// Package queue is the war-ticket waiting room (spec §7).
//
// State lives in Redis only, per event (keys share a {event} hash tag):
//
//	q:{ev}:line    ZSET account -> score. In lottery mode, joiners before sales open get a
//	               random score in [0,1), so their order is a fair draw;
//	               later joiners get 2+unix ms, i.e. arrival order after them.
//	q:{ev}:cursor  highest score let through so far ("-inf" before any).
//	q:{ev}:adm     HASH account -> unix seconds first seen admitted, which
//	               fixes when the admission token expires.
//
// Nobody is ever removed except to requeue at the back after an unused
// admission ran out, so counting scores gives stable places in line.
//
// ponytail: Redis is the only store, so if it is down nobody can join or be
// admitted (fail closed: no overselling, just a pause). Run Redis with AOF
// and a replica; an outage loses no tickets, only the shuffle.
package queue

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	queuev1 "github.com/UnknowUser0/golan-event/gen/go/golan/queue/v1"
	"github.com/UnknowUser0/golan-event/pkg/admission"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/rdb"
	"github.com/UnknowUser0/golan-event/pkg/realtime"
)

type Server struct {
	queuev1.UnimplementedQueueServiceServer
	Redis        *redis.Client
	Events       eventv1.EventServiceClient
	AdmissionKey []byte
	// RealtimeKey signs Centrifugo connection tokens (HS256).
	RealtimeKey []byte
	// Publish sends a message to a Centrifugo channel; nil disables push
	// (clients then rely on polling GetStatus).
	Publish func(ctx context.Context, channel string, data any) error
	// Human reports whether a Turnstile token is valid.
	Human func(ctx context.Context, token, remoteIP string) (bool, error)
	// AdmitPerSecond is how many buyers each event lets through per second:
	// the checkout path's safe throughput, measured with the k6 war test.
	AdmitPerSecond int
	// AdmissionTTL is how long an admitted buyer has to place an order.
	AdmissionTTL time.Duration
	// OpensBefore is how long before sales the waiting room accepts joiners.
	OpensBefore time.Duration
	Now         func() time.Time

	events sync.Map // event id -> cached
}

type cached struct {
	room    room
	fetched time.Time
}

type room struct {
	opens, ends time.Time
	ok          bool // published and in war-ticket mode
	lottery     bool // draw the line among early joiners instead of first come, first served
}

// eventCacheTTL keeps a join storm from turning into a GetEvent storm.
// ponytail: an organizer's change to sale times reaches the queue after up
// to this long — invalidate via event.events (Kafka) if that ever matters.
const eventCacheTTL = 15 * time.Second

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func keys(ev string) (line, cursor, adm string) {
	p := "q:{" + ev + "}:"
	return p + "line", p + "cursor", p + "adm"
}

// activeKey lists events that have a queue, scored by when they end.
const activeKey = "q:active"

func (s *Server) room(ctx context.Context, ev string) (room, error) {
	if c, ok := s.events.Load(ev); ok && s.now().Sub(c.(cached).fetched) < eventCacheTTL {
		return c.(cached).room, nil
	}
	r, err := s.Events.GetEvent(ctx, &eventv1.GetEventRequest{Id: ev})
	if status.Code(err) == codes.NotFound || status.Code(err) == codes.InvalidArgument {
		return room{}, status.Error(codes.NotFound, "event not found")
	}
	if err != nil {
		return room{}, err
	}
	e := r.GetEvent()
	rm := room{lottery: e.GetLottery(), ends: e.GetEndsAt().AsTime(), ok: e.GetWaitingRoom() && e.GetStatus() == eventv1.EventStatus_EVENT_STATUS_PUBLISHED}
	// Sales open at the earliest tier's start; a tier with none is on sale
	// from publication, so the queue admits straight away.
	for i, t := range e.GetTiers() {
		start := time.Time{}
		if t.GetSaleStartsAt().IsValid() {
			start = t.GetSaleStartsAt().AsTime()
		}
		if i == 0 || start.Before(rm.opens) {
			rm.opens = start
		}
	}
	s.events.Store(ev, cached{rm, s.now()})
	return rm, nil
}

