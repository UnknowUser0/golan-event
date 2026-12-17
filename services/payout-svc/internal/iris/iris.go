// Package iris is the slice of Midtrans Payouts (Iris) that payout-svc
// uses: create, approve, reject, details, and notification signatures.
// Docs: https://iris-docs.midtrans.com.
//
// Iris has separate users for the two halves of maker/approver: the
// creator's API key can only create, the approver's only approve or
// reject. Keeping the keys apart means no single leaked key moves money.
//
// TODO(spec §5, verify with Midtrans): payout fees, whether Iris accepts an
// idempotency key (the docs show none, so a timed-out create is never
// retried blindly), and the exact bytes the notification signature covers.
package iris

import (
	"bytes"
	"context"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
)

type Client struct {
	BaseURL     string // https://iris.sandbox.midtrans.com or https://app.midtrans.com/iris
	CreatorKey  string
	ApproverKey string
	HTTP        *http.Client
}

// APIError is a non-2xx answer: Iris saw the request and refused it.
type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string { return fmt.Sprintf("iris: HTTP %d: %s", e.Status, e.Body) }

// Refused reports whether err is a definite refusal (4xx), as opposed to a
// timeout or 5xx where Iris may or may not have acted.
func Refused(err error) bool {
	var e *APIError
	return errors.As(err, &e) && e.Status >= 400 && e.Status < 500
}

// Amount reads Iris amounts sent as numbers or as strings ("100000.00").
type Amount int64

func (a *Amount) UnmarshalJSON(b []byte) error {
	s := string(bytes.Trim(b, `"`))
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f < 0 || f != math.Trunc(f) {
		return fmt.Errorf("iris: bad amount %s", b)
	}
	*a = Amount(f)
	return nil
}

type Payout struct {
	BeneficiaryName    string `json:"beneficiary_name"`
	BeneficiaryAccount string `json:"beneficiary_account"`
	BeneficiaryBank    string `json:"beneficiary_bank"`
	Amount             int64  `json:"amount"`
	Notes              string `json:"notes"` // Iris limit: 17 characters
}

// Details is GET /api/v1/payouts/{reference_no} and the notification body.
type Details struct {
	ReferenceNo string `json:"reference_no"`
	Amount      Amount `json:"amount"`
	// queued, approved, processed, completed, failed, rejected
	Status string `json:"status"`
}

func (c *Client) do(ctx context.Context, key, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(key+":")))
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode/100 != 2 {
		return &APIError{Status: resp.StatusCode, Body: string(b)}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("iris: decode %s: %w", path, err)
	}
	return nil
}

// Create asks Iris for one payout (maker) and returns its reference number.
func (c *Client) Create(ctx context.Context, p Payout) (string, error) {
	var out struct {
		Payouts []struct {
			Status      string `json:"status"`
			ReferenceNo string `json:"reference_no"`
		} `json:"payouts"`
	}
	if err := c.do(ctx, c.CreatorKey, http.MethodPost, "/api/v1/payouts", map[string]any{"payouts": []Payout{p}}, &out); err != nil {
		return "", err
	}
	if len(out.Payouts) != 1 || out.Payouts[0].ReferenceNo == "" {
		return "", errors.New("iris: create answered without a reference_no")
	}
	return out.Payouts[0].ReferenceNo, nil
}

// Approve releases a payout (approver). otp is the approver's
// authenticator code, empty when the account does not require one.
func (c *Client) Approve(ctx context.Context, ref, otp string) error {
	in := map[string]any{"reference_nos": []string{ref}}
	if otp != "" {
		n, err := strconv.Atoi(otp)
		if err != nil || len(otp) != 6 {
			return &APIError{Status: http.StatusBadRequest, Body: "OTP must be 6 digits"}
		}
		in["otp"] = n
	}
	return c.do(ctx, c.ApproverKey, http.MethodPost, "/api/v1/payouts/approve", in, nil)
}

func (c *Client) Reject(ctx context.Context, ref, reason string) error {
	return c.do(ctx, c.ApproverKey, http.MethodPost, "/api/v1/payouts/reject",
		map[string]any{"reference_nos": []string{ref}, "reject_reason": reason}, nil)
}

func (c *Client) Get(ctx context.Context, ref string) (Details, error) {
	var d Details
	err := c.do(ctx, c.CreatorKey, http.MethodGet, "/api/v1/payouts/"+url.PathEscape(ref), nil, &d)
	return d, err
}

// Sign is the Iris-Signature header for body: hex SHA-512 of body + key.
func Sign(body []byte, key string) string {
	h := sha512.Sum512(append(append([]byte{}, body...), key...))
	return hex.EncodeToString(h[:])
}

// Verify checks a notification's Iris-Signature in constant time.
func Verify(body []byte, key, header string) bool {
	return subtle.ConstantTimeCompare([]byte(Sign(body, key)), []byte(header)) == 1
}
