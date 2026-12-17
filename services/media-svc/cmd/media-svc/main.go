// media-svc: uploads, virus scanning and image URLs.
//
//	media-svc                         serve (API + scan worker)
//	media-svc migrate up|down|status  run migrations by hand
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	mediav1 "github.com/UnknowUser0/golan-event/gen/go/golan/media/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/config"
	"github.com/UnknowUser0/golan-event/pkg/jobs"
	"github.com/UnknowUser0/golan-event/pkg/pg"
	"github.com/UnknowUser0/golan-event/pkg/svc"
	"github.com/UnknowUser0/golan-event/services/media-svc/internal/media"
	"github.com/UnknowUser0/golan-event/services/media-svc/migrations"
)

const name, schema = "media-svc", "media_svc"

func main() {
	svc.Healthcheck(os.Args[1:])
	if err := run(context.Background(), os.Args[1:]); err != nil {
		slog.Error(name+" failed", "err", err)
		os.Exit(1)
	}
}

func s3Client(endpoint, region, key, secret string, pathStyle bool) (*minio.Client, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("bad S3 endpoint %q", endpoint)
	}
	lookup := minio.BucketLookupDNS
	if pathStyle {
		lookup = minio.BucketLookupPath
	}
	// Region is set so presigning never makes a network call to discover it.
	return minio.New(u.Host, &minio.Options{
		Creds: credentials.NewStaticV4(key, secret, ""), Secure: u.Scheme == "https",
		Region: region, BucketLookup: lookup,
	})
}

func run(ctx context.Context, args []string) error {
	var env config.Env
	dbURL := env.Secret("DATABASE_URL")
	s3Endpoint := env.Required("S3_ENDPOINT")
	s3Public := env.Required("S3_PUBLIC_ENDPOINT")
	region := env.Required("S3_REGION")
	s3Key, s3Secret := env.Secret("S3_ACCESS_KEY"), env.Secret("S3_SECRET_KEY")
	pathStyle := env.Optional("S3_FORCE_PATH_STYLE", "false") == "true"
	buckets := media.Buckets{Quarantine: env.Required("S3_BUCKET_QUARANTINE"), Public: env.Required("S3_BUCKET_PUBLIC"), Private: env.Required("S3_BUCKET_PRIVATE")}
	imgURL, imgKey, imgSalt := env.Required("IMGPROXY_URL"), env.Secret("IMGPROXY_KEY"), env.Secret("IMGPROXY_SALT")
	clamd := env.Required("CLAMAV_ADDR")
	natsURL, natsUser, natsPass := env.Required("NATS_URL"), env.Required("NATS_USER"), env.Secret("NATS_PASSWORD")
	userAddr := env.Required("USER_SVC_ADDR")
	if err := env.Err(); err != nil {
		return err
	}
	defer svc.SetupOTel(ctx)(context.Background())
	db, err := pg.Connect(ctx, dbURL, schema)
	if err != nil {
		return err
	}
	defer db.Close()
	if len(args) == 2 && args[0] == "migrate" {
		return pg.MigrateCommand(ctx, db, schema, migrations.FS, args[1])
	} else if len(args) > 0 {
		return fmt.Errorf("usage: %s [migrate up|down|status]", name)
	}
	if err := pg.Migrate(ctx, db, schema, migrations.FS); err != nil {
		return err
	}
	s3, err := s3Client(s3Endpoint, region, s3Key, s3Secret, pathStyle)
	if err != nil {
		return err
	}
	presign, err := s3Client(s3Public, region, s3Key, s3Secret, pathStyle)
	if err != nil {
		return err
	}
	if err := media.EnsureBuckets(ctx, s3, buckets, region); err != nil {
		return err
	}
	img, err := media.NewImgproxy(imgURL, imgKey, imgSalt)
	if err != nil {
		return err
	}
	nc, js, err := jobs.Connect(natsURL, natsUser, natsPass, name)
	if err != nil {
		return err
	}
	defer nc.Close()
	// The consumer owns its stream (spec §8a).
	if err := jobs.EnsureStream(ctx, js, media.ScanStream, []string{"jobs.media.>"}, 24*time.Hour); err != nil {
		return err
	}
	users, err := svc.Dial(userAddr)
	if err != nil {
		return err
	}
	srv := &media.Server{DB: db, S3: s3, Presign: presign, Buckets: buckets, Imgproxy: img, JS: js,
		Users: userv1.NewUserServiceClient(users), ClamdAddr: clamd}
	s := svc.New(name)
	mediav1.RegisterMediaServiceServer(s.GRPC, srv)
	return s.Run(ctx, func(ctx context.Context) error {
		return jobs.Run(ctx, js, media.ScanStream, "media-scan", media.ScanSubject, srv.Scan)
	})
}
