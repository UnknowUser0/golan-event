package inventory

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	inventoryv1 "github.com/UnknowUser0/golan-event/gen/go/golan/inventory/v1"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/pkg/rdbtest"
	"github.com/UnknowUser0/golan-event/services/inventory-svc/migrations"
)

func servers(t *testing.T) map[string]*Server {
	return map[string]*Server{
		"redis+pg": {DB: pgtest.Pool(t, migrations.FS), Redis: rdbtest.Client(t)},
		"pg only":  {DB: pgtest.Pool(t, migrations.FS)},
	}
}

func reserve(s *Server, order, tier, event uuid.UUID, qty, capacity int32) error {
	_, err := s.Reserve(context.Background(), &inventoryv1.ReserveRequest{
		OrderId: order.String(), TierId: tier.String(), EventId: event.String(),
		Quantity: qty, Capacity: capacity, ExpiresAt: timestamppb.New(time.Now().Add(10 * time.Minute)),
	})
	return err
}

func counts(t *testing.T, s *Server, tier uuid.UUID) (sold, held int32) {
	t.Helper()
	if err := s.DB.QueryRow(context.Background(), `SELECT sold, held FROM stock WHERE tier_id = $1`, tier).Scan(&sold, &held); err != nil {
		t.Fatal(err)
	}
	return
}

// The war in miniature: far more buyers than seats, all at once.
func TestNoOversellUnderRace(t *testing.T) {
	for name, s := range servers(t) {
		t.Run(name, func(t *testing.T) {
			tier, event := uuid.New(), uuid.New()
			const capacity, buyers = 50, 400
			var ok, soldOut atomic.Int32
			var wg sync.WaitGroup
			for range buyers {
				wg.Go(func() {
					err := reserve(s, uuid.New(), tier, event, 1, capacity)
					switch status.Code(err) {
					case codes.OK:
						ok.Add(1)
					case codes.ResourceExhausted:
						soldOut.Add(1)
					default:
						t.Error(err)
					}
				})
			}
			wg.Wait()
			if ok.Load() != capacity || soldOut.Load() != buyers-capacity {
				t.Fatalf("reserved %d, sold out %d; want %d and %d", ok.Load(), soldOut.Load(), capacity, buyers-capacity)
			}
			if sold, held := counts(t, s, tier); sold+held != capacity {
				t.Fatalf("db sold+held = %d", sold+held)
			}
		})
	}
}

func TestLifecycle(t *testing.T) {
	ctx := context.Background()
	for name, s := range servers(t) {
		t.Run(name, func(t *testing.T) {
			tier, event := uuid.New(), uuid.New()
			a, b := uuid.New(), uuid.New()
			if err := reserve(s, a, tier, event, 2, 3); err != nil {
				t.Fatal(err)
			}
			// Repeat is idempotent and takes nothing more.
			if err := reserve(s, a, tier, event, 2, 3); err != nil {
				t.Fatal(err)
			}
			if err := reserve(s, b, tier, event, 2, 3); status.Code(err) != codes.ResourceExhausted {
				t.Fatalf("want sold out, got %v", err)
			}
			// Quota grows: b fits now.
			if err := reserve(s, b, tier, event, 2, 4); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Confirm(ctx, &inventoryv1.ConfirmRequest{OrderId: a.String()}); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Confirm(ctx, &inventoryv1.ConfirmRequest{OrderId: a.String()}); err != nil {
				t.Fatal("confirm must be idempotent:", err)
			}
			// Releasing a confirmed order without refund keeps the seats.
			s.Release(ctx, &inventoryv1.ReleaseRequest{OrderId: a.String()})
			s.Release(ctx, &inventoryv1.ReleaseRequest{OrderId: b.String()})
			s.Release(ctx, &inventoryv1.ReleaseRequest{OrderId: b.String()})
			if sold, held := counts(t, s, tier); sold != 2 || held != 0 {
				t.Fatalf("sold %d held %d", sold, held)
			}
			if _, err := s.Confirm(ctx, &inventoryv1.ConfirmRequest{OrderId: b.String()}); status.Code(err) != codes.FailedPrecondition {
				t.Fatalf("confirm after release: %v", err)
			}
			// Late payment: the released order reserves again and confirms.
			if err := reserve(s, b, tier, event, 2, 4); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Confirm(ctx, &inventoryv1.ConfirmRequest{OrderId: b.String()}); err != nil {
				t.Fatal(err)
			}
			// Refund gives confirmed seats back.
			s.Release(ctx, &inventoryv1.ReleaseRequest{OrderId: a.String(), Refund: true})
			if sold, held := counts(t, s, tier); sold != 2 || held != 0 {
				t.Fatalf("after refund sold %d held %d", sold, held)
			}
			av, err := s.GetAvailability(ctx, &inventoryv1.GetAvailabilityRequest{TierIds: []string{tier.String()}})
			if err != nil || len(av.Tiers) != 1 || av.Tiers[0].Remaining != 2 {
				t.Fatalf("availability %v %v", av, err)
			}
		})
	}
}

func TestSweepReleasesExpiredHolds(t *testing.T) {
	ctx := context.Background()
	for name, s := range servers(t) {
		t.Run(name, func(t *testing.T) {
			tier, event, order := uuid.New(), uuid.New(), uuid.New()
			_, err := s.Reserve(ctx, &inventoryv1.ReserveRequest{OrderId: order.String(), TierId: tier.String(), EventId: event.String(),
				Quantity: 1, Capacity: 1, ExpiresAt: timestamppb.New(time.Now().Add(-Grace - time.Second))})
			if err != nil {
				t.Fatal(err)
			}
			if err := s.sweepOnce(ctx); err != nil {
				t.Fatal(err)
			}
			if err := reserve(s, uuid.New(), tier, event, 1, 1); err != nil {
				t.Fatal("seat not returned:", err)
			}
		})
	}
}

// A counter that drifted low (crash between Redis and PostgreSQL) heals on
// resync instead of turning buyers away forever.
func TestResyncHealsDrift(t *testing.T) {
	ctx := context.Background()
	s := &Server{DB: pgtest.Pool(t, migrations.FS), Redis: rdbtest.Client(t)}
	tier, event := uuid.New(), uuid.New()
	if err := reserve(s, uuid.New(), tier, event, 1, 5); err != nil {
		t.Fatal(err)
	}
	s.Redis.Set(ctx, availKey(tier), 0, 0)
	if err := reserve(s, uuid.New(), tier, event, 1, 5); status.Code(err) != codes.ResourceExhausted {
		t.Fatal("drifted counter should gate:", err)
	}
	if err := s.resync(ctx); err != nil {
		t.Fatal(err)
	}
	if err := reserve(s, uuid.New(), tier, event, 1, 5); err != nil {
		t.Fatal("after resync:", err)
	}
}
