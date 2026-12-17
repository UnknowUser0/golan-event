package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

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
