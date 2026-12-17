package search

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	searchv1 "github.com/UnknowUser0/golan-event/gen/go/golan/search/v1"
)

var now = time.Date(2027, 3, 1, 10, 0, 0, 0, time.UTC)

func TestQueryFilters(t *testing.T) {
	q, err := query(&searchv1.SearchEventsRequest{
		Category: `Musik" OR category = "x`, City: "Jakarta", FreeOnly: true,
		Latitude: -6.2, Longitude: 106.8, RadiusKm: 5, Sort: searchv1.Sort_SORT_NEAREST, Page: 2, PageSize: 10,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	f := strings.Join(q["filter"].([]string), " AND ")
	want := `endsAt > 1803895200 AND category = "Musik\" OR category = \"x" AND city = "Jakarta" AND free = true AND _geoRadius(-6.2,106.8, 5000)`
	if f != want {
		t.Fatalf("filter\n got %s\nwant %s", f, want)
	}
	if s := q["sort"].([]string); len(s) != 1 || s[0] != "_geoPoint(-6.2,106.8):asc" {
		t.Fatalf("sort %v", s)
	}
	for _, bad := range []*searchv1.SearchEventsRequest{
		{Sort: searchv1.Sort_SORT_NEAREST},
		{Page: 100, PageSize: 50},
		{Latitude: 91, Longitude: 1},
		{OrganizationId: "not-a-uuid"},
	} {
		if _, err := query(bad, now); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%v: want InvalidArgument, got %v", bad, err)
		}
	}
	if q, _ := query(&searchv1.SearchEventsRequest{}, now); q["sort"].([]string)[0] != "startsAt:asc" || q["hitsPerPage"] != 20 {
		t.Fatalf("empty query defaults: %v", q)
	}
}

func TestHashVectorIsUnitLength(t *testing.T) {
	v := hashVector("Konser Jazz di Jakarta, jazz!", 384)
	var n float64
	for _, x := range v {
		n += float64(x * x)
	}
	if math.Abs(n-1) > 1e-5 {
		t.Fatalf("norm %v", n)
	}
	if z := hashVector("  ", 8); z[0] != 1 {
		t.Fatal("empty text must still give a non-zero vector")
	}
}

// fakeEvents stands in for event-svc.
type fakeEvents struct {
	eventv1.EventServiceClient
	events map[string]*eventv1.Event
}

func (f fakeEvents) GetEvent(_ context.Context, r *eventv1.GetEventRequest, _ ...grpc.CallOption) (*eventv1.GetEventResponse, error) {
	e, ok := f.events[r.GetId()]
	if !ok || e.Status == eventv1.EventStatus_EVENT_STATUS_DRAFT {
		return nil, status.Error(codes.NotFound, "event not found")
	}
	return &eventv1.GetEventResponse{Event: e}, nil
}

func ev(title, category, city string, price int64, lat, lng float64, start time.Time) *eventv1.Event {
	return &eventv1.Event{
		Id: uuid.NewString(), OrganizationId: "0b0b0b0b-0000-4000-8000-000000000001", Slug: strings.ToLower(strings.ReplaceAll(title, " ", "-")),
		Title: title, Summary: title + " bersama teman", Category: category, Timezone: "Asia/Jakarta",
		StartsAt: timestamppb.New(start), EndsAt: timestamppb.New(start.Add(3 * time.Hour)),
		Venue:  &eventv1.Venue{Name: "Gedung " + city, City: city, Latitude: lat, Longitude: lng},
		Status: eventv1.EventStatus_EVENT_STATUS_PUBLISHED,
		Tiers:  []*eventv1.Tier{{Name: "Reguler", Price: &commonv1.Money{Idr: price}}},
	}
}

// TestIndexAndSearch runs against the dev Meilisearch and Qdrant
// (TEST_MEILI_URL/KEY, TEST_QDRANT_URL/KEY) in throwaway index/collection.
func TestIndexAndSearch(t *testing.T) {
	mu, qu := os.Getenv("TEST_MEILI_URL"), os.Getenv("TEST_QDRANT_URL")
	if mu == "" || qu == "" {
		t.Skip("TEST_MEILI_URL / TEST_QDRANT_URL not set")
	}
	ctx := context.Background()
	emb := httptest.NewServer(FakeEmbedder("k", 384))
	defer emb.Close()
	name := "test_" + strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	jazz := ev("Konser Jazz Senja", "Musik", "Jakarta", 0, -6.2, 106.8, now.Add(48*time.Hour))
	jazz2 := ev("Festival Jazz Pantai", "Musik", "Bandung", 100_000, -6.9, 107.6, now.Add(24*time.Hour))
	photo := ev("Workshop Fotografi Jalanan", "Workshop", "Jakarta", 50_000, 0, 0, now.Add(72*time.Hour))
	past := ev("Jazz Kemarin", "Musik", "Jakarta", 0, 0, 0, now.Add(-48*time.Hour))
	draft := ev("Jazz Rahasia", "Musik", "Jakarta", 0, 0, 0, now.Add(96*time.Hour))
	draft.Status = eventv1.EventStatus_EVENT_STATUS_DRAFT
	fe := fakeEvents{events: map[string]*eventv1.Event{}}
	for _, e := range []*eventv1.Event{jazz, jazz2, photo, past, draft} {
		fe.events[e.Id] = e
	}
	s := &Server{Events: fe, Meili: Meili(mu, os.Getenv("TEST_MEILI_KEY")), Qdrant: Qdrant(qu, os.Getenv("TEST_QDRANT_KEY")),
		Embed: Embed(emb.URL, "k"), Model: "fake", Dims: 384, Index: name, Collection: name,
		HTTP: &http.Client{Timeout: 10 * time.Second}, Now: func() time.Time { return now }}
	t.Cleanup(func() {
		_ = call(ctx, s.HTTP, s.Meili, http.MethodDelete, "/indexes/"+name, nil, nil)
		_ = call(ctx, s.HTTP, s.Qdrant, http.MethodDelete, "/collections/"+name, nil, nil)
	})

	for range 2 { // ensure is idempotent
		if err := s.Ensure(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if empty, err := s.Empty(ctx); err != nil || !empty {
		t.Fatalf("new index must read empty: %v %v", empty, err)
	}
	for _, e := range []*eventv1.Event{jazz, jazz2, photo, past, draft} {
		if err := s.Sync(ctx, e.Id); err != nil {
			t.Fatal(err)
		}
	}
	search := func(r *searchv1.SearchEventsRequest) *searchv1.SearchEventsResponse {
		t.Helper()
		res, err := s.SearchEvents(ctx, r)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	titles := func(hits []*searchv1.EventHit) string {
		var out []string
		for _, h := range hits {
			out = append(out, h.Title)
		}
		return strings.Join(out, "|")
	}
	// Meilisearch indexes asynchronously.
	deadline := time.Now().Add(15 * time.Second)
	for search(&searchv1.SearchEventsRequest{}).Total != 3 {
		if time.Now().After(deadline) {
			t.Fatalf("index never reached 3 upcoming events: %s", titles(search(&searchv1.SearchEventsRequest{}).Hits))
		}
		time.Sleep(100 * time.Millisecond)
	}

	if got := titles(search(&searchv1.SearchEventsRequest{}).Hits); got != "Festival Jazz Pantai|Konser Jazz Senja|Workshop Fotografi Jalanan" {
		t.Errorf("no query: soonest first, past and draft hidden; got %s", got)
	}
	if got := search(&searchv1.SearchEventsRequest{Q: "jaz"}); got.Total != 2 {
		t.Errorf("typo/prefix query: %s", titles(got.Hits))
	}
	if got := titles(search(&searchv1.SearchEventsRequest{City: "Jakarta", FreeOnly: true}).Hits); got != "Konser Jazz Senja" {
		t.Errorf("city+free: %s", got)
	}
	if got := search(&searchv1.SearchEventsRequest{City: `Jakarta" OR city = "Bandung`}); got.Total != 0 {
		t.Errorf("filter injection matched %s", titles(got.Hits))
	}
	res := search(&searchv1.SearchEventsRequest{Sort: searchv1.Sort_SORT_CHEAPEST})
	if titles(res.Hits) != "Konser Jazz Senja|Workshop Fotografi Jalanan|Festival Jazz Pantai" || res.Hits[0].MinPrice.Idr != 0 {
		t.Errorf("cheapest: %s", titles(res.Hits))
	}
	if c := res.Categories; len(c) != 2 || c[0].Value != "Musik" || c[0].Count != 2 {
		t.Errorf("category facets: %v", c)
	}
	near := search(&searchv1.SearchEventsRequest{Latitude: -6.91, Longitude: 107.61, RadiusKm: 50, Sort: searchv1.Sort_SORT_NEAREST})
	if titles(near.Hits) != "Festival Jazz Pantai" || near.Hits[0].DistanceM == 0 || near.Hits[0].DistanceM > 5000 {
		t.Errorf("near Bandung: %s %v", titles(near.Hits), near.Hits)
	}

	sim, err := s.SimilarEvents(ctx, &searchv1.SimilarEventsRequest{EventId: jazz.Id})
	if err != nil {
		t.Fatal(err)
	}
	if len(sim.Hits) == 0 || sim.Hits[0].Title != "Festival Jazz Pantai" || strings.Contains(titles(sim.Hits), "Senja") || strings.Contains(titles(sim.Hits), "Kemarin") {
		t.Errorf("similar to Konser Jazz Senja: %s", titles(sim.Hits))
	}
	rec, err := s.RecommendEvents(ctx, &searchv1.RecommendEventsRequest{SeedEventIds: []string{photo.Id, uuid.NewString(), draft.Id}})
	if err != nil || len(rec.Hits) != 2 {
		t.Fatalf("recommend with unknown seeds: %v %v", titles(rec.GetHits()), err)
	}
	if rec, err := s.RecommendEvents(ctx, &searchv1.RecommendEventsRequest{SeedEventIds: []string{uuid.NewString()}}); err != nil || len(rec.Hits) != 0 {
		t.Fatalf("only unknown seeds: %v %v", rec, err)
	}

	// Cancelling removes the event from both stores.
	jazz2.Status = eventv1.EventStatus_EVENT_STATUS_CANCELLED
	if err := s.Sync(ctx, jazz2.Id); err != nil {
		t.Fatal(err)
	}
	for search(&searchv1.SearchEventsRequest{Q: "jazz"}).Total != 1 {
		if time.Now().After(deadline.Add(10 * time.Second)) {
			t.Fatal("cancelled event still searchable")
		}
		time.Sleep(100 * time.Millisecond)
	}
	if sim, _ := s.SimilarEvents(ctx, &searchv1.SimilarEventsRequest{EventId: jazz.Id}); strings.Contains(titles(sim.Hits), "Pantai") {
		t.Errorf("cancelled event still recommended: %s", titles(sim.Hits))
	}
	if empty, err := s.Empty(ctx); err != nil || empty {
		t.Fatalf("filled index read empty: %v %v", empty, err)
	}
}
