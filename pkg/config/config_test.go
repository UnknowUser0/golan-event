package config

import (
	"strings"
	"testing"
	"time"
)

func TestRequiredReportsAllMissingAtOnce(t *testing.T) {
	t.Setenv("CFG_PRESENT", "ok")
	t.Setenv("CFG_BLANK", "   ")

	var e Env
	if got := e.Required("CFG_PRESENT"); got != "ok" {
		t.Fatalf("Required(CFG_PRESENT) = %q, want ok", got)
	}
	e.Required("CFG_ZETA_ABSENT")
	e.Required("CFG_BLANK")

	err := e.Err()
	if err == nil {
		t.Fatal("Err() = nil, want missing keys")
	}
	// Sorted, and blank counts as missing.
	if !strings.Contains(err.Error(), "CFG_BLANK, CFG_ZETA_ABSENT") {
		t.Fatalf("Err() = %q, want both keys sorted", err)
	}
	if strings.Contains(err.Error(), "CFG_PRESENT") {
		t.Fatalf("Err() lists a present key: %q", err)
	}
}

func TestOptional(t *testing.T) {
	t.Setenv("CFG_PORT", "9090")
	var e Env
	if got := e.Optional("CFG_PORT", "8080"); got != "9090" {
		t.Fatalf("got %q, want 9090", got)
	}
	if got := e.Optional("CFG_UNSET_PORT", "8080"); got != "8080" {
		t.Fatalf("got %q, want default 8080", got)
	}
	if err := e.Err(); err != nil {
		t.Fatalf("Optional must never make Err non-nil: %v", err)
	}
}

func TestSecretRejectsDevPlaceholdersInProduction(t *testing.T) {
	t.Setenv("CFG_PLAIN", "dev-only-postgres-pw")
	t.Setenv("CFG_HEX", "6465762d6f6e6c79abcd")
	t.Setenv("CFG_REAL", "s3cr3t-from-vault")

	t.Setenv("APP_ENV", "development")
	var dev Env
	dev.Secret("CFG_PLAIN")
	dev.Secret("CFG_HEX")
	if err := dev.Err(); err != nil {
		t.Fatalf("placeholders must be fine outside production: %v", err)
	}

	t.Setenv("APP_ENV", "production")
	var prod Env
	prod.Secret("CFG_PLAIN")
	prod.Secret("CFG_HEX")
	prod.Secret("CFG_REAL")
	err := prod.Err()
	if err == nil {
		t.Fatal("want production to reject dev-only placeholders")
	}
	for _, k := range []string{"CFG_PLAIN", "CFG_HEX"} {
		if !strings.Contains(err.Error(), k) {
			t.Errorf("Err() = %q, missing %s", err, k)
		}
	}
	if strings.Contains(err.Error(), "CFG_REAL") {
		t.Errorf("Err() rejected a real secret: %q", err)
	}
}

func TestNumbers(t *testing.T) {
	t.Setenv("CFG_N", "12")
	t.Setenv("CFG_BAD_N", "twelve")
	t.Setenv("CFG_D", "90s")
	var e Env
	if e.Int("CFG_N", 1) != 12 || e.Int("CFG_UNSET_N", 7) != 7 || e.Duration("CFG_D", time.Minute) != 90*time.Second {
		t.Fatal("wrong values")
	}
	if e.Err() != nil {
		t.Fatal(e.Err())
	}
	e.Int("CFG_BAD_N", 1)
	if err := e.Err(); err == nil || !strings.Contains(err.Error(), "CFG_BAD_N") {
		t.Fatalf("a bad number must be reported, got %v", err)
	}
}
