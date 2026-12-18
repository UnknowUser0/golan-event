// Package payout turns organizer balances into bank transfers (spec §6):
// it releases each event's money after the hold period, collects
// withdrawal requests, builds one batch per organizer per month on the
// payout date, and pays it through Midtrans Payouts with maker/approver.
package payout

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	ledgerv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ledger/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	payoutv1 "github.com/UnknowUser0/golan-event/gen/go/golan/payout/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/audit"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/services/payout-svc/internal/iris"
)

const (
	Name  = "payout-svc"
	Topic = "payout.events"
)

type Server struct {
	payoutv1.UnimplementedPayoutServiceServer
	DB        *pgxpool.Pool
	Orgs      orgv1.OrganizerServiceClient
	Users     userv1.UserServiceClient
	Ledger    ledgerv1.LedgerServiceClient
	Events    eventv1.EventServiceClient
	Iris      *iris.Client
	NotifyKey string // verifies Iris-Signature
	Now       func() time.Time
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Server) finance(ctx context.Context, org string) (auth.Claims, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return c, err
	}
	if _, err := uuid.Parse(org); err != nil {
		return c, status.Error(codes.InvalidArgument, "invalid organization id")
	}
	m, err := s.Orgs.CheckMembership(ctx, &orgv1.CheckMembershipRequest{OrganizationId: org, UserId: c.Sub,
		Roles: []orgv1.Role{orgv1.Role_ROLE_OWNER, orgv1.Role_ROLE_FINANCE}})
	if err != nil {
		return c, err
	}
	if !m.Member {
		return c, status.Error(codes.PermissionDenied, "owner or finance role required")
	}
	return c, nil
}

func (s *Server) superAdmin(ctx context.Context) (auth.Claims, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return c, err
	}
	r, err := s.Users.HasPermission(ctx, &userv1.HasPermissionRequest{UserId: c.Sub, Permission: "payout.manage"})
	if err != nil {
		return c, err
	}
	if !r.Allowed {
		return c, status.Error(codes.PermissionDenied, "you do not have permission: payout.manage")
	}
	return c, nil
}

type querier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

const policyCols = `coalesce(organization_id::text, ''), payout_day_of_month, to_char(cutoff_time, 'HH24:MI'), timezone,
	hold_days_after_event, min_withdrawal_amount, shift_to_next_business_day, updated_at, updated_by`

func scanPolicy(row pgx.Row) (Policy, error) {
	var p Policy
	err := row.Scan(&p.OrgID, &p.Day, &p.Cutoff, &p.TZ, &p.HoldDays, &p.Min, &p.Shift, &p.UpdatedAt, &p.UpdatedBy)
	return p, err
}

// policy is org's override, else the default.
func policy(ctx context.Context, q querier, org string) (Policy, error) {
	return scanPolicy(q.QueryRow(ctx, `SELECT `+policyCols+` FROM payout_policies
		WHERE organization_id = $1 OR organization_id IS NULL ORDER BY organization_id NULLS LAST LIMIT 1`, org))
}

func (p Policy) proto() *payoutv1.PayoutPolicy {
	return &payoutv1.PayoutPolicy{OrganizationId: p.OrgID, PayoutDayOfMonth: int32(p.Day), CutoffTime: p.Cutoff, Timezone: p.TZ,
		HoldDaysAfterEvent: int32(p.HoldDays), MinWithdrawalAmount: &commonv1.Money{Idr: p.Min},
		ShiftToNextBusinessDay: p.Shift, UpdatedAt: timestamppb.New(p.UpdatedAt), UpdatedBy: p.UpdatedBy}
}

