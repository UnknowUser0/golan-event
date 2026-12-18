// Package organizer implements OrganizerService: organizations, members,
// KYC and the payout account.
package organizer

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	mediav1 "github.com/UnknowUser0/golan-event/gen/go/golan/media/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/audit"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/crypto"
	"github.com/UnknowUser0/golan-event/pkg/paging"
)

type Server struct {
	orgv1.UnimplementedOrganizerServiceServer
	DB     *pgxpool.Pool
	Users  userv1.UserServiceClient
	Media  mediav1.MediaServiceClient
	Sealer *crypto.Sealer
}

var (
	slugRe    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$`)
	bankRe    = regexp.MustCompile(`^[a-z0-9_]{2,30}$`) // Midtrans Payouts bank codes, e.g. "bca"
	accountRe = regexp.MustCompile(`^[0-9]{5,20}$`)
	phoneRe   = regexp.MustCompile(`^\+?[0-9]{8,15}$`)
)

var roleNames = map[orgv1.Role]string{
	orgv1.Role_ROLE_OWNER:         "owner",
	orgv1.Role_ROLE_STAFF_CHECKIN: "staff_checkin",
	orgv1.Role_ROLE_FINANCE:       "finance",
}

func roleOf(s string) orgv1.Role {
	for r, n := range roleNames {
		if n == s {
			return r
		}
	}
	return orgv1.Role_ROLE_UNSPECIFIED
}

var kycStatuses = map[string]orgv1.KycStatus{
	"":         orgv1.KycStatus_KYC_STATUS_NOT_SUBMITTED,
	"pending":  orgv1.KycStatus_KYC_STATUS_PENDING,
	"approved": orgv1.KycStatus_KYC_STATUS_APPROVED,
	"rejected": orgv1.KycStatus_KYC_STATUS_REJECTED,
}

// requireRole returns the caller if they are a member with one of roles
// (any member when roles is empty). Non-members get NotFound, not
// PermissionDenied, so org ids can't be probed for draft data.
func (s *Server) requireRole(ctx context.Context, orgID string, roles ...orgv1.Role) (auth.Claims, orgv1.Role, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return c, 0, err
	}
	if _, err := uuid.Parse(orgID); err != nil {
		return c, 0, status.Error(codes.InvalidArgument, "invalid organization id")
	}
	var role string
	err = s.DB.QueryRow(ctx, `SELECT role FROM members WHERE organization_id = $1 AND user_id = $2`, orgID, c.Sub).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, 0, status.Error(codes.NotFound, "organization not found")
	}
	if err != nil {
		return c, 0, err
	}
	r := roleOf(role)
	if len(roles) > 0 && !slices.Contains(roles, r) {
		return c, r, status.Errorf(codes.PermissionDenied, "requires role %v", roles)
	}
	return c, r, nil
}

func (s *Server) requireSuperAdmin(ctx context.Context) (auth.Claims, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return c, err
	}
	r, err := s.Users.HasPermission(ctx, &userv1.HasPermissionRequest{UserId: c.Sub, Permission: "org.verify"})
	if err != nil {
		return c, err
	}
	if !r.Allowed {
		return c, status.Error(codes.PermissionDenied, "you do not have permission: org.verify")
	}
	return c, nil
}

// Name is this service's name in the central audit trail.
const Name = "organizer-svc"

// record keeps the organization's own log and stages the central audit
// fact in the same transaction.
func record(ctx context.Context, tx pgx.Tx, orgID, actor, action string, detail map[string]any) error {
	if detail == nil {
		detail = map[string]any{}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO audit_log (organization_id, actor, action, detail) VALUES ($1, $2, $3, $4)`, orgID, actor, action, detail); err != nil {
		return err
	}
	return audit.Record(ctx, tx, Name, actor, "organizer."+action, "organization", orgID, detail)
}

