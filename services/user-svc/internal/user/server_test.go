package user

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditv1 "github.com/UnknowUser0/golan-event/gen/go/golan/audit/v1"

	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/services/user-svc/migrations"
)

func as(sub, email string, verified bool) context.Context {
	return auth.WithClaims(context.Background(), auth.Claims{Sub: sub, Email: email, EmailVerified: verified, Name: sub})
}

func roles(t *testing.T, s *Server, sub string) []string {
	t.Helper()
	r, err := s.GetUser(context.Background(), &userv1.GetUserRequest{Id: sub})
	if err != nil {
		t.Fatal(err)
	}
	return r.User.Roles
}

func TestBootstrapSuperAdmin(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS), BootstrapEmail: "Boss@Example.com"}

	// Unverified email never bootstraps, even when it matches.
	if _, err := s.GetMe(as("u-unverified", "boss@example.com", false), nil); err != nil {
		t.Fatal(err)
	}
	if r := roles(t, s, "u-unverified"); len(r) != 0 {
		t.Fatalf("unverified got roles %v", r)
	}
	// Someone else logging in gets nothing.
	if _, err := s.GetMe(as("u-other", "other@example.com", true), nil); err != nil {
		t.Fatal(err)
	}
	// The matching verified email becomes super admin (case-insensitive).
	me, err := s.GetMe(as("u-boss", "boss@example.com", true), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(me.User.Roles) != 1 || me.User.Roles[0] != roleSuperAdmin {
		t.Fatalf("roles = %v", me.User.Roles)
	}
	// Once a super admin exists the bootstrap no longer applies.
	s.BootstrapEmail = "other@example.com"
	if _, err := s.GetMe(as("u-other", "other@example.com", true), nil); err != nil {
		t.Fatal(err)
	}
	if r := roles(t, s, "u-other"); len(r) != 0 {
		t.Fatalf("second bootstrap granted %v", r)
	}
	var audits int
	s.DB.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action = 'grant_super_admin'`).Scan(&audits)
	if audits != 1 {
		t.Fatalf("audit rows = %d, want 1", audits)
	}
}

// Concurrent first logins of the same account must grant exactly once.
func TestBootstrapConcurrent(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS), BootstrapEmail: "boss@example.com"}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := s.GetMe(as("u-boss", "boss@example.com", true), nil); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	var n int
	s.DB.QueryRow(context.Background(), `SELECT count(*) FROM audit_log`).Scan(&n)
	if n != 1 {
		t.Fatalf("audit rows = %d, want 1", n)
	}
}

func TestGrantSuperAdminCLI(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS)}
	ctx := context.Background()
	if err := GrantSuperAdmin(ctx, s.DB, "nobody@example.com", "cli"); err == nil {
		t.Fatal("granted to a user who never signed in")
	}
	s.GetMe(as("u1", "a@example.com", true), nil)
	if err := GrantSuperAdmin(ctx, s.DB, "A@example.com", "cli"); err != nil {
		t.Fatal(err)
	}
	if err := GrantSuperAdmin(ctx, s.DB, "a@example.com", "cli"); err != nil { // idempotent
		t.Fatal(err)
	}
	if ok, _ := s.IsSuperAdmin(ctx, &userv1.IsSuperAdminRequest{UserId: "u1"}); !ok.SuperAdmin {
		t.Fatal("not super admin")
	}
	var n int
	s.DB.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE actor = 'cli'`).Scan(&n)
	if n != 1 {
		t.Fatalf("audit rows = %d, want 1", n)
	}
}

