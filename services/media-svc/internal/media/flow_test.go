package media

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"net/http"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	mediav1 "github.com/UnknowUser0/golan-event/gen/go/golan/media/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
	"github.com/UnknowUser0/golan-event/pkg/jobs"
	"github.com/UnknowUser0/golan-event/pkg/pgtest"
	"github.com/UnknowUser0/golan-event/services/media-svc/migrations"
)

type noAdmins struct{ userv1.UserServiceClient }

func (noAdmins) IsSuperAdmin(_ context.Context, r *userv1.IsSuperAdminRequest, _ ...grpc.CallOption) (*userv1.IsSuperAdminResponse, error) {
	return &userv1.IsSuperAdminResponse{SuperAdmin: r.UserId == "admin"}, nil
}
func (noAdmins) HasPermission(_ context.Context, r *userv1.HasPermissionRequest, _ ...grpc.CallOption) (*userv1.HasPermissionResponse, error) {
	return &userv1.HasPermissionResponse{Allowed: r.UserId == "admin"}, nil
}


func container(t *testing.T, req testcontainers.ContainerRequest, port string) string {
	t.Helper()
	ctx := context.Background()
	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: req, Started: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Terminate(context.Background()) })
	ep, err := c.PortEndpoint(ctx, port, "")
	if err != nil {
		t.Fatal(err)
	}
	return ep
}

func newFlowServer(t *testing.T) *Server {
	t.Helper()
	ctx := context.Background()
	s3Addr := container(t, testcontainers.ContainerRequest{
		Image: "chrislusf/seaweedfs:4.58", Cmd: []string{"server", "-dir=/data", "-s3", "-s3.port=8333"},
		Env:          map[string]string{"AWS_ACCESS_KEY_ID": "k", "AWS_SECRET_ACCESS_KEY": "secret"},
		ExposedPorts: []string{"8333/tcp"}, WaitingFor: wait.ForHTTP("/healthz").WithPort("8333/tcp").WithStartupTimeout(90 * time.Second),
	}, "8333/tcp")
	natsAddr := container(t, testcontainers.ContainerRequest{
		Image: "nats:2.15.4-alpine", Cmd: []string{"-js"}, ExposedPorts: []string{"4222/tcp"},
		WaitingFor: wait.ForLog("Server is ready"),
	}, "4222/tcp")

	s3, err := minio.New(s3Addr, &minio.Options{Creds: credentials.NewStaticV4("k", "secret", ""), Region: "us-east-1", BucketLookup: minio.BucketLookupPath})
	if err != nil {
		t.Fatal(err)
	}
	b := Buckets{Quarantine: "quarantine", Public: "public", Private: "private"}
	deadline := time.Now().Add(60 * time.Second) // S3 gateway answers /healthz before the filer is ready
	for {
		err = EnsureBuckets(ctx, s3, b, "us-east-1")
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(time.Second)
	}
	if err != nil {
		t.Fatal(err)
	}
	_, js, err := jobs.Connect("nats://"+natsAddr, "", "", "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := jobs.EnsureStream(ctx, js, ScanStream, []string{"jobs.media.>"}, time.Hour); err != nil {
		t.Fatal(err)
	}
	img, _ := NewImgproxy("http://img", "aa", "bb")
	return &Server{DB: pgtest.Pool(t, migrations.FS), S3: s3, Presign: s3, Buckets: b, Imgproxy: img,
		JS: js, Users: noAdmins{}, ClamdAddr: fakeClamd(t)}
}

func as(sub string) context.Context {
	return auth.WithClaims(context.Background(), auth.Claims{Sub: sub})
}

func pngBytes() []byte {
	var buf bytes.Buffer
	png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	return buf.Bytes()
}

// upload runs the browser side: create, PUT to the presigned URL, complete.
func upload(t *testing.T, s *Server, owner string, purpose mediav1.Purpose, ct string, body []byte) string {
	t.Helper()
	cu, err := s.CreateUpload(as(owner), &mediav1.CreateUploadRequest{Purpose: purpose, ContentType: ct, SizeBytes: int64(len(body))})
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodPut, cu.UploadUrl, bytes.NewReader(body))
	req.Header.Set("Content-Type", ct)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("PUT: %v %v", resp, err)
	}
	resp.Body.Close()
	if _, err := s.CompleteUpload(as(owner), &mediav1.CompleteUploadRequest{Id: cu.Media.Id}); err != nil {
		t.Fatal(err)
	}
	return cu.Media.Id
}