// closed reports whether this month's batch for org is already built.
func closed(ctx context.Context, q querier, org string, p Policy, now time.Time) (bool, error) {
	loc, err := time.LoadLocation(p.TZ)
	if err != nil {
		return false, err
	}
	l := now.In(loc)
	var ok bool
	err = q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM batches WHERE organization_id = $1 AND period = $2)`,
		org, Period(l.Year(), l.Month())).Scan(&ok)
	return ok, err
}

// sums are the organizer's withdrawals that hold money: requested or
// batched (reserved), and paid.
func sums(ctx context.Context, q querier, org string) (reserved, paid int64, err error) {
	err = q.QueryRow(ctx, `SELECT
		coalesce(sum(amount) FILTER (WHERE status IN ('requested', 'batched')), 0),
		coalesce(sum(amount) FILTER (WHERE status = 'paid'), 0)
		FROM withdrawals WHERE organization_id = $1`, org).Scan(&reserved, &paid)
	return
}

func (s *Server) released(ctx context.Context, org string) (int64, error) {
	r, err := s.Ledger.GetReleased(ctx, &ledgerv1.GetReleasedRequest{OrganizationId: org})
	if err != nil {
		return 0, err
	}
	return r.GetReleased().GetIdr(), nil
}

func money(v int64) *commonv1.Money { return &commonv1.Money{Idr: v} }

func (s *Server) GetPayoutOverview(ctx context.Context, r *payoutv1.GetPayoutOverviewRequest) (*payoutv1.GetPayoutOverviewResponse, error) {
	org := r.GetOrganizationId()
	if _, err := s.finance(ctx, org); err != nil {
		return nil, err
	}
	p, err := policy(ctx, s.DB, org)
	if err != nil {
		return nil, err
	}
	now := s.now()
	done, err := closed(ctx, s.DB, org, p, now)
	if err != nil {
		return nil, err
	}
	_, at, err := p.Next(now, done)
	if err != nil {
		return nil, err
	}
	rel, err := s.released(ctx, org)
	if err != nil {
		return nil, err
	}
	reserved, paid, err := sums(ctx, s.DB, org)
	if err != nil {
		return nil, err
	}
	ws, err := s.withdrawals(ctx, `organization_id = $1 ORDER BY created_at DESC LIMIT 50`, org)
	if err != nil {
		return nil, err
	}
	return &payoutv1.GetPayoutOverviewResponse{
		Policy: p.proto(), NextCutoffAt: timestamppb.New(at), NextPayoutDate: at.Format("2006-01-02"),
		Available: money(rel - paid), Reserved: money(reserved), Withdrawable: money(max(rel-paid-reserved, 0)),
		Withdrawals: ws,
	}, nil
}

const withdrawalCols = `id, organization_id, amount, status, coalesce(batch_id::text, ''), requested_by, failure_reason, created_at`

func scanWithdrawal(row pgx.Row) (*payoutv1.Withdrawal, error) {
	w := &payoutv1.Withdrawal{}
	var id, org uuid.UUID
	var amount int64
	var st string
	var at time.Time
	if err := row.Scan(&id, &org, &amount, &st, &w.BatchId, &w.RequestedBy, &w.FailureReason, &at); err != nil {
		return nil, err
	}
	w.Id, w.OrganizationId, w.Amount, w.CreatedAt = id.String(), org.String(), money(amount), timestamppb.New(at)
	w.Status = payoutv1.WithdrawalStatus(payoutv1.WithdrawalStatus_value["WITHDRAWAL_STATUS_"+strings.ToUpper(st)])
	return w, nil
}

func (s *Server) withdrawals(ctx context.Context, where string, args ...any) ([]*payoutv1.Withdrawal, error) {
	rows, err := s.DB.Query(ctx, `SELECT `+withdrawalCols+` FROM withdrawals WHERE `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*payoutv1.Withdrawal
	for rows.Next() {
		w, err := scanWithdrawal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// lockOrg serializes balance checks for one organizer across replicas.
func lockOrg(ctx context.Context, tx pgx.Tx, org string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('payout:' || $1, 0))`, org)
	return err
}

