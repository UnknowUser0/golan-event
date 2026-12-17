//go:build e2e

package e2e

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	checkinv1 "github.com/UnknowUser0/golan-event/gen/go/golan/checkin/v1"
	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	ticketv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ticket/v1"
	"github.com/UnknowUser0/golan-event/pkg/ticketqr"
)

// TestCheckin: a ticket's rotating QR gets its holder in exactly once, the
// ticket shows as used afterwards, and only the organizer's people can scan.
func TestCheckin(t *testing.T) {
	orgs := orgv1.NewOrganizerServiceClient(dial(t, env(t, "ORGANIZER_SVC_ADDR", "organizer-svc:9000")))
	events := eventv1.NewEventServiceClient(dial(t, env(t, "EVENT_SVC_ADDR", "event-svc:9000")))
	orders := orderv1.NewOrderServiceClient(dial(t, env(t, "ORDER_SVC_ADDR", "order-svc:9000")))
	tickets := ticketv1.NewTicketServiceClient(dial(t, env(t, "TICKET_SVC_ADDR", "ticket-svc:9000")))
	gate := checkinv1.NewCheckinServiceClient(dial(t, env(t, "CHECKIN_SVC_ADDR", "checkin-svc:9000")))

	o, err := orgs.CreateOrganization(as(owner), &orgv1.CreateOrganizationRequest{Name: "E2E Gate", Slug: fmt.Sprintf("e2e-gate-%d", time.Now().Unix())})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	ev, err := events.CreateEvent(as(owner), &eventv1.CreateEventRequest{OrganizationId: o.GetOrganization().GetId(), Event: &eventv1.Event{
		Title: "E2E Gate Konser", Summary: "e2e", Category: "music", Timezone: "Asia/Jakarta",
		StartsAt: timestamppb.New(now.Add(48 * time.Hour)), EndsAt: timestamppb.New(now.Add(51 * time.Hour)),
		Venue: &eventv1.Venue{Name: "GBK", City: "Jakarta"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	eventID := ev.GetEvent().GetId()
	tr, err := events.UpsertTier(as(owner), &eventv1.UpsertTierRequest{EventId: eventID, Tier: &eventv1.Tier{
		Name: "Gratis", Price: &commonv1.Money{Idr: 0}, Quota: 10,
		SaleStartsAt: timestamppb.New(now.Add(-time.Minute)), SaleEndsAt: timestamppb.New(now.Add(47 * time.Hour)),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := events.PublishEvent(as(owner), &eventv1.PublishEventRequest{Id: eventID}); err != nil {
		t.Fatal(err)
	}
	if _, err := orders.CreateOrder(as(buyer), &orderv1.CreateOrderRequest{TierId: tr.GetTier().GetId(), Quantity: 1, IdempotencyKey: uuid.NewString()}); err != nil {
		t.Fatal(err)
	}

	// The ticket reaches the gate's copy through Kafka.
	var ticketID string
	eventually(t, "ticket on the gate manifest", func() error {
		m, err := gate.GetManifest(as(owner), &checkinv1.GetManifestRequest{EventId: eventID})
		if err != nil {
			return err
		}
		if len(m.GetTickets()) != 1 {
			return fmt.Errorf("%d tickets on the manifest", len(m.GetTickets()))
		}
		ticketID = m.GetTickets()[0].GetTicketId()
		return nil
	})
	got, err := tickets.GetTicket(as(buyer), &ticketv1.GetTicketRequest{Id: ticketID})
	if err != nil || len(got.GetQrKey()) == 0 {
		t.Fatalf("holder's QR key: %v", err)
	}
	payload := ticketqr.Payload(got.GetQrKey(), ticketID, got.GetServerTime().AsTime())

	if _, err := gate.Scan(as(other), &checkinv1.ScanRequest{EventId: eventID, Payload: payload}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("a stranger scanned: %v", err)
	}
	r, err := gate.Scan(as(owner), &checkinv1.ScanRequest{EventId: eventID, Payload: payload, DeviceId: "e2e"})
	if err != nil || r.GetResult() != checkinv1.ScanResult_SCAN_RESULT_ADMITTED || r.GetTicket().GetHolderName() != buyer.Name {
		t.Fatalf("first scan: %v %v", r, err)
	}
	r, err = gate.Scan(as(owner), &checkinv1.ScanRequest{EventId: eventID, Payload: payload, DeviceId: "e2e"})
	if err != nil || r.GetResult() != checkinv1.ScanResult_SCAN_RESULT_ALREADY_USED {
		t.Fatalf("second scan: %v %v", r, err)
	}
	eventually(t, "ticket marked used", func() error {
		got, err := tickets.GetTicket(as(buyer), &ticketv1.GetTicketRequest{Id: ticketID})
		if err != nil {
			return err
		}
		if got.GetTicket().GetStatus() != ticketv1.TicketStatus_TICKET_STATUS_USED || len(got.GetQrKey()) != 0 {
			return fmt.Errorf("status %v", got.GetTicket().GetStatus())
		}
		return nil
	})
	st, err := gate.GetStats(as(owner), &checkinv1.GetStatsRequest{EventId: eventID})
	if err != nil || st.GetTickets() != 1 || st.GetCheckedIn() != 1 || st.GetRejected() != 1 {
		t.Fatalf("stats: %v %v", st, err)
	}
}
