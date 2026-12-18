// Package user implements UserService.
package user

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/audit"
	"github.com/UnknowUser0/golan-event/pkg/auth"
)

const roleSuperAdmin = "super_admin"

// bootstrapLock serializes super-admin bootstrap across replicas so two
// first logins can never both become the "first" super admin.
const bootstrapLock = 7_301_001

type Server struct {
	userv1.UnimplementedUserServiceServer
	DB *pgxpool.Pool
	// BootstrapEmail is BOOTSTRAP_SUPERADMIN_EMAIL (may be empty).
	BootstrapEmail string
	// WhatsApp sends verification codes; nil means the feature is not set up.
	WhatsApp WhatsApp
	// DeleteIdentity removes the person from the login provider; nil means account deletion is not set up.
	DeleteIdentity func(ctx context.Context, sub string) error
}

// WarnIfBootstrapIgnored logs once at start when the bootstrap email can no
// longer apply (spec §8a: ignored with a warning once a super admin exists).
func (s *Server) WarnIfBootstrapIgnored(ctx context.Context) error {
	if s.BootstrapEmail == "" {
		return nil
	}
	exists, err := s.superAdminExists(ctx, s.DB)
	if err == nil && exists {
		slog.Warn("BOOTSTRAP_SUPERADMIN_EMAIL is ignored: a super admin already exists; use `user-svc grant-superadmin --email`")
	}
	return err
}

func (s *Server) GetMe(ctx context.Context, _ *userv1.GetMeRequest) (*userv1.GetMeResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if c.Email == "" {
		// Logto must put email in the access token (logto-bootstrap sets the
		// custom claims); without it organizers can't invite this user.
		return nil, status.Error(codes.FailedPrecondition, "access token has no email claim")
	}
	_, err = s.DB.Exec(ctx, `
		INSERT INTO users (id, email, email_verified, name, picture) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET email = $2, email_verified = $3, name = $4, picture = $5, updated_at = now()
		WHERE (users.email, users.email_verified, users.name, users.picture) IS DISTINCT FROM ($2, $3, $4, $5)`,
		c.Sub, c.Email, c.EmailVerified, c.Name, c.Picture)
	if err != nil {
		return nil, err
	}
	if s.BootstrapEmail != "" && c.EmailVerified && strings.EqualFold(c.Email, s.BootstrapEmail) {
		if err := s.bootstrap(ctx, c.Sub); err != nil {
			return nil, err
		}
	}
	u, err := s.get(ctx, c.Sub)
	if err != nil {
		return nil, err
	}
	// Onboarding answers are the person's own; only they get them back.
	if err := s.DB.QueryRow(ctx, `SELECT coalesce(birth_date::text, ''), gender, country, city FROM users WHERE id = $1`, c.Sub).
		Scan(&u.BirthDate, &u.Gender, &u.Country, &u.City); err != nil {
		return nil, err
	}
	return &userv1.GetMeResponse{User: u}, nil
}

// bootstrap grants super admin to userID only while nobody has it.
func (s *Server) bootstrap(ctx context.Context, userID string) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, bootstrapLock); err != nil {
			return err
		}
		exists, err := s.superAdminExists(ctx, tx)
		if err != nil || exists {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO user_roles (user_id, role, granted_by) VALUES ($1, $2, 'bootstrap')`, userID, roleSuperAdmin); err != nil {
			return err
		}
		slog.Info("super admin bootstrapped", "user_id", userID)
		return record(ctx, tx, "bootstrap", "grant_super_admin", userID)
	})
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (s *Server) superAdminExists(ctx context.Context, q querier) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_roles WHERE role = $1)`, roleSuperAdmin).Scan(&ok)
	return ok, err
}

// Name is this service's name in the central audit trail.
const Name = "user-svc"

// record keeps the local privilege log and stages the central audit fact.
func record(ctx context.Context, tx pgx.Tx, actor, action, target string) error {
	if _, err := tx.Exec(ctx, `INSERT INTO audit_log (actor, action, target) VALUES ($1, $2, $3)`, actor, action, target); err != nil {
		return err
	}
	return audit.Record(ctx, tx, Name, actor, "user."+action, "user", target, nil)
}