const orgCols = `o.id, o.slug, o.name, o.description, o.logo_media_id, coalesce(k.status, ''), o.created_at,
	o.org_type, o.country, o.city, o.address, o.postal_code, o.contact_email, o.contact_phone, o.pic_name, o.banner_media_id, o.topics, coalesce(to_char(o.founded_on, 'YYYY-MM-DD'), '')`

// scanOrg reads orgCols, then any extra columns the query appended.
func scanOrg(row pgx.Row, extra ...any) (*orgv1.Organization, error) {
	o := &orgv1.Organization{}
	var id uuid.UUID
	var kyc string
	var created time.Time
	dest := append([]any{&id, &o.Slug, &o.Name, &o.Description, &o.LogoMediaId, &kyc, &created,
		&o.OrgType, &o.Country, &o.City, &o.Address, &o.PostalCode, &o.ContactEmail, &o.ContactPhone, &o.PicName, &o.BannerMediaId, &o.Topics, &o.FoundedOn}, extra...)
	if err := row.Scan(dest...); err != nil {
		return nil, err
	}
	o.Id, o.KycStatus, o.CreatedAt = id.String(), kycStatuses[kyc], timestamppb.New(created)
	return o, nil
}

func (s *Server) getOrg(ctx context.Context, id string) (*orgv1.Organization, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid organization id")
	}
	o, err := scanOrg(s.DB.QueryRow(ctx, `SELECT `+orgCols+` FROM organizations o LEFT JOIN kyc k ON k.organization_id = o.id WHERE o.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "organization not found")
	}
	return o, err
}

var orgTypes = []string{"individual", "community", "foundation", "cv", "pt", "other"}

var topicRe = regexp.MustCompile(`^[a-z0-9-]{2,30}$`)

// cleanTopics trims, lower-cases and de-duplicates; 1 to 3 topics are required.
func cleanTopics(in []string) ([]string, error) {
	out := make([]string, 0, 3)
	for _, v := range in {
		v = strings.ToLower(strings.TrimSpace(v))
		if !topicRe.MatchString(v) {
			return nil, status.Error(codes.InvalidArgument, "topic must be 2-30 of a-z, 0-9 and dashes")
		}
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	if len(out) < 1 || len(out) > 3 {
		return nil, status.Error(codes.InvalidArgument, "choose 1 to 3 topics")
	}
	return out, nil
}

// between reports whether v has lo..hi characters.
func between(v string, lo, hi int) bool { n := len([]rune(v)); return n >= lo && n <= hi }

func (s *Server) CreateOrganization(ctx context.Context, r *orgv1.CreateOrganizationRequest) (*orgv1.CreateOrganizationResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	t := func(v string) string { return strings.TrimSpace(v) }
	name, legal, email := t(r.GetName()), t(r.GetLegalName()), strings.ToLower(t(r.GetContactEmail()))
	switch {
	case !between(name, 2, 100):
		return nil, status.Error(codes.InvalidArgument, "name must be 2-100 characters")
	case !slugRe.MatchString(r.GetSlug()):
		return nil, status.Error(codes.InvalidArgument, "slug must be 3-40 of a-z, 0-9 and dashes")
	case !slices.Contains(orgTypes, r.GetOrgType()):
		return nil, status.Errorf(codes.InvalidArgument, "org_type must be one of %v", orgTypes)
	case !between(legal, 2, 150):
		return nil, status.Error(codes.InvalidArgument, "legal name must be 2-150 characters")
	case !between(t(r.GetCountry()), 2, 80) || !between(t(r.GetCity()), 2, 80):
		return nil, status.Error(codes.InvalidArgument, "country and city: 2-80 characters")
	case !between(t(r.GetAddress()), 8, 300):
		return nil, status.Error(codes.InvalidArgument, "address must be 8-300 characters")
	case len(t(r.GetPostalCode())) > 12 || !between(t(r.GetPicName()), 2, 80):
		return nil, status.Error(codes.InvalidArgument, "postal code up to 12 characters; person in charge 2-80 characters")
	case len(email) > 120 || !strings.Contains(email, "@") || !phoneRe.MatchString(t(r.GetContactPhone())):
		return nil, status.Error(codes.InvalidArgument, "contact email and phone (digits, 8-15) are required")
	}
	topics, err := cleanTopics(r.GetTopics())
	if err != nil {
		return nil, err
	}
	founded, err := parseFounded(r.GetFoundedOn())
	if err != nil {
		return nil, err
	}
	if c.Email == "" {
		return nil, status.Error(codes.FailedPrecondition, "account has no email")
	}
	if err := s.checkDocument(ctx, r.GetDocumentMediaId()); err != nil {
		return nil, err
	}
	id := uuid.Must(uuid.NewV7())
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO organizations (id, slug, name, description, created_by, org_type, country, city, address, postal_code, contact_email, contact_phone, pic_name, topics, founded_on)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`,
			id, r.GetSlug(), name, t(r.GetDescription()), c.Sub, r.GetOrgType(), t(r.GetCountry()), t(r.GetCity()), t(r.GetAddress()),
			t(r.GetPostalCode()), email, t(r.GetContactPhone()), t(r.GetPicName()), topics, founded)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO members (organization_id, user_id, role, email, name) VALUES ($1, $2, 'owner', $3, $4)`, id, c.Sub, c.Email, c.Name); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO kyc (organization_id, legal_name, document_media_id, status) VALUES ($1, $2, $3, 'pending')`, id, legal, r.GetDocumentMediaId()); err != nil {
			return err
		}
		return record(ctx, tx, id.String(), c.Sub, "create_organization", nil)
	})
	if isUnique(err) {
		return nil, status.Error(codes.AlreadyExists, "slug is taken")
	}
	if err != nil {
		return nil, err
	}
	o, err := s.getOrg(ctx, id.String())
	return &orgv1.CreateOrganizationResponse{Organization: o}, err
}

