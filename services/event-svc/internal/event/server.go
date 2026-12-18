// Package event implements EventService: events, tiers, rundown, speakers
// and publishing. Quota is only the configured number here; live stock is
// inventory-svc's job.
package event

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	inventoryv1 "github.com/UnknowUser0/golan-event/gen/go/golan/inventory/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/outbox"
	"github.com/UnknowUser0/golan-event/pkg/paging"
)

// Topic carries EventChanged facts (search indexing, order refunds on cancel).
const Topic = "event.events"

// MaxPriceIDR is the QRIS order ceiling (spec §5): one ticket can't exceed it.
const MaxPriceIDR = 10_000_000

type Server struct {
	eventv1.UnimplementedEventServiceServer
	DB        *pgxpool.Pool
	Orgs      orgv1.OrganizerServiceClient
	Users     userv1.UserServiceClient           // IsSuperAdmin, for moderation
	Inventory inventoryv1.InventoryServiceClient // stock for low-stock reminders
	Now       func() time.Time
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

var statusNames = map[string]eventv1.EventStatus{
	"draft":     eventv1.EventStatus_EVENT_STATUS_DRAFT,
	"published": eventv1.EventStatus_EVENT_STATUS_PUBLISHED,
	"cancelled": eventv1.EventStatus_EVENT_STATUS_CANCELLED,
	"hidden":    eventv1.EventStatus_EVENT_STATUS_HIDDEN,
}

// member checks the caller's role in orgID through organizer-svc. With no
// roles any member passes.
func (s *Server) member(ctx context.Context, orgID string, roles ...orgv1.Role) (auth.Claims, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return c, err
	}
	r, err := s.Orgs.CheckMembership(ctx, &orgv1.CheckMembershipRequest{OrganizationId: orgID, UserId: c.Sub, Roles: roles})
	if err != nil {
		return c, err
	}
	if !r.Member {
		if r.Role != orgv1.Role_ROLE_UNSPECIFIED {
			return c, status.Error(codes.PermissionDenied, "organization owner only")
		}
		return c, status.Error(codes.NotFound, "not found")
	}
	return c, nil
}

// ownerOfEvent loads the event's org and checks the caller owns it.
func (s *Server) ownerOfEvent(ctx context.Context, eventID string) (orgID, st string, err error) {
	if _, err := uuid.Parse(eventID); err != nil {
		return "", "", status.Error(codes.InvalidArgument, "invalid event id")
	}
	var org uuid.UUID
	err = s.DB.QueryRow(ctx, `SELECT organization_id, status FROM events WHERE id = $1`, eventID).Scan(&org, &st)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", status.Error(codes.NotFound, "event not found")
	}
	if err != nil {
		return "", "", err
	}
	if _, err := s.member(ctx, org.String(), orgv1.Role_ROLE_OWNER); err != nil {
		return "", "", err
	}
	return org.String(), st, nil
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(title string, id uuid.UUID) string {
	t := strings.Map(func(r rune) rune {
		if r > unicode.MaxASCII {
			return ' '
		}
		return unicode.ToLower(r)
	}, title)
	t = strings.Trim(nonSlug.ReplaceAllString(t, "-"), "-")
	if len(t) > 50 {
		t = strings.TrimRight(t[:50], "-")
	}
	h := strings.ReplaceAll(id.String(), "-", "")
	return strings.TrimPrefix(t+"-"+h[len(h)-6:], "-")
}

// validateEvent checks the editable fields shared by create and update.
func validateEvent(e *eventv1.Event) error {
	title := strings.TrimSpace(e.GetTitle())
	switch {
	case len([]rune(title)) < 3 || len([]rune(title)) > 150:
		return status.Error(codes.InvalidArgument, "title must be 3-150 characters")
	case e.GetStartsAt() == nil || e.GetEndsAt() == nil:
		return status.Error(codes.InvalidArgument, "starts_at and ends_at are required")
	case !e.GetEndsAt().AsTime().After(e.GetStartsAt().AsTime()):
		return status.Error(codes.InvalidArgument, "ends_at must be after starts_at")
	case len(e.GetDescription()) > 20_000:
		return status.Error(codes.InvalidArgument, "description is too long")
	}
	tz := e.GetTimezone()
	if tz == "" {
		e.Timezone = "Asia/Jakarta"
	} else if _, err := time.LoadLocation(tz); err != nil {
		return status.Error(codes.InvalidArgument, "unknown timezone")
	}
	v := e.GetVenue()
	if v.GetOnlineUrl() == "" && (strings.TrimSpace(v.GetName()) == "" || strings.TrimSpace(v.GetCity()) == "") {
		return status.Error(codes.InvalidArgument, "venue needs a name and city, or an online_url")
	}
	if u := v.GetOnlineUrl(); u != "" && !strings.HasPrefix(u, "https://") {
		return status.Error(codes.InvalidArgument, "online_url must be https")
	}
	return nil
}

