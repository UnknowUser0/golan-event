package user

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
)

// Platform permissions. Services ask for one of these by name; roles (rows in
// the database) decide who holds them. Adding a permission means adding it
// here and asking for it in the service that enforces it.
const (
	PermUsersRead        = "users.read"
	PermAuditRead        = "audit.read"
	PermOrgVerify        = "org.verify"
	PermModerationManage = "moderation.manage"
	PermPayoutManage     = "payout.manage"
	PermFeeManage        = "fee.manage"
	PermMediaReview      = "media.review"
	PermRolesManage      = "roles.manage"
)

var catalog = []*userv1.PermissionInfo{
	{Id: PermUsersRead, Description: "Melihat daftar pengguna"},
	{Id: PermAuditRead, Description: "Membaca log audit"},
	{Id: PermOrgVerify, Description: "Memverifikasi (KYC) penyelenggara"},
	{Id: PermModerationManage, Description: "Menyembunyikan dan menayangkan kembali acara"},
	{Id: PermPayoutManage, Description: "Mengatur dan menyetujui pencairan dana"},
	{Id: PermFeeManage, Description: "Mengubah biaya platform"},
	{Id: PermMediaReview, Description: "Melihat dokumen pribadi untuk verifikasi"},
	{Id: PermRolesManage, Description: "Mengatur peran dan pemegangnya"},
}

var roleID = regexp.MustCompile(`^[a-z][a-z0-9_]{1,31}$`)

func validPermission(p string) bool {
	for _, c := range catalog {
		if c.Id == p {
			return true
		}
	}
	return false
}

