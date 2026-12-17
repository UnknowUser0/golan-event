// Package midtrans is the small slice of the Midtrans Core API this
// platform uses: dynamic QRIS charges, status, cancel, direct refund, and
// webhook signatures. Docs: https://docs.midtrans.com/reference/qris and
// https://docs.midtrans.com/docs/https-notification-webhooks.
package midtrans

import (
	"bytes"
	"context"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// MaxAmount is the largest single QRIS payment (Rp10.000.000), so it is also
// the platform's order cap (spec §5).
const MaxAmount = 10_000_000

type Client struct {
	BaseURL   string // https://api.sandbox.midtrans.com or https://api.midtrans.com
	ServerKey string
	Acquirer  string // "gopay" or "airpay shopee"
	HTTP      *http.Client
}

// Status is the part of a charge/status/notification body we act on.
type Status struct {
	OrderID           string `json:"order_id"`
	TransactionID     string `json:"transaction_id"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	StatusCode        string `json:"status_code"`
	StatusMessage     string `json:"status_message"`
	GrossAmount       string `json:"gross_amount"`
	QRString          string `json:"qr_string"`
	ExpiryTime        string `json:"expiry_time"`
	SettlementTime    string `json:"settlement_time"`
	SignatureKey      string `json:"signature_key"`
	Actions           []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"actions"`
}

// Amount parses gross_amount ("5539.00") into whole rupiah.
func (s Status) Amount() (int64, error) {
	f, err := strconv.ParseFloat(s.GrossAmount, 64)
	if err != nil || f < 0 || f != math.Trunc(f) {
		return 0, fmt.Errorf("bad gross_amount %q", s.GrossAmount)
	}
	return int64(f), nil
}

// QRURL is the Midtrans-hosted QR image, for clients that can't render qr_string.
func (s Status) QRURL() string {
	for _, a := range s.Actions {
		if a.Name == "generate-qr-code" {
			return a.URL
		}
	}
	return ""
}

// Paid reports whether the money arrived (settlement, or capture that the
// fraud check accepted).
func (s Status) Paid() bool {
	return s.TransactionStatus == "settlement" ||
		(s.TransactionStatus == "capture" && (s.FraudStatus == "" || s.FraudStatus == "accept"))
}

// APIError is a non-success answer from Midtrans.
type APIError struct {
	HTTP       int
	StatusCode string
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("midtrans: http %d status_code %s: %s", e.HTTP, e.StatusCode, e.Message)
}

// Charge creates a dynamic QRIS that expires at exp (Midtrans counts whole minutes).
func (c *Client) Charge(ctx context.Context, orderID string, amount int64, exp time.Time) (Status, error) {
	mins := max(int(math.Ceil(time.Until(exp).Minutes())), 1)
	body := map[string]any{
		"payment_type":        "qris",
		"transaction_details": map[string]any{"order_id": orderID, "gross_amount": amount},
		"qris":                map[string]any{"acquirer": c.Acquirer},
		"custom_expiry":       map[string]any{"expiry_duration": mins, "unit": "minute"},
	}
	return c.do(ctx, http.MethodPost, "/v2/charge", body, "201")
}

// GetStatus is the source of truth: a webhook is only a hint to call it.
func (c *Client) GetStatus(ctx context.Context, orderID string) (Status, error) {
	return c.do(ctx, http.MethodGet, "/v2/"+url.PathEscape(orderID)+"/status", nil, "200", "201", "202", "407")
}

// Cancel voids an unpaid charge. Midtrans answers with the resulting status,
// which may be "settlement" if the buyer paid at the last second.
func (c *Client) Cancel(ctx context.Context, orderID string) (Status, error) {
	return c.do(ctx, http.MethodPost, "/v2/"+url.PathEscape(orderID)+"/cancel", nil, "200", "412")
}

// Refund returns the full amount. refund_key = order id makes a retried
// refund a duplicate (406) instead of a second refund.
func (c *Client) Refund(ctx context.Context, orderID, reason string) (Status, error) {
	body := map[string]any{"refund_key": orderID, "reason": reason}
	return c.do(ctx, http.MethodPost, "/v2/"+url.PathEscape(orderID)+"/refund/online/direct", body, "200", "406")
}

func (c *Client) do(ctx context.Context, method, path string, body any, ok ...string) (Status, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return Status{}, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, rd)
	if err != nil {
		return Status{}, err
	}
	req.SetBasicAuth(c.ServerKey, "")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return Status{}, err
	}
	defer resp.Body.Close()
	var st Status
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&st); err != nil {
		return Status{}, fmt.Errorf("midtrans: http %d, undecodable body: %w", resp.StatusCode, err)
	}
	for _, code := range ok {
		if st.StatusCode == code && resp.StatusCode < 500 {
			return st, nil
		}
	}
	return st, &APIError{HTTP: resp.StatusCode, StatusCode: st.StatusCode, Message: st.StatusMessage}
}

// Signature is SHA512(order_id + status_code + gross_amount + server key), hex.
func Signature(orderID, statusCode, grossAmount, serverKey string) string {
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	return hex.EncodeToString(sum[:])
}

// ErrBadSignature means the notification did not come from Midtrans.
var ErrBadSignature = errors.New("midtrans: bad signature")

// VerifyNotification checks the signature in constant time.
func VerifyNotification(n Status, serverKey string) error {
	want := Signature(n.OrderID, n.StatusCode, n.GrossAmount, serverKey)
	if subtle.ConstantTimeCompare([]byte(want), []byte(n.SignatureKey)) != 1 {
		return ErrBadSignature
	}
	return nil
}
