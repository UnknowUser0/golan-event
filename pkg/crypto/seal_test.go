package crypto

import (
	"strings"
	"testing"
)

func TestSealRoundTripAndBinding(t *testing.T) {
	s, err := NewSealer(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	c := s.Seal([]byte("1234567890"), []byte("org-1"))
	p, err := s.Open(c, []byte("org-1"))
	if err != nil || string(p) != "1234567890" {
		t.Fatalf("open = %q, %v", p, err)
	}
	if _, err := s.Open(c, []byte("org-2")); err == nil {
		t.Fatal("opened with the wrong row binding")
	}
	c[len(c)-1] ^= 1
	if _, err := s.Open(c, []byte("org-1")); err == nil {
		t.Fatal("opened tampered ciphertext")
	}
	if _, err := NewSealer("short"); err == nil {
		t.Fatal("accepted a short key")
	}
}