func (s *Server) RequestWithdrawal(ctx context.Context, r *payoutv1.RequestWithdrawalRequest) (*payoutv1.RequestWithdrawalResponse, error) {
	org, amount := r.GetOrganizationId(), r.GetAmount().GetIdr()
	c, err := s.finance(ctx, org)
	if err != nil {
		return nil, err
	}
	if amount <= 0 {
		return nil, status.Error(codes.InvalidArgument, "amount must be positive")
	}
	if _, err := s.Orgs.GetPayoutAccount(auth.Forward(ctx), &orgv1.GetPayoutAccountRequest{OrganizationId: org}); status.Code(err) == codes.NotFound {
		return nil, status.Error(codes.FailedPrecondition, "set a payout bank account first")
	} else if err != nil {
		return nil, err
	}
	var w *payoutv1.Withdrawal
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if err := lockOrg(ctx, tx, org); err != nil {
			return err
		}
		p, err := policy(ctx, tx, org)
		if err != nil {
			return err
		}
		if amount < p.Min {
			return status.Errorf(codes.InvalidArgument, "the minimum withdrawal is Rp%d", p.Min)
		}
		// Read under the lock: a concurrent request for the same organizer
		// waits, then sees this one in reserved.
		rel, err := s.released(ctx, org)
		if err != nil {
			return err
		}
		reserved, paid, err := sums(ctx, tx, org)
		if err != nil {
			return err
		}
		if amount > rel-paid-reserved {
			return status.Errorf(codes.FailedPrecondition, "only Rp%d can be withdrawn", max(rel-paid-reserved, 0))
		}
		id := uuid.Must(uuid.NewV7())
		if w, err = scanWithdrawal(tx.QueryRow(ctx, `INSERT INTO withdrawals (id, organization_id, amount, status, requested_by)
			VALUES ($1, $2, $3, 'requested', $4) RETURNING `+withdrawalCols, id, org, amount, c.Sub)); err != nil {
			return err
		}
		return audit.Record(ctx, tx, Name, c.Sub, "payout.withdrawal_requested", "organization", org,
			map[string]any{"withdrawal_id": w.Id, "amount": amount})
	})
	if err != nil {
		return nil, err
	}
	return &payoutv1.RequestWithdrawalResponse{Withdrawal: w}, nil
}

func (s *Server) CancelWithdrawal(ctx context.Context, r *payoutv1.CancelWithdrawalRequest) (*payoutv1.CancelWithdrawalResponse, error) {
	org := r.GetOrganizationId()
	c, err := s.finance(ctx, org)
	if err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(r.GetWithdrawalId()); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid withdrawal id")
	}
	var w *payoutv1.Withdrawal
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		w, err = scanWithdrawal(tx.QueryRow(ctx, `UPDATE withdrawals SET status = 'cancelled', updated_at = now()
			WHERE id = $1 AND organization_id = $2 AND status = 'requested' RETURNING `+withdrawalCols, r.GetWithdrawalId(), org))
		if errors.Is(err, pgx.ErrNoRows) {
			return status.Error(codes.FailedPrecondition, "only a withdrawal that is not batched yet can be cancelled")
		}
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, Name, c.Sub, "payout.withdrawal_cancelled", "organization", org, map[string]any{"withdrawal_id": w.Id})
	})
	if err != nil {
		return nil, err
	}
	return &payoutv1.CancelWithdrawalResponse{Withdrawal: w}, nil
}

