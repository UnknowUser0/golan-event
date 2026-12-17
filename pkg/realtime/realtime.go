// Package realtime signs Centrifugo tokens and publishes through
// Centrifugo's HTTP server API. Shared by queue-svc and checkin-svc.
package realtime

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// MinKeyLen is the shortest HMAC key accepted for Centrifugo tokens.
const MinKeyLen = 32

// ConnToken is a Centrifugo connection JWT (HS256). Hand-rolled with the
// standard library: it is a few lines and the only JWTs we sign.
func ConnToken(key []byte, sub string, exp time.Time) (string, error) {
	return sign(key, map[string]any{"sub": sub, "exp": exp.Unix()})
}

// SubToken lets sub subscribe to one channel in a namespace that refuses
// client-side subscribes (private channels such as gate:<event>).
func SubToken(key []byte, sub, channel string, exp time.Time) (string, error) {
	return sign(key, map[string]any{"sub": sub, "channel": channel, "exp": exp.Unix()})
}

func sign(key []byte, c map[string]any) (string, error) {
	if len(key) < MinKeyLen {
		return "", errors.New("realtime key must be at least 32 bytes")
	}
	enc := base64.RawURLEncoding
	claims, _ := json.Marshal(c)
	body := enc.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + enc.EncodeToString(claims)
	m := hmac.New(sha256.New, key)
	m.Write([]byte(body))
	return body + "." + enc.EncodeToString(m.Sum(nil)), nil
}

// Centrifugo publishes through its HTTP server API.
type Centrifugo struct {
	URL, APIKey string
	Client      *http.Client
}

func (c *Centrifugo) Publish(ctx context.Context, channel string, data any) error {
	b, err := json.Marshal(map[string]any{"channel": channel, "data": data})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.URL, "/")+"/api/publish", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.APIKey)
	res, err := c.Client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var out struct {
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("centrifugo publish: HTTP %d", res.StatusCode)
	}
	if json.NewDecoder(res.Body).Decode(&out) == nil && out.Error != nil {
		return fmt.Errorf("centrifugo publish: %d %s", out.Error.Code, out.Error.Message)
	}
	return nil
}
