// Package ledger books money facts as balanced double-entry transactions
// and answers what each organizer is owed. It never moves money itself.
//
// TODO(spec §5): Midtrans' QRIS fee (MDR) is not booked yet. The rate is
// contractual, so it must come from configuration or Midtrans settlement
// reports, never a constant; until then midtrans_clearing overstates cash
// by that fee and the daily reconciliation report is the source for it.
package ledger

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	ledgerv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ledger/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	paymentv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payment/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
)

type Server struct {
	ledgerv1.UnimplementedLedgerServiceServer
	DB   *pgxpool.Pool
	Orgs orgv1.OrganizerServiceClient
}

// Leg is one entry: amount > 0 debits account, < 0 credits it.
type Leg struct {
	Account string
	Org     string // only for org_* accounts
	Amount  int64
}

// Book records one balanced transaction, once per source. Returns false
// when source was already booked.
func (s *Server) Book(ctx context.Context, kind, source, reference, org string, legs ...Leg) (bool, error) {
	booked := false
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		id := uuid.New()
		var orgID *string
		if org != "" {
			orgID = &org
		}
		tag, err := tx.Exec(ctx, `INSERT INTO transactions (id, kind, reference, organization_id, source) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (source) DO NOTHING`, id, kind, reference, orgID, source)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		for _, l := range legs {
			if l.Amount == 0 {
				continue // e.g. a zero fee
			}
			var lo *string
			if l.Org != "" {
				lo = &l.Org
			}
			if _, err := tx.Exec(ctx, `INSERT INTO entries (transaction_id, account, organization_id, amount) VALUES ($1, $2, $3, $4)`,
				id, l.Account, lo, l.Amount); err != nil {
				return err
			}
		}
		booked = true
		return nil
	})
	return booked, err
}

// Handle consumes payment.events and order.events.
//
//	PaymentSucceeded  Dr midtrans_clearing  A   / Cr suspense A
//	OrderIssued       Dr suspense           A   / Cr org_pending A-F, Cr platform_fee_revenue F
//	OrderRefunded     reverses OrderIssued
//	PaymentRefunded   reverses PaymentSucceeded
//
// suspense nets to zero per order once both sides arrive, whatever order
// the two topics deliver them in.
func (s *Server) Handle(ctx context.Context, r *kgo.Record) error {
	var err error
	switch kafka.TypeOf(r) {
	case string(proto.MessageName(&paymentv1.PaymentSucceeded{})):
		var ev paymentv1.PaymentSucceeded
		if proto.Unmarshal(r.Value, &ev) != nil {
			return nil
		}
		a := ev.GetAmount().GetIdr()
		_, err = s.Book(ctx, "payment", "payment_succeeded:"+ev.GetOrderId(), ev.GetOrderId(), "",
			Leg{Account: "midtrans_clearing", Amount: a}, Leg{Account: "suspense", Amount: -a})
	case string(proto.MessageName(&paymentv1.PaymentRefunded{})):
		var ev paymentv1.PaymentRefunded
		if proto.Unmarshal(r.Value, &ev) != nil {
			return nil
		}
		a := ev.GetAmount().GetIdr()
		_, err = s.Book(ctx, "payment_refund", "payment_refunded:"+ev.GetOrderId(), ev.GetOrderId(), "",
			Leg{Account: "suspense", Amount: a}, Leg{Account: "midtrans_clearing", Amount: -a})
	case string(proto.MessageName(&orderv1.OrderIssued{})):
		var ev orderv1.OrderIssued
		if proto.Unmarshal(r.Value, &ev) != nil {
			return nil
		}
		a, f, org := ev.GetTotal().GetIdr(), ev.GetPlatformFee().GetIdr(), ev.GetOrganizationId()
		if a == 0 {
			return nil // free tickets move no money
		}
		_, err = s.Book(ctx, "order_issued", "order_issued:"+ev.GetOrderId(), ev.GetOrderId(), org,
			Leg{Account: "suspense", Amount: a}, Leg{Account: "org_pending", Org: org, Amount: -(a - f)},
			Leg{Account: "platform_fee_revenue", Amount: -f})
	case string(proto.MessageName(&orderv1.OrderRefunded{})):
		var ev orderv1.OrderRefunded
		if proto.Unmarshal(r.Value, &ev) != nil {
			return nil
		}
		a, f, org := ev.GetTotal().GetIdr(), ev.GetPlatformFee().GetIdr(), ev.GetOrganizationId()
		if a == 0 {
			return nil
		}
		// ponytail: always takes back from org_pending — once phase 6 moves money to org_available, refund from whichever account holds it.
		_, err = s.Book(ctx, "order_refund", "order_refunded:"+ev.GetOrderId(), ev.GetOrderId(), org,
			Leg{Account: "org_pending", Org: org, Amount: a - f}, Leg{Account: "platform_fee_revenue", Amount: f},
			Leg{Account: "suspense", Amount: -a})
	}
	return err
}