func (s *Server) CreateEvent(ctx context.Context, r *eventv1.CreateEventRequest) (*eventv1.CreateEventResponse, error) {
	c, err := s.member(ctx, r.GetOrganizationId(), orgv1.Role_ROLE_OWNER)
	if err != nil {
		return nil, err
	}
	if err := s.requireKyc(ctx, r.GetOrganizationId()); err != nil {
		return nil, err
	}
	e := r.GetEvent()
	if err := validateEvent(e); err != nil {
		return nil, err
	}
	venue, _ := protojson.Marshal(e.GetVenue())
	id := uuid.Must(uuid.NewV7())
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO events (id, organization_id, slug, title, summary, description, category,
			starts_at, ends_at, timezone, venue, city, cover_media_id, waiting_room, lottery, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`,
			id, r.GetOrganizationId(), slugify(e.GetTitle(), id), strings.TrimSpace(e.GetTitle()), e.GetSummary(), e.GetDescription(),
			e.GetCategory(), e.GetStartsAt().AsTime(), e.GetEndsAt().AsTime(), e.GetTimezone(), venue,
			strings.TrimSpace(e.GetVenue().GetCity()), e.GetCoverMediaId(), e.GetWaitingRoom(), e.GetWaitingRoom() && e.GetLottery(), c.Sub)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO event_details (event_id) VALUES ($1)`, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	ev, err := s.load(ctx, id.String())
	return &eventv1.CreateEventResponse{Event: ev}, err
}

func (s *Server) UpdateEvent(ctx context.Context, r *eventv1.UpdateEventRequest) (*eventv1.UpdateEventResponse, error) {
	e := r.GetEvent()
	org, st, err := s.ownerOfEvent(ctx, e.GetId())
	if err != nil {
		return nil, err
	}
	if st == "cancelled" {
		return nil, status.Error(codes.FailedPrecondition, "event is cancelled")
	}
	if err := validateEvent(e); err != nil {
		return nil, err
	}
	venue, _ := protojson.Marshal(e.GetVenue())
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE events SET title = $2, summary = $3, description = $4, category = $5, starts_at = $6,
			ends_at = $7, timezone = $8, venue = $9, city = $10, cover_media_id = $11, waiting_room = $12, lottery = $13, updated_at = now()
			WHERE id = $1`,
			e.GetId(), strings.TrimSpace(e.GetTitle()), e.GetSummary(), e.GetDescription(), e.GetCategory(),
			e.GetStartsAt().AsTime(), e.GetEndsAt().AsTime(), e.GetTimezone(), venue, strings.TrimSpace(e.GetVenue().GetCity()),
			e.GetCoverMediaId(), e.GetWaitingRoom(), e.GetWaitingRoom() && e.GetLottery())
		if err != nil {
			return err
		}
		if st == "published" {
			return s.changed(ctx, tx, e.GetId(), org, st)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	ev, err := s.load(ctx, e.GetId())
	return &eventv1.UpdateEventResponse{Event: ev}, err
}

// changed stages an EventChanged fact in the same transaction.
func (s *Server) changed(ctx context.Context, tx pgx.Tx, id, org, st string) error {
	return outbox.Add(ctx, tx, Topic, id, &eventv1.EventChanged{
		EventId: id, OrganizationId: org, Status: statusNames[st], Version: s.now().UnixMilli(),
	})
}

// load reads the full event (tiers sorted, rundown, speakers).
func (s *Server) load(ctx context.Context, idOrSlug string) (*eventv1.Event, error) {
	col := "slug"
	if _, err := uuid.Parse(idOrSlug); err == nil {
		col = "id"
	}
	e := &eventv1.Event{Venue: &eventv1.Venue{}}
	var id, org uuid.UUID
	var st string
	var venue, rundown, speakers []byte
	var starts, ends, created time.Time
	var published *time.Time
	err := s.DB.QueryRow(ctx, `SELECT e.id, e.organization_id, e.slug, e.title, e.summary, e.description, e.category,
		e.starts_at, e.ends_at, e.timezone, e.venue, e.cover_media_id, e.waiting_room, e.lottery, e.status, e.published_at, e.created_at,
		e.moderation_reason, d.rundown, d.speakers
		FROM events e JOIN event_details d ON d.event_id = e.id WHERE e.`+col+` = $1`, idOrSlug).
		Scan(&id, &org, &e.Slug, &e.Title, &e.Summary, &e.Description, &e.Category, &starts, &ends, &e.Timezone,
			&venue, &e.CoverMediaId, &e.WaitingRoom, &e.Lottery, &st, &published, &created, &e.ModerationReason, &rundown, &speakers)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "event not found")
	}
	if err != nil {
		return nil, err
	}
	e.Id, e.OrganizationId, e.Status = id.String(), org.String(), statusNames[st]
	e.StartsAt, e.EndsAt, e.CreatedAt = timestamppb.New(starts), timestamppb.New(ends), timestamppb.New(created)
	if published != nil {
		e.PublishedAt = timestamppb.New(*published)
	}
	opts := protojson.UnmarshalOptions{DiscardUnknown: true}
	var rd eventv1.SetRundownRequest
	var sp eventv1.SetSpeakersRequest
	if err := errors.Join(opts.Unmarshal(venue, e.Venue), opts.Unmarshal(rundown, &rd), opts.Unmarshal(speakers, &sp)); err != nil {
		return nil, fmt.Errorf("decode event %s: %w", id, err)
	}
	e.Rundown, e.Speakers = rd.Items, sp.Speakers
	e.Tiers, err = s.tiers(ctx, id)
	return e, err
}

const tierCols = `id, event_id, name, description, price_idr, quota, sale_starts_at, sale_ends_at, per_account_limit, sort_order, day`

func scanTier(row pgx.Row) (*eventv1.Tier, error) {
	t := &eventv1.Tier{Price: &commonv1.Money{}}
	var id, ev uuid.UUID
	var ss, se time.Time
	if err := row.Scan(&id, &ev, &t.Name, &t.Description, &t.Price.Idr, &t.Quota, &ss, &se, &t.PerAccountLimit, &t.SortOrder, &t.Day); err != nil {
		return nil, err
	}
	t.Id, t.EventId, t.SaleStartsAt, t.SaleEndsAt = id.String(), ev.String(), timestamppb.New(ss), timestamppb.New(se)
	return t, nil
}

func (s *Server) tiers(ctx context.Context, eventID uuid.UUID) ([]*eventv1.Tier, error) {
	rows, err := s.DB.Query(ctx, `SELECT `+tierCols+` FROM tiers WHERE event_id = $1 ORDER BY sort_order, price_idr, id`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*eventv1.Tier
	for rows.Next() {
		t, err := scanTier(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Server) GetEvent(ctx context.Context, r *eventv1.GetEventRequest) (*eventv1.GetEventResponse, error) {
	e, err := s.load(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	if e.Status == eventv1.EventStatus_EVENT_STATUS_DRAFT || e.Status == eventv1.EventStatus_EVENT_STATUS_HIDDEN {
		// Drafts and hidden events are visible to organization members only
		// (who see why it was hidden); others get the same NotFound as for
		// an id that doesn't exist.
		if _, err := s.member(ctx, e.OrganizationId); err != nil {
			return nil, status.Error(codes.NotFound, "event not found")
		}
	}
	return &eventv1.GetEventResponse{Event: e}, nil
}

func (s *Server) ListPublishedEvents(ctx context.Context, r *eventv1.ListPublishedEventsRequest) (*eventv1.ListPublishedEventsResponse, error) {
	size := r.GetPageSize()
	if size <= 0 || size > 50 {
		size = 20
	}
	// Keyset page token "<starts_at unix nanos>_<id>": stable while events are added.
	afterTime, afterID := time.Unix(0, 0), uuid.Nil
	if tok := r.GetPageToken(); tok != "" {
		var ns int64
		var id string
		if _, err := fmt.Sscanf(strings.Replace(tok, "_", " ", 1), "%d %s", &ns, &id); err != nil {
			return nil, status.Error(codes.InvalidArgument, "bad page token")
		}
		afterTime, afterID = time.Unix(0, ns), uuid.MustParse(id)
	}
	rows, err := s.DB.Query(ctx, `SELECT id FROM events
		WHERE status = 'published' AND ends_at > $1 AND (starts_at, id) > ($2, $3)
		  AND ($4 = '' OR lower(city) = lower($4)) AND ($5 = '' OR category = $5)
		ORDER BY starts_at, id LIMIT $6`, s.now(), afterTime, afterID, r.GetCity(), r.GetCategory(), size+1)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	resp := &eventv1.ListPublishedEventsResponse{}
	more := len(ids) > int(size)
	if more {
		ids = ids[:size]
	}
	// ponytail: one load per event (max 50) — batch tiers into one query if
	// the listing ever shows up in latency dashboards (CDN caches it anyway).
	for _, id := range ids {
		e, err := s.load(ctx, id.String())
		if err != nil {
			return nil, err
		}
		e.Description, e.Rundown, e.Speakers = "", nil, nil // listing payload stays small
		resp.Events = append(resp.Events, e)
	}
	if more {
		last := resp.Events[len(resp.Events)-1]
		resp.NextPageToken = fmt.Sprintf("%d_%s", last.StartsAt.AsTime().UnixNano(), last.Id)
	}
	return resp, nil
}

func (s *Server) ListOrganizationEvents(ctx context.Context, r *eventv1.ListOrganizationEventsRequest) (*eventv1.ListOrganizationEventsResponse, error) {
	if _, err := s.member(ctx, r.GetOrganizationId()); err != nil {
		return nil, err
	}
	limit, offset := paging.Parse(r.GetPageToken(), r.GetPageSize(), 50, 200)
	rows, err := s.DB.Query(ctx, `SELECT id FROM events WHERE organization_id = $1 ORDER BY starts_at DESC, id LIMIT $2 OFFSET $3`, r.GetOrganizationId(), limit+1, offset)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, err
	}
	resp := &eventv1.ListOrganizationEventsResponse{NextPageToken: paging.Next(offset, limit, len(ids))}
	if len(ids) > limit {
		ids = ids[:limit]
	}
	for _, id := range ids {
		e, err := s.load(ctx, id.String())
		if err != nil {
			return nil, err
		}
		resp.Events = append(resp.Events, e)
	}
	return resp, nil
}

func validateTier(t *eventv1.Tier) error {
	name := strings.TrimSpace(t.GetName())
	switch {
	case len([]rune(name)) < 1 || len([]rune(name)) > 80:
		return status.Error(codes.InvalidArgument, "tier name must be 1-80 characters")
	case t.GetPrice().GetIdr() < 0 || t.GetPrice().GetIdr() > MaxPriceIDR:
		return status.Errorf(codes.InvalidArgument, "price must be 0-%d IDR", MaxPriceIDR)
	case t.GetQuota() < 1 || t.GetQuota() > 1_000_000:
		return status.Error(codes.InvalidArgument, "quota must be 1-1000000")
	case t.GetSaleStartsAt() == nil || t.GetSaleEndsAt() == nil:
		return status.Error(codes.InvalidArgument, "sale_starts_at and sale_ends_at are required")
	case !t.GetSaleEndsAt().AsTime().After(t.GetSaleStartsAt().AsTime()):
		return status.Error(codes.InvalidArgument, "sale must end after it starts")
	case t.GetPerAccountLimit() < 0 || t.GetPerAccountLimit() > 10:
		return status.Error(codes.InvalidArgument, "per_account_limit must be 0-10")
	case t.GetDay() < 0 || t.GetDay() > 30:
		return status.Error(codes.InvalidArgument, "day must be 0-30")
	}
	return nil
}

func (s *Server) UpsertTier(ctx context.Context, r *eventv1.UpsertTierRequest) (*eventv1.UpsertTierResponse, error) {
	org, st, err := s.ownerOfEvent(ctx, r.GetEventId())
	if err != nil {
		return nil, err
	}
	if st == "cancelled" {
		return nil, status.Error(codes.FailedPrecondition, "event is cancelled")
	}
	t := r.GetTier()
	if err := validateTier(t); err != nil {
		return nil, err
	}
	if st == "published" && t.GetPrice().GetIdr() > 0 {
		if err := s.requireKyc(ctx, org); err != nil {
			return nil, err
		}
	}
	var id uuid.UUID
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if t.GetId() == "" {
			id = uuid.Must(uuid.NewV7())
			_, err := tx.Exec(ctx, `INSERT INTO tiers (`+tierCols+`) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
				id, r.GetEventId(), strings.TrimSpace(t.GetName()), t.GetDescription(), t.GetPrice().GetIdr(), t.GetQuota(),
				t.GetSaleStartsAt().AsTime(), t.GetSaleEndsAt().AsTime(), t.GetPerAccountLimit(), t.GetSortOrder(), t.GetDay())
			if err != nil {
				return err
			}
		} else {
			var err error
			if id, err = uuid.Parse(t.GetId()); err != nil {
				return status.Error(codes.InvalidArgument, "invalid tier id")
			}
			var price int64
			var quota, day int32
			err = tx.QueryRow(ctx, `SELECT price_idr, quota, day FROM tiers WHERE id = $1 AND event_id = $2 FOR UPDATE`, id, r.GetEventId()).Scan(&price, &quota, &day)
			if errors.Is(err, pgx.ErrNoRows) {
				return status.Error(codes.NotFound, "tier not found")
			}
			if err != nil {
				return err
			}
			// Once on sale, buyers have paid this price and may hold these
			// seats: the price is frozen and quota can only grow.
			if st == "published" && (price != t.GetPrice().GetIdr() || t.GetQuota() < quota || day != t.GetDay()) {
				return status.Error(codes.FailedPrecondition, "published tier: price and day are fixed and quota can only increase")
			}
			if _, err := tx.Exec(ctx, `UPDATE tiers SET name = $2, description = $3, price_idr = $4, quota = $5, sale_starts_at = $6,
				sale_ends_at = $7, per_account_limit = $8, sort_order = $9, day = $10 WHERE id = $1`,
				id, strings.TrimSpace(t.GetName()), t.GetDescription(), t.GetPrice().GetIdr(), t.GetQuota(),
				t.GetSaleStartsAt().AsTime(), t.GetSaleEndsAt().AsTime(), t.GetPerAccountLimit(), t.GetSortOrder(), t.GetDay()); err != nil {
				return err
			}
		}
		if st == "published" {
			return s.changed(ctx, tx, r.GetEventId(), org, st)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	tier, err := scanTier(s.DB.QueryRow(ctx, `SELECT `+tierCols+` FROM tiers WHERE id = $1`, id))
	return &eventv1.UpsertTierResponse{Tier: tier}, err
}