// checkDocument: media-svc only returns a private document to its uploader, so
// reading it also proves the caller uploaded it.
func (s *Server) checkDocument(ctx context.Context, mediaID string) error {
	m, err := s.Media.GetMedia(ctx, &mediav1.GetMediaRequest{Id: mediaID})
	if err != nil {
		return err
	}
	if m.Media.Purpose != mediav1.Purpose_PURPOSE_PRIVATE_DOCUMENT || m.Media.Status != mediav1.Status_STATUS_READY {
		return status.Error(codes.FailedPrecondition, "document must be a scanned private document")
	}
	return nil
}

func isUnique(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

func (s *Server) GetOrganization(ctx context.Context, r *orgv1.GetOrganizationRequest) (*orgv1.GetOrganizationResponse, error) {
	o, err := s.getOrg(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	return &orgv1.GetOrganizationResponse{Organization: o}, nil
}

func (s *Server) ListMyOrganizations(ctx context.Context, _ *orgv1.ListMyOrganizationsRequest) (*orgv1.ListMyOrganizationsResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.orgsOf(ctx, c.Sub)
}

func (s *Server) ListUserOrganizations(ctx context.Context, r *orgv1.ListUserOrganizationsRequest) (*orgv1.ListMyOrganizationsResponse, error) {
	if _, err := s.requireSuperAdmin(ctx); err != nil {
		return nil, err
	}
	return s.orgsOf(ctx, r.GetUserId())
}

func (s *Server) orgsOf(ctx context.Context, userID string) (*orgv1.ListMyOrganizationsResponse, error) {
	rows, err := s.DB.Query(ctx, `SELECT `+orgCols+`, m.role FROM members m
		JOIN organizations o ON o.id = m.organization_id LEFT JOIN kyc k ON k.organization_id = o.id
		WHERE m.user_id = $1 ORDER BY o.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	resp := &orgv1.ListMyOrganizationsResponse{}
	for rows.Next() {
		var role string
		o, err := scanOrg(rows, &role)
		if err != nil {
			return nil, err
		}
		resp.Organizations = append(resp.Organizations, o)
		resp.Roles = append(resp.Roles, roleOf(role))
	}
	return resp, rows.Err()
}

// parseFounded accepts an empty date (nil) or YYYY-MM-DD between 1900 and today.
func parseFounded(v string) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	d, err := time.Parse(time.DateOnly, v)
	if err != nil || d.Year() < 1900 || d.After(time.Now()) {
		return nil, status.Error(codes.InvalidArgument, "founded_on: a date from 1900 until today")
	}
	return &d, nil
}

func (s *Server) UpdateOrganization(ctx context.Context, r *orgv1.UpdateOrganizationRequest) (*orgv1.UpdateOrganizationResponse, error) {
	c, _, err := s.requireRole(ctx, r.GetId(), orgv1.Role_ROLE_OWNER)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(r.GetName())
	if l := len([]rune(name)); l < 2 || l > 100 {
		return nil, status.Error(codes.InvalidArgument, "name must be 2-100 characters")
	}
	for _, m := range []string{r.GetLogoMediaId(), r.GetBannerMediaId()} {
		if m != "" && uuid.Validate(m) != nil {
			return nil, status.Error(codes.InvalidArgument, "media id is not valid")
		}
	}
	topics, err := cleanTopics(r.GetTopics())
	if err != nil {
		return nil, err
	}
	founded, err := parseFounded(r.GetFoundedOn())
	if err != nil {
		return nil, err
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE organizations SET name = $2, description = $3, logo_media_id = $4, banner_media_id = $5, topics = $6, founded_on = $7 WHERE id = $1`,
			r.GetId(), name, strings.TrimSpace(r.GetDescription()), r.GetLogoMediaId(), r.GetBannerMediaId(), topics, founded); err != nil {
			return err
		}
		return record(ctx, tx, r.GetId(), c.Sub, "update_organization", nil)
	})
	if err != nil {
		return nil, err
	}
	o, err := s.getOrg(ctx, r.GetId())
	return &orgv1.UpdateOrganizationResponse{Organization: o}, err
}

