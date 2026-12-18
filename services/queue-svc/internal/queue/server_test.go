package queue

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	queuev1 "github.com/UnknowUser0/golan-event/gen/go/golan/queue/v1"
	"github.com/UnknowUser0/golan-event/pkg/admission"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/rdbtest"
)

type fakeEvents struct {
	eventv1.EventServiceClient
	ev *eventv1.Event
}

func (f *fakeEvents) GetEvent(context.Context, *eventv1.GetEventRequest, ...grpc.CallOption) (*eventv1.GetEventResponse, error) {
	return &eventv1.GetEventResponse{Event: f.ev}, nil
}

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

var key = []byte("test-admission-key-0123456789abcdef")

func setup(t *testing.T, rate int) (*Server, *clock, time.Time) {
	t.Helper()
	clk := &clock{t: time.Now().Truncate(time.Second)}
	opens := clk.t.Add(10 * time.Minute)
	ev := &eventv1.Event{Id: "ev1", WaitingRoom: true, Lottery: true, Status: eventv1.EventStatus_EVENT_STATUS_PUBLISHED,
		EndsAt: timestamppb.New(clk.t.Add(48 * time.Hour)),
		Tiers: []*eventv1.Tier{
			{SaleStartsAt: timestamppb.New(opens.Add(time.Hour))},
			{SaleStartsAt: timestamppb.New(opens)}, // earliest tier opens the queue
		}}
	s := &Server{Redis: rdbtest.Client(t), Events: &fakeEvents{ev: ev}, AdmissionKey: key, RealtimeKey: key,
		Human:          func(_ context.Context, tok, _ string) (bool, error) { return tok == "human", nil },
		AdmitPerSecond: rate, AdmissionTTL: 5 * time.Minute, OpensBefore: 30 * time.Minute, Now: clk.now}
	return s, clk, opens
}

func as(user string) context.Context {
	return auth.WithClaims(context.Background(), auth.Claims{Sub: user})
}

func join(t *testing.T, s *Server, user string) *queuev1.Status {
	t.Helper()
	r, err := s.Join(as(user), &queuev1.JoinRequest{EventId: "ev1", TurnstileToken: "human"})
	if err != nil {
		t.Fatalf("join %s: %v", user, err)
	}
	return r.Status
}

func get(t *testing.T, s *Server, user string) *queuev1.Status {
	t.Helper()
	r, err := s.GetStatus(as(user), &queuev1.GetStatusRequest{EventId: "ev1"})
	if err != nil {
		t.Fatal(err)
	}
	return r.Status
}

