package user

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// WhatsApp sends one text message to a phone number (digits, country code first).
type WhatsApp interface {
	Send(ctx context.Context, phone, text string) error
}

// WAHA talks to a WAHA (WhatsApp HTTP API) server: POST /api/sendText.
type WAHA struct {
	URL, Key, Session string
	HTTP              *http.Client
}

func (w *WAHA) Send(ctx context.Context, phone, text string) error {
	body, _ := json.Marshal(map[string]string{"chatId": phone + "@c.us", "text": text, "session": w.Session})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(w.URL, "/")+"/api/sendText", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if w.Key != "" {
		req.Header.Set("X-Api-Key", w.Key)
	}
	c := w.HTTP
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("waha: sendText returned %s", res.Status)
	}
	return nil
}
