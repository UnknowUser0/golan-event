//go:build e2e

package e2e

import (
	"fmt"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	searchv1 "github.com/UnknowUser0/golan-event/gen/go/golan/search/v1"
)

// TestSearch: a published event reaches search through Kafka, in date
// order and with the free filter working, shows up in "similar" for its sibling, and a cancel takes
// it out again.
func TestSearch(t *testing.T) {
	orgs := orgv1.NewOrganizerServiceClient(dial(t, env(t, "ORGANIZER_SVC_ADDR", "organizer-svc:9000")))
	events := eventv1.NewEventServiceClient(dial(t, env(t, "EVENT_SVC_ADDR", "event-svc:9000")))
	search := searchv1.NewSearchServiceClient(dial(t, env(t, "SEARCH_SVC_ADDR", "search-svc:9000")))

	stamp := time.Now().Unix()
	word := fmt.Sprintf("zebra%d", stamp) // unique, so earlier runs don't match
	o, err := orgs.CreateOrganization(as(owner), &orgv1.CreateOrganizationRequest{Name: "E2E Search", Slug: fmt.Sprintf("e2e-search-%d", stamp)})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	publish := func(title string, startIn time.Duration) string {
		ev, err := events.CreateEvent(as(owner), &eventv1.CreateEventRequest{OrganizationId: o.GetOrganization().GetId(), Event: &eventv1.Event{
			Title: title, Summary: "e2e " + word, Category: "workshop", Timezone: "Asia/Jakarta",
			StartsAt: timestamppb.New(now.Add(startIn)), EndsAt: timestamppb.New(now.Add(startIn + 3*time.Hour)),
			Venue: &eventv1.Venue{Name: "Gedung Sate", City: "Bandung"},
		}})
		if err != nil {
			t.Fatal(err)
		}
		id := ev.GetEvent().GetId()
		if _, err := events.UpsertTier(as(owner), &eventv1.UpsertTierRequest{EventId: id, Tier: &eventv1.Tier{
			Name: "Gratis", Price: &commonv1.Money{Idr: 0}, Quota: 10,
			SaleStartsAt: timestamppb.New(now.Add(-time.Minute)), SaleEndsAt: timestamppb.New(now.Add(startIn - time.Hour)),
		}}); err != nil {
			t.Fatal(err)
		}
		if _, err := events.PublishEvent(as(owner), &eventv1.PublishEventRequest{Id: id}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	// Meilisearch typo tolerance also matches earlier runs' zebra<unix>
	// words, so only this run's organization counts.
	mine := func(hits []*searchv1.EventHit) (out []*searchv1.EventHit) {
		for _, h := range hits {
			if h.GetOrganizationId() == o.GetOrganization().GetId() {
				out = append(out, h)
			}
		}
		return out
	}
	a := publish("Kelas Fotografi "+word, 72*time.Hour)
	b := publish("Kelas Fotografi Lanjutan "+word, 96*time.Hour)

	eventually(t, "both events searchable", func() error {
		r, err := search.SearchEvents(as(buyer), &searchv1.SearchEventsRequest{Q: word, City: "Bandung", FreeOnly: true, Sort: searchv1.Sort_SORT_SOONEST})
		if err != nil {
			return err
		}
		if h := mine(r.GetHits()); len(h) != 2 || h[0].GetId() != a || h[1].GetId() != b {
			return fmt.Errorf("hits %v", h)
		}
		return nil
	})
	eventually(t, "sibling is similar", func() error {
		r, err := search.SimilarEvents(as(buyer), &searchv1.SimilarEventsRequest{EventId: a, Limit: 24})
		if err != nil {
			return err
		}
		for _, h := range r.GetHits() {
			if h.GetId() == a {
				return fmt.Errorf("event is similar to itself")
			}
			if h.GetId() == b {
				return nil
			}
		}
		return fmt.Errorf("sibling missing from %d hits", len(r.GetHits()))
	})

	if _, err := events.CancelEvent(as(owner), &eventv1.CancelEventRequest{Id: b, Reason: "e2e"}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "cancelled event leaves search", func() error {
		r, err := search.SearchEvents(as(buyer), &searchv1.SearchEventsRequest{Q: word})
		if err != nil {
			return err
		}
		if h := mine(r.GetHits()); len(h) != 1 {
			return fmt.Errorf("%d hits", len(h))
		}
		return nil
	})
}
