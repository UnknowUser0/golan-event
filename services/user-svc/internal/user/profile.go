package user

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
)

const (
	codeTTL       = 10 * time.Minute
	resendAfter   = 60 * time.Second
	maxSendPerDay = 5
	maxAttempts   = 5
	maxSetupFails = 10
	setupLockFor  = 15 * time.Minute
)

func sum(parts ...string) string {
	h := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(h[:])
}

func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// normalizePhone turns 08xx, 62xx and +62xx into 62xx and rejects the rest.
func normalizePhone(in string) (string, error) {
	var b strings.Builder
	for i, r := range strings.TrimSpace(in) {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '+' && i == 0, r == ' ', r == '-', r == '(', r == ')':
		default:
			return "", status.Error(codes.InvalidArgument, "phone: digits only, like 0812 3456 7890")
		}
	}
	d := b.String()
	if strings.HasPrefix(d, "0") {
		d = "62" + d[1:]
	}
	if !strings.HasPrefix(d, "62") || len(d) < 10 || len(d) > 15 {
		return "", status.Error(codes.InvalidArgument, "phone: use an Indonesian mobile number, like 0812 3456 7890")
	}
	return d, nil
}

func maskPhone(p string) string {
	if len(p) < 8 {
		return ""
	}
	return "+" + p[:4] + "****" + p[len(p)-3:]
}

func (s *Server) me(ctx context.Context) (auth.Claims, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return c, err
	}
	if _, err := s.GetMe(ctx, &userv1.GetMeRequest{}); err != nil { // makes sure the row exists
		return c, err
	}
	return c, nil
}

func (s *Server) CompleteOnboarding(ctx context.Context, r *userv1.CompleteOnboardingRequest) (*userv1.CompleteOnboardingResponse, error) {
	c, err := s.me(ctx)
	if err != nil {
		return nil, err
	}
	name, country, city := strings.TrimSpace(r.GetDisplayName()), strings.TrimSpace(r.GetCountry()), strings.TrimSpace(r.GetCity())
	if n := utf8.RuneCountInString(name); n < 2 || n > 60 {
		return nil, status.Error(codes.InvalidArgument, "display_name: 2 to 60 characters")
	}
	born, err := time.Parse(time.DateOnly, r.GetBirthDate())
	if err != nil || born.After(time.Now().AddDate(-13, 0, 0)) || born.Before(time.Now().AddDate(-120, 0, 0)) {
		return nil, status.Error(codes.InvalidArgument, "birth_date: a valid date, at least 13 years ago")
	}
	if g := r.GetGender(); g != "male" && g != "female" && g != "undisclosed" {
		return nil, status.Error(codes.InvalidArgument, `gender must be "male", "female" or "undisclosed"`)
	}
	// shortcut: country/city are only length-checked here; the web form offers the CountriesNow list. Validate against it if free text becomes a problem.
	if n, m := utf8.RuneCountInString(country), utf8.RuneCountInString(city); n < 2 || n > 80 || m < 2 || m > 80 {
		return nil, status.Error(codes.InvalidArgument, "country and city: 2 to 80 characters")
	}
	if _, err := s.DB.Exec(ctx, `UPDATE users SET display_name = $2, birth_date = $3, gender = $4, country = $5, city = $6,
		onboarded_at = coalesce(onboarded_at, now()), updated_at = now() WHERE id = $1`, c.Sub, name, born, r.GetGender(), country, city); err != nil {
		return nil, err
	}
	u, err := s.get(ctx, c.Sub)
	return &userv1.CompleteOnboardingResponse{User: u}, err
}

func validMedia(id string) bool { return id == "" || uuid.Validate(id) == nil }

func (s *Server) UpdateProfile(ctx context.Context, r *userv1.UpdateProfileRequest) (*userv1.UpdateProfileResponse, error) {
	c, err := s.me(ctx)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(r.GetDisplayName())
	if n := utf8.RuneCountInString(name); n != 0 && (n < 2 || n > 60) {
		return nil, status.Error(codes.InvalidArgument, "display_name: 2 to 60 characters")
	}
	if !validMedia(r.GetAvatarMediaId()) || !validMedia(r.GetBannerMediaId()) {
		return nil, status.Error(codes.InvalidArgument, "media id is not valid")
	}
	if _, err := s.DB.Exec(ctx, `UPDATE users SET display_name = $2, avatar_media_id = $3, banner_media_id = $4, updated_at = now() WHERE id = $1`,
		c.Sub, name, r.GetAvatarMediaId(), r.GetBannerMediaId()); err != nil {
		return nil, err
	}
	u, err := s.get(ctx, c.Sub)
	return &userv1.UpdateProfileResponse{User: u}, err
}