func (s *Server) ListMembers(ctx context.Context, r *orgv1.ListMembersRequest) (*orgv1.ListMembersResponse, error) {
	if _, _, err := s.requireRole(ctx, r.GetOrganizationId()); err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(ctx, `SELECT user_id, email, name, role FROM members WHERE organization_id = $1 ORDER BY added_at`, r.GetOrganizationId())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	resp := &orgv1.ListMembersResponse{}
	for rows.Next() {
		m := &orgv1.Member{}
		var role string
		if err := rows.Scan(&m.UserId, &m.Email, &m.Name, &role); err != nil {
			return nil, err
		}
		m.Role = roleOf(role)
		resp.Members = append(resp.Members, m)
	}
	return resp, rows.Err()
}

func (s *Server) AddMember(ctx context.Context, r *orgv1.AddMemberRequest) (*orgv1.AddMemberResponse, error) {
	c, _, err := s.requireRole(ctx, r.GetOrganizationId(), orgv1.Role_ROLE_OWNER)
	if err != nil {
		return nil, err
	}
	role, ok := roleNames[r.GetRole()]
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "role is required")
	}
	u, err := s.Users.FindUserByEmail(ctx, &userv1.FindUserByEmailRequest{Email: r.GetEmail()})
	if err != nil {
		return nil, err // NotFound explains the invitee must sign in once
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO members (organization_id, user_id, role, email, name) VALUES ($1, $2, $3, $4, $5)`,
			r.GetOrganizationId(), u.User.Id, role, u.User.Email, u.User.Name)
		if err != nil {
			return err
		}
		return record(ctx, tx, r.GetOrganizationId(), c.Sub, "add_member", map[string]any{"user_id": u.User.Id, "role": role})
	})
	if isUnique(err) {
		return nil, status.Error(codes.AlreadyExists, "already a member")
	}
	if err != nil {
		return nil, err
	}
	return &orgv1.AddMemberResponse{Member: &orgv1.Member{UserId: u.User.Id, Email: u.User.Email, Name: u.User.Name, Role: r.GetRole()}}, nil
}

func (s *Server) RemoveMember(ctx context.Context, r *orgv1.RemoveMemberRequest) (*orgv1.RemoveMemberResponse, error) {
	c, _, err := s.requireRole(ctx, r.GetOrganizationId(), orgv1.Role_ROLE_OWNER)
	if err != nil {
		return nil, err
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// Lock the org row so two owners removing each other can't leave none.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM organizations WHERE id = $1 FOR UPDATE`, r.GetOrganizationId()); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM members WHERE organization_id = $1 AND user_id = $2`, r.GetOrganizationId(), r.GetUserId())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return status.Error(codes.NotFound, "not a member")
		}
		var owners int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM members WHERE organization_id = $1 AND role = 'owner'`, r.GetOrganizationId()).Scan(&owners); err != nil {
			return err
		}
		if owners == 0 {
			return status.Error(codes.FailedPrecondition, "an organization needs at least one owner")
		}
		return record(ctx, tx, r.GetOrganizationId(), c.Sub, "remove_member", map[string]any{"user_id": r.GetUserId()})
	})
	if err != nil {
		return nil, err
	}
	return &orgv1.RemoveMemberResponse{}, nil
}

