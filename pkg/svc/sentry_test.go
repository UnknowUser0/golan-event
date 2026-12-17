package svc

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// TestSentry: Error logs reach Sentry with their attrs; lower levels don't.
func TestSentry(t *testing.T) {
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, string(b))
		mu.Unlock()
	}))
	defer srv.Close()
	prev := slog.Default()
	defer slog.SetDefault(prev)
	// As SetupOTel does: wrapping slog's built-in default would loop
	// through the log package.
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))

	t.Setenv("SENTRY_DSN", "http://public@"+strings.TrimPrefix(srv.URL, "http://")+"/1")
	flush := setupSentry()
	slog.Info("just info")
	slog.Error("reconcile failed", "day", "2026-12-17")
	flush()

	mu.Lock()
	defer mu.Unlock()
	all := strings.Join(got, "\n")
	if !strings.Contains(all, "reconcile failed") || !strings.Contains(all, "2026-12-17") {
		t.Fatalf("error event missing: %q", all)
	}
	if strings.Contains(all, "just info") {
		t.Fatal("info record was sent")
	}
}

func TestSentryOffWithoutDSN(t *testing.T) {
	t.Setenv("SENTRY_DSN", "")
	prev := slog.Default()
	setupSentry()()
	if slog.Default() != prev {
		t.Fatal("handler replaced without a DSN")
	}
}
