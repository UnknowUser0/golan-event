package ticketqr

import (
	"encoding/hex"
	"testing"
	"time"
)

var (
	master = []byte("0123456789abcdef0123456789abcdef")
	id     = "3f2b8c1e-9d4a-4b7e-8f00-1a2b3c4d5e6f"
	at     = time.Unix(1_800_000_000, 0) // step 60000000
)

// TestVector pins the algorithm; apps/web/src/lib/ticketqr.test.ts checks
// the browser implementation against the same strings.
func TestVector(t *testing.T) {
	k := Key(master, id, "GLN-AAAA-BBBB")
	if got := hex.EncodeToString(k); got != wantKey {
		t.Fatalf("key %s", got)
	}
	if got := Payload(k, id, at); got != wantPayload {
		t.Fatalf("payload %s", got)
	}
}

func TestCheckWindow(t *testing.T) {
	k := Key(master, id, "GLN-AAAA-BBBB")
	gid, step, sig, err := Parse(Payload(k, id, at))
	if err != nil || gid != id {
		t.Fatalf("parse: %v %s", err, gid)
	}
	for _, c := range []struct {
		now  time.Time
		want error
	}{
		{at, nil},
		{at.Add(Step), nil},          // scanner clock a step ahead
		{at.Add(-Step), nil},         // or behind
		{at.Add(2 * Step), ErrStale}, // a minute-old screenshot
		{at.Add(-2 * Step), ErrStale},
	} {
		if got := Check(k, id, step, sig, c.now); got != c.want {
			t.Errorf("now %v: %v want %v", c.now.Sub(at), got, c.want)
		}
	}
	// The old holder's key no longer works once the code changes on transfer.
	if Check(Key(master, id, "GLN-CCCC-DDDD"), id, step, sig, at) != ErrForged {
		t.Fatal("old key accepted after transfer")
	}
	if Check(k, id, step, "0000000000000000", at) != ErrForged {
		t.Fatal("forged MAC accepted")
	}
}

func TestParseRejectsJunk(t *testing.T) {
	for _, p := range []string{"", "GLN-AAAA-BBBB", "GLN1:x:1:0011223344556677", "GLN1:" + id + ":abc:0011223344556677",
		"GLN1:" + id + ":1:00", "GLN2:" + id + ":1:0011223344556677", "GLN1:" + id + ":1:0011223344556677:extra"} {
		if _, _, _, err := Parse(p); err == nil {
			t.Errorf("accepted %q", p)
		}
	}
}

const (
	wantKey     = "fb5561edcdb9b4365ead69a76f8d60e168573dfa85e577df387e1a6df070c383"
	wantPayload = "GLN1:3F2B8C1E-9D4A-4B7E-8F00-1A2B3C4D5E6F:60000000:EE16B35F73072E8A"
)
