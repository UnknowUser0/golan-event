package realtime

import (
	"strings"
	"testing"
	"time"
)

func TestConnToken(t *testing.T) {
	if _, err := ConnToken([]byte("short"), "u", time.Now()); err == nil {
		t.Fatal("short key accepted")
	}
	tok, err := ConnToken([]byte("0123456789abcdef0123456789abcdef"), "u", time.Unix(2000000000, 0))
	if err != nil {
		t.Fatal(err)
	}
	// Known-good HS256 of {"alg":"HS256","typ":"JWT"}.{"exp":2000000000,"sub":"u"}.
	const head = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjIwMDAwMDAwMDAsInN1YiI6InUifQ."
	if tok[:len(head)] != head {
		t.Fatalf("unexpected token %s", tok)
	}
}

func TestSubTokenNamesTheChannel(t *testing.T) {
	tok, err := SubToken([]byte("0123456789abcdef0123456789abcdef"), "u", "gate:e1", time.Unix(2000000000, 0))
	if err != nil {
		t.Fatal(err)
	}
	// {"channel":"gate:e1","exp":2000000000,"sub":"u"}
	const claims = "eyJjaGFubmVsIjoiZ2F0ZTplMSIsImV4cCI6MjAwMDAwMDAwMCwic3ViIjoidSJ9"
	if got := strings.Split(tok, ".")[1]; got != claims {
		t.Fatalf("claims %s", got)
	}
}
