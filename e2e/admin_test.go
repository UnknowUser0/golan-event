//go:build e2e

// Admin and finance controls against the running stack (spec §6, §10):
// platform fee, payout policy override, moderation, the Iris webhook through
// Envoy, and the central audit trail fed by every service over Kafka.
//
// A full payout (event ends → hold → payout date → Iris) needs days of
// wall-clock time; payout-svc's own tests run that lifecycle against the
// Iris simulator with a fake clock.
package e2e

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	payoutv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payout/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
)

func TestAdmin(t *testing.T) {
	users := userv1.NewUserServiceClient(dial(t, env(t, "USER_SVC_ADDR", "user-svc:9000")))
	orgs := orgv1.NewOrganizerServiceClient(dial(t, env(t, "ORGANIZER_SVC_ADDR", "organizer-svc:9000")))
	events := eventv1.NewEventServiceClient(dial(t, env(t, "EVENT_SVC_ADDR", "event-svc:9000")))
	orders := orderv1.NewOrderServiceClient(dial(t, env(t, "ORDER_SVC_ADDR", "order-svc:9000")))
	payouts := payoutv1.NewPayoutServiceClient(dial(t, env(t, "PAYOUT_SVC_ADDR", "payout-svc:9000")))
	gateway := env(t, "E2E_GATEWAY_URL", "http://envoy:8080")

	// 1. Platform fee: only a super admin edits it; restored afterwards.
	cur, err := orders.GetPlatformFee(as(admin), &orderv1.GetPlatformFeeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := orders.SetPlatformFee(as(owner), &orderv1.SetPlatformFeeRequest{Bps: 0}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("organizer set the fee: %v", err)
	}
	if _, err := orders.SetPlatformFee(as(admin), &orderv1.SetPlatformFeeRequest{Bps: cur.GetFee().GetBps(), Flat: cur.GetFee().GetFlat()}); err != nil {
		t.Fatal(err)
	}

	// 2. A payout policy override for a new organization.
	o, err := orgs.CreateOrganization(as(owner), &orgv1.CreateOrganizationRequest{Name: "E2E Admin Org", Slug: fmt.Sprintf("e2e-admin-%d", time.Now().UnixNano())})
	if err != nil {
		t.Fatal(err)
	}
	orgID := o.GetOrganization().GetId()
	pol := &payoutv1.PayoutPolicy{OrganizationId: orgID, PayoutDayOfMonth: 15, CutoffTime: "09:00", Timezone: "Asia/Jakarta",
		HoldDaysAfterEvent: 3, MinWithdrawalAmount: &commonv1.Money{Idr: 100_000}, ShiftToNextBusinessDay: true}
	if _, err := payouts.SetPayoutPolicy(as(owner), &payoutv1.SetPayoutPolicyRequest{Policy: pol}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("organizer set a policy: %v", err)
	}
	if _, err := payouts.SetPayoutPolicy(as(admin), &payoutv1.SetPayoutPolicyRequest{Policy: pol}); err != nil {
		t.Fatal(err)
	}
	ov, err := payouts.GetPayoutOverview(as(owner), &payoutv1.GetPayoutOverviewRequest{OrganizationId: orgID})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(ov.GetNextPayoutDate(), "-15") && !strings.HasSuffix(ov.GetNextPayoutDate(), "-16") && !strings.HasSuffix(ov.GetNextPayoutDate(), "-17") {
		t.Fatalf("next payout date %q ignores the override (day 15, shifted past a weekend at most)", ov.GetNextPayoutDate())
	}
	// Nothing sold yet: no withdrawal, and never without a bank account.
	_, err = payouts.RequestWithdrawal(as(owner), &payoutv1.RequestWithdrawalRequest{OrganizationId: orgID, Amount: &commonv1.Money{Idr: 100_000}})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("withdrawal with no funds: %v", err)
	}

	// 3. Moderation: a published event is hidden from buyers, then restored.
	now := time.Now()
	ev, err := events.CreateEvent(as(owner), &eventv1.CreateEventRequest{OrganizationId: orgID, Event: &eventv1.Event{
		Title: "E2E Moderasi", Summary: "e2e", Category: "music", Timezone: "Asia/Jakarta",
		StartsAt: timestamppb.New(now.Add(72 * time.Hour)), EndsAt: timestamppb.New(now.Add(75 * time.Hour)),
		Venue: &eventv1.Venue{Name: "GBK", City: "Jakarta"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	eventID := ev.GetEvent().GetId()
	if _, err := events.UpsertTier(as(owner), &eventv1.UpsertTierRequest{EventId: eventID, Tier: &eventv1.Tier{
		Name: "Gratis", Price: &commonv1.Money{}, Quota: 5,
		SaleStartsAt: timestamppb.New(now.Add(-time.Minute)), SaleEndsAt: timestamppb.New(now.Add(72 * time.Hour)),
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := events.PublishEvent(as(owner), &eventv1.PublishEventRequest{Id: eventID}); err != nil {
		t.Fatal(err)
	}
	if _, err := events.ModerateEvent(as(admin), &eventv1.ModerateEventRequest{Id: eventID, Hide: true}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("hide without a reason: %v", err)
	}
	if _, err := events.ModerateEvent(as(admin), &eventv1.ModerateEventRequest{Id: eventID, Hide: true, Reason: "e2e check"}); err != nil {
		t.Fatal(err)
	}
	if code := httpStatus(t, http.MethodGet, gateway+"/api/public/v1/events/"+eventID); code != http.StatusNotFound {
		t.Fatalf("hidden event through Envoy: %d, want 404", code)
	}
	if _, err := events.ModerateEvent(as(admin), &eventv1.ModerateEventRequest{Id: eventID}); err != nil {
		t.Fatal(err)
	}
	if code := httpStatus(t, http.MethodGet, gateway+"/api/public/v1/events/"+eventID); code != 200 {
		t.Fatalf("restored event through Envoy: %d", code)
	}

	// 4. A forged Iris notification is refused at payout-svc, through Envoy.
	if code := httpStatus(t, http.MethodPost, gateway+"/webhooks/midtrans-payouts"); code != http.StatusUnauthorized {
		t.Fatalf("unsigned Iris notification: %d, want 401", code)
	}

	// 5. The audit trail has the facts from four services, via Kafka.
	eventually(t, "audit trail", func() error {
		want := map[string]bool{"organizer.create_organization": false, "payout.policy_set": false, "event.hidden": false, "event.restored": false}
		for _, target := range []string{orgID, eventID} {
			l, err := users.ListAuditLog(as(admin), &userv1.ListAuditLogRequest{TargetId: target, PageSize: 100})
			if err != nil {
				return err
			}
			for _, e := range l.GetEntries() {
				if _, ok := want[e.GetAction()]; ok {
					want[e.GetAction()] = true
				}
			}
		}
		for a, seen := range want {
			if !seen {
				return fmt.Errorf("no %s yet", a)
			}
		}
		l, err := users.ListAuditLog(as(admin), &userv1.ListAuditLogRequest{Service: "order-svc", PageSize: 1})
		if err != nil {
			return err
		}
		if len(l.GetEntries()) == 0 || l.GetEntries()[0].GetActorEmail() != admin.Email {
			return fmt.Errorf("platform fee change not in the trail: %v", l.GetEntries())
		}
		return nil
	})
	if _, err := users.ListAuditLog(as(owner), &userv1.ListAuditLogRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("organizer read the audit trail: %v", err)
	}
}
