// Package media implements MediaService and the scan worker: browser →
// presigned PUT into quarantine → CompleteUpload → NATS scan job → ClamAV +
// type sniffing → copy to the public or private bucket.
package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/nats-io/nats.go/jetstream"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	mediav1 "github.com/UnknowUser0/golan-event/gen/go/golan/media/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/jobs"
)

const (
	ScanStream  = "MEDIA_JOBS"
	ScanSubject = "jobs.media.scan"
	maxBytes    = 10 << 20
	uploadTTL   = 15 * time.Minute
	downloadTTL = 5 * time.Minute
)

// Allowed types per purpose. SVG is excluded on purpose: it can carry script.
var allowed = map[mediav1.Purpose][]string{
	mediav1.Purpose_PURPOSE_PUBLIC_IMAGE:     {"image/jpeg", "image/png", "image/webp"},
	mediav1.Purpose_PURPOSE_PRIVATE_DOCUMENT: {"application/pdf", "image/jpeg", "image/png"},
}

var purposeNames = map[mediav1.Purpose]string{
	mediav1.Purpose_PURPOSE_PUBLIC_IMAGE:     "public_image",
	mediav1.Purpose_PURPOSE_PRIVATE_DOCUMENT: "private_document",
}

var statusNames = map[string]mediav1.Status{
	"pending_upload": mediav1.Status_STATUS_PENDING_UPLOAD,
	"scanning":       mediav1.Status_STATUS_SCANNING,
	"ready":          mediav1.Status_STATUS_READY,
	"infected":       mediav1.Status_STATUS_INFECTED,
	"rejected":       mediav1.Status_STATUS_REJECTED,
}

type Buckets struct{ Quarantine, Public, Private string }

type Server struct {
	mediav1.UnimplementedMediaServiceServer
	DB *pgxpool.Pool
	// S3 talks to storage; Presign has the same credentials but the public
	// endpoint, because a presigned URL's signature covers the host the
	// browser connects to.
	S3, Presign *minio.Client
	Buckets     Buckets
	Imgproxy    *Imgproxy
	JS          jetstream.JetStream
	Users       userv1.UserServiceClient
	ClamdAddr   string
}

type row struct {
	id                          uuid.UUID
	owner, purpose, st, ct, key string
	size                        int64
}

func (s *Server) get(ctx context.Context, id string) (*row, error) {
	r := &row{}
	if _, err := uuid.Parse(id); err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid media id")
	}
	err := s.DB.QueryRow(ctx, `SELECT id, owner_id, purpose, status, content_type, object_key, size_bytes FROM media WHERE id = $1`, id).
		Scan(&r.id, &r.owner, &r.purpose, &r.st, &r.ct, &r.key, &r.size)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "media not found")
	}
	return r, err
}

func (r *row) proto() *mediav1.Media {
	p := mediav1.Purpose_PURPOSE_PUBLIC_IMAGE
	if r.purpose == "private_document" {
		p = mediav1.Purpose_PURPOSE_PRIVATE_DOCUMENT
	}
	return &mediav1.Media{Id: r.id.String(), Purpose: p, Status: statusNames[r.st], ContentType: r.ct, SizeBytes: r.size, Urls: map[string]string{}}
}

