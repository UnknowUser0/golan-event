package rdb_test

import (
	"context"
	"testing"
	"time"

	"github.com/UnknowUser0/golan-event/pkg/rdb"
	"github.com/UnknowUser0/golan-event/pkg/rdbtest"
)

func TestAllow(t *testing.T) {
	c := rdbtest.Client(t)
	ctx := context.Background()
	for i := 1; i <= 4; i++ {
		ok, err := rdb.Allow(ctx, c, "u1", 3, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		if want := i <= 3; ok != want {
			t.Fatalf("hit %d: allowed=%v, want %v", i, ok, want)
		}
	}
	if ok, _ := rdb.Allow(ctx, c, "u2", 3, time.Hour); !ok {
		t.Fatal("another key shares the counter")
	}
}
