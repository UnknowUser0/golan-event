package user

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/services/user-svc/migrations"
)

func code(err error) codes.Code { return status.Code(err) }

func TestRBAC(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS), BootstrapEmail: "boss@example.com"}
	for _, u := range [][2]string{{"boss", "boss@example.com"}, {"ana", "ana@example.com"}, {"bob", "bob@example.com"}} {
		if _, err := s.GetMe(as(u[0], u[1], true), nil); err != nil {
			t.Fatal(err)
		}
	}
	boss, ana, bob := as("boss", "boss@example.com", true), as("ana", "ana@example.com", true), as("bob", "bob@example.com", true)
	has := func(id, perm string) bool {
		r, err := s.HasPermission(context.Background(), &userv1.HasPermissionRequest{UserId: id, Permission: perm})
		if err != nil {
			t.Fatal(err)
		}
		return r.Allowed
	}

	// Super admin may do everything; a plain user nothing.
	if !has("boss", PermRolesManage) || has("ana", PermAuditRead) {
		t.Fatal("bootstrap super admin must hold all, a plain user none")
	}
	// Only roles.manage can read or change roles.
	if _, err := s.ListRoles(ana, &userv1.ListRolesRequest{}); code(err) != codes.PermissionDenied {
		t.Fatalf("plain user listing roles: %v", err)
	}

	// The built-in admin role works once granted, but cannot manage roles.
	if _, err := s.SetUserRoles(boss, &userv1.SetUserRolesRequest{UserId: "ana", Roles: []string{"admin"}}); err != nil {
		t.Fatal(err)
	}
	if !has("ana", PermPayoutManage) || has("ana", PermRolesManage) {
		t.Fatal("admin holds platform actions but not roles.manage")
	}
	if _, err := s.SetUserRoles(ana, &userv1.SetUserRolesRequest{UserId: "bob", Roles: []string{"admin"}}); code(err) != codes.PermissionDenied {
		t.Fatalf("admin must not grant roles: %v", err)
	}

	// A custom role: created, validated, held, then edited.
	if _, err := s.SaveRole(boss, &userv1.SaveRoleRequest{Id: "auditor", Name: "Auditor", Permissions: []string{"audit.read", "bogus"}}); code(err) != codes.InvalidArgument {
		t.Fatalf("unknown permission accepted: %v", err)
	}
	if _, err := s.SaveRole(boss, &userv1.SaveRoleRequest{Id: "auditor", Name: "Auditor", Permissions: []string{PermAuditRead}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetUserRoles(boss, &userv1.SetUserRolesRequest{UserId: "bob", Roles: []string{"auditor", "user"}}); err != nil {
		t.Fatal(err)
	}
	if !has("bob", PermAuditRead) || has("bob", PermUsersRead) {
		t.Fatal("custom role grants exactly its permissions")
	}
	if _, err := s.ListAuditLog(bob, &userv1.ListAuditLogRequest{}); err != nil {
		t.Fatalf("auditor reading the audit log: %v", err)
	}
	if _, err := s.DeleteRole(boss, &userv1.DeleteRoleRequest{Id: "auditor"}); code(err) != codes.FailedPrecondition {
		t.Fatalf("deleting a role with members: %v", err)
	}
	if _, err := s.DeleteRole(boss, &userv1.DeleteRoleRequest{Id: "admin"}); code(err) != codes.FailedPrecondition {
		t.Fatalf("deleting a built-in role: %v", err)
	}
	if _, err := s.SaveRole(boss, &userv1.SaveRoleRequest{Id: roleSuperAdmin, Name: "x"}); code(err) != codes.FailedPrecondition {
		t.Fatalf("editing super_admin: %v", err)
	}

	// Never zero super admins.
	if _, err := s.SetUserRoles(boss, &userv1.SetUserRolesRequest{UserId: "boss", Roles: nil}); code(err) != codes.FailedPrecondition {
		t.Fatalf("removing the last super admin: %v", err)
	}
	if _, err := s.SetUserRoles(boss, &userv1.SetUserRolesRequest{UserId: "bob", Roles: []string{"ghost"}}); code(err) != codes.InvalidArgument {
		t.Fatalf("unknown role: %v", err)
	}
	if _, err := s.SetUserRoles(boss, &userv1.SetUserRolesRequest{UserId: "bob", Roles: nil}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteRole(boss, &userv1.DeleteRoleRequest{Id: "auditor"}); err != nil {
		t.Fatal(err)
	}
}