func (s *Server) ListPayoutPolicies(ctx context.Context, _ *payoutv1.ListPayoutPoliciesRequest) (*payoutv1.ListPayoutPoliciesResponse, error) {
	if _, err := s.superAdmin(ctx); err != nil {
		return nil, err
	}
	rows, err := s.DB.Query(ctx, `SELECT `+policyCols+` FROM payout_policies ORDER BY organization_id NULLS FIRST`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	resp := &payoutv1.ListPayoutPoliciesResponse{}
	for rows.Next() {
		p, err := scanPolicy(rows)
		if err != nil {
			return nil, err
		}
		if p.OrgID == "" {
			resp.DefaultPolicy = p.proto()
		} else {
			resp.Overrides = append(resp.Overrides, p.proto())
		}
	}
	return resp, rows.Err()
}

var cutoffRe = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

func (s *Server) SetPayoutPolicy(ctx context.Context, r *payoutv1.SetPayoutPolicyRequest) (*payoutv1.SetPayoutPolicyResponse, error) {
	c, err := s.superAdmin(ctx)
	if err != nil {
		return nil, err
	}
	in := r.GetPolicy()
	var org *string
	if o := in.GetOrganizationId(); o != "" {
		if _, err := uuid.Parse(o); err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid organization id")
		}
		org = &o
	}
	switch {
	case in.GetPayoutDayOfMonth() < 1 || in.GetPayoutDayOfMonth() > 28:
		// Every month has a 28th, so the payout date always exists.
		return nil, status.Error(codes.InvalidArgument, "payout_day_of_month must be 1-28")
	case !cutoffRe.MatchString(in.GetCutoffTime()):
		return nil, status.Error(codes.InvalidArgument, "cutoff_time must be HH:MM")
	case in.GetHoldDaysAfterEvent() < 0 || in.GetHoldDaysAfterEvent() > 365:
		return nil, status.Error(codes.InvalidArgument, "hold_days_after_event must be 0-365")
	case in.GetMinWithdrawalAmount().GetIdr() < 0:
		return nil, status.Error(codes.InvalidArgument, "min_withdrawal_amount cannot be negative")
	}
	if _, err := time.LoadLocation(in.GetTimezone()); err != nil || in.GetTimezone() == "" {
		return nil, status.Error(codes.InvalidArgument, "unknown timezone")
	}
	var p Policy
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if p, err = scanPolicy(tx.QueryRow(ctx, `INSERT INTO payout_policies (organization_id, payout_day_of_month, cutoff_time, timezone,
			hold_days_after_event, min_withdrawal_amount, shift_to_next_business_day, updated_by)
			VALUES ($1, $2, $3::time, $4, $5, $6, $7, $8)
			ON CONFLICT (organization_id) DO UPDATE SET payout_day_of_month = $2, cutoff_time = $3::time, timezone = $4,
			  hold_days_after_event = $5, min_withdrawal_amount = $6, shift_to_next_business_day = $7, updated_by = $8, updated_at = now()
			RETURNING `+policyCols, org, in.GetPayoutDayOfMonth(), in.GetCutoffTime(), in.GetTimezone(), in.GetHoldDaysAfterEvent(),
			in.GetMinWithdrawalAmount().GetIdr(), in.GetShiftToNextBusinessDay(), c.Sub)); err != nil {
			return err
		}
		target := "default"
		if org != nil {
			target = *org
		}
		return audit.Record(ctx, tx, Name, c.Sub, "payout.policy_set", "payout_policy", target, map[string]any{
			"payout_day_of_month": p.Day, "cutoff_time": p.Cutoff, "timezone": p.TZ, "hold_days_after_event": p.HoldDays,
			"min_withdrawal_amount": p.Min, "shift_to_next_business_day": p.Shift})
	})
	if err != nil {
		return nil, err
	}
	return &payoutv1.SetPayoutPolicyResponse{Policy: p.proto()}, nil
}

func (s *Server) DeletePayoutPolicy(ctx context.Context, r *payoutv1.DeletePayoutPolicyRequest) (*payoutv1.DeletePayoutPolicyResponse, error) {
	c, err := s.superAdmin(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(r.GetOrganizationId()); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid organization id (the default cannot be deleted)")
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM payout_policies WHERE organization_id = $1`, r.GetOrganizationId())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return status.Error(codes.NotFound, "no override for this organization")
		}
		return audit.Record(ctx, tx, Name, c.Sub, "payout.policy_deleted", "payout_policy", r.GetOrganizationId(), nil)
	})
	if err != nil {
		return nil, err
	}
	return &payoutv1.DeletePayoutPolicyResponse{}, nil
}

const batchCols = `b.id, b.organization_id, b.period, b.amount, b.status, coalesce(b.reference_no, ''), b.maker_id, b.approver_id,
	b.bank_code, b.account_last4, b.error, (SELECT count(*) FROM withdrawals w WHERE w.batch_id = b.id), b.created_at, b.updated_at`

func scanBatch(row pgx.Row) (*payoutv1.Batch, error) {
	b := &payoutv1.Batch{}
	var id, org uuid.UUID
	var amount int64
	var st string
	var created, updated time.Time
	if err := row.Scan(&id, &org, &b.Period, &amount, &st, &b.ReferenceNo, &b.MakerId, &b.ApproverId, &b.BankCode,
		&b.AccountLast4, &b.Error, &b.Withdrawals, &created, &updated); err != nil {
		return nil, err
	}
	b.Id, b.OrganizationId, b.Amount = id.String(), org.String(), money(amount)
	b.CreatedAt, b.UpdatedAt = timestamppb.New(created), timestamppb.New(updated)
	b.Status = payoutv1.BatchStatus(payoutv1.BatchStatus_value["BATCH_STATUS_"+strings.ToUpper(st)])
	return b, nil
}

func (s *Server) batch(ctx context.Context, q querier, id string) (*payoutv1.Batch, error) {
	b, err := scanBatch(q.QueryRow(ctx, `SELECT `+batchCols+` FROM batches b WHERE b.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "batch not found")
	}
	return b, err
}