func (s *Server) StartPhoneVerification(ctx context.Context, r *userv1.StartPhoneVerificationRequest) (*userv1.StartPhoneVerificationResponse, error) {
	c, err := s.me(ctx)
	if err != nil {
		return nil, err
	}
	if s.WhatsApp == nil {
		return nil, status.Error(codes.FailedPrecondition, "WhatsApp verification is not set up on this server")
	}
	phone, err := normalizePhone(r.GetPhone())
	if err != nil {
		return nil, err
	}
	var taken bool
	if err := s.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE phone = $1 AND phone_verified_at IS NOT NULL AND id <> $2)`, phone, c.Sub).Scan(&taken); err != nil {
		return nil, err
	}
	if taken {
		return nil, status.Error(codes.AlreadyExists, "that number is already used by another account")
	}
	var sentAt time.Time
	var day time.Time
	var dayN int
	err = s.DB.QueryRow(ctx, `SELECT sent_at, day, day_sent FROM phone_verifications WHERE user_id = $1`, c.Sub).Scan(&sentAt, &day, &dayN)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err == nil {
		if wait := time.Until(sentAt.Add(resendAfter)); wait > 0 {
			return nil, status.Errorf(codes.ResourceExhausted, "wait %d seconds before asking for another code", int(wait.Seconds())+1)
		}
		if day.Format("2006-01-02") == time.Now().Format("2006-01-02") && dayN >= maxSendPerDay {
			return nil, status.Error(codes.ResourceExhausted, "too many codes today, try again tomorrow")
		}
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return nil, err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	if _, err := s.DB.Exec(ctx, `
		INSERT INTO phone_verifications (user_id, phone, code_hash, expires_at)
		VALUES ($1, $2, $3, now() + $4::interval)
		ON CONFLICT (user_id) DO UPDATE SET phone = $2, code_hash = $3, expires_at = now() + $4::interval, attempts = 0, sent_at = now(),
		  day_sent = CASE WHEN phone_verifications.day = current_date THEN phone_verifications.day_sent + 1 ELSE 1 END, day = current_date`,
		c.Sub, phone, sum(c.Sub, phone, code), fmt.Sprintf("%d seconds", int(codeTTL.Seconds()))); err != nil {
		return nil, err
	}
	text := "Kode verifikasi Golan Event: " + code + "\nBerlaku 10 menit. Jangan bagikan kode ini ke siapa pun."
	if err := s.WhatsApp.Send(ctx, phone, text); err != nil {
		slog.Error("whatsapp send failed", "err", err)
		return nil, status.Error(codes.Unavailable, "could not send the WhatsApp message, try again in a moment")
	}
	return &userv1.StartPhoneVerificationResponse{RetryAfterSeconds: int32(resendAfter.Seconds())}, nil
}

func (s *Server) ConfirmPhoneVerification(ctx context.Context, r *userv1.ConfirmPhoneVerificationRequest) (*userv1.ConfirmPhoneVerificationResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var phone, hash string
		var exp time.Time
		var attempts int
		err := tx.QueryRow(ctx, `SELECT phone, code_hash, expires_at, attempts FROM phone_verifications WHERE user_id = $1 FOR UPDATE`, c.Sub).Scan(&phone, &hash, &exp, &attempts)
		if errors.Is(err, pgx.ErrNoRows) {
			return status.Error(codes.FailedPrecondition, "ask for a code first")
		}
		if err != nil {
			return err
		}
		if time.Now().After(exp) {
			return status.Error(codes.FailedPrecondition, "the code has expired, ask for a new one")
		}
		if attempts >= maxAttempts {
			return status.Error(codes.ResourceExhausted, "too many wrong codes, ask for a new one")
		}
		if !same(hash, sum(c.Sub, phone, strings.TrimSpace(r.GetCode()))) {
			// The failed attempt must persist, so commit it and return the error after.
			if _, err := tx.Exec(ctx, `UPDATE phone_verifications SET attempts = attempts + 1 WHERE user_id = $1`, c.Sub); err != nil {
				return err
			}
			return errWrongCode
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET phone = $2, phone_verified_at = now(), updated_at = now() WHERE id = $1`, c.Sub, phone); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM phone_verifications WHERE user_id = $1`, c.Sub)
		return err
	})
	if errors.Is(err, errWrongCode) {
		return nil, status.Error(codes.InvalidArgument, "that code is not right")
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return nil, status.Error(codes.AlreadyExists, "that number is already used by another account")
	}
	if err != nil {
		return nil, err
	}
	u, err := s.get(ctx, c.Sub)
	return &userv1.ConfirmPhoneVerificationResponse{User: u}, err
}

// errWrongCode lets the attempt counter commit, then reports the mistake.
var errWrongCode = errors.New("wrong code")

// ---- first-run setup

// EnsureSetupCode runs at start. While no super admin exists there is exactly one
// setup code: SETUP_CODE if given, else a random one printed once in this log.
func (s *Server) EnsureSetupCode(ctx context.Context, fromEnv string) error {
	exists, err := s.superAdminExists(ctx, s.DB)
	if err != nil {
		return err
	}
	if exists {
		_, err = s.DB.Exec(ctx, `DELETE FROM setup_code`)
		return err
	}
	code := fromEnv
	if code == "" {
		var have bool
		if err := s.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM setup_code)`).Scan(&have); err != nil || have {
			return err
		}
		b := make([]byte, 10)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		code = base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
	}
	tag, err := s.DB.Exec(ctx, `INSERT INTO setup_code (id, code_hash) VALUES (1, $1)
		ON CONFLICT (id) DO UPDATE SET code_hash = $1, failed = 0, locked_until = NULL WHERE setup_code.code_hash <> $1`, sum("setup", code))
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 && fromEnv == "" {
		slog.Warn("FIRST SETUP: there is no super admin yet. Open /siapkan, sign in with Google and enter this code", "setup_code", code)
	}
	return nil
}

