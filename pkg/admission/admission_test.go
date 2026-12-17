package admission

import (
	"testing"
	"time"
)

func TestTokenBinding(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	now := time.Now()
	tok, err := Sign(key, "ev1", "user|1", now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(key, tok, "ev1", "user|1", now); err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}
	for name, check := range map[string]func() error{
		"other user":  func() error { return Verify(key, tok, "ev1", "user|2", now) },
		"other event": func() error { return Verify(key, tok, "ev2", "user|1", now) },
		"expired":     func() error { return Verify(key, tok, "ev1", "user|1", now.Add(time.Minute)) },
		"other key":   func() error { return Verify([]byte("ffffffffffffffffffffffffffffffff"), tok, "ev1", "user|1", now) },
		"tampered":    func() error { return Verify(key, tok[:len(tok)-2]+"AA", "ev1", "user|1", now) },
		"garbage":     func() error { return Verify(key, "nope", "ev1", "user|1", now) },
	} {
		if check() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := Sign([]byte("short"), "ev1", "u", now); err == nil {
		t.Error("short key accepted")
	}
}