func (s *Server) ListBatches(ctx context.Context, r *payoutv1.ListBatchesRequest) (*payoutv1.ListBatchesResponse, error) {
	if _, err := s.superAdmin(ctx); err != nil {
		return nil, err
	}
	size := r.GetPageSize()
	if size <= 0 || size > 100 {
		size = 50
	}
	st := ""
	if r.GetStatus() != payoutv1.BatchStatus_BATCH_STATUS_UNSPECIFIED {
		st = strings.ToLower(strings.TrimPrefix(r.GetStatus().String(), "BATCH_STATUS_"))
	}
	// Keyset token "<created unix nanos>_<id>", newest first.
	before, beforeID := time.Unix(1<<40, 0), uuid.Max
	if tok := r.GetPageToken(); tok != "" {
		ns, id, ok := strings.Cut(tok, "_")
		n, err := strconv.ParseInt(ns, 10, 64)
		u, err2 := uuid.Parse(id)
		if !ok || err != nil || err2 != nil {
			return nil, status.Error(codes.InvalidArgument, "bad page token")
		}
		before, beforeID = time.Unix(0, n), u
	}
	rows, err := s.DB.Query(ctx, `SELECT `+batchCols+` FROM batches b
		WHERE ($1 = '' OR b.status = $1) AND (b.created_at, b.id) < ($2, $3)
		ORDER BY b.created_at DESC, b.id DESC LIMIT $4`, st, before, beforeID, size+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	resp := &payoutv1.ListBatchesResponse{}
	for rows.Next() {
		b, err := scanBatch(rows)
		if err != nil {
			return nil, err
		}
		if len(resp.Batches) == int(size) {
			last := resp.Batches[size-1]
			resp.NextPageToken = fmt.Sprintf("%d_%s", last.CreatedAt.AsTime().UnixNano(), last.Id)
			break
		}
		resp.Batches = append(resp.Batches, b)
	}
	return resp, rows.Err()
}

// move changes a batch's status only from the given one, so two admins
// pressing at once cannot both act.
func move(ctx context.Context, tx pgx.Tx, id, from, to string, set string, args ...any) error {
	q := `UPDATE batches SET status = $3, updated_at = now()` + set + ` WHERE id = $1 AND status = $2`
	tag, err := tx.Exec(ctx, q, append([]any{id, from, to}, args...)...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return status.Errorf(codes.FailedPrecondition, "batch is not %s", strings.ReplaceAll(from, "_", " "))
	}
	return nil
}

func (s *Server) SubmitBatch(ctx context.Context, r *payoutv1.SubmitBatchRequest) (*payoutv1.SubmitBatchResponse, error) {
	c, err := s.superAdmin(ctx)
	if err != nil {
		return nil, err
	}
	b, err := s.batch(ctx, s.DB, r.GetId())
	if err != nil {
		return nil, err
	}
	acct, err := s.Orgs.RevealPayoutAccount(ctx, &orgv1.RevealPayoutAccountRequest{OrganizationId: b.OrganizationId})
	if err != nil {
		return nil, fmt.Errorf("payout account: %w", err)
	}
	// Claim the batch before calling Midtrans: a second click, or a crash
	// mid-call, can never create a second transfer.
	if err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		return move(ctx, tx, b.Id, "pending_submit", "submitting", `, maker_id = $4, bank_code = $5, account_last4 = $6, error = ''`,
			c.Sub, acct.BankCode, acct.AccountLast4)
	}); err != nil {
		return nil, err
	}
	ref, ierr := s.Iris.Create(ctx, iris.Payout{BeneficiaryName: acct.AccountHolder, BeneficiaryAccount: acct.AccountNumber,
		BeneficiaryBank: acct.BankCode, Amount: b.Amount.GetIdr(), Notes: "Golan " + b.Period})
	err = pgx.BeginFunc(context.WithoutCancel(ctx), s.DB, func(tx pgx.Tx) error {
		action, detail := "payout.batch_submitted", map[string]any{"reference_no": ref, "amount": b.Amount.GetIdr()}
		switch {
		case ierr == nil:
			if e := move(ctx, tx, b.Id, "submitting", "awaiting_approval", `, reference_no = $4`, ref); e != nil {
				return e
			}
		case iris.Refused(ierr):
			// Midtrans refused it, so nothing was created: the maker can fix and retry.
			action, detail = "payout.batch_submit_refused", map[string]any{"error": ierr.Error()}
			if e := move(ctx, tx, b.Id, "submitting", "pending_submit", `, error = $4`, ierr.Error()); e != nil {
				return e
			}
		default:
			// Timeout or 5xx: Midtrans may have created it. Never retry blindly.
			action, detail = "payout.batch_submit_unknown", map[string]any{"error": ierr.Error()}
			if e := move(ctx, tx, b.Id, "submitting", "submit_unknown", `, error = $4`,
				"Midtrans did not answer: check the Iris portal for a payout with notes \"Golan "+b.Period+"\", then resolve. "+ierr.Error()); e != nil {
				return e
			}
		}
		return audit.Record(ctx, tx, Name, c.Sub, action, "payout_batch", b.Id, detail)
	})
	if err != nil {
		return nil, err
	}
	b, err = s.batch(ctx, s.DB, b.Id)
	return &payoutv1.SubmitBatchResponse{Batch: b}, err
}