func (s *Server) SubmitKyc(ctx context.Context, r *orgv1.SubmitKycRequest) (*orgv1.SubmitKycResponse, error) {
	c, _, err := s.requireRole(ctx, r.GetOrganizationId(), orgv1.Role_ROLE_OWNER)
	if err != nil {
		return nil, err
	}
	legal := strings.TrimSpace(r.GetLegalName())
	if l := len([]rune(legal)); l < 2 || l > 150 {
		return nil, status.Error(codes.InvalidArgument, "legal name must be 2-150 characters")
	}
	if err := s.checkDocument(ctx, r.GetDocumentMediaId()); err != nil {
		return nil, err
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			INSERT INTO kyc (organization_id, legal_name, document_media_id, status) VALUES ($1, $2, $3, 'pending')
			ON CONFLICT (organization_id) DO UPDATE SET legal_name = $2, document_media_id = $3, status = 'pending',
			  note = '', submitted_at = now(), reviewed_by = NULL, reviewed_at = NULL
			WHERE kyc.status = 'rejected'`, r.GetOrganizationId(), legal, r.GetDocumentMediaId())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return status.Error(codes.FailedPrecondition, "KYC is already pending or approved")
		}
		return record(ctx, tx, r.GetOrganizationId(), c.Sub, "submit_kyc", nil)
	})
	if err != nil {
		return nil, err
	}
	return &orgv1.SubmitKycResponse{Status: orgv1.KycStatus_KYC_STATUS_PENDING}, nil
}

func (s *Server) ReviewKyc(ctx context.Context, r *orgv1.ReviewKycRequest) (*orgv1.ReviewKycResponse, error) {
	c, err := s.requireSuperAdmin(ctx)
	if err != nil {
		return nil, err
	}
	next, st := "rejected", orgv1.KycStatus_KYC_STATUS_REJECTED
	if r.GetApprove() {
		next, st = "approved", orgv1.KycStatus_KYC_STATUS_APPROVED
	} else if strings.TrimSpace(r.GetNote()) == "" {
		return nil, status.Error(codes.InvalidArgument, "a rejection needs a note for the organizer")
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE kyc SET status = $2, note = $3, reviewed_by = $4, reviewed_at = now()
			WHERE organization_id = $1 AND status = 'pending'`, r.GetOrganizationId(), next, strings.TrimSpace(r.GetNote()), c.Sub)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return status.Error(codes.FailedPrecondition, "no pending KYC for this organization")
		}
		return record(ctx, tx, r.GetOrganizationId(), c.Sub, "review_kyc", map[string]any{"status": next})
	})
	if err != nil {
		return nil, err
	}
	return &orgv1.ReviewKycResponse{Status: st}, nil
}