// permissionsOf lists what a user may do. Super admin gets the whole catalog.
func (s *Server) permissionsOf(ctx context.Context, q interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}, userID string) ([]string, error) {
	rows, err := q.Query(ctx, `
		SELECT DISTINCT p.permission FROM user_roles ur
		JOIN role_permissions p ON p.role = ur.role WHERE ur.user_id = $1 ORDER BY 1`, userID)
	if err != nil {
		return nil, err
	}
	perms, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	var sa bool
	if err := s.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_roles WHERE user_id = $1 AND role = $2)`, userID, roleSuperAdmin).Scan(&sa); err != nil {
		return nil, err
	}
	if sa {
		perms = perms[:0]
		for _, c := range catalog {
			perms = append(perms, c.Id)
		}
		sort.Strings(perms)
	}
	return perms, nil
}

func (s *Server) can(ctx context.Context, userID, perm string) (bool, error) {
	var ok bool
	err := s.DB.QueryRow(ctx, `
		SELECT EXISTS (
		  SELECT 1 FROM user_roles ur
		  WHERE ur.user_id = $1 AND (ur.role = $3 OR EXISTS (
		    SELECT 1 FROM role_permissions p WHERE p.role = ur.role AND p.permission = $2)))`,
		userID, perm, roleSuperAdmin).Scan(&ok)
	return ok, err
}

func (s *Server) HasPermission(ctx context.Context, r *userv1.HasPermissionRequest) (*userv1.HasPermissionResponse, error) {
	ok, err := s.can(ctx, r.GetUserId(), r.GetPermission())
	return &userv1.HasPermissionResponse{Allowed: ok}, err
}

// require is the check every admin RPC in this service starts with.
func (s *Server) require(ctx context.Context, perm string) (auth.Claims, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return c, err
	}
	ok, err := s.can(ctx, c.Sub, perm)
	if err != nil {
		return c, err
	}
	if !ok {
		return c, status.Error(codes.PermissionDenied, "you do not have permission: "+perm)
	}
	return c, nil
}

func (s *Server) role(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, id string) (*userv1.Role, error) {
	r := &userv1.Role{}
	err := q.QueryRow(ctx, `
		SELECT r.id, r.name, r.description, r.system,
		       coalesce((SELECT array_agg(permission ORDER BY permission) FROM role_permissions WHERE role = r.id), '{}'),
		       (SELECT count(*) FROM user_roles WHERE role = r.id)
		FROM roles r WHERE r.id = $1`, id).Scan(&r.Id, &r.Name, &r.Description, &r.System, &r.Permissions, &r.Members)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "role not found")
	}
	return r, err
}

func (s *Server) ListRoles(ctx context.Context, _ *userv1.ListRolesRequest) (*userv1.ListRolesResponse, error) {
	if _, err := s.require(ctx, PermRolesManage); err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(ctx, `SELECT id FROM roles ORDER BY system DESC, created_at, id`)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	resp := &userv1.ListRolesResponse{Catalog: catalog}
	for _, id := range ids {
		r, err := s.role(ctx, s.DB, id)
		if err != nil {
			return nil, err
		}
		if id == roleSuperAdmin { // shown as it works: everything
			r.Permissions = nil
			for _, c := range catalog {
				r.Permissions = append(r.Permissions, c.Id)
			}
		}
		resp.Roles = append(resp.Roles, r)
	}
	return resp, nil
}

func (s *Server) SaveRole(ctx context.Context, r *userv1.SaveRoleRequest) (*userv1.SaveRoleResponse, error) {
	c, err := s.require(ctx, PermRolesManage)
	if err != nil {
		return nil, err
	}
	id, name := r.GetId(), strings.TrimSpace(r.GetName())
	switch {
	case !roleID.MatchString(id):
		return nil, status.Error(codes.InvalidArgument, "role id: 2-32 chars, lowercase letters, digits or _, starting with a letter")
	case id == roleSuperAdmin:
		return nil, status.Error(codes.FailedPrecondition, "super_admin cannot be edited: it always may do everything")
	case name == "" || len(name) > 60:
		return nil, status.Error(codes.InvalidArgument, "name is required (max 60 chars)")
	case len(r.GetDescription()) > 200:
		return nil, status.Error(codes.InvalidArgument, "description is too long (max 200 chars)")
	}
	seen := map[string]bool{}
	for _, p := range r.GetPermissions() {
		if !validPermission(p) {
			return nil, status.Errorf(codes.InvalidArgument, "unknown permission %q", p)
		}
		seen[p] = true
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO roles (id, name, description) VALUES ($1, $2, $3)
			ON CONFLICT (id) DO UPDATE SET name = $2, description = $3`, id, name, strings.TrimSpace(r.GetDescription())); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM role_permissions WHERE role = $1`, id); err != nil {
			return err
		}
		for p := range seen {
			if _, err := tx.Exec(ctx, `INSERT INTO role_permissions (role, permission) VALUES ($1, $2)`, id, p); err != nil {
				return err
			}
		}
		return record(ctx, tx, c.Sub, "save_role", id)
	})
	if err != nil {
		return nil, err
	}
	out, err := s.role(ctx, s.DB, id)
	return &userv1.SaveRoleResponse{Role: out}, err
}

func (s *Server) DeleteRole(ctx context.Context, r *userv1.DeleteRoleRequest) (*userv1.DeleteRoleResponse, error) {
	c, err := s.require(ctx, PermRolesManage)
	if err != nil {
		return nil, err
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		cur, err := s.role(ctx, tx, r.GetId())
		if err != nil {
			return err
		}
		if cur.System {
			return status.Error(codes.FailedPrecondition, "built-in roles cannot be deleted")
		}
		if cur.Members > 0 {
			return status.Error(codes.FailedPrecondition, "this role still has members: remove it from them first")
		}
		if _, err := tx.Exec(ctx, `DELETE FROM roles WHERE id = $1`, r.GetId()); err != nil {
			return err
		}
		return record(ctx, tx, c.Sub, "delete_role", r.GetId())
	})
	return &userv1.DeleteRoleResponse{}, err
}

func (s *Server) SetUserRoles(ctx context.Context, r *userv1.SetUserRolesRequest) (*userv1.SetUserRolesResponse, error) {
	c, err := s.require(ctx, PermRolesManage)
	if err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, id := range r.GetRoles() {
		if id != "user" { // implicit for everyone, never stored
			want[id] = true
		}
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// Serialize with bootstrap and with other role edits so "keep one super admin" holds.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, bootstrapLock); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, r.GetUserId()).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return status.Error(codes.NotFound, "user not found")
		}
		for id := range want {
			var ok bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM roles WHERE id = $1)`, id).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return status.Errorf(codes.InvalidArgument, "unknown role %q", id)
			}
		}
		rows, err := tx.Query(ctx, `SELECT role FROM user_roles WHERE user_id = $1`, r.GetUserId())
		if err != nil {
			return err
		}
		have, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		had := map[string]bool{}
		for _, id := range have {
			had[id] = true
		}
		// Only a super admin may hand out or take away super_admin.
		if had[roleSuperAdmin] != want[roleSuperAdmin] {
			if ok, err := s.can(ctx, c.Sub, PermRolesManage); err != nil || !ok {
				return status.Error(codes.PermissionDenied, "only a super admin can change super_admin")
			}
			var actorSuper bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_roles WHERE user_id = $1 AND role = $2)`, c.Sub, roleSuperAdmin).Scan(&actorSuper); err != nil {
				return err
			}
			if !actorSuper {
				return status.Error(codes.PermissionDenied, "only a super admin can change super_admin")
			}
		}
		if had[roleSuperAdmin] && !want[roleSuperAdmin] {
			var others int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM user_roles WHERE role = $1 AND user_id <> $2`, roleSuperAdmin, r.GetUserId()).Scan(&others); err != nil {
				return err
			}
			if others == 0 {
				return status.Error(codes.FailedPrecondition, "there must always be at least one super admin")
			}
		}
		for id := range had {
			if !want[id] {
				if _, err := tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1 AND role = $2`, r.GetUserId(), id); err != nil {
					return err
				}
				if err := record(ctx, tx, c.Sub, "revoke_role:"+id, r.GetUserId()); err != nil {
					return err
				}
			}
		}
		for id := range want {
			if !had[id] {
				if _, err := tx.Exec(ctx, `INSERT INTO user_roles (user_id, role, granted_by) VALUES ($1, $2, $3)`, r.GetUserId(), id, c.Sub); err != nil {
					return err
				}
				if err := record(ctx, tx, c.Sub, "grant_role:"+id, r.GetUserId()); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	u, err := s.get(ctx, r.GetUserId())
	return &userv1.SetUserRolesResponse{User: u}, err
}
