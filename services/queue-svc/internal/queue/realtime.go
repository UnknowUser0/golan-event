package queue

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
	"net/url"
	"strings"
	"time"
)

// connToken is a Centrifugo connection JWT (HS256). Hand-rolled with the
// standard library: it is ten lines and the only JWT this service signs.
func connToken(key []byte, sub string, exp time.Time) (string, error) {
	if len(key) < 32 {
		return "", errors.New("realtime key must be at least 32 bytes")
	}
	enc := base64.RawURLEncoding
	claims, _ := json.Marshal(map[string]any{"sub": sub, "exp": exp.Unix()})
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

// Cloudflare documents these test secrets: one always passes, one always
// fails. Dev and e2e use the passing one, so no request leaves the network;
// main refuses both in production.
const (
	TurnstileTestPass = "1x0000000000000000000000000000000AA"
	TurnstileTestFail = "2x0000000000000000000000000000000AA"
)

type Turnstile struct {
	Secret string
	Client *http.Client
}

func (t *Turnstile) Verify(ctx context.Context, token, remoteIP string) (bool, error) {
	if token == "" || len(token) > 2048 {
		return false, nil
	}
	switch t.Secret {
	case TurnstileTestPass:
		return true, nil
	case TurnstileTestFail:
		return false, nil
	}
	form := url.Values{"secret": {t.Secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://challenges.cloudflare.com/turnstile/v0/siteverify", strings.NewReader(form.Encode()))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := t.Client.Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	var out struct {
		Success bool `json:"success"`
	}
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("turnstile: HTTP %d", res.StatusCode)
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return false, err
	}
	return out.Success, nil
}