func (s *Server) ListKycSubmissions(ctx context.Context, r *orgv1.ListKycSubmissionsRequest) (*orgv1.ListKycSubmissionsResponse, error) {
	if _, err := s.requireSuperAdmin(ctx); err != nil {
		return nil, err
	}
	want := ""
	for k, v := range kycStatuses {
		if v == r.GetStatus() && k != "" {
			want = k
		}
	}
	rows, err := s.DB.Query(ctx, `SELECT `+orgCols+`, k.legal_name, k.document_media_id, k.note, k.submitted_at
		FROM kyc k JOIN organizations o ON o.id = k.organization_id
		WHERE $1 = '' OR k.status = $1 ORDER BY k.submitted_at LIMIT 200`, want)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	resp := &orgv1.ListKycSubmissionsResponse{}
	for rows.Next() {
		k := &orgv1.KycSubmission{}
		var at time.Time
		o, err := scanOrg(rows, &k.LegalName, &k.DocumentMediaId, &k.Note, &at)
		if err != nil {
			return nil, err
		}
		k.Organization, k.OrganizationId, k.OrganizationName, k.Status, k.SubmittedAt = o, o.Id, o.Name, o.KycStatus, timestamppb.New(at)
		resp.Submissions = append(resp.Submissions, k)
	}
	return resp, rows.Err()
}

func (s *Server) ListOrganizations(ctx context.Context, r *orgv1.ListOrganizationsRequest) (*orgv1.ListOrganizationsResponse, error) {
	if _, err := s.requireSuperAdmin(ctx); err != nil {
		return nil, err
	}
	limit, offset := paging.Parse(r.GetPageToken(), r.GetPageSize(), 24, 60)
	like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(strings.TrimSpace(r.GetQuery())) + "%"
	rows, err := s.DB.Query(ctx, `SELECT `+orgCols+` FROM organizations o LEFT JOIN kyc k ON k.organization_id = o.id
		WHERE o.name ILIKE $1 OR o.slug ILIKE $1 OR o.city ILIKE $1 ORDER BY lower(o.name), o.id LIMIT $2 OFFSET $3`, like, limit+1, offset)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (*orgv1.Organization, error) { return scanOrg(r) })
	if err != nil {
		return nil, err
	}
	next := paging.Next(offset, limit, len(list))
	if len(list) > limit {
		list = list[:limit]
	}
	return &orgv1.ListOrganizationsResponse{Organizations: list, NextPageToken: next}, nil
}