func TestListUsersSuperAdminOnly(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS)}
	for _, id := range []string{"a", "b", "c"} {
		s.GetMe(as(id, id+"@example.com", true), nil)
	}
	_, err := s.ListUsers(as("a", "a@example.com", true), &userv1.ListUsersRequest{})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("err = %v, want PermissionDenied", err)
	}
	GrantSuperAdmin(context.Background(), s.DB, "a@example.com", "cli")
	r, err := s.ListUsers(as("a", "a@example.com", true), &userv1.ListUsersRequest{PageSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Users) != 2 || r.NextPageToken == "" {
		t.Fatalf("page 1: %d users, token %q", len(r.Users), r.NextPageToken)
	}
	r2, _ := s.ListUsers(as("a", "a@example.com", true), &userv1.ListUsersRequest{PageSize: 2, PageToken: r.NextPageToken})
	if len(r2.Users) != 1 || r2.NextPageToken != "" {
		t.Fatalf("page 2: %d users, token %q", len(r2.Users), r2.NextPageToken)
	}
}

func TestGetMeNeedsLoginAndEmail(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS)}
	if _, err := s.GetMe(context.Background(), nil); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("err = %v", err)
	}
	if _, err := s.GetMe(as("x", "", true), nil); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("err = %v", err)
	}
}

func TestAuditTrail(t *testing.T) {
	s := &Server{DB: pgtest.Pool(t, migrations.FS)}
	ctx := context.Background()
	s.GetMe(as("boss", "boss@example.com", true), nil)
	// Granting goes through record(): it must stage a fact in the outbox.
	if err := GrantSuperAdmin(ctx, s.DB, "boss@example.com", "cli"); err != nil {
		t.Fatal(err)
	}
	var staged int
	s.DB.QueryRow(ctx, `SELECT count(*) FROM outbox WHERE topic = 'audit.events'`).Scan(&staged)
	if staged != 1 {
		t.Fatalf("outbox has %d audit facts, want 1", staged)
	}
	rec := func(id, service, actor, target string) *kgo.Record {
		b, _ := proto.Marshal(&auditv1.AuditRecorded{Id: id, Service: service, ActorId: actor, Action: "x.y",
			TargetType: "t", TargetId: target, DetailJson: `{"k":1}`, At: timestamppb.Now()})
		return &kgo.Record{Value: b, Headers: []kgo.RecordHeader{{Key: "type", Value: []byte(proto.MessageName(&auditv1.AuditRecorded{}))}}}
	}
	ids := []string{uuid.NewString(), uuid.NewString(), uuid.NewString()}
	for i, id := range ids {
		svcName := "order-svc"
		if i == 2 {
			svcName = "payout-svc"
		}
		if err := s.HandleAudit(ctx, rec(id, svcName, "boss", "target-"+id)); err != nil {
			t.Fatal(err)
		}
	}
	s.HandleAudit(ctx, rec(ids[0], "order-svc", "boss", "dup")) // redelivery is a no-op
	s.HandleAudit(ctx, &kgo.Record{Value: []byte("junk"), Headers: []kgo.RecordHeader{{Key: "type", Value: []byte(proto.MessageName(&auditv1.AuditRecorded{}))}}})

	if _, err := s.ListAuditLog(as("nobody", "n@example.com", true), &userv1.ListAuditLogRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("non-admin: %v", err)
	}
	boss := as("boss", "boss@example.com", true)
	p1, err := s.ListAuditLog(boss, &userv1.ListAuditLogRequest{PageSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(p1.Entries) != 2 || p1.NextPageToken == "" || p1.Entries[0].Id != ids[2] || p1.Entries[0].ActorEmail != "boss@example.com" {
		t.Fatalf("page 1 = %v", p1)
	}
	p2, _ := s.ListAuditLog(boss, &userv1.ListAuditLogRequest{PageSize: 2, PageToken: p1.NextPageToken})
	if len(p2.Entries) != 1 || p2.NextPageToken != "" || p2.Entries[0].Id != ids[0] {
		t.Fatalf("page 2 = %v", p2)
	}
	f, _ := s.ListAuditLog(boss, &userv1.ListAuditLogRequest{Service: "payout-svc"})
	if len(f.Entries) != 1 || f.Entries[0].DetailJson != `{"k": 1}` {
		t.Fatalf("filtered = %v", f)
	}
	if _, err := s.ListAuditLog(boss, &userv1.ListAuditLogRequest{PageToken: "x"}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad token: %v", err)
	}
}
