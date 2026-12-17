package search

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	searchv1 "github.com/UnknowUser0/golan-event/gen/go/golan/search/v1"
)

const maxPageSize, maxResults = 50, 1000

// quote makes a value safe inside a Meilisearch filter string.
func quote(v string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(v) + `"`
}

// query builds the Meilisearch search body; split out so the filter rules
// are tested without a server.
func query(r *searchv1.SearchEventsRequest, now time.Time) (map[string]any, error) {
	size := int(r.GetPageSize())
	if size <= 0 || size > maxPageSize {
		size = 20
	}
	page := max(int(r.GetPage()), 1)
	if page*size > maxResults {
		return nil, status.Error(codes.InvalidArgument, "page is past the last result")
	}
	if len(r.GetQ()) > 200 {
		return nil, status.Error(codes.InvalidArgument, "q is too long")
	}
	// Events that already ended never show; past events have no page to buy from.
	filter := []string{"endsAt > " + strconv.FormatInt(now.Unix(), 10)}
	add := func(field, v string) {
		if v != "" {
			filter = append(filter, field+" = "+quote(v))
		}
	}
	add("category", r.GetCategory())
	add("city", r.GetCity())
	if r.GetOrganizationId() != "" {
		if _, err := uuid.Parse(r.GetOrganizationId()); err != nil {
			return nil, status.Error(codes.InvalidArgument, "organization_id must be a UUID")
		}
		add("organizationId", r.GetOrganizationId())
	}
	if r.GetFreeOnly() {
		filter = append(filter, "free = true")
	}
	if r.GetOnlineOnly() {
		filter = append(filter, "online = true")
	}
	if t := r.GetStartsAfter(); t != nil {
		filter = append(filter, "startsAt >= "+strconv.FormatInt(t.GetSeconds(), 10))
	}
	if t := r.GetStartsBefore(); t != nil {
		filter = append(filter, "startsAt <= "+strconv.FormatInt(t.GetSeconds(), 10))
	}
	lat, lng := r.GetLatitude(), r.GetLongitude()
	located := lat != 0 || lng != 0
	if located && (lat < -90 || lat > 90 || lng < -180 || lng > 180) {
		return nil, status.Error(codes.InvalidArgument, "latitude/longitude out of range")
	}
	point := strconv.FormatFloat(lat, 'f', -1, 64) + "," + strconv.FormatFloat(lng, 'f', -1, 64)
	if located && r.GetRadiusKm() > 0 {
		filter = append(filter, fmt.Sprintf("_geoRadius(%s, %d)", point, min(r.GetRadiusKm(), 20000)*1000))
	}
	var sort []string
	switch r.GetSort() {
	case searchv1.Sort_SORT_SOONEST:
		sort = []string{"startsAt:asc"}
	case searchv1.Sort_SORT_CHEAPEST:
		sort = []string{"minPrice:asc", "startsAt:asc"}
	case searchv1.Sort_SORT_NEAREST:
		if !located {
			return nil, status.Error(codes.InvalidArgument, "nearest needs latitude and longitude")
		}
		sort = []string{"_geoPoint(" + point + "):asc"}
	default:
		if r.GetQ() == "" { // nothing to rank by relevance: soonest first
			sort = []string{"startsAt:asc"}
		}
	}
	return map[string]any{
		"q": r.GetQ(), "filter": filter, "sort": sort, "page": page, "hitsPerPage": size,
		"facets": []string{"category", "city"}, "attributesToRetrieve": retrieve,
	}, nil
}

func (s *Server) SearchEvents(ctx context.Context, r *searchv1.SearchEventsRequest) (*searchv1.SearchEventsResponse, error) {
	body, err := query(r, s.Now())
	if err != nil {
		return nil, err
	}
	var res struct {
		Hits              []doc                       `json:"hits"`
		TotalHits         int64                       `json:"totalHits"`
		TotalPages        int32                       `json:"totalPages"`
		Page              int32                       `json:"page"`
		FacetDistribution map[string]map[string]int64 `json:"facetDistribution"`
	}
	if err := call(ctx, s.HTTP, s.Meili, http.MethodPost, "/indexes/"+s.Index+"/search", body, &res); err != nil {
		return nil, status.Errorf(codes.Unavailable, "search: %v", err)
	}
	out := &searchv1.SearchEventsResponse{Total: res.TotalHits, Page: res.Page, TotalPages: res.TotalPages,
		Categories: facets(res.FacetDistribution["category"]), Cities: facets(res.FacetDistribution["city"])}
	for _, d := range res.Hits {
		out.Hits = append(out.Hits, d.hit())
	}
	return out, nil
}

func facets(m map[string]int64) []*searchv1.FacetValue {
	out := make([]*searchv1.FacetValue, 0, len(m))
	for v, n := range m {
		if v != "" {
			out = append(out, &searchv1.FacetValue{Value: v, Count: n})
		}
	}
	slices.SortFunc(out, func(a, b *searchv1.FacetValue) int {
		if a.Count != b.Count {
			return int(b.Count - a.Count)
		}
		return strings.Compare(a.Value, b.Value)
	})
	return out
}