func (s *Server) SetPayoutAccount(ctx context.Context, r *orgv1.SetPayoutAccountRequest) (*orgv1.SetPayoutAccountResponse, error) {
	c, _, err := s.requireRole(ctx, r.GetOrganizationId(), orgv1.Role_ROLE_OWNER)
	if err != nil {
		return nil, err
	}
	holder := strings.TrimSpace(r.GetAccountHolder())
	switch {
	case !bankRe.MatchString(r.GetBankCode()):
		return nil, status.Error(codes.InvalidArgument, "invalid bank code")
	case !accountRe.MatchString(r.GetAccountNumber()):
		return nil, status.Error(codes.InvalidArgument, "account number must be 5-20 digits")
	case len([]rune(holder)) < 2 || len([]rune(holder)) > 100:
		return nil, status.Error(codes.InvalidArgument, "account holder must be 2-100 characters")
	}
	num := r.GetAccountNumber()
	last4 := num[len(num)-4:]
	sealed := s.Sealer.Seal([]byte(num), []byte(r.GetOrganizationId()))
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var kyc string
		err := tx.QueryRow(ctx, `SELECT status FROM kyc WHERE organization_id = $1`, r.GetOrganizationId()).Scan(&kyc)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if kyc != "approved" {
			return status.Error(codes.FailedPrecondition, "KYC must be approved before setting a payout account")
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO payout_accounts (organization_id, bank_code, account_holder, account_sealed, account_last4, updated_by)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (organization_id) DO UPDATE SET bank_code = $2, account_holder = $3, account_sealed = $4,
			  account_last4 = $5, updated_by = $6, updated_at = now()`,
			r.GetOrganizationId(), r.GetBankCode(), holder, sealed, last4, c.Sub); err != nil {
			return err
		}
		// Never the full number in the audit log.
		return record(ctx, tx, r.GetOrganizationId(), c.Sub, "set_payout_account", map[string]any{"bank": r.GetBankCode(), "last4": last4})
	})
	if err != nil {
		return nil, err
	}
	return s.payoutAccount(ctx, r.GetOrganizationId())
}

func (s *Server) payoutAccount(ctx context.Context, orgID string) (*orgv1.SetPayoutAccountResponse, error) {
	a := &orgv1.PayoutAccount{}
	var at time.Time
	err := s.DB.QueryRow(ctx, `SELECT bank_code, account_holder, account_last4, updated_at FROM payout_accounts WHERE organization_id = $1`, orgID).
		Scan(&a.BankCode, &a.AccountHolder, &a.AccountNumberLast4, &at)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "no payout account")
	}
	if err != nil {
		return nil, err
	}
	a.UpdatedAt = timestamppb.New(at)
	return &orgv1.SetPayoutAccountResponse{Account: a}, nil
}

func (s *Server) GetPayoutAccount(ctx context.Context, r *orgv1.GetPayoutAccountRequest) (*orgv1.GetPayoutAccountResponse, error) {
	if _, _, err := s.requireRole(ctx, r.GetOrganizationId(), orgv1.Role_ROLE_OWNER, orgv1.Role_ROLE_FINANCE); err != nil {
		return nil, err
	}
	a, err := s.payoutAccount(ctx, r.GetOrganizationId())
	if err != nil {
		return nil, err
	}
	return &orgv1.GetPayoutAccountResponse{Account: a.Account}, nil
}

// RevealPayoutAccount is internal (no HTTP route, so Envoy never exposes
// it): payout-svc needs the full number to send a transfer.
func (s *Server) RevealPayoutAccount(ctx context.Context, r *orgv1.RevealPayoutAccountRequest) (*orgv1.RevealPayoutAccountResponse, error) {
	if _, err := uuid.Parse(r.GetOrganizationId()); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid organization id")
	}
	resp := &orgv1.RevealPayoutAccountResponse{}
	var sealed []byte
	err := s.DB.QueryRow(ctx, `SELECT bank_code, account_holder, account_sealed, account_last4 FROM payout_accounts WHERE organization_id = $1`,
		r.GetOrganizationId()).Scan(&resp.BankCode, &resp.AccountHolder, &sealed, &resp.AccountLast4)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "no payout account")
	}
	if err != nil {
		return nil, err
	}
	num, err := s.Sealer.Open(sealed, []byte(r.GetOrganizationId()))
	if err != nil {
		return nil, fmt.Errorf("open payout account: %w", err)
	}
	resp.AccountNumber = string(num)
	return resp, nil
}

func (s *Server) CheckMembership(ctx context.Context, r *orgv1.CheckMembershipRequest) (*orgv1.CheckMembershipResponse, error) {
	if _, err := uuid.Parse(r.GetOrganizationId()); err != nil {
		return &orgv1.CheckMembershipResponse{}, nil
	}
	var role string
	err := s.DB.QueryRow(ctx, `SELECT role FROM members WHERE organization_id = $1 AND user_id = $2`, r.GetOrganizationId(), r.GetUserId()).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return &orgv1.CheckMembershipResponse{}, nil
	}
	if err != nil {
		return nil, err
	}
	ro := roleOf(role)
	ok := len(r.GetRoles()) == 0 || slices.Contains(r.GetRoles(), ro)
	return &orgv1.CheckMembershipResponse{Member: ok, Role: ro}, nil
}
