package user

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditv1 "github.com/UnknowUser0/golan-event/gen/go/golan/audit/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
)

// HandleAudit stores one audit.events record. Idempotent on the fact's id
// because Kafka delivers at least once.
func (s *Server) HandleAudit(ctx context.Context, r *kgo.Record) error {
	if kafka.TypeOf(r) != string(proto.MessageName(&auditv1.AuditRecorded{})) {
		return nil
	}
	var a auditv1.AuditRecorded
	if err := proto.Unmarshal(r.Value, &a); err != nil || a.GetId() == "" {
		// A malformed record would block the partition forever; skip it loudly.
		slog.Error("audit: bad record skipped", "offset", r.Offset, "err", err)
		return nil
	}
	detail := a.GetDetailJson()
	if detail == "" {
		detail = "{}"
	}
	_, err := s.DB.Exec(ctx, `
		INSERT INTO audit_trail (id, service, actor_id, action, target_type, target_id, detail, at)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8) ON CONFLICT (id) DO NOTHING`,
		a.GetId(), a.GetService(), a.GetActorId(), a.GetAction(), a.GetTargetType(), a.GetTargetId(), detail, a.GetAt().AsTime())
	return err
}

func (s *Server) ListAuditLog(ctx context.Context, r *userv1.ListAuditLogRequest) (*userv1.ListAuditLogResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	if ok, err := s.IsSuperAdmin(ctx, &userv1.IsSuperAdminRequest{UserId: c.Sub}); err != nil {
		return nil, err
	} else if !ok.SuperAdmin {
		return nil, status.Error(codes.PermissionDenied, "super admin only")
	}
	size := r.GetPageSize()
	if size <= 0 || size > 100 {
		size = 50
	}
	var before int64 // newest first; the token is the last seq seen
	if t := r.GetPageToken(); t != "" {
		if before, err = strconv.ParseInt(t, 10, 64); err != nil {
			return nil, status.Error(codes.InvalidArgument, "bad page_token")
		}
	}
	rows, err := s.DB.Query(ctx, `
		SELECT a.seq, a.id::text, a.service, a.actor_id, coalesce(u.email, ''), a.action, a.target_type, a.target_id, a.detail::text, a.at
		FROM audit_trail a LEFT JOIN users u ON u.id = a.actor_id
		WHERE ($1 = 0 OR a.seq < $1) AND ($2 = '' OR a.service = $2) AND ($3 = '' OR a.target_id = $3)
		ORDER BY a.seq DESC LIMIT $4`, before, r.GetService(), r.GetTargetId(), size+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	resp := &userv1.ListAuditLogResponse{}
	var last int64
	for rows.Next() {
		if len(resp.Entries) == int(size) {
			resp.NextPageToken = strconv.FormatInt(last, 10)
			break
		}
		var e userv1.AuditEntry
		var at time.Time
		if err := rows.Scan(&last, &e.Id, &e.Service, &e.ActorId, &e.ActorEmail, &e.Action, &e.TargetType, &e.TargetId, &e.DetailJson, &at); err != nil {
			return nil, err
		}
		e.At = timestamppb.New(at)
		resp.Entries = append(resp.Entries, &e)
	}
	return resp, rows.Err()
}