func (d doc) hit() *searchv1.EventHit {
	h := &searchv1.EventHit{
		Id: d.ID, Slug: d.Slug, Title: d.Title, Summary: d.Summary, Category: d.Category, City: d.City,
		VenueName: d.VenueName, StartsAt: timestamppb.New(time.Unix(d.StartsAt, 0)), EndsAt: timestamppb.New(time.Unix(d.EndsAt, 0)),
		Timezone: d.Timezone, CoverMediaId: d.CoverMediaID,
		Online: d.Online, WaitingRoom: d.WaitingRoom, OrganizationId: d.OrganizationID,
	}
	if d.MinPrice != noPrice { // unset = nothing on sale yet
		h.MinPrice = &commonv1.Money{Idr: d.MinPrice}
	}
	if d.GeoDistance != nil {
		h.DistanceM = *d.GeoDistance
	}
	return h
}

func (s *Server) SimilarEvents(ctx context.Context, r *searchv1.SimilarEventsRequest) (*searchv1.SimilarEventsResponse, error) {
	hits, err := s.recommend(ctx, []string{r.GetEventId()}, r.GetLimit())
	return &searchv1.SimilarEventsResponse{Hits: hits}, err
}

func (s *Server) RecommendEvents(ctx context.Context, r *searchv1.RecommendEventsRequest) (*searchv1.RecommendEventsResponse, error) {
	if len(r.GetSeedEventIds()) > 20 {
		return nil, status.Error(codes.InvalidArgument, "at most 20 seed events")
	}
	hits, err := s.recommend(ctx, r.GetSeedEventIds(), r.GetLimit())
	return &searchv1.RecommendEventsResponse{Hits: hits}, err
}

// recommend returns upcoming events nearest to the seeds' vectors, seeds
// excluded, in Qdrant's order, with their cards from Meilisearch.
func (s *Server) recommend(ctx context.Context, seeds []string, limit int32) ([]*searchv1.EventHit, error) {
	if limit <= 0 || limit > 24 {
		limit = 8
	}
	for _, id := range seeds {
		if _, err := uuid.Parse(id); err != nil {
			return nil, status.Error(codes.InvalidArgument, "event ids must be UUIDs")
		}
	}
	// Seeds that aren't indexed (drafts, cancelled, unknown) would make Qdrant
	// fail the whole query: keep the ones it has.
	var found struct {
		Result []struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	if len(seeds) > 0 {
		if err := call(ctx, s.HTTP, s.Qdrant, http.MethodPost, "/collections/"+s.Collection+"/points",
			map[string]any{"ids": seeds, "with_payload": false, "with_vector": false}, &found); err != nil {
			return nil, status.Errorf(codes.Unavailable, "recommend: %v", err)
		}
	}
	if len(found.Result) == 0 {
		return nil, nil
	}
	positive := make([]string, len(found.Result))
	for i, p := range found.Result {
		positive[i] = p.ID
	}
	var res struct {
		Result struct {
			Points []struct {
				ID string `json:"id"`
			} `json:"points"`
		} `json:"result"`
	}
	if err := call(ctx, s.HTTP, s.Qdrant, http.MethodPost, "/collections/"+s.Collection+"/points/query", map[string]any{
		"query": map[string]any{"recommend": map[string]any{"positive": positive, "strategy": "average_vector"}},
		"filter": map[string]any{
			"must":     []any{map[string]any{"key": "endsAt", "range": map[string]int64{"gt": s.Now().Unix()}}},
			"must_not": []any{map[string]any{"has_id": seeds}},
		},
		"limit": limit,
	}, &res); err != nil {
		return nil, status.Errorf(codes.Unavailable, "recommend: %v", err)
	}
	if len(res.Result.Points) == 0 {
		return nil, nil
	}
	ids := make([]string, len(res.Result.Points))
	for i, p := range res.Result.Points {
		ids[i] = quote(p.ID)
	}
	var cards struct {
		Hits []doc `json:"hits"`
	}
	if err := call(ctx, s.HTTP, s.Meili, http.MethodPost, "/indexes/"+s.Index+"/search", map[string]any{
		"q": "", "filter": "id IN [" + strings.Join(ids, ",") + "]", "limit": len(ids), "attributesToRetrieve": retrieve,
	}, &cards); err != nil {
		return nil, status.Errorf(codes.Unavailable, "recommend: %v", err)
	}
	byID := make(map[string]doc, len(cards.Hits))
	for _, d := range cards.Hits {
		byID[d.ID] = d
	}
	var out []*searchv1.EventHit
	for _, p := range res.Result.Points {
		if d, ok := byID[p.ID]; ok { // a card can lag its vector by a moment
			out = append(out, d.hit())
		}
	}
	return out, nil
}