func (s *Server) Join(ctx context.Context, r *queuev1.JoinRequest) (*queuev1.JoinResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	ev := r.GetEventId()
	// Each join is a Turnstile check and an event lookup; a few per minute
	// is plenty for a person, and refreshing doesn't need Join.
	if ok, err := rdb.Allow(ctx, s.Redis, "qjoin:"+c.Sub, 10, time.Minute); err != nil {
		return nil, unavailable(err)
	} else if !ok {
		return nil, status.Error(codes.ResourceExhausted, "too many attempts; wait a minute and try again")
	}
	rm, err := s.room(ctx, ev)
	if err != nil {
		return nil, err
	}
	now := s.now()
	switch {
	case !rm.ok:
		return nil, status.Error(codes.FailedPrecondition, "this event has no waiting room")
	case !now.Before(rm.ends):
		return nil, status.Error(codes.FailedPrecondition, "this event has ended")
	case now.Before(rm.opens.Add(-s.OpensBefore)):
		return nil, status.Errorf(codes.FailedPrecondition, "the waiting room opens at %s", rm.opens.Add(-s.OpensBefore).Format(time.RFC3339))
	}
	st, err := s.status(ctx, ev, c.Sub, rm)
	if err != nil {
		return nil, err
	}
	if st.State != queuev1.QueueState_QUEUE_STATE_NOT_JOINED && st.State != queuev1.QueueState_QUEUE_STATE_EXPIRED {
		return &queuev1.JoinResponse{Status: st}, nil // already in line: keep the place
	}
	if ok, err := s.Human(ctx, r.GetTurnstileToken(), remoteIP(ctx)); err != nil {
		return nil, status.Error(codes.Unavailable, "could not check you are human; try again")
	} else if !ok {
		return nil, status.Error(codes.PermissionDenied, "human check failed; reload the page and try again")
	}
	line, _, adm := keys(ev)
	score := 2 + float64(now.UnixMilli())
	if rm.lottery && now.Before(rm.opens) {
		score = randomScore()
	}
	_, err = s.Redis.TxPipelined(ctx, func(p redis.Pipeliner) error {
		if st.State == queuev1.QueueState_QUEUE_STATE_EXPIRED {
			// To the back of the line, as a new arrival.
			p.ZAddXX(ctx, line, redis.Z{Score: score, Member: c.Sub})
			p.HDel(ctx, adm, c.Sub)
		} else {
			// NX: two racing joins from one account keep the first place.
			p.ZAddNX(ctx, line, redis.Z{Score: score, Member: c.Sub})
		}
		p.ZAdd(ctx, activeKey, redis.Z{Score: float64(rm.ends.Unix()), Member: ev})
		return nil
	})
	if err != nil {
		return nil, unavailable(err)
	}
	if st, err = s.status(ctx, ev, c.Sub, rm); err != nil {
		return nil, err
	}
	return &queuev1.JoinResponse{Status: st}, nil
}

func (s *Server) GetStatus(ctx context.Context, r *queuev1.GetStatusRequest) (*queuev1.GetStatusResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	rm, err := s.room(ctx, r.GetEventId())
	if err != nil {
		return nil, err
	}
	st, err := s.status(ctx, r.GetEventId(), c.Sub, rm)
	if err != nil {
		return nil, err
	}
	return &queuev1.GetStatusResponse{Status: st}, nil
}

func (s *Server) status(ctx context.Context, ev, user string, rm room) (*queuev1.Status, error) {
	now := s.now()
	line, cursorKey, adm := keys(ev)
	st := &queuev1.Status{OpensAt: timestamppb.New(rm.opens), ServerTime: timestamppb.New(now)}
	var score *redis.FloatCmd
	var cursor *redis.StringCmd
	var total *redis.IntCmd
	_, err := s.Redis.Pipelined(ctx, func(p redis.Pipeliner) error {
		score, cursor, total = p.ZScore(ctx, line, user), p.Get(ctx, cursorKey), p.ZCard(ctx, line)
		return nil
	})
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, unavailable(err)
	}
	st.Total = total.Val()
	if errors.Is(score.Err(), redis.Nil) {
		st.State = queuev1.QueueState_QUEUE_STATE_NOT_JOINED
		return st, nil
	}
	st.RealtimeChannel = "event:" + ev
	if st.RealtimeToken, err = realtime.ConnToken(s.RealtimeKey, user, now.Add(time.Hour)); err != nil {
		return nil, err
	}
	if now.Before(rm.opens) {
		st.State = queuev1.QueueState_QUEUE_STATE_WAITING_FOR_OPEN
		return st, nil
	}
	cur := "-inf"
	if cursor.Err() == nil {
		cur = cursor.Val()
	}
	curF, err := strconv.ParseFloat(cur, 64)
	if err != nil {
		return nil, status.Error(codes.Internal, "corrupt queue cursor")
	}
	mine := strconv.FormatFloat(score.Val(), 'g', -1, 64)
	var before, admitted *redis.IntCmd
	_, err = s.Redis.Pipelined(ctx, func(p redis.Pipeliner) error {
		before = p.ZCount(ctx, line, "-inf", "("+mine)
		admitted = p.ZCount(ctx, line, "-inf", cur)
		return nil
	})
	if err != nil {
		return nil, unavailable(err)
	}
	st.Position, st.Admitted = before.Val()+1, admitted.Val()
	if score.Val() > curF {
		st.State = queuev1.QueueState_QUEUE_STATE_WAITING
		st.Ahead = before.Val() - admitted.Val()
		return st, nil
	}
	// Admitted. The window starts the first time the buyer sees it, so a
	// slow poller doesn't lose their turn before they knew about it.
	if err := s.Redis.HSetNX(ctx, adm, user, now.Unix()).Err(); err != nil {
		return nil, unavailable(err)
	}
	at, err := s.Redis.HGet(ctx, adm, user).Int64()
	if err != nil {
		return nil, unavailable(err)
	}
	exp := time.Unix(at, 0).Add(s.AdmissionTTL)
	if !now.Before(exp) {
		st.State = queuev1.QueueState_QUEUE_STATE_EXPIRED
		return st, nil
	}
	tok, err := admission.Sign(s.AdmissionKey, ev, user, exp)
	if err != nil {
		return nil, err
	}
	st.State, st.AdmissionToken, st.AdmissionExpiresAt = queuev1.QueueState_QUEUE_STATE_ADMITTED, tok, timestamppb.New(exp)
	return st, nil
}