func (s *Server) DeleteTier(ctx context.Context, r *eventv1.DeleteTierRequest) (*eventv1.DeleteTierResponse, error) {
	_, st, err := s.ownerOfEvent(ctx, r.GetEventId())
	if err != nil {
		return nil, err
	}
	if st != "draft" {
		return nil, status.Error(codes.FailedPrecondition, "tiers can only be deleted from a draft")
	}
	if _, err := uuid.Parse(r.GetTierId()); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tier id")
	}
	tag, err := s.DB.Exec(ctx, `DELETE FROM tiers WHERE id = $1 AND event_id = $2`, r.GetTierId(), r.GetEventId())
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, status.Error(codes.NotFound, "tier not found")
	}
	return &eventv1.DeleteTierResponse{}, nil
}

func (s *Server) SetRundown(ctx context.Context, r *eventv1.SetRundownRequest) (*eventv1.SetRundownResponse, error) {
	if _, _, err := s.ownerOfEvent(ctx, r.GetEventId()); err != nil {
		return nil, err
	}
	if len(r.GetItems()) > 200 {
		return nil, status.Error(codes.InvalidArgument, "at most 200 rundown items")
	}
	for _, it := range r.GetItems() {
		if strings.TrimSpace(it.GetTitle()) == "" || it.GetStartsAt() == nil {
			return nil, status.Error(codes.InvalidArgument, "each rundown item needs a title and starts_at")
		}
	}
	b, _ := protojson.Marshal(&eventv1.SetRundownRequest{Items: r.GetItems()})
	_, err := s.DB.Exec(ctx, `UPDATE event_details SET rundown = $2 WHERE event_id = $1`, r.GetEventId(), b)
	return &eventv1.SetRundownResponse{}, err
}