func (s *Server) CreateUpload(ctx context.Context, r *mediav1.CreateUploadRequest) (*mediav1.CreateUploadResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	purpose, ok := purposeNames[r.GetPurpose()]
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "purpose is required")
	}
	if !slices.Contains(allowed[r.GetPurpose()], r.GetContentType()) {
		return nil, status.Errorf(codes.InvalidArgument, "content_type must be one of %v", allowed[r.GetPurpose()])
	}
	if r.GetSizeBytes() <= 0 || r.GetSizeBytes() > maxBytes {
		return nil, status.Errorf(codes.InvalidArgument, "size must be 1-%d bytes", maxBytes)
	}
	// ponytail: no per-user upload quota yet — Envoy's rate limit is the only
	// brake. Add a daily count check here if storage abuse shows up.
	id := uuid.Must(uuid.NewV7())
	now := time.Now().UTC()
	key := fmt.Sprintf("%04d/%02d/%s", now.Year(), now.Month(), id) // no user-supplied text in keys
	if _, err := s.DB.Exec(ctx, `INSERT INTO media (id, owner_id, purpose, status, content_type, size_bytes, object_key)
		VALUES ($1, $2, $3, 'pending_upload', $4, $5, $6)`, id, c.Sub, purpose, r.GetContentType(), r.GetSizeBytes(), key); err != nil {
		return nil, err
	}
	// Content-Type is part of the signature, so the browser can't swap it.
	u, err := s.Presign.PresignHeader(ctx, http.MethodPut, s.Buckets.Quarantine, key, uploadTTL, nil,
		http.Header{"Content-Type": {r.GetContentType()}})
	if err != nil {
		return nil, err
	}
	m, _ := s.get(ctx, id.String())
	return &mediav1.CreateUploadResponse{Media: m.proto(), UploadUrl: u.String()}, nil
}

func (s *Server) CompleteUpload(ctx context.Context, r *mediav1.CompleteUploadRequest) (*mediav1.CompleteUploadResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	m, err := s.get(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	if m.owner != c.Sub {
		return nil, status.Error(codes.NotFound, "media not found")
	}
	if m.st != "pending_upload" {
		return &mediav1.CompleteUploadResponse{Media: m.proto()}, nil // idempotent retry
	}
	info, err := s.S3.StatObject(ctx, s.Buckets.Quarantine, m.key, minio.StatObjectOptions{})
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "upload not found; PUT the file first")
	}
	if info.Size != m.size {
		s.S3.RemoveObject(ctx, s.Buckets.Quarantine, m.key, minio.RemoveObjectOptions{})
		s.DB.Exec(ctx, `UPDATE media SET status = 'rejected', reason = 'size mismatch' WHERE id = $1`, m.id)
		return nil, status.Error(codes.InvalidArgument, "uploaded size differs from the declared size")
	}
	tag, err := s.DB.Exec(ctx, `UPDATE media SET status = 'scanning' WHERE id = $1 AND status = 'pending_upload'`, m.id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 1 {
		// ponytail: DB update then publish is not atomic — if the publish fails
		// the row sits in "scanning"; the client's retry of CompleteUpload
		// returns early. Add a sweeper that re-enqueues stale "scanning" rows
		// if this is ever seen in practice.
		if err := jobs.Publish(ctx, s.JS, ScanSubject, m.id.String(), &mediav1.ScanJob{MediaId: m.id.String()}); err != nil {
			s.DB.Exec(ctx, `UPDATE media SET status = 'pending_upload' WHERE id = $1`, m.id) // let the client retry
			return nil, err
		}
	}
	m.st = "scanning"
	return &mediav1.CompleteUploadResponse{Media: m.proto()}, nil
}