func (s *Server) GetSetupStatus(ctx context.Context, _ *userv1.GetSetupStatusRequest) (*userv1.GetSetupStatusResponse, error) {
	exists, err := s.superAdminExists(ctx, s.DB)
	return &userv1.GetSetupStatusResponse{Needed: !exists}, err
}

func (s *Server) ClaimSuperAdmin(ctx context.Context, r *userv1.ClaimSuperAdminRequest) (*userv1.ClaimSuperAdminResponse, error) {
	c, err := s.me(ctx)
	if err != nil {
		return nil, err
	}
	if !c.EmailVerified {
		return nil, status.Error(codes.FailedPrecondition, "your email is not verified")
	}
	var wrong bool
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, bootstrapLock); err != nil {
			return err
		}
		if exists, err := s.superAdminExists(ctx, tx); err != nil {
			return err
		} else if exists {
			return status.Error(codes.FailedPrecondition, "setup is already done")
		}
		var hash string
		var failed int
		var locked *time.Time
		err := tx.QueryRow(ctx, `SELECT code_hash, failed, locked_until FROM setup_code WHERE id = 1 FOR UPDATE`).Scan(&hash, &failed, &locked)
		if errors.Is(err, pgx.ErrNoRows) {
			return status.Error(codes.FailedPrecondition, "no setup code exists: restart user-svc to create one")
		}
		if err != nil {
			return err
		}
		if locked != nil && time.Now().Before(*locked) {
			return status.Error(codes.ResourceExhausted, "too many wrong codes, try again in a few minutes")
		}
		if !same(hash, sum("setup", strings.TrimSpace(r.GetSetupCode()))) {
			failed++
			var until *time.Time
			if failed >= maxSetupFails {
				t := time.Now().Add(setupLockFor)
				until, failed = &t, 0
			}
			if _, err := tx.Exec(ctx, `UPDATE setup_code SET failed = $1, locked_until = $2 WHERE id = 1`, failed, until); err != nil {
				return err
			}
			wrong = true
			return nil // commit the counter, report below
		}
		if _, err := tx.Exec(ctx, `INSERT INTO user_roles (user_id, role, granted_by) VALUES ($1, $2, 'setup')`, c.Sub, roleSuperAdmin); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM setup_code`); err != nil {
			return err
		}
		slog.Info("super admin claimed through setup", "user_id", c.Sub)
		return record(ctx, tx, "setup", "grant_super_admin", c.Sub)
	})
	if err != nil {
		return nil, err
	}
	if wrong {
		return nil, status.Error(codes.InvalidArgument, "that setup code is not right")
	}
	u, err := s.get(ctx, c.Sub)
	return &userv1.ClaimSuperAdminResponse{User: u}, err
}