func (s *Server) ApproveBatch(ctx context.Context, r *payoutv1.ApproveBatchRequest) (*payoutv1.ApproveBatchResponse, error) {
	c, err := s.superAdmin(ctx)
	if err != nil {
		return nil, err
	}
	b, err := s.batch(ctx, s.DB, r.GetId())
	if err != nil {
		return nil, err
	}
	if b.Status != payoutv1.BatchStatus_BATCH_STATUS_AWAITING_APPROVAL {
		return nil, status.Error(codes.FailedPrecondition, "batch is not awaiting approval")
	}
	if b.MakerId == c.Sub {
		return nil, status.Error(codes.PermissionDenied, "the approver must be a different admin from the maker")
	}
	if err := s.Iris.Approve(ctx, b.ReferenceNo, r.GetOtp()); err != nil {
		// Still awaiting approval either way; a timeout that did approve is
		// picked up by the status sync.
		pgx.BeginFunc(context.WithoutCancel(ctx), s.DB, func(tx pgx.Tx) error {
			_, e := tx.Exec(ctx, `UPDATE batches SET error = $2, updated_at = now() WHERE id = $1`, b.Id, err.Error())
			return e
		})
		if iris.Refused(err) {
			return nil, status.Errorf(codes.FailedPrecondition, "Midtrans refused the approval: %v", err)
		}
		return nil, status.Errorf(codes.Unavailable, "Midtrans did not answer: %v", err)
	}
	err = pgx.BeginFunc(context.WithoutCancel(ctx), s.DB, func(tx pgx.Tx) error {
		// A fast notification may already have moved the batch on; keep
		// that status and just record who approved.
		if _, err := tx.Exec(ctx, `UPDATE batches SET approver_id = $2, error = '', updated_at = now(),
			status = CASE WHEN status = 'awaiting_approval' THEN 'approved' ELSE status END WHERE id = $1`, b.Id, c.Sub); err != nil {
			return err
		}
		return audit.Record(ctx, tx, Name, c.Sub, "payout.batch_approved", "payout_batch", b.Id,
			map[string]any{"reference_no": b.ReferenceNo, "amount": b.Amount.GetIdr()})
	})
	if err != nil {
		return nil, err
	}
	b, err = s.batch(ctx, s.DB, b.Id)
	return &payoutv1.ApproveBatchResponse{Batch: b}, err
}

