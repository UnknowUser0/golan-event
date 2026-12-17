// Package config reads service configuration from environment variables.
//
// Every service fails fast at startup: all missing required variables are
// reported in one error so a broken .env is fixed in one pass, not one
// variable per restart. Secrets never get defaults (spec §8).
package config

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Env collects lookups and remembers which required keys were missing.
type Env struct {
	missing []string
}

// Required returns the value of key, or records it as missing.
// Empty counts as missing: an empty secret is as broken as an absent one.
func (e *Env) Required(key string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		e.missing = append(e.missing, key)
	}
	return v
}

// devOnlyHex is "dev-only" hex-encoded: hex keys in .env.example (imgproxy)
// use it as a prefix because they can't contain the plain marker.
const devOnlyHex = "6465762d6f6e6c79"

// Secret is Required plus a production guard: the placeholder secrets in
// .env.example are marked "dev-only" so `cp .env.example .env` works locally,
// and this refuses to boot production with one of them.
func (e *Env) Secret(key string) string {
	v := e.Required(key)
	if v != "" && strings.EqualFold(os.Getenv("APP_ENV"), "production") &&
		(strings.Contains(strings.ToLower(v), "dev-only") || strings.HasPrefix(strings.ToLower(v), devOnlyHex)) {
		e.missing = append(e.missing, key+" (dev-only placeholder in production)")
	}
	return v
}

// Optional returns the value of key or def. Use only for non-secret tuning
// knobs (ports, timeouts), never for credentials.
func (e *Env) Optional(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// Err reports every missing required key at once, or nil.
// Int is Optional for a whole number; a value that doesn't parse is
// reported with the missing keys rather than silently replaced by def.
func (e *Env) Int(key string, def int) int {
	v := e.Optional(key, strconv.Itoa(def))
	n, err := strconv.Atoi(v)
	if err != nil {
		e.missing = append(e.missing, key+" (not a whole number)")
	}
	return n
}

// Duration is Optional for a Go duration such as "5m" or "90s".
func (e *Env) Duration(key string, def time.Duration) time.Duration {
	v := e.Optional(key, def.String())
	d, err := time.ParseDuration(v)
	if err != nil {
		e.missing = append(e.missing, key+" (not a duration like 5m)")
	}
	return d
}

// Invalid records a value that is set but unusable, reported with the rest.
func (e *Env) Invalid(key, reason string) {
	e.missing = append(e.missing, key+" ("+reason+")")
}

func (e *Env) Err() error {
	if len(e.missing) == 0 {
		return nil
	}
	m := append([]string(nil), e.missing...)
	sort.Strings(m)
	return fmt.Errorf("missing required env vars (see .env.example): %s", strings.Join(m, ", "))
}