func (s *Server) SetSpeakers(ctx context.Context, r *eventv1.SetSpeakersRequest) (*eventv1.SetSpeakersResponse, error) {
	if _, _, err := s.ownerOfEvent(ctx, r.GetEventId()); err != nil {
		return nil, err
	}
	if len(r.GetSpeakers()) > 100 {
		return nil, status.Error(codes.InvalidArgument, "at most 100 speakers")
	}
	for _, sp := range r.GetSpeakers() {
		if strings.TrimSpace(sp.GetName()) == "" {
			return nil, status.Error(codes.InvalidArgument, "each speaker needs a name")
		}
	}
	b, _ := protojson.Marshal(&eventv1.SetSpeakersRequest{Speakers: r.GetSpeakers()})
	_, err := s.DB.Exec(ctx, `UPDATE event_details SET speakers = $2 WHERE event_id = $1`, r.GetEventId(), b)
	return &eventv1.SetSpeakersResponse{}, err
}

func (s *Server) PublishEvent(ctx context.Context, r *eventv1.PublishEventRequest) (*eventv1.PublishEventResponse, error) {
	org, st, err := s.ownerOfEvent(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	if st != "draft" {
		return nil, status.Error(codes.FailedPrecondition, "only a draft can be published")
	}
	e, err := s.load(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	if !e.StartsAt.AsTime().After(s.now()) {
		return nil, status.Error(codes.FailedPrecondition, "event has already started")
	}
	if len(e.Tiers) == 0 {
		return nil, status.Error(codes.FailedPrecondition, "add at least one ticket tier")
	}
	for _, t := range e.Tiers {
		if t.SaleEndsAt.AsTime().After(e.EndsAt.AsTime()) {
			return nil, status.Errorf(codes.FailedPrecondition, "tier %q sells past the end of the event", t.Name)
		}
	}
	if err := s.requireKyc(ctx, org); err != nil {
		return nil, err
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE events SET status = 'published', published_at = now(), updated_at = now() WHERE id = $1 AND status = 'draft'`, r.GetId())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return status.Error(codes.Aborted, "event changed concurrently; retry")
		}
		return s.changed(ctx, tx, r.GetId(), org, "published")
	})
	if err != nil {
		return nil, err
	}
	e, err = s.load(ctx, r.GetId())
	return &eventv1.PublishEventResponse{Event: e}, err
}

// requireKyc: only organizations an admin has verified may create or publish events.
func (s *Server) requireKyc(ctx context.Context, org string) error {
	o, err := s.Orgs.GetOrganization(ctx, &orgv1.GetOrganizationRequest{Id: org})
	if err != nil {
		return err
	}
	if o.Organization.KycStatus != orgv1.KycStatus_KYC_STATUS_APPROVED {
		return status.Error(codes.FailedPrecondition, "the organization must be verified by an admin first")
	}
	return nil
}

func (s *Server) CancelEvent(ctx context.Context, r *eventv1.CancelEventRequest) (*eventv1.CancelEventResponse, error) {
	org, st, err := s.ownerOfEvent(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	if st == "cancelled" {
		return nil, status.Error(codes.FailedPrecondition, "already cancelled")
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE events SET status = 'cancelled', updated_at = now() WHERE id = $1`, r.GetId()); err != nil {
			return err
		}
		// order-svc reacts to this by refunding paid orders.
		return s.changed(ctx, tx, r.GetId(), org, "cancelled")
	})
	if err != nil {
		return nil, err
	}
	e, err := s.load(ctx, r.GetId())
	return &eventv1.CancelEventResponse{Event: e}, err
}

func (s *Server) GetTier(ctx context.Context, r *eventv1.GetTierRequest) (*eventv1.GetTierResponse, error) {
	if _, err := uuid.Parse(r.GetTierId()); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid tier id")
	}
	t, err := scanTier(s.DB.QueryRow(ctx, `SELECT `+tierCols+` FROM tiers WHERE id = $1`, r.GetTierId()))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "tier not found")
	}
	if err != nil {
		return nil, err
	}
	resp := &eventv1.GetTierResponse{Tier: t}
	var org uuid.UUID
	var st, title string
	var starts, ends time.Time
	err = s.DB.QueryRow(ctx, `SELECT organization_id, status, starts_at, ends_at, title, waiting_room FROM events WHERE id = $1`, t.EventId).
		Scan(&org, &st, &starts, &ends, &title, &resp.WaitingRoom)
	if err != nil {
		return nil, err
	}
	resp.OrganizationId, resp.EventStatus, resp.EventTitle = org.String(), statusNames[st], title
	resp.EventStartsAt, resp.EventEndsAt = timestamppb.New(starts), timestamppb.New(ends)
	return resp, nil
}