// GrantSuperAdmin is the `user-svc grant-superadmin --email` command. The
// user must have signed in once (users only exist after a Logto login).
func GrantSuperAdmin(ctx context.Context, db *pgxpool.Pool, email, actor string) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var id string
		var verified bool
		err := tx.QueryRow(ctx, `SELECT id, email_verified FROM users WHERE lower(email) = lower($1)`, email).Scan(&id, &verified)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("no user with email %q: they must sign in once first", email)
		}
		if err != nil {
			return err
		}
		if !verified {
			return fmt.Errorf("email %q is not verified", email)
		}
		tag, err := tx.Exec(ctx, `INSERT INTO user_roles (user_id, role, granted_by) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, id, roleSuperAdmin, actor)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			slog.Info("already a super admin", "user_id", id)
			return nil
		}
		return record(ctx, tx, actor, "grant_super_admin", id)
	})
}

func (s *Server) get(ctx context.Context, id string) (*userv1.User, error) {
	u := &userv1.User{}
	var created time.Time
	err := s.DB.QueryRow(ctx, `
		SELECT u.id, u.email, u.email_verified, coalesce(nullif(u.display_name, ''), u.name), u.picture, u.created_at,
		       coalesce(array_agg(r.role) FILTER (WHERE r.role IS NOT NULL), '{}'),
		       u.avatar_media_id, u.banner_media_id, CASE WHEN u.phone_verified_at IS NULL THEN '' ELSE u.phone END,
		       u.phone_verified_at IS NOT NULL, u.onboarded_at IS NOT NULL
		FROM users u LEFT JOIN user_roles r ON r.user_id = u.id
		WHERE u.id = $1 GROUP BY u.id`, id).
		Scan(&u.Id, &u.Email, &u.EmailVerified, &u.Name, &u.Picture, &created, &u.Roles,
			&u.AvatarMediaId, &u.BannerMediaId, &u.Phone, &u.PhoneVerified, &u.Onboarded)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	if err != nil {
		return nil, err
	}
	u.CreatedAt = timestamppb.New(created)
	u.Phone = maskPhone(u.Phone)
	if u.Permissions, err = s.permissionsOf(ctx, s.DB, id); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Server) GetUser(ctx context.Context, r *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	u, err := s.get(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	return &userv1.GetUserResponse{User: u}, nil
}

func (s *Server) FindUserByEmail(ctx context.Context, r *userv1.FindUserByEmailRequest) (*userv1.FindUserByEmailResponse, error) {
	var ids []string
	rows, err := s.DB.Query(ctx, `SELECT id FROM users WHERE lower(email) = lower($1) AND email_verified ORDER BY created_at LIMIT 2`, strings.TrimSpace(r.GetEmail()))
	if err != nil {
		return nil, err
	}
	ids, err = pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	switch len(ids) {
	case 0:
		return nil, status.Error(codes.NotFound, "no user with that verified email; they must sign in once first")
	case 1:
	default:
		return nil, status.Error(codes.FailedPrecondition, "email belongs to more than one account")
	}
	u, err := s.get(ctx, ids[0])
	if err != nil {
		return nil, err
	}
	return &userv1.FindUserByEmailResponse{User: u}, nil
}

func (s *Server) IsSuperAdmin(ctx context.Context, r *userv1.IsSuperAdminRequest) (*userv1.IsSuperAdminResponse, error) {
	var ok bool
	err := s.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_roles WHERE user_id = $1 AND role = $2)`, r.GetUserId(), roleSuperAdmin).Scan(&ok)
	return &userv1.IsSuperAdminResponse{SuperAdmin: ok}, err
}

func (s *Server) GetUserAdmin(ctx context.Context, r *userv1.GetUserAdminRequest) (*userv1.GetUserAdminResponse, error) {
	if _, err := s.require(ctx, PermUsersRead); err != nil {
		return nil, err
	}
	u, err := s.get(ctx, r.GetUserId())
	if err != nil {
		return nil, err
	}
	return &userv1.GetUserAdminResponse{User: u}, nil
}

func (s *Server) ListUsers(ctx context.Context, r *userv1.ListUsersRequest) (*userv1.ListUsersResponse, error) {
	if _, err := s.require(ctx, PermUsersRead); err != nil {
		return nil, err
	}
	size := r.GetPageSize()
	if size <= 0 || size > 100 {
		size = 50
	}
	// Keyset paging on id: stable while users sign up concurrently.
	rows, err := s.DB.Query(ctx, `
		SELECT id FROM users
		WHERE id > $1 AND ($2 = '' OR email ILIKE '%' || $2 || '%' OR name ILIKE '%' || $2 || '%')
		ORDER BY id LIMIT $3`, r.GetPageToken(), r.GetQuery(), size+1)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	resp := &userv1.ListUsersResponse{}
	if len(ids) > int(size) {
		ids = ids[:size]
		resp.NextPageToken = ids[len(ids)-1]
	}
	// ponytail: one query per row (max 100, admin-only page) — join roles into
	// the list query if this page ever gets hot.
	for _, id := range ids {
		u, err := s.get(ctx, id)
		if err != nil {
			return nil, err
		}
		resp.Users = append(resp.Users, u)
	}
	return resp, nil
}

func (s *Server) DeleteMyAccount(ctx context.Context, _ *userv1.DeleteMyAccountRequest) (*userv1.DeleteMyAccountResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if s.DeleteIdentity == nil {
		return nil, status.Error(codes.FailedPrecondition, "account deletion is not set up on this server")
	}
	if ok, err := s.IsSuperAdmin(ctx, &userv1.IsSuperAdminRequest{UserId: c.Sub}); err != nil {
		return nil, err
	} else if ok.GetSuperAdmin() {
		return nil, status.Error(codes.FailedPrecondition, "a super admin cannot delete their own account")
	}
	// Wipe first: if the identity delete fails the person can simply retry, and
	// nothing personal is left behind in the meantime.
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE users SET email = 'deleted-' || id || '@deleted.invalid', email_verified = false, name = '', picture = '',
			display_name = 'Pengguna terhapus', birth_date = NULL, gender = '', country = '', city = '', avatar_media_id = '', banner_media_id = '',
			phone = '', phone_verified_at = NULL, onboarded_at = NULL, updated_at = now() WHERE id = $1`, c.Sub); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1`, c.Sub); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM phone_verifications WHERE user_id = $1`, c.Sub); err != nil {
			return err
		}
		return record(ctx, tx, c.Sub, "delete_account", c.Sub)
	})
	if err != nil {
		return nil, err
	}
	if err := s.DeleteIdentity(ctx, c.Sub); err != nil {
		return nil, status.Error(codes.Unavailable, "could not remove the login identity, try again")
	}
	return &userv1.DeleteMyAccountResponse{}, nil
}
