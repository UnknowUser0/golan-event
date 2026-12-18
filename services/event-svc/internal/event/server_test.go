package event

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/services/event-svc/migrations"
)

const org = "0190a000-0000-7000-8000-000000000001"

// fakeOrgs: "owner" owns org, "staff" is check-in staff, everyone else is out.
type fakeOrgs struct {
	orgv1.OrganizerServiceClient
	kyc orgv1.KycStatus
}

func (f *fakeOrgs) CheckMembership(_ context.Context, r *orgv1.CheckMembershipRequest, _ ...grpc.CallOption) (*orgv1.CheckMembershipResponse, error) {
	role := map[string]orgv1.Role{"owner": orgv1.Role_ROLE_OWNER, "staff": orgv1.Role_ROLE_STAFF_CHECKIN}[r.UserId]
	if r.OrganizationId != org || role == 0 {
		return &orgv1.CheckMembershipResponse{}, nil
	}
	ok := len(r.Roles) == 0
	for _, want := range r.Roles {
		ok = ok || want == role
	}
	return &orgv1.CheckMembershipResponse{Member: ok, Role: role}, nil
}

func (f *fakeOrgs) GetOrganization(context.Context, *orgv1.GetOrganizationRequest, ...grpc.CallOption) (*orgv1.GetOrganizationResponse, error) {
	return &orgv1.GetOrganizationResponse{Organization: &orgv1.Organization{Id: org, KycStatus: f.kyc}}, nil
}

var now = time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)

func newServer(t *testing.T) (*Server, *fakeOrgs) {
	f := &fakeOrgs{kyc: orgv1.KycStatus_KYC_STATUS_APPROVED} // verified by default; tests of the gate unset it
	return &Server{DB: pgtest.Pool(t, migrations.FS), Orgs: f, Users: fakeUsers{}, Now: func() time.Time { return now }}, f
}

func as(sub string) context.Context {
	return auth.WithClaims(context.Background(), auth.Claims{Sub: sub, Email: sub + "@example.com"})
}