func (s *Server) finance(ctx context.Context, org string) error {
	c, err := auth.Require(ctx)
	if err != nil {
		return err
	}
	if _, err := uuid.Parse(org); err != nil {
		return status.Error(codes.InvalidArgument, "invalid organization id")
	}
	m, err := s.Orgs.CheckMembership(ctx, &orgv1.CheckMembershipRequest{OrganizationId: org, UserId: c.Sub,
		Roles: []orgv1.Role{orgv1.Role_ROLE_OWNER, orgv1.Role_ROLE_FINANCE}})
	if err != nil {
		return err
	}
	if !m.Member {
		return status.Error(codes.PermissionDenied, "owner or finance role required")
	}
	return nil
}

func (s *Server) GetBalance(ctx context.Context, r *ledgerv1.GetBalanceRequest) (*ledgerv1.GetBalanceResponse, error) {
	if err := s.finance(ctx, r.GetOrganizationId()); err != nil {
		return nil, err
	}
	// Organizer accounts are credit-normal, so the balance is -sum.
	var pending, available, paidOut int64
	err := s.DB.QueryRow(ctx, `SELECT
		COALESCE(-sum(e.amount) FILTER (WHERE e.account = 'org_pending'), 0),
		COALESCE(-sum(e.amount) FILTER (WHERE e.account = 'org_available'), 0),
		COALESCE(sum(e.amount) FILTER (WHERE e.account = 'org_available' AND t.kind = 'payout'), 0)
		FROM entries e JOIN transactions t ON t.id = e.transaction_id WHERE e.organization_id = $1`, r.GetOrganizationId()).
		Scan(&pending, &available, &paidOut)
	if err != nil {
		return nil, err
	}
	return &ledgerv1.GetBalanceResponse{Pending: &commonv1.Money{Idr: pending}, Available: &commonv1.Money{Idr: available},
		PaidOut: &commonv1.Money{Idr: paidOut}}, nil
}

func (s *Server) ListEntries(ctx context.Context, r *ledgerv1.ListEntriesRequest) (*ledgerv1.ListEntriesResponse, error) {
	if err := s.finance(ctx, r.GetOrganizationId()); err != nil {
		return nil, err
	}
	size := r.GetPageSize()
	if size <= 0 || size > 200 {
		size = 50
	}
	before := int64(1<<63 - 1)
	if tok := r.GetPageToken(); tok != "" {
		v, err := strconv.ParseInt(tok, 10, 64)
		if err != nil || v <= 0 {
			return nil, status.Error(codes.InvalidArgument, "invalid page token")
		}
		before = v
	}
	rows, err := s.DB.Query(ctx, `SELECT e.id, t.id, t.kind, t.reference, e.account, e.amount, e.created_at
		FROM entries e JOIN transactions t ON t.id = e.transaction_id
		WHERE e.organization_id = $1 AND e.id < $2 ORDER BY e.id DESC LIMIT $3`, r.GetOrganizationId(), before, size+1)
	if err != nil {
		return nil, err
	}
	resp := &ledgerv1.ListEntriesResponse{}
	var last int64
	for rows.Next() {
		var id, amount int64
		var txn uuid.UUID
		var e ledgerv1.Entry
		var at time.Time
		if err := rows.Scan(&id, &txn, &e.Kind, &e.Reference, &e.Account, &amount, &at); err != nil {
			rows.Close()
			return nil, err
		}
		if len(resp.Entries) == int(size) {
			resp.NextPageToken = strconv.FormatInt(last, 10)
			break
		}
		// Shown from the organizer's side: money owed to them is positive.
		e.TransactionId, e.Amount, e.CreatedAt = txn.String(), &commonv1.Money{Idr: -amount}, timestamppb.New(at)
		resp.Entries = append(resp.Entries, &e)
		last = id
	}
	rows.Close()
	if err := rows.Err(); err != nil && !errors.Is(err, context.Canceled) {
		return nil, err
	}
	return resp, nil
}

// Trial returns the sum of all entries, which must be zero; exposed for the
// tests and the reconciliation job.
func (s *Server) Trial(ctx context.Context) (int64, error) {
	var n int64
	err := s.DB.QueryRow(ctx, `SELECT COALESCE(sum(amount), 0) FROM entries`).Scan(&n)
	if err != nil {
		slog.Error("ledger: trial balance", "err", err)
	}
	return n, err
}
