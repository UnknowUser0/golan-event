// Package admission signs and checks waiting-room admission tokens (spec §7).
// queue-svc signs one when a buyer's turn comes; order-svc accepts an order
// for a waiting-room event only with a valid, unexpired token bound to the
// same account and event. Both read the shared ADMISSION_TOKEN_KEY.
package admission

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// MinKeyLen keeps a weak key from ever signing tokens.
const MinKeyLen = 32

var ErrInvalid = errors.New("invalid or expired admission token")

// Sign returns "v1.<event>.<user b64>.<exp unix>.<sig>". The user id is
// base64url-encoded because Logto subjects are opaque strings.
func Sign(key []byte, eventID, userID string, exp time.Time) (string, error) {
	if len(key) < MinKeyLen {
		return "", fmt.Errorf("admission key must be at least %d bytes", MinKeyLen)
	}
	body := "v1." + eventID + "." + base64.RawURLEncoding.EncodeToString([]byte(userID)) + "." + strconv.FormatInt(exp.Unix(), 10)
	return body + "." + mac(key, body), nil
}

// Verify checks the signature, binding and expiry at now.
func Verify(key []byte, token, eventID, userID string, now time.Time) error {
	i := strings.LastIndexByte(token, '.')
	if i < 0 || len(key) < MinKeyLen {
		return ErrInvalid
	}
	body, sig := token[:i], token[i+1:]
	if !hmac.Equal([]byte(sig), []byte(mac(key, body))) {
		return ErrInvalid
	}
	p := strings.Split(body, ".")
	if len(p) != 4 || p[0] != "v1" || p[1] != eventID || p[2] != base64.RawURLEncoding.EncodeToString([]byte(userID)) {
		return ErrInvalid
	}
	exp, err := strconv.ParseInt(p[3], 10, 64)
	if err != nil || now.Unix() >= exp {
		return ErrInvalid
	}
	return nil
}

func mac(key []byte, body string) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(body))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}
