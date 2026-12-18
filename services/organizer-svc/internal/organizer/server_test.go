package organizer

import (
	"context"
	"strings"
	"sync"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	mediav1 "github.com/UnknowUser0/golan-event/gen/go/golan/media/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/crypto"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/services/organizer-svc/migrations"
)

type fakeUsers struct {
	userv1.UserServiceClient
	admins map[string]bool
}

func (f fakeUsers) IsSuperAdmin(_ context.Context, r *userv1.IsSuperAdminRequest, _ ...grpc.CallOption) (*userv1.IsSuperAdminResponse, error) {
	return &userv1.IsSuperAdminResponse{SuperAdmin: f.admins[r.UserId]}, nil
}
func (f fakeUsers) HasPermission(_ context.Context, r *userv1.HasPermissionRequest, _ ...grpc.CallOption) (*userv1.HasPermissionResponse, error) {
	return &userv1.HasPermissionResponse{Allowed: f.admins[r.UserId]}, nil
}


func (f fakeUsers) FindUserByEmail(_ context.Context, r *userv1.FindUserByEmailRequest, _ ...grpc.CallOption) (*userv1.FindUserByEmailResponse, error) {
	id, _, _ := strings.Cut(r.Email, "@")
	if id == "ghost" {
		return nil, status.Error(codes.NotFound, "no user")
	}
	return &userv1.FindUserByEmailResponse{User: &userv1.User{Id: id, Email: r.Email, Name: id}}, nil
}

type fakeMedia struct{ mediav1.MediaServiceClient }

func (fakeMedia) GetMedia(_ context.Context, r *mediav1.GetMediaRequest, _ ...grpc.CallOption) (*mediav1.GetMediaResponse, error) {
	m := &mediav1.Media{Id: r.Id, Purpose: mediav1.Purpose_PURPOSE_PRIVATE_DOCUMENT, Status: mediav1.Status_STATUS_READY}
	if r.Id == "image" {
		m.Purpose = mediav1.Purpose_PURPOSE_PUBLIC_IMAGE
	}
	return &mediav1.GetMediaResponse{Media: m}, nil
}

func newServer(t *testing.T) *Server {
	sealer, _ := crypto.NewSealer(strings.Repeat("11", 32))
	return &Server{DB: pgtest.Pool(t, migrations.FS), Users: fakeUsers{admins: map[string]bool{"admin": true}}, Media: fakeMedia{}, Sealer: sealer}
}

func as(sub string) context.Context {
	return auth.WithClaims(context.Background(), auth.Claims{Sub: sub, Email: sub + "@example.com", EmailVerified: true, Name: sub})
}

