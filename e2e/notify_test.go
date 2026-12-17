//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	notificationv1 "github.com/UnknowUser0/golan-event/gen/go/golan/notification/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	ticketv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ticket/v1"
)

// TestNotify: an issued order and a ticket transfer each reach Novu (the
// fake in compose's dev profile) as one trigger, through Kafka and NATS.
func TestNotify(t *testing.T) {
	novu := env(t, "FAKE_NOVU_URL", "http://fake-novu:8080")
	key := env(t, "NOVU_API_KEY", "")
	orgs := orgv1.NewOrganizerServiceClient(dial(t, env(t, "ORGANIZER_SVC_ADDR", "organizer-svc:9000")))
	events := eventv1.NewEventServiceClient(dial(t, env(t, "EVENT_SVC_ADDR", "event-svc:9000")))
	orders := orderv1.NewOrderServiceClient(dial(t, env(t, "ORDER_SVC_ADDR", "order-svc:9000")))
	tickets := ticketv1.NewTicketServiceClient(dial(t, env(t, "TICKET_SVC_ADDR", "ticket-svc:9000")))

	stamp := time.Now().Unix()
	o, err := orgs.CreateOrganization(as(owner), &orgv1.CreateOrganizationRequest{Name: "E2E Notify", Slug: fmt.Sprintf("e2e-notify-%d", stamp)})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	ev, err := events.CreateEvent(as(owner), &eventv1.CreateEventRequest{OrganizationId: o.GetOrganization().GetId(), Event: &eventv1.Event{
		Title: "E2E Kabar", Summary: "e2e", Category: "music", Timezone: "Asia/Makassar",
		StartsAt: timestamppb.New(now.Add(48 * time.Hour)), EndsAt: timestamppb.New(now.Add(51 * time.Hour)),
		Venue: &eventv1.Venue{Name: "Pantai", City: "Denpasar"},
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
	order, err := orders.CreateOrder(as(buyer), &orderv1.CreateOrderRequest{TierId: tr.GetTier().GetId(), Quantity: 1, IdempotencyKey: uuid.NewString()})
	if err != nil {
		t.Fatal(err)
	}
	trigger := func(tx string) (map[string]any, error) {
		req, _ := http.NewRequestWithContext(base, http.MethodGet, novu+"/fake/triggers", nil)
		req.Header.Set("Authorization", "ApiKey "+key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		var out struct{ Data []map[string]any }
		if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
			return nil, err
		}
		for _, tr := range out.Data {
			if tr["transactionId"] == tx {
				return tr, nil
			}
		}
		return nil, fmt.Errorf("no trigger %s among %d", tx, len(out.Data))
	}

	eventually(t, "ticket email triggered", func() error {
		tr, err := trigger("order-issued-" + order.GetOrder().GetId())
		if err != nil {
			return err
		}
		to, p := tr["to"].(map[string]any), tr["payload"].(map[string]any)
		if tr["name"] != "order-issued" || to["subscriberId"] != buyer.Sub || to["email"] != buyer.Email || p["total"] != "Gratis" {
			return fmt.Errorf("trigger %v", tr)
		}
		if w, _ := p["when"].(string); len(w) < 10 || w[len(w)-4:] != "WITA" {
			return fmt.Errorf("when %q is not in the event's zone", w)
		}
		return nil
	})

	var ticketID string
	eventually(t, "ticket issued", func() error {
		mine, err := tickets.ListMyTickets(as(buyer), &ticketv1.ListMyTicketsRequest{})
		if err != nil {
			return err
		}
		for _, tk := range mine.GetTickets() {
			if tk.GetEventId() == eventID {
				ticketID = tk.GetId()
				return nil
			}
		}
		return fmt.Errorf("no ticket yet")
	})
	moved, err := tickets.TransferTicket(as(buyer), &ticketv1.TransferTicketRequest{Id: ticketID, RecipientEmail: other.Email})
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "transfer email triggered", func() error {
		// version: the ticket's after the transfer (see ticket.events)
		for v := 1; v <= 5; v++ {
			tr, err := trigger(fmt.Sprintf("ticket-transfer-%s-%d", ticketID, v))
			if err == nil {
				if to := tr["to"].(map[string]any); to["email"] != other.Email {
					return fmt.Errorf("transfer mail to %v", to)
				}
				return nil
			}
		}
		return fmt.Errorf("no transfer trigger for %s (status %v)", ticketID, moved.GetTicket().GetStatus())
	})
	// Give the ticket back so a rerun of other tests sees a clean state.
	if _, err := tickets.CancelTransfer(as(buyer), &ticketv1.CancelTransferRequest{Id: ticketID}); err != nil {
		t.Fatal(err)
	}
}

// TestPushDevice: the phone's token reaches the user's Novu subscriber
// through the gRPC service, and the public route needs a signed-in user.
func TestPushDevice(t *testing.T) {
	novu := env(t, "FAKE_NOVU_URL", "http://fake-novu:8080")
	key := env(t, "NOVU_API_KEY", "")
	gateway := env(t, "E2E_GATEWAY_URL", "http://envoy:8080")
	svc := notificationv1.NewNotificationServiceClient(dial(t, env(t, "NOTIFICATION_SVC_ADDR", "notification-svc:9000")))

	if code := httpStatus(t, http.MethodPost, gateway+"/api/v1/me/push-devices"); code != http.StatusUnauthorized {
		t.Fatalf("anonymous register: %d, want 401", code)
	}
	token := fmt.Sprintf("e2e-fcm-%d", time.Now().UnixNano())
	if _, err := svc.RegisterPushDevice(as(buyer), &notificationv1.RegisterPushDeviceRequest{Platform: notificationv1.PushPlatform_PUSH_PLATFORM_ANDROID, Token: token}); err != nil {
		t.Fatal(err)
	}
	tokens := func() []any {
		req, _ := http.NewRequestWithContext(base, http.MethodGet, novu+"/fake/subscribers/"+buyer.Sub, nil)
		req.Header.Set("Authorization", "ApiKey "+key)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var s struct {
			Data struct {
				Channels []struct {
					ProviderID  string `json:"providerId"`
					Credentials struct {
						DeviceTokens []any `json:"deviceTokens"`
					} `json:"credentials"`
				} `json:"channels"`
			} `json:"data"`
		}
		if err := json.NewDecoder(res.Body).Decode(&s); err != nil {
			t.Fatal(err)
		}
		for _, c := range s.Data.Channels {
			if c.ProviderID == "fcm" {
				return c.Credentials.DeviceTokens
			}
		}
		return nil
	}
	has := func() bool {
		for _, v := range tokens() {
			if v == token {
				return true
			}
		}
		return false
	}
	if !has() {
		t.Fatalf("token missing after register: %v", tokens())
	}
	if _, err := svc.UnregisterPushDevice(as(buyer), &notificationv1.UnregisterPushDeviceRequest{Platform: notificationv1.PushPlatform_PUSH_PLATFORM_ANDROID, Token: token}); err != nil {
		t.Fatal(err)
	}
	if has() {
		t.Fatal("token still there after unregister")
	}
}