func TestShuffleBatchesAndToken(t *testing.T) {
	s, clk, opens := setup(t, 3)
	ctx := context.Background()
	const n = 20
	for i := range n {
		if st := join(t, s, fmt.Sprint("u", i)); st.State != queuev1.QueueState_QUEUE_STATE_WAITING_FOR_OPEN || st.RealtimeToken == "" {
			t.Fatalf("pre-open join: %v", st)
		}
	}
	if err := s.Tick(ctx); err != nil { // before opening: nobody goes through
		t.Fatal(err)
	}
	clk.add(opens.Sub(clk.now()))
	late := join(t, s, "late")
	if late.State != queuev1.QueueState_QUEUE_STATE_WAITING || late.Position != n+1 {
		t.Fatalf("a joiner after opening must queue behind the draw: %v", late)
	}
	pos := map[int64]string{}
	inOrder := true
	for i := range n {
		st := get(t, s, fmt.Sprint("u", i))
		if st.State != queuev1.QueueState_QUEUE_STATE_WAITING || st.Ahead != st.Position-1 {
			t.Fatalf("u%d: %v", i, st)
		}
		pos[st.Position] = fmt.Sprint("u", i)
		inOrder = inOrder && st.Position == int64(i+1)
	}
	if len(pos) != n {
		t.Fatalf("places are not a permutation: %v", pos)
	}
	if inOrder {
		t.Fatal("pre-open joiners kept join order; the draw is not random") // 1 in 20!
	}

	if err := s.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	for p := int64(1); p <= n; p++ {
		st := get(t, s, pos[p])
		if p <= 3 {
			if st.State != queuev1.QueueState_QUEUE_STATE_ADMITTED || st.Admitted != 3 {
				t.Fatalf("place %d should be through after one batch of 3: %v", p, st)
			}
			if err := admission.Verify(key, st.AdmissionToken, "ev1", pos[p], clk.now()); err != nil {
				t.Fatalf("token: %v", err)
			}
			if admission.Verify(key, st.AdmissionToken, "ev1", "someone-else", clk.now()) == nil {
				t.Fatal("token works for another account")
			}
		} else if st.State != queuev1.QueueState_QUEUE_STATE_WAITING || st.Ahead != p-4 {
			t.Fatalf("place %d after one batch: %v", p, st)
		}
	}

	// The window starts when the buyer first sees it and does not slide.
	first := get(t, s, pos[1]).AdmissionExpiresAt.AsTime()
	clk.add(4 * time.Minute)
	if again := get(t, s, pos[1]).AdmissionExpiresAt.AsTime(); !again.Equal(first) {
		t.Fatalf("admission window moved from %v to %v", first, again)
	}
	clk.add(time.Minute)
	if st := get(t, s, pos[1]); st.State != queuev1.QueueState_QUEUE_STATE_EXPIRED || st.AdmissionToken != "" {
		t.Fatalf("unused admission must expire: %v", st)
	}
	if st := join(t, s, pos[1]); st.State != queuev1.QueueState_QUEUE_STATE_WAITING || st.Position != n+1 {
		t.Fatalf("expired buyer must requeue at the back: %v", st)
	}

	// Batches continue until everyone is through, then the cursor stays put.
	for range 10 {
		clk.add(time.Second)
		if err := s.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if st := get(t, s, "late"); st.Admitted != n+1 || st.State != queuev1.QueueState_QUEUE_STATE_ADMITTED {
		t.Fatalf("everyone should be through: %v", st)
	}
}

func TestJoinRules(t *testing.T) {
	s, clk, opens := setup(t, 10)
	clk.t = opens.Add(-40 * time.Minute)
	if _, err := s.Join(as("u"), &queuev1.JoinRequest{EventId: "ev1", TurnstileToken: "human"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("join before the room opens: %v", err)
	}
	clk.t = opens.Add(-time.Minute)
	if _, err := s.Join(as("u"), &queuev1.JoinRequest{EventId: "ev1", TurnstileToken: "bot"}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("join without passing Turnstile: %v", err)
	}
	if _, err := s.Join(context.Background(), &queuev1.JoinRequest{EventId: "ev1", TurnstileToken: "human"}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("anonymous join: %v", err)
	}
	clk.t = opens
	first := join(t, s, "u")
	// Joining again (another tab, a retry) keeps the place and needs no new check.
	r, err := s.Join(as("u"), &queuev1.JoinRequest{EventId: "ev1"})
	if err != nil || r.Status.Position != first.Position {
		t.Fatalf("rejoin moved the buyer: %v %v", r, err)
	}
	for range 10 {
		s.Join(as("u"), &queuev1.JoinRequest{EventId: "ev1"})
	}
	if _, err := s.Join(as("u"), &queuev1.JoinRequest{EventId: "ev1"}); status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("join spam is not limited: %v", err)
	}
	s.Events.(*fakeEvents).ev.WaitingRoom = false
	s.events.Clear()
	if _, err := s.Join(as("v"), &queuev1.JoinRequest{EventId: "ev1", TurnstileToken: "human"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("join an event without a waiting room: %v", err)
	}
}

// Without the lottery flag, arrival order is the line, before and after opening.
func TestFirstComeFirstServed(t *testing.T) {
	s, clk, _ := setup(t, 3)
	s.Events.(*fakeEvents).ev.Lottery = false
	for i := range 8 {
		join(t, s, fmt.Sprint("u", i))
		clk.add(time.Millisecond)
	}
	clk.add(time.Hour)
	for i := range 8 {
		if st := get(t, s, fmt.Sprint("u", i)); st.Position != int64(i+1) {
			t.Fatalf("u%d is at %d, want %d: arrival order was not kept", i, st.Position, i+1)
		}
	}
}

func TestReplicasShareOneBatchPerSecond(t *testing.T) {
	s, clk, opens := setup(t, 5)
	clk.t = opens.Add(-time.Minute)
	for i := range 30 {
		join(t, s, fmt.Sprint("u", i))
	}
	clk.t = opens
	replicas := []*Server{s}
	for range 3 {
		r := &Server{Redis: s.Redis, Events: s.Events, AdmissionKey: key, RealtimeKey: key, Human: s.Human,
			AdmitPerSecond: 5, AdmissionTTL: time.Minute, OpensBefore: time.Hour, Now: clk.now}
		replicas = append(replicas, r)
	}
	var wg sync.WaitGroup
	for _, r := range replicas {
		wg.Go(func() {
			if err := r.Tick(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if st := get(t, s, "u0"); st.Admitted != 5 {
		t.Fatalf("4 replicas ticking together admitted %d, want one batch of 5", st.Admitted)
	}
}