func code(t *testing.T, err error, want codes.Code) {
	t.Helper()
	if status.Code(err) != want {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

// orgReq is a complete, valid application; tests break one field at a time.
func orgReq(name, slug string) *orgv1.CreateOrganizationRequest {
	return &orgv1.CreateOrganizationRequest{Name: name, Slug: slug, OrgType: "pt", Country: "Indonesia", City: "Jakarta",
		Address: "Jl. Merdeka No. 1", ContactEmail: "halo@example.com", ContactPhone: "081234567890", PicName: "Alice",
		LegalName: "PT Golan", DocumentMediaId: "doc", Topics: []string{"budaya"}}
}

func createOrg(t *testing.T, s *Server, owner, slug string) string {
	t.Helper()
	r, err := s.CreateOrganization(as(owner), orgReq("Org "+slug, slug))
	if err != nil {
		t.Fatal(err)
	}
	return r.Organization.Id
}

func TestOrganizationAndMembers(t *testing.T) {
	s := newServer(t)
	id := createOrg(t, s, "alice", "konser-jkt")

	_, err := s.CreateOrganization(as("bob"), orgReq("Dup", "konser-jkt"))
	code(t, err, codes.AlreadyExists)
	_, err = s.CreateOrganization(as("bob"), orgReq("Bad", "Bad Slug"))
	code(t, err, codes.InvalidArgument)
	noType := orgReq("No type", "no-type")
	noType.OrgType = "kerajaan"
	_, err = s.CreateOrganization(as("bob"), noType)
	code(t, err, codes.InvalidArgument)
	pic := orgReq("Image doc", "image-doc")
	pic.DocumentMediaId = "image"
	_, err = s.CreateOrganization(as("bob"), pic)
	code(t, err, codes.FailedPrecondition) // a public image is not a verification document

	// Only owners add members; non-members can't even see the org's members.
	_, err = s.AddMember(as("bob"), &orgv1.AddMemberRequest{OrganizationId: id, Email: "carol@example.com", Role: orgv1.Role_ROLE_FINANCE})
	code(t, err, codes.NotFound)
	if _, err := s.AddMember(as("alice"), &orgv1.AddMemberRequest{OrganizationId: id, Email: "bob@example.com", Role: orgv1.Role_ROLE_STAFF_CHECKIN}); err != nil {
		t.Fatal(err)
	}
	_, err = s.AddMember(as("alice"), &orgv1.AddMemberRequest{OrganizationId: id, Email: "bob@example.com", Role: orgv1.Role_ROLE_FINANCE})
	code(t, err, codes.AlreadyExists)
	_, err = s.AddMember(as("alice"), &orgv1.AddMemberRequest{OrganizationId: id, Email: "ghost@example.com", Role: orgv1.Role_ROLE_FINANCE})
	code(t, err, codes.NotFound)
	_, err = s.AddMember(as("bob"), &orgv1.AddMemberRequest{OrganizationId: id, Email: "carol@example.com", Role: orgv1.Role_ROLE_FINANCE})
	code(t, err, codes.PermissionDenied)

	m, err := s.ListMembers(as("bob"), &orgv1.ListMembersRequest{OrganizationId: id})
	if err != nil || len(m.Members) != 2 {
		t.Fatalf("members = %v, %v", m, err)
	}
	cm, _ := s.CheckMembership(context.Background(), &orgv1.CheckMembershipRequest{OrganizationId: id, UserId: "bob", Roles: []orgv1.Role{orgv1.Role_ROLE_OWNER}})
	if cm.Member || cm.Role != orgv1.Role_ROLE_STAFF_CHECKIN {
		t.Fatalf("check = %v", cm)
	}
	my, _ := s.ListMyOrganizations(as("bob"), nil)
	if len(my.Organizations) != 1 || my.Roles[0] != orgv1.Role_ROLE_STAFF_CHECKIN {
		t.Fatalf("my orgs = %v", my)
	}
}

// Two owners removing each other at once must not leave the org ownerless.
func TestLastOwnerCannotBeRemoved(t *testing.T) {
	s := newServer(t)
	id := createOrg(t, s, "alice", "duo")
	s.AddMember(as("alice"), &orgv1.AddMemberRequest{OrganizationId: id, Email: "bob@example.com", Role: orgv1.Role_ROLE_OWNER})
	var wg sync.WaitGroup
	wg.Go(func() { s.RemoveMember(as("alice"), &orgv1.RemoveMemberRequest{OrganizationId: id, UserId: "bob"}) })
	wg.Go(func() { s.RemoveMember(as("bob"), &orgv1.RemoveMemberRequest{OrganizationId: id, UserId: "alice"}) })
	wg.Wait()
	var owners int
	s.DB.QueryRow(context.Background(), `SELECT count(*) FROM members WHERE role = 'owner'`).Scan(&owners)
	if owners != 1 {
		t.Fatalf("owners = %d, want 1", owners)
	}
}

func TestKycAndPayoutAccount(t *testing.T) {
	s := newServer(t)
	id := createOrg(t, s, "alice", "kyc-org")
	acct := &orgv1.SetPayoutAccountRequest{OrganizationId: id, BankCode: "bca", AccountNumber: "1234567890", AccountHolder: "PT Golan"}

	// Creating the organization already submitted the verification.
	o, _ := s.GetOrganization(context.Background(), &orgv1.GetOrganizationRequest{Id: id})
	if o.Organization.KycStatus != orgv1.KycStatus_KYC_STATUS_PENDING || o.Organization.City != "Jakarta" {
		t.Fatalf("org = %v", o.Organization)
	}
	_, err := s.SetPayoutAccount(as("alice"), acct)
	code(t, err, codes.FailedPrecondition) // not approved yet
	_, err = s.SubmitKyc(as("alice"), &orgv1.SubmitKycRequest{OrganizationId: id, LegalName: "PT Golan", DocumentMediaId: "doc"})
	code(t, err, codes.FailedPrecondition) // already pending

	// A rejection lets the owner apply again.
	if _, err := s.ReviewKyc(as("admin"), &orgv1.ReviewKycRequest{OrganizationId: id, Note: "dokumen buram"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SubmitKyc(as("alice"), &orgv1.SubmitKycRequest{OrganizationId: id, LegalName: "PT Golan", DocumentMediaId: "doc"}); err != nil {
		t.Fatal(err)
	}

	_, err = s.ReviewKyc(as("alice"), &orgv1.ReviewKycRequest{OrganizationId: id, Approve: true})
	code(t, err, codes.PermissionDenied)
	_, err = s.ReviewKyc(as("admin"), &orgv1.ReviewKycRequest{OrganizationId: id})
	code(t, err, codes.InvalidArgument) // rejection without a note
	if _, err := s.ReviewKyc(as("admin"), &orgv1.ReviewKycRequest{OrganizationId: id, Approve: true}); err != nil {
		t.Fatal(err)
	}
	list, _ := s.ListKycSubmissions(as("admin"), &orgv1.ListKycSubmissionsRequest{Status: orgv1.KycStatus_KYC_STATUS_APPROVED})
	if len(list.Submissions) != 1 {
		t.Fatalf("submissions = %v", list)
	}

	a, err := s.SetPayoutAccount(as("alice"), acct)
	if err != nil {
		t.Fatal(err)
	}
	if a.Account.AccountNumberLast4 != "7890" {
		t.Fatalf("last4 = %q", a.Account.AccountNumberLast4)
	}
	// The full number is never stored in plain text or written to the audit log.
	var plain int
	s.DB.QueryRow(context.Background(), `SELECT count(*) FROM payout_accounts WHERE position('1234567890' in convert_from(account_sealed, 'LATIN1')) > 0`).Scan(&plain)
	var inAudit int
	s.DB.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE detail::text LIKE '%1234567890%'`).Scan(&inAudit)
	if plain != 0 || inAudit != 0 {
		t.Fatalf("account number leaked: sealed=%d audit=%d", plain, inAudit)
	}
	var sealed []byte
	s.DB.QueryRow(context.Background(), `SELECT account_sealed FROM payout_accounts`).Scan(&sealed)
	if p, err := s.Sealer.Open(sealed, []byte(id)); err != nil || string(p) != "1234567890" {
		t.Fatalf("open = %q, %v", p, err)
	}
	// Internal-only (no HTTP route): payout-svc needs the number to pay out.
	rv, err := s.RevealPayoutAccount(context.Background(), &orgv1.RevealPayoutAccountRequest{OrganizationId: id})
	if err != nil || rv.AccountNumber != "1234567890" || rv.BankCode != "bca" {
		t.Fatalf("reveal = %v, %v", rv, err)
	}
	_, err = s.RevealPayoutAccount(context.Background(), &orgv1.RevealPayoutAccountRequest{OrganizationId: createOrg(t, s, "bob", "no-acct")})
	code(t, err, codes.NotFound)
	// Every action is staged for the central trail, without the number.
	var facts, leaked int
	s.DB.QueryRow(context.Background(), `SELECT count(*), count(*) FILTER (WHERE position('1234567890' in convert_from(payload, 'LATIN1')) > 0) FROM outbox WHERE topic = 'audit.events'`).Scan(&facts, &leaked)
	if facts < 4 || leaked != 0 {
		t.Fatalf("audit facts = %d, leaked = %d", facts, leaked)
	}

	s.AddMember(as("alice"), &orgv1.AddMemberRequest{OrganizationId: id, Email: "fin@example.com", Role: orgv1.Role_ROLE_FINANCE})
	s.AddMember(as("alice"), &orgv1.AddMemberRequest{OrganizationId: id, Email: "staff@example.com", Role: orgv1.Role_ROLE_STAFF_CHECKIN})
	if _, err := s.GetPayoutAccount(as("fin"), &orgv1.GetPayoutAccountRequest{OrganizationId: id}); err != nil {
		t.Fatal(err)
	}
	_, err = s.GetPayoutAccount(as("staff"), &orgv1.GetPayoutAccountRequest{OrganizationId: id})
	code(t, err, codes.PermissionDenied)
	_, err = s.SetPayoutAccount(as("fin"), acct)
	code(t, err, codes.PermissionDenied)
}

func TestCleanTopics(t *testing.T) {
	got, err := cleanTopics([]string{" Budaya ", "budaya", "anime"})
	if err != nil || len(got) != 2 || got[0] != "budaya" || got[1] != "anime" {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, bad := range [][]string{nil, {"a"}, {"Bad Topic"}, {"a1", "b2", "c3", "d4"}} {
		if _, err := cleanTopics(bad); err == nil {
			t.Fatalf("%v should fail", bad)
		}
	}
}

func TestParseFounded(t *testing.T) {
	if d, err := parseFounded(""); d != nil || err != nil {
		t.Fatalf("empty is allowed: %v %v", d, err)
	}
	for _, ok := range []string{"2019-03-17", "1900-01-01"} {
		if _, err := parseFounded(ok); err != nil {
			t.Fatalf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"2019-13-01", "1899-12-31", "2999-01-01", "17/03/2019", "x"} {
		if _, err := parseFounded(bad); err == nil {
			t.Fatalf("%s must be refused", bad)
		}
	}
}

func TestListOrganizationsIsAdminOnlyAndSearchable(t *testing.T) {
	s := newServer(t)
	a := createOrg(t, s, "alice", "senandika-a")
	createOrg(t, s, "bob", "kopi-b")
	_, err := s.ListOrganizations(as("alice"), &orgv1.ListOrganizationsRequest{})
	code(t, err, codes.PermissionDenied)

	all, err := s.ListOrganizations(as("admin"), &orgv1.ListOrganizationsRequest{})
	if err != nil || len(all.Organizations) != 2 {
		t.Fatalf("all = %v %v", all, err)
	}
	one, _ := s.ListOrganizations(as("admin"), &orgv1.ListOrganizationsRequest{Query: "senandika"})
	if len(one.Organizations) != 1 || one.Organizations[0].Id != a {
		t.Fatalf("search = %v", one)
	}
	// % and _ are plain characters, not wildcards
	none, _ := s.ListOrganizations(as("admin"), &orgv1.ListOrganizationsRequest{Query: "%"})
	if len(none.Organizations) != 0 {
		t.Fatalf("%% matched everything: %v", none)
	}
	page, _ := s.ListOrganizations(as("admin"), &orgv1.ListOrganizationsRequest{PageSize: 1})
	if len(page.Organizations) != 1 || page.NextPageToken == "" {
		t.Fatalf("paging = %v", page)
	}
}
