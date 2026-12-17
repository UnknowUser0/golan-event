// Package search keeps a discovery copy of published events in
// Meilisearch (keyword, typo, filters, facets, geo) and Qdrant ("similar"
// and "for you"), built from event.events, and answers search RPCs from it.
package search

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	searchv1 "github.com/UnknowUser0/golan-event/gen/go/golan/search/v1"
)

// Server indexes events and serves SearchService.
type Server struct {
	searchv1.UnimplementedSearchServiceServer
	Events            eventv1.EventServiceClient
	Meili, Qdrant     Endpoint
	Embed             Endpoint
	Model             string
	Dims              int
	Index, Collection string // "events" in production; tests use their own
	HTTP              *http.Client
	Now               func() time.Time
}

// doc is one event in Meilisearch; the JSON names are the index fields.
type doc struct {
	ID             string `json:"id"`
	Slug           string `json:"slug"`
	Title          string `json:"title"`
	Summary        string `json:"summary"`
	Description    string `json:"description,omitempty"`
	Category       string `json:"category"`
	City           string `json:"city"`
	VenueName      string `json:"venueName"`
	StartsAt       int64  `json:"startsAt"` // unix seconds: Meili filters and sorts numbers
	EndsAt         int64  `json:"endsAt"`
	Timezone       string `json:"timezone"`
	CoverMediaID   string `json:"coverMediaId"`
	MinPrice       int64  `json:"minPrice"`
	Free           bool   `json:"free"`
	Online         bool   `json:"online"`
	WaitingRoom    bool   `json:"waitingRoom"`
	OrganizationID string `json:"organizationId"`
	Geo            *geo   `json:"_geo,omitempty"`
	GeoDistance    *int64 `json:"_geoDistance,omitempty"` // filled by Meili on geo sort
}

type geo struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// noPrice marks an event with no tiers yet; it sorts last under "cheapest".
const noPrice = 1 << 53

func toDoc(e *eventv1.Event) doc {
	d := doc{
		ID: e.GetId(), Slug: e.GetSlug(), Title: e.GetTitle(), Summary: e.GetSummary(),
		Description: e.GetDescription(), Category: e.GetCategory(), City: e.GetVenue().GetCity(),
		VenueName: e.GetVenue().GetName(), StartsAt: e.GetStartsAt().GetSeconds(), EndsAt: e.GetEndsAt().GetSeconds(),
		Timezone: e.GetTimezone(), CoverMediaID: e.GetCoverMediaId(), Online: e.GetVenue().GetOnlineUrl() != "",
		WaitingRoom: e.GetWaitingRoom(), OrganizationID: e.GetOrganizationId(), MinPrice: -1,
	}
	for _, t := range e.GetTiers() {
		if p := t.GetPrice().GetIdr(); d.MinPrice < 0 || p < d.MinPrice {
			d.MinPrice = p
		}
	}
	if d.MinPrice < 0 { // no tiers yet: nothing to buy, sorts last by price
		d.MinPrice = noPrice
	}
	d.Free = d.MinPrice == 0
	if v := e.GetVenue(); v.GetLatitude() != 0 || v.GetLongitude() != 0 {
		d.Geo = &geo{v.GetLatitude(), v.GetLongitude()}
	}
	return d
}

// passage is the text embedded for "similar". The "passage: " prefix is what
// multilingual-e5 expects (ADR 0006); only passages are embedded, never
// queries, so there is no "query: " side.
// ponytail: prefix tied to e5 — drop it when switching to a model without one.
func passage(d doc) string {
	desc := []rune(d.Description)
	if len(desc) > 1000 {
		desc = desc[:1000]
	}
	return "passage: " + strings.Join([]string{d.Title, d.Summary, d.Category, d.City, string(desc)}, "\n")
}

var (
	searchable = []string{"title", "summary", "category", "city", "venueName", "description"}
	filterable = []string{"id", "category", "city", "free", "online", "startsAt", "endsAt", "organizationId", "minPrice", "_geo"}
	sortable   = []string{"startsAt", "minPrice", "_geo"}
	// Hits leave the description out: result cards don't show it.
	retrieve = []string{"id", "slug", "title", "summary", "category", "city", "venueName", "startsAt", "endsAt", "timezone", "coverMediaId", "minPrice", "online", "waitingRoom", "organizationId", "_geo", "_geoDistance"}
)

