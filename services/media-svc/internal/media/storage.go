package media

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/lifecycle"
)

// EnsureBuckets creates the buckets media-svc owns (spec §8a). Quarantine
// gets a 1-day expiry: uploads that were never completed or scanned must not
// pile up. Lifecycle is best effort because not every S3 implements it.
func EnsureBuckets(ctx context.Context, c *minio.Client, b Buckets, region string) error {
	for _, name := range []string{b.Quarantine, b.Public, b.Private} {
		ok, err := c.BucketExists(ctx, name)
		if err != nil {
			return fmt.Errorf("bucket %s: %w", name, err)
		}
		if !ok {
			if err := c.MakeBucket(ctx, name, minio.MakeBucketOptions{Region: region}); err != nil {
				return fmt.Errorf("create bucket %s: %w", name, err)
			}
			slog.Info("bucket created", "bucket", name)
		}
	}
	lc := lifecycle.NewConfiguration()
	lc.Rules = []lifecycle.Rule{{
		ID: "expire-unscanned", Status: "Enabled",
		RuleFilter: lifecycle.Filter{Prefix: ""},
		Expiration: lifecycle.Expiration{Days: 1},
	}}
	if err := c.SetBucketLifecycle(ctx, b.Quarantine, lc); err != nil {
		slog.Warn("quarantine lifecycle rule not applied; stale uploads need manual cleanup", "bucket", b.Quarantine, "err", err)
	}
	return nil
}
