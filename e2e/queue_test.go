//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	queuev1 "github.com/UnknowUser0/golan-event/gen/go/golan/queue/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
)

// TestWaitingRoom: a war-ticket event only sells through the queue. Two
// buyers join before sales open, are let through when they open, and only
// their own admission token gets them an order.
func TestWaitingRoom(t *testing.T) {
	orgs := orgv1.NewOrganizerServiceClient(dial(t, env(t, "ORGANIZER_SVC_ADDR", "organizer-svc:9000")))
	events := eventv1.NewEventServiceClient(dial(t, env(t, "EVENT_SVC_ADDR", "event-svc:9000")))
	orders := orderv1.NewOrderServiceClient(dial(t, env(t, "ORDER_SVC_ADDR", "order-svc:9000")))
	queue := queuev1.NewQueueServiceClient(dial(t, env(t, "QUEUE_SVC_ADDR", "queue-svc:9000")))

	o, err := orgs.CreateOrganization(as(owner), &orgv1.CreateOrganizationRequest{Name: "E2E War", Slug: fmt.Sprintf("e2e-war-%d", time.Now().Unix())})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	opens := now.Add(8 * time.Second)
	ev, err := events.CreateEvent(as(owner), &eventv1.CreateEventRequest{OrganizationId: o.GetOrganization().GetId(), Event: &eventv1.Event{
		Title: "E2E War Konser", Summary: "e2e", Category: "music", Timezone: "Asia/Jakarta", WaitingRoom: true,
		StartsAt: timestamppb.New(now.Add(48 * time.Hour)), EndsAt: timestamppb.New(now.Add(51 * time.Hour)),
		Venue: &eventv1.Venue{Name: "GBK", City: "Jakarta"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	eventID := ev.GetEvent().GetId()
	tr, err := events.UpsertTier(as(owner), &eventv1.UpsertTierRequest{EventId: eventID, Tier: &eventv1.Tier{
		Name: "Festival", Price: &commonv1.Money{Idr: 0}, Quota: 3, PerAccountLimit: 1,
		SaleStartsAt: timestamppb.New(opens), SaleEndsAt: timestamppb.New(now.Add(47 * time.Hour)),
	}})
	if err != nil {
		t.Fatal(err)
	}
	tier := tr.GetTier().GetId()
	if _, err := events.PublishEvent(as(owner), &eventv1.PublishEventRequest{Id: eventID}); err != nil {
		t.Fatal(err)
	}

	// Before sales open: both join; nobody is through yet.
	people := map[string]auth.Claims{"buyer": buyer, "other": other}
	for who, c := range people {
		j, err := queue.Join(as(c), &queuev1.JoinRequest{EventId: eventID, TurnstileToken: "e2e"})
		if err != nil {
			t.Fatalf("%s joins: %v", who, err)
		}
		if j.GetStatus().GetState() != queuev1.QueueState_QUEUE_STATE_WAITING_FOR_OPEN {
			t.Fatalf("%s before opening: %v", who, j.GetStatus().GetState())
		}
	}

	// When sales open, the next batch lets both through.
	time.Sleep(time.Until(opens))
	tokens := map[string]string{}
	eventually(t, "admitted", func() error {
		for who, c := range people {
			s, err := queue.GetStatus(as(c), &queuev1.GetStatusRequest{EventId: eventID})
			if err != nil {
				return err
			}
			if s.GetStatus().GetState() != queuev1.QueueState_QUEUE_STATE_ADMITTED {
				return fmt.Errorf("%s: %v", who, s.GetStatus().GetState())
			}
			tokens[who] = s.GetStatus().GetAdmissionToken()
		}
		return nil
	})

	order := func(tok string) error {
		_, err := orders.CreateOrder(as(buyer), &orderv1.CreateOrderRequest{TierId: tier, Quantity: 1, IdempotencyKey: uuid.NewString(), AdmissionToken: tok})
		return err
	}
	if err := order(""); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("order without passing the queue: %v", err)
	}
	if err := order(tokens["other"]); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("order with another account's token: %v", err)
	}
	if err := order(tokens["buyer"]); err != nil {
		t.Fatalf("order with own token: %v", err)
	}

	// Progress reached Centrifugo for the queue page's live counter.
	eventually(t, "queue progress pushed", func() error {
		body := strings.NewReader(fmt.Sprintf(`{"channel":"event:%s","limit":1,"reverse":true}`, eventID))
		req, _ := http.NewRequestWithContext(base, http.MethodPost, env(t, "CENTRIFUGO_URL", "http://centrifugo:8000")+"/api/history", body)
		req.Header.Set("X-API-Key", env(t, "CENTRIFUGO_API_KEY", ""))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		var out struct {
			Result struct {
				Publications []struct {
					Data struct {
						Admitted int `json:"admitted"`
					} `json:"data"`
				} `json:"publications"`
			} `json:"result"`
		}
		if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
			return err
		}
		if p := out.Result.Publications; len(p) == 0 || p[0].Data.Admitted != 2 {
			return fmt.Errorf("history %+v", p)
		}
		return nil
	})
}