func (s *Server) RejectBatch(ctx context.Context, r *payoutv1.RejectBatchRequest) (*payoutv1.RejectBatchResponse, error) {
	c, err := s.superAdmin(ctx)
	if err != nil {
		return nil, err
	}
	reason := strings.TrimSpace(r.GetReason())
	if reason == "" || len(reason) > 200 {
		return nil, status.Error(codes.InvalidArgument, "a reason (up to 200 characters) is required")
	}
	b, err := s.batch(ctx, s.DB, r.GetId())
	if err != nil {
		return nil, err
	}
	from := "pending_submit"
	switch b.Status {
	case payoutv1.BatchStatus_BATCH_STATUS_PENDING_SUBMIT:
		// Never sent to Midtrans: reject locally.
	case payoutv1.BatchStatus_BATCH_STATUS_AWAITING_APPROVAL:
		from = "awaiting_approval"
		if err := s.Iris.Reject(ctx, b.ReferenceNo, reason); err != nil {
			return nil, status.Errorf(codes.FailedPrecondition, "Midtrans did not reject it: %v", err)
		}
	default:
		return nil, status.Error(codes.FailedPrecondition, "only a batch that is not approved yet can be rejected")
	}
	err = pgx.BeginFunc(context.WithoutCancel(ctx), s.DB, func(tx pgx.Tx) error {
		if err := move(ctx, tx, b.Id, from, "rejected", `, approver_id = $4, error = $5`, c.Sub, reason); err != nil {
			return err
		}
		if err := failWithdrawals(ctx, tx, b.Id, "Ditolak admin: "+reason); err != nil {
			return err
		}
		return audit.Record(ctx, tx, Name, c.Sub, "payout.batch_rejected", "payout_batch", b.Id, map[string]any{"reason": reason})
	})
	if err != nil {
		return nil, err
	}
	b, err = s.batch(ctx, s.DB, b.Id)
	return &payoutv1.RejectBatchResponse{Batch: b}, err
}

func (s *Server) ResolveBatch(ctx context.Context, r *payoutv1.ResolveBatchRequest) (*payoutv1.ResolveBatchResponse, error) {
	c, err := s.superAdmin(ctx)
	if err != nil {
		return nil, err
	}
	b, err := s.batch(ctx, s.DB, r.GetId())
	if err != nil {
		return nil, err
	}
	if b.Status != payoutv1.BatchStatus_BATCH_STATUS_SUBMIT_UNKNOWN {
		return nil, status.Error(codes.FailedPrecondition, "batch is not waiting to be resolved")
	}
	ref := strings.TrimSpace(r.GetReferenceNo())
	if ref != "" {
		// Trust Midtrans, not the form: the payout must exist with this amount.
		d, err := s.Iris.Get(ctx, ref)
		if err != nil {
			return nil, status.Errorf(codes.FailedPrecondition, "Midtrans has no payout %s: %v", ref, err)
		}
		if int64(d.Amount) != b.Amount.GetIdr() {
			return nil, status.Errorf(codes.FailedPrecondition, "payout %s is Rp%d, the batch is Rp%d", ref, int64(d.Amount), b.Amount.GetIdr())
		}
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var e error
		if ref != "" {
			e = move(ctx, tx, b.Id, "submit_unknown", "awaiting_approval", `, reference_no = $4, error = ''`, ref)
		} else {
			e = move(ctx, tx, b.Id, "submit_unknown", "pending_submit", `, error = ''`)
		}
		if e != nil {
			return e
		}
		return audit.Record(ctx, tx, Name, c.Sub, "payout.batch_resolved", "payout_batch", b.Id, map[string]any{"reference_no": ref})
	})
	if err != nil {
		return nil, err
	}
	b, err = s.batch(ctx, s.DB, b.Id)
	return &payoutv1.ResolveBatchResponse{Batch: b}, err
}

func failWithdrawals(ctx context.Context, tx pgx.Tx, batch, reason string) error {
	_, err := tx.Exec(ctx, `UPDATE withdrawals SET status = 'failed', failure_reason = $2, updated_at = now()
		WHERE batch_id = $1 AND status = 'batched'`, batch, reason)
	return err
}