func get(t *testing.T, s *Server, ctx context.Context, id string) *mediav1.Media {
	t.Helper()
	r, err := s.GetMedia(ctx, &mediav1.GetMediaRequest{Id: id})
	if err != nil {
		t.Fatal(err)
	}
	return r.Media
}

func TestUploadScanPublish(t *testing.T) {
	if testing.Short() {
		t.Skip("needs Docker")
	}
	s := newFlowServer(t)
	ctx := context.Background()

	// Clean image → public bucket, imgproxy URLs, quarantine emptied.
	id := upload(t, s, "alice", mediav1.Purpose_PURPOSE_PUBLIC_IMAGE, "image/png", pngBytes())
	if m := get(t, s, ctx, id); m.Status != mediav1.Status_STATUS_SCANNING || len(m.Urls) != 0 {
		t.Fatalf("before scan: %v", m)
	}
	if err := s.Scan(ctx, &mediav1.ScanJob{MediaId: id}); err != nil {
		t.Fatal(err)
	}
	m := get(t, s, ctx, id)
	if m.Status != mediav1.Status_STATUS_READY || m.Urls["card"] == "" {
		t.Fatalf("after scan: %v", m)
	}
	if err := s.Scan(ctx, &mediav1.ScanJob{MediaId: id}); err != nil { // redelivery is a no-op
		t.Fatal(err)
	}
	r, _ := s.get(ctx, id)
	if _, err := s.S3.StatObject(ctx, "public", r.key, minio.StatObjectOptions{}); err != nil {
		t.Fatalf("not in public bucket: %v", err)
	}
	if _, err := s.S3.StatObject(ctx, "quarantine", r.key, minio.StatObjectOptions{}); err == nil {
		t.Fatal("still in quarantine")
	}

	// Infected file never leaves quarantine.
	bad := append(pngBytes(), []byte("EICAR")...)
	id = upload(t, s, "alice", mediav1.Purpose_PURPOSE_PUBLIC_IMAGE, "image/png", bad)
	s.Scan(ctx, &mediav1.ScanJob{MediaId: id})
	if m := get(t, s, ctx, id); m.Status != mediav1.Status_STATUS_INFECTED || len(m.Urls) != 0 {
		t.Fatalf("infected: %v", m)
	}

	// HTML declared as PNG is rejected by sniffing.
	id = upload(t, s, "alice", mediav1.Purpose_PURPOSE_PUBLIC_IMAGE, "image/png", []byte("<html><script>alert(1)</script></html>"))
	s.Scan(ctx, &mediav1.ScanJob{MediaId: id})
	if m := get(t, s, ctx, id); m.Status != mediav1.Status_STATUS_REJECTED {
		t.Fatalf("spoofed: %v", m)
	}

	// Private document: uploader and super admin only.
	pdf := []byte("%PDF-1.4\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF")
	id = upload(t, s, "alice", mediav1.Purpose_PURPOSE_PRIVATE_DOCUMENT, "application/pdf", pdf)
	s.Scan(ctx, &mediav1.ScanJob{MediaId: id})
	if m := get(t, s, as("alice"), id); m.Status != mediav1.Status_STATUS_READY || m.Urls["download"] == "" {
		t.Fatalf("owner view: %v", m)
	}
	if m := get(t, s, as("admin"), id); m.Urls["download"] == "" {
		t.Fatalf("admin view: %v", m)
	}
	for _, ctx := range []context.Context{context.Background(), as("bob")} {
		if _, err := s.GetMedia(ctx, &mediav1.GetMediaRequest{Id: id}); status.Code(err) != codes.NotFound {
			t.Fatalf("stranger saw private doc: %v", err)
		}
	}
	// Only the uploader can complete an upload.
	_, err := s.CompleteUpload(as("bob"), &mediav1.CompleteUploadRequest{Id: id})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("complete by stranger: %v", err)
	}
}

func TestUploadValidation(t *testing.T) {
	s := &Server{}
	cases := []*mediav1.CreateUploadRequest{
		{Purpose: mediav1.Purpose_PURPOSE_PUBLIC_IMAGE, ContentType: "image/svg+xml", SizeBytes: 10},
		{Purpose: mediav1.Purpose_PURPOSE_PUBLIC_IMAGE, ContentType: "application/pdf", SizeBytes: 10},
		{Purpose: mediav1.Purpose_PURPOSE_PUBLIC_IMAGE, ContentType: "image/png", SizeBytes: maxBytes + 1},
		{ContentType: "image/png", SizeBytes: 10},
	}
	for _, c := range cases {
		if _, err := s.CreateUpload(as("a"), c); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%v: err = %v", c, err)
		}
	}
}