// advance lets the next batch through: it moves the cursor to the n-th
// score after it (or the last one) and reports how many are through.
var advance = redis.NewScript(`
local cur = redis.call('GET', KEYS[2]) or '-inf'
local nxt = redis.call('ZRANGE', KEYS[1], '(' .. cur, '+inf', 'BYSCORE', 'LIMIT', tonumber(ARGV[1]) - 1, 1, 'WITHSCORES')
if #nxt == 0 then
  nxt = redis.call('ZRANGE', KEYS[1], -1, -1, 'WITHSCORES')
end
if #nxt > 0 and (cur == '-inf' or tonumber(nxt[2]) > tonumber(cur)) then
  cur = nxt[2]
  redis.call('SET', KEYS[2], cur, 'PXAT', ARGV[2])
end
return {redis.call('ZCOUNT', KEYS[1], '-inf', cur), redis.call('ZCARD', KEYS[1])}`)

// Tick admits one batch for every event whose sales are open. Run it once a
// second; replicas take turns per event through a short lock.
func (s *Server) Tick(ctx context.Context) error {
	now := s.now()
	if err := s.Redis.ZRemRangeByScore(ctx, activeKey, "-inf", strconv.FormatInt(now.Unix(), 10)).Err(); err != nil {
		return err
	}
	evs, err := s.Redis.ZRange(ctx, activeKey, 0, -1).Result()
	if err != nil {
		return err
	}
	for _, ev := range evs {
		rm, err := s.room(ctx, ev)
		if err != nil {
			slog.Warn("queue tick: event lookup failed", "event", ev, "err", err)
			continue
		}
		if now.Before(rm.opens) {
			continue
		}
		line, cursor, adm := keys(ev)
		// One batch per event per second across replicas: the first to
		// claim this second's key runs it.
		tick := "q:{" + ev + "}:tick:" + strconv.FormatInt(now.Unix(), 10)
		if ok, err := s.Redis.SetNX(ctx, tick, 1, 5*time.Second).Result(); err != nil || !ok {
			continue
		}
		// Keys outlive the event by a day for support questions, then go.
		gone := rm.ends.Add(24 * time.Hour)
		res, err := advance.Run(ctx, s.Redis, []string{line, cursor}, s.AdmitPerSecond, gone.UnixMilli()).Int64Slice()
		if err != nil {
			slog.Warn("queue tick failed", "event", ev, "err", err)
			continue
		}
		s.Redis.ExpireAt(ctx, line, gone)
		s.Redis.ExpireAt(ctx, adm, gone)
		if s.Publish != nil {
			// One broadcast per event per second, however long the line:
			// clients subtract it from their own position.
			if err := s.Publish(ctx, "event:"+ev, map[string]any{"type": "queue", "admitted": res[0], "total": res[1]}); err != nil {
				slog.Warn("queue push failed", "event", ev, "err", err)
			}
		}
	}
	return nil
}

// Run ticks every second until ctx ends.
func (s *Server) Run(ctx context.Context) error {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			if err := s.Tick(ctx); err != nil {
				slog.Warn("queue tick", "err", err)
			}
		}
	}
}

// randomScore draws from crypto/rand so nobody can predict or game the
// shuffle; 53 bits fill a float64's mantissa exactly.
func randomScore() float64 {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return float64(binary.BigEndian.Uint64(b[:])>>11) / (1 << 53)
}

func remoteIP(ctx context.Context) string {
	md, _ := metadata.FromIncomingContext(ctx)
	// Envoy trusts one hop (Cloudflare) and sets x-envoy-external-address.
	if v := md.Get("x-envoy-external-address"); len(v) > 0 {
		return v[0]
	}
	return ""
}

func unavailable(err error) error {
	slog.Warn("queue redis error", "err", err)
	return status.Error(codes.Unavailable, "the waiting room is busy; try again in a moment")
}