func (s *Server) GetMedia(ctx context.Context, r *mediav1.GetMediaRequest) (*mediav1.GetMediaResponse, error) {
	m, err := s.get(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	out := m.proto()
	if m.purpose == "private_document" {
		// Only the uploader or someone with media.review may know it exists.
		c, ok := auth.FromContext(ctx)
		if !ok {
			return nil, status.Error(codes.NotFound, "media not found")
		}
		if c.Sub != m.owner {
			a, err := s.Users.HasPermission(ctx, &userv1.HasPermissionRequest{UserId: c.Sub, Permission: "media.review"})
			if err != nil {
				return nil, err
			}
			if !a.Allowed {
				return nil, status.Error(codes.NotFound, "media not found")
			}
		}
		if m.st == "ready" {
			u, err := s.Presign.PresignedGetObject(ctx, s.Buckets.Private, m.key, downloadTTL, nil)
			if err != nil {
				return nil, err
			}
			out.Urls["download"] = u.String()
		}
		return &mediav1.GetMediaResponse{Media: out}, nil
	}
	if m.st == "ready" {
		src := "s3://" + s.Buckets.Public + "/" + m.key
		for name, opts := range Presets {
			out.Urls[name] = s.Imgproxy.URL(opts, src, "webp")
		}
	}
	return &mediav1.GetMediaResponse{Media: out}, nil
}

// DeleteMedia removes the object from whichever bucket holds it, then the record.
// Replacing a photo calls this for the old one, so storage does not pile up.
func (s *Server) DeleteMedia(ctx context.Context, r *mediav1.DeleteMediaRequest) (*mediav1.DeleteMediaResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	m, err := s.get(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	if m.owner != c.Sub {
		return nil, status.Error(codes.PermissionDenied, "only the uploader can delete this file")
	}
	// A scan may still be moving the file, so try the quarantine and the final bucket both.
	final := s.Buckets.Public
	if m.purpose == "private_document" {
		final = s.Buckets.Private
	}
	for _, b := range []string{s.Buckets.Quarantine, final} {
		if err := s.S3.RemoveObject(ctx, b, m.key, minio.RemoveObjectOptions{}); err != nil {
			return nil, status.Errorf(codes.Unavailable, "delete from storage: %v", err)
		}
	}
	if _, err := s.DB.Exec(ctx, `DELETE FROM media WHERE id = $1`, m.id); err != nil {
		return nil, err
	}
	return &mediav1.DeleteMediaResponse{}, nil
}

// Scan is the NATS job handler. Idempotent: a redelivered job for media that
// is no longer "scanning" is acked and ignored.
func (s *Server) Scan(ctx context.Context, j *mediav1.ScanJob) error {
	m, err := s.get(ctx, j.GetMediaId())
	if status.Code(err) == codes.NotFound || status.Code(err) == codes.InvalidArgument {
		return fmt.Errorf("%w: %v", jobs.Permanent, err)
	}
	if err != nil {
		return err
	}
	if m.st != "scanning" {
		return nil
	}
	obj, err := s.S3.GetObject(ctx, s.Buckets.Quarantine, m.key, minio.GetObjectOptions{})
	if err != nil {
		return err
	}
	defer obj.Close()
	head := make([]byte, 512)
	n, err := io.ReadFull(obj, head) // DetectContentType looks at 512 bytes
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}
	head = head[:n]
	// The declared type is only a claim: sniff the bytes too, so a script
	// renamed to .png never reaches the public bucket.
	if sniffed := http.DetectContentType(head); sniffed != m.ct {
		return s.finish(ctx, m, "rejected", "content is "+sniffed+", declared "+m.ct)
	}
	sig, err := scanClamd(s.ClamdAddr, io.MultiReader(bytes.NewReader(head), obj))
	if err != nil {
		return err // ClamAV down or undecided: retry, never publish unscanned
	}
	if sig != "" {
		return s.finish(ctx, m, "infected", sig)
	}
	dst := s.Buckets.Public
	if m.purpose == "private_document" {
		dst = s.Buckets.Private
	}
	if _, err := s.S3.CopyObject(ctx, minio.CopyDestOptions{Bucket: dst, Object: m.key},
		minio.CopySrcOptions{Bucket: s.Buckets.Quarantine, Object: m.key}); err != nil {
		return err
	}
	return s.finish(ctx, m, "ready", "")
}

func (s *Server) finish(ctx context.Context, m *row, st, reason string) error {
	if _, err := s.DB.Exec(ctx, `UPDATE media SET status = $2, reason = $3, scanned_at = now() WHERE id = $1 AND status = 'scanning'`,
		m.id, st, reason); err != nil {
		return err
	}
	if err := s.S3.RemoveObject(ctx, s.Buckets.Quarantine, m.key, minio.RemoveObjectOptions{}); err != nil {
		// Harmless leftover; the quarantine lifecycle rule expires it.
		slog.Warn("quarantine cleanup failed", "media_id", m.id, "err", err)
	}
	if st != "ready" {
		slog.Warn("upload refused", "media_id", m.id, "status", st, "reason", reason)
	}
	return nil
}