// Ensure creates the index, its settings and the Qdrant collection (spec §8a
// "ensure"); safe to run on every start and from many replicas.
func (s *Server) Ensure(ctx context.Context) error {
	var task struct {
		TaskUID int64 `json:"taskUid"`
	}
	// Creating an index that exists fails as a task, not as a request: fine.
	if err := call(ctx, s.HTTP, s.Meili, http.MethodPost, "/indexes", map[string]string{"uid": s.Index, "primaryKey": "id"}, &task); err != nil {
		return fmt.Errorf("meilisearch: %w", err)
	}
	if err := call(ctx, s.HTTP, s.Meili, http.MethodPatch, "/indexes/"+s.Index+"/settings", map[string]any{
		"searchableAttributes": searchable, "filterableAttributes": filterable, "sortableAttributes": sortable,
		"faceting":   map[string]any{"maxValuesPerFacet": 50},
		"pagination": map[string]any{"maxTotalHits": 1000},
	}, &task); err != nil {
		return fmt.Errorf("meilisearch settings: %w", err)
	}
	if err := s.waitTask(ctx, task.TaskUID); err != nil {
		return fmt.Errorf("meilisearch settings: %w", err)
	}

	var col struct {
		Result struct {
			Config struct {
				Params struct {
					Vectors struct {
						Size int `json:"size"`
					} `json:"vectors"`
				} `json:"params"`
			} `json:"config"`
		} `json:"result"`
	}
	err := call(ctx, s.HTTP, s.Qdrant, http.MethodGet, "/collections/"+s.Collection, nil, &col)
	switch {
	case notFound(err):
		err = call(ctx, s.HTTP, s.Qdrant, http.MethodPut, "/collections/"+s.Collection,
			map[string]any{"vectors": map[string]any{"size": s.Dims, "distance": "Cosine"}}, nil)
		var he *HTTPError
		if errors.As(err, &he) && he.Status == http.StatusConflict {
			err = nil // another replica made it first
		}
	case err == nil && col.Result.Config.Params.Vectors.Size != s.Dims:
		return fmt.Errorf("qdrant collection %q has %d dimensions but EMBEDDING_DIMENSIONS is %d: the model changed; delete the collection to rebuild it from Kafka",
			s.Collection, col.Result.Config.Params.Vectors.Size, s.Dims)
	}
	if err != nil {
		return fmt.Errorf("qdrant: %w", err)
	}
	// Payload index: "not finished yet" filters run on every query.
	if err := call(ctx, s.HTTP, s.Qdrant, http.MethodPut, "/collections/"+s.Collection+"/index?wait=true",
		map[string]string{"field_name": "endsAt", "field_schema": "integer"}, nil); err != nil {
		return fmt.Errorf("qdrant index: %w", err)
	}
	return nil
}

func (s *Server) waitTask(ctx context.Context, uid int64) error {
	for {
		var t struct {
			Status string `json:"status"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := call(ctx, s.HTTP, s.Meili, http.MethodGet, fmt.Sprintf("/tasks/%d", uid), nil, &t); err != nil {
			return err
		}
		switch t.Status {
		case "succeeded":
			return nil
		case "failed", "canceled":
			if t.Error != nil {
				return errors.New(t.Error.Message)
			}
			return errors.New("task " + t.Status)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// Empty reports whether either store has no events, which means a new
// install or a lost volume: main then replays event.events from the start.
func (s *Server) Empty(ctx context.Context) (bool, error) {
	var st struct {
		NumberOfDocuments int64 `json:"numberOfDocuments"`
	}
	if err := call(ctx, s.HTTP, s.Meili, http.MethodGet, "/indexes/"+s.Index+"/stats", nil, &st); err != nil {
		return false, err
	}
	var col struct {
		Result struct {
			PointsCount int64 `json:"points_count"`
		} `json:"result"`
	}
	if err := call(ctx, s.HTTP, s.Qdrant, http.MethodGet, "/collections/"+s.Collection, nil, &col); err != nil {
		return false, err
	}
	return st.NumberOfDocuments == 0 || col.Result.PointsCount == 0, nil
}

// HandleEvent is the event.events consumer. The fact only says "this event
// changed": we read the event as it is now, so replays and out-of-order
// duplicates all end in the current state.
func (s *Server) HandleEvent(ctx context.Context, r *kgo.Record) error {
	if kafka.TypeOf(r) != string((&eventv1.EventChanged{}).ProtoReflect().Descriptor().FullName()) {
		return nil
	}
	var m eventv1.EventChanged
	if err := proto.Unmarshal(r.Value, &m); err != nil {
		slog.Error("search: undecodable EventChanged skipped", "offset", r.Offset, "err", err)
		return nil
	}
	return s.Sync(ctx, m.GetEventId())
}

// Sync makes both stores match event id.
func (s *Server) Sync(ctx context.Context, id string) error {
	res, err := s.Events.GetEvent(ctx, &eventv1.GetEventRequest{Id: id})
	if status.Code(err) == codes.NotFound || (err == nil && res.GetEvent().GetStatus() != eventv1.EventStatus_EVENT_STATUS_PUBLISHED) {
		return s.remove(ctx, id)
	}
	if err != nil {
		return err
	}
	d := toDoc(res.GetEvent())
	vec, err := s.embed(ctx, []string{passage(d)})
	if err != nil {
		return err
	}
	if err := call(ctx, s.HTTP, s.Meili, http.MethodPost, "/indexes/"+s.Index+"/documents", []doc{d}, nil); err != nil {
		return fmt.Errorf("meilisearch: %w", err)
	}
	return call(ctx, s.HTTP, s.Qdrant, http.MethodPut, "/collections/"+s.Collection+"/points?wait=true", map[string]any{
		"points": []map[string]any{{"id": d.ID, "vector": vec[0], "payload": map[string]any{"endsAt": d.EndsAt}}},
	}, nil)
}

func (s *Server) remove(ctx context.Context, id string) error {
	if err := call(ctx, s.HTTP, s.Meili, http.MethodDelete, "/indexes/"+s.Index+"/documents/"+id, nil, nil); err != nil {
		return fmt.Errorf("meilisearch: %w", err)
	}
	return call(ctx, s.HTTP, s.Qdrant, http.MethodPost, "/collections/"+s.Collection+"/points/delete?wait=true",
		map[string]any{"points": []string{id}}, nil)
}