func code(t *testing.T, err error, want codes.Code) {
	t.Helper()
	if status.Code(err) != want {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func ts(d time.Duration) *timestamppb.Timestamp { return timestamppb.New(now.Add(d)) }

func draft(t *testing.T, s *Server, title string, in time.Duration) *eventv1.Event {
	t.Helper()
	r, err := s.CreateEvent(as("owner"), &eventv1.CreateEventRequest{OrganizationId: org, Event: &eventv1.Event{
		Title: title, StartsAt: ts(in), EndsAt: ts(in + 4*time.Hour), Category: "music",
		Venue: &eventv1.Venue{Name: "GBK", City: "Jakarta"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return r.Event
}

func tier(price int64, quota int32) *eventv1.Tier {
	return &eventv1.Tier{Name: "Reguler", Price: &commonv1.Money{Idr: price}, Quota: quota,
		SaleStartsAt: ts(-time.Hour), SaleEndsAt: ts(24 * time.Hour)}
}

func outboxRows(t *testing.T, s *Server) int {
	var n int
	s.DB.QueryRow(context.Background(), `SELECT count(*) FROM outbox`).Scan(&n)
	return n
}

func TestEventLifecycle(t *testing.T) {
	s, orgs := newServer(t)
	e := draft(t, s, "Konser Senja Jakarta!", 48*time.Hour)
	if e.Status != eventv1.EventStatus_EVENT_STATUS_DRAFT || e.Slug == "" || e.Timezone != "Asia/Jakarta" {
		t.Fatalf("draft = %v", e)
	}

	// Drafts are invisible to the public and to non-members.
	_, err := s.GetEvent(context.Background(), &eventv1.GetEventRequest{Id: e.Id})
	code(t, err, codes.NotFound)
	_, err = s.GetEvent(as("stranger"), &eventv1.GetEventRequest{Id: e.Slug})
	code(t, err, codes.NotFound)
	if _, err := s.GetEvent(as("staff"), &eventv1.GetEventRequest{Id: e.Id}); err != nil {
		t.Fatal(err)
	}
	// Staff can look but not edit.
	_, err = s.UpsertTier(as("staff"), &eventv1.UpsertTierRequest{EventId: e.Id, Tier: tier(0, 100)})
	code(t, err, codes.PermissionDenied)

	_, err = s.PublishEvent(as("owner"), &eventv1.PublishEventRequest{Id: e.Id})
	code(t, err, codes.FailedPrecondition) // no tiers
	_, err = s.UpsertTier(as("owner"), &eventv1.UpsertTierRequest{EventId: e.Id, Tier: tier(MaxPriceIDR+1, 10)})
	code(t, err, codes.InvalidArgument)
	orgs.kyc = orgv1.KycStatus_KYC_STATUS_UNSPECIFIED
	paid, err := s.UpsertTier(as("owner"), &eventv1.UpsertTierRequest{EventId: e.Id, Tier: tier(150_000, 500)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.PublishEvent(as("owner"), &eventv1.PublishEventRequest{Id: e.Id})
	code(t, err, codes.FailedPrecondition) // paid tier without KYC
	if outboxRows(t, s) != 0 {
		t.Fatal("draft changes must not emit events")
	}

	orgs.kyc = orgv1.KycStatus_KYC_STATUS_APPROVED
	pub, err := s.PublishEvent(as("owner"), &eventv1.PublishEventRequest{Id: e.Id})
	if err != nil {
		t.Fatal(err)
	}
	if pub.Event.Status != eventv1.EventStatus_EVENT_STATUS_PUBLISHED || outboxRows(t, s) != 1 {
		t.Fatalf("status %v, outbox %d", pub.Event.Status, outboxRows(t, s))
	}
	if _, err := s.GetEvent(context.Background(), &eventv1.GetEventRequest{Id: e.Slug}); err != nil {
		t.Fatal(err)
	}

	// Published: price frozen, quota only up.
	paid.Tier.Price.Idr = 99_000
	_, err = s.UpsertTier(as("owner"), &eventv1.UpsertTierRequest{EventId: e.Id, Tier: paid.Tier})
	code(t, err, codes.FailedPrecondition)
	paid.Tier.Price.Idr, paid.Tier.Quota = 150_000, 400
	_, err = s.UpsertTier(as("owner"), &eventv1.UpsertTierRequest{EventId: e.Id, Tier: paid.Tier})
	code(t, err, codes.FailedPrecondition)
	paid.Tier.Quota = 800
	if _, err := s.UpsertTier(as("owner"), &eventv1.UpsertTierRequest{EventId: e.Id, Tier: paid.Tier}); err != nil {
		t.Fatal(err)
	}
	_, err = s.DeleteTier(as("owner"), &eventv1.DeleteTierRequest{EventId: e.Id, TierId: paid.Tier.Id})
	code(t, err, codes.FailedPrecondition)

	gt, err := s.GetTier(context.Background(), &eventv1.GetTierRequest{TierId: paid.Tier.Id})
	if err != nil || gt.Tier.Quota != 800 || gt.OrganizationId != org || gt.EventStatus != eventv1.EventStatus_EVENT_STATUS_PUBLISHED {
		t.Fatalf("GetTier = %v, %v", gt, err)
	}

	if _, err := s.CancelEvent(as("owner"), &eventv1.CancelEventRequest{Id: e.Id}); err != nil {
		t.Fatal(err)
	}
	if outboxRows(t, s) != 3 { // publish + quota change + cancel
		t.Fatalf("outbox = %d", outboxRows(t, s))
	}
}

func TestRundownSpeakersAndValidation(t *testing.T) {
	s, _ := newServer(t)
	e := draft(t, s, "Tech Talk", 24*time.Hour)
	_, err := s.SetRundown(as("owner"), &eventv1.SetRundownRequest{EventId: e.Id, Items: []*eventv1.RundownItem{{Title: "Opening", StartsAt: ts(24 * time.Hour)}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetSpeakers(as("owner"), &eventv1.SetSpeakersRequest{EventId: e.Id, Speakers: []*eventv1.Speaker{{Name: "Sky", Title: "Engineer"}}}); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetEvent(as("owner"), &eventv1.GetEventRequest{Id: e.Id})
	if len(got.Event.Rundown) != 1 || got.Event.Speakers[0].Name != "Sky" {
		t.Fatalf("details = %v %v", got.Event.Rundown, got.Event.Speakers)
	}
	_, err = s.CreateEvent(as("owner"), &eventv1.CreateEventRequest{OrganizationId: org, Event: &eventv1.Event{
		Title: "Bad", StartsAt: ts(2 * time.Hour), EndsAt: ts(time.Hour), Venue: &eventv1.Venue{Name: "X", City: "Y"}}})
	code(t, err, codes.InvalidArgument)
	_, err = s.CreateEvent(as("owner"), &eventv1.CreateEventRequest{OrganizationId: org, Event: &eventv1.Event{
		Title: "Online", StartsAt: ts(time.Hour), EndsAt: ts(2 * time.Hour), Venue: &eventv1.Venue{OnlineUrl: "http://insecure"}}})
	code(t, err, codes.InvalidArgument)
	_, err = s.CreateEvent(as("stranger"), &eventv1.CreateEventRequest{OrganizationId: org, Event: &eventv1.Event{}})
	code(t, err, codes.NotFound)
}

func TestListPublishedPaging(t *testing.T) {
	s, _ := newServer(t)
	for i := range 5 {
		e := draft(t, s, "Free Event", time.Duration(i+1)*time.Hour)
		tr := tier(0, 50)
		tr.SaleEndsAt = ts(time.Duration(i+1) * time.Hour)
		if _, err := s.UpsertTier(as("owner"), &eventv1.UpsertTierRequest{EventId: e.Id, Tier: tr}); err != nil {
			t.Fatal(err)
		}
		if i < 4 { // one stays a draft
			if _, err := s.PublishEvent(as("owner"), &eventv1.PublishEventRequest{Id: e.Id}); err != nil {
				t.Fatal(err)
			}
		}
	}
	var seen int
	tok := ""
	for page := 0; page < 5; page++ {
		r, err := s.ListPublishedEvents(context.Background(), &eventv1.ListPublishedEventsRequest{PageSize: 3, PageToken: tok})
		if err != nil {
			t.Fatal(err)
		}
		seen += len(r.Events)
		if tok = r.NextPageToken; tok == "" {
			break
		}
	}
	if seen != 4 {
		t.Fatalf("listed %d events, want 4", seen)
	}
}

func TestSlugify(t *testing.T) {
	id := [16]byte{15: 0xab}
	if got := slugify("Konser  Senja — Jakarta!", id); got != "konser-senja-jakarta-0000ab" {
		t.Fatalf("slug = %q", got)
	}
	if got := slugify("日本", id); got != "0000ab" {
		t.Fatalf("slug = %q", got)
	}
}

type fakeUsers struct{ userv1.UserServiceClient }

func (fakeUsers) IsSuperAdmin(_ context.Context, r *userv1.IsSuperAdminRequest, _ ...grpc.CallOption) (*userv1.IsSuperAdminResponse, error) {
	return &userv1.IsSuperAdminResponse{SuperAdmin: r.UserId == "admin"}, nil
}
func (fakeUsers) HasPermission(_ context.Context, r *userv1.HasPermissionRequest, _ ...grpc.CallOption) (*userv1.HasPermissionResponse, error) {
	return &userv1.HasPermissionResponse{Allowed: r.UserId == "admin"}, nil
}


func TestModeration(t *testing.T) {
	s, orgs := newServer(t)
	orgs.kyc = orgv1.KycStatus_KYC_STATUS_APPROVED
	e := draft(t, s, "Festival Ragu", 48*time.Hour)
	if _, err := s.UpsertTier(as("owner"), &eventv1.UpsertTierRequest{EventId: e.Id, Tier: tier(100_000, 10)}); err != nil {
		t.Fatal(err)
	}
	// A draft cannot be hidden (nor published by moderation).
	_, err := s.ModerateEvent(as("admin"), &eventv1.ModerateEventRequest{Id: e.Id, Hide: true, Reason: "penipuan"})
	code(t, err, codes.FailedPrecondition)
	if _, err := s.PublishEvent(as("owner"), &eventv1.PublishEventRequest{Id: e.Id}); err != nil {
		t.Fatal(err)
	}
	_, err = s.ModerateEvent(as("owner"), &eventv1.ModerateEventRequest{Id: e.Id, Hide: true, Reason: "x"})
	code(t, err, codes.PermissionDenied)
	_, err = s.ModerateEvent(as("admin"), &eventv1.ModerateEventRequest{Id: e.Id, Hide: true})
	code(t, err, codes.InvalidArgument)
	h, err := s.ModerateEvent(as("admin"), &eventv1.ModerateEventRequest{Id: e.Id, Hide: true, Reason: "laporan penipuan"})
	if err != nil || h.Event.Status != eventv1.EventStatus_EVENT_STATUS_HIDDEN || h.Event.ModerationReason != "laporan penipuan" {
		t.Fatalf("hide %v %v", h, err)
	}
	// Hidden: gone for the public, off sale, visible to its organizer with the reason.
	_, err = s.GetEvent(context.Background(), &eventv1.GetEventRequest{Id: e.Id})
	code(t, err, codes.NotFound)
	if g, err := s.GetEvent(as("owner"), &eventv1.GetEventRequest{Id: e.Id}); err != nil || g.Event.ModerationReason == "" {
		t.Fatalf("owner view %v %v", g, err)
	}
	l, _ := s.ListPublishedEvents(context.Background(), &eventv1.ListPublishedEventsRequest{})
	if len(l.Events) != 0 {
		t.Fatalf("hidden event listed: %v", l.Events)
	}
	_, err = s.PublishEvent(as("owner"), &eventv1.PublishEventRequest{Id: e.Id})
	code(t, err, codes.FailedPrecondition) // the organizer cannot undo moderation
	hl, err := s.ListHiddenEvents(as("admin"), &eventv1.ListHiddenEventsRequest{})
	if err != nil || len(hl.Events) != 1 {
		t.Fatalf("hidden list %v %v", hl, err)
	}
	r, err := s.ModerateEvent(as("admin"), &eventv1.ModerateEventRequest{Id: e.Id})
	if err != nil || r.Event.Status != eventv1.EventStatus_EVENT_STATUS_PUBLISHED || r.Event.ModerationReason != "" {
		t.Fatalf("restore %v %v", r, err)
	}
	var audits, changes int
	s.DB.QueryRow(context.Background(), `SELECT count(*) FILTER (WHERE topic = 'audit.events'), count(*) FILTER (WHERE topic = $1) FROM outbox`, Topic).Scan(&audits, &changes)
	if audits != 2 || changes != 3 { // publish, hide, restore
		t.Fatalf("audit %d, EventChanged %d", audits, changes)
	}
}
