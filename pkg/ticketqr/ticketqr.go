// Package ticketqr is the rotating ticket QR (spec §4 ticket, §11 scanner).
//
// Each ticket has a key derived from a server secret, its id and its current
// code; the code changes on transfer, so the old holder's key dies with it.
// The holder's app gets the key and draws a new QR every Step:
//
//	GLN1:<TICKET-UUID>:<step>:<MAC>   step = unix / 30, MAC = HMAC-SHA256(key, "<uuid>:<step>")[:8] hex
//
// Everything is upper case so the QR uses alphanumeric mode (smaller,
// quicker to read). The gate accepts the current step and one either side
// for clock drift, so a screenshot is useless after about a minute. The
// same algorithm runs in apps/web (WebCrypto) and the scanner; the test
// vector in ticketqr_test.go pins it.
package ticketqr

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	Step     = 30 * time.Second
	prefix   = "GLN1:"
	macBytes = 8 // 64 bits: forging needs ~2^63 tries per 90 s window
	// MinKeyLen is the shortest master key accepted.
	MinKeyLen = 32
)

// Key derives a ticket's QR key. id is the canonical lower-case UUID.
func Key(master []byte, id, code string) []byte {
	m := hmac.New(sha256.New, master)
	m.Write([]byte("ticket-qr:" + strings.ToLower(id) + ":" + code))
	return m.Sum(nil)
}

func stepOf(t time.Time) int64 { return t.Unix() / int64(Step/time.Second) }

func mac(key []byte, id string, step int64) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(strings.ToUpper(id) + ":" + strconv.FormatInt(step, 10)))
	return strings.ToUpper(hex.EncodeToString(m.Sum(nil)[:macBytes]))
}

// Payload is what the holder's screen shows at t.
func Payload(key []byte, id string, t time.Time) string {
	s := stepOf(t)
	return prefix + strings.ToUpper(id) + ":" + strconv.FormatInt(s, 10) + ":" + mac(key, id, s)
}

var ErrMalformed = errors.New("not a Golan ticket QR")

// Parse returns the ticket id (lower case) inside a payload so the gate can
// look up its key; it does not check the MAC.
func Parse(p string) (id string, step int64, sig string, err error) {
	parts := strings.Split(strings.TrimSpace(p), ":")
	if len(parts) != 4 || parts[0]+":" != prefix {
		return "", 0, "", ErrMalformed
	}
	u, err := uuid.Parse(parts[1])
	if err != nil {
		return "", 0, "", ErrMalformed
	}
	step, err = strconv.ParseInt(parts[2], 10, 64)
	if err != nil || len(parts[3]) != macBytes*2 {
		return "", 0, "", ErrMalformed
	}
	return u.String(), step, parts[3], nil
}

var (
	ErrForged = errors.New("QR signature does not match the ticket")
	ErrStale  = errors.New("QR is more than a step old")
)

// Check verifies sig is the ticket's MAC for step (ErrForged otherwise) and
// that step is within one Step of now (ErrStale otherwise). The MAC is
// checked first so a forger learns nothing about timing.
func Check(key []byte, id string, step int64, sig string, now time.Time) error {
	if !hmac.Equal([]byte(mac(key, id, step)), []byte(strings.ToUpper(sig))) {
		return ErrForged
	}
	if d := stepOf(now) - step; d < -1 || d > 1 {
		return ErrStale
	}
	return nil
}
