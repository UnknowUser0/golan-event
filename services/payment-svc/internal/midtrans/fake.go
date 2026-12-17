package midtrans

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Fake is an in-memory Midtrans for tests and local development (spec §12:
// webhook simulation). It speaks the same endpoints the Client uses and adds
//
//	POST /_sim/pay/{order_id}     settle the charge and send its webhook
//	POST /_sim/notify/{order_id}  re-send the last webhook (duplicates)
//
// Never run it where real money moves: `payment-svc fake-midtrans` refuses
// APP_ENV=production.
type Fake struct {
	ServerKey  string
	WebhookURL string // where /_sim/* sends notifications; empty: none
	HTTP       *http.Client

	mu      sync.Mutex
	charges map[string]*fakeCharge
	// Refunds counts refund calls that moved money, per order, so tests can
	// prove a refund happens exactly once.
	Refunds map[string]int
}

type fakeCharge struct {
	amount  int64
	status  string
	expires time.Time
	txID    string
}

func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	user, _, _ := r.BasicAuth()
	if !strings.HasPrefix(r.URL.Path, "/_sim/") && subtle.ConstantTimeCompare([]byte(user), []byte(f.ServerKey)) != 1 {
		writeJSON(w, 401, Status{StatusCode: "401", StatusMessage: "unauthorized"})
		return
	}
	f.mu.Lock()
	if f.charges == nil {
		f.charges, f.Refunds = map[string]*fakeCharge{}, map[string]int{}
	}
	f.mu.Unlock()
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/v2/charge":
		f.charge(w, r)
	case len(parts) == 3 && parts[0] == "v2" && parts[2] == "status" && r.Method == http.MethodGet:
		f.respond(w, parts[1], "200")
	case len(parts) == 3 && parts[0] == "v2" && parts[2] == "cancel" && r.Method == http.MethodPost:
		f.mutate(w, parts[1], func(c *fakeCharge) string {
			if c.status != "pending" {
				return "412"
			}
			c.status = "cancel"
			return "200"
		})
	case len(parts) == 5 && parts[0] == "v2" && parts[2] == "refund" && r.Method == http.MethodPost:
		f.mutate(w, parts[1], func(c *fakeCharge) string {
			switch c.status {
			case "refund":
				return "406"
			case "settlement":
				c.status = "refund"
				f.Refunds[parts[1]]++
				return "200"
			}
			return "412"
		})
	case len(parts) == 3 && parts[0] == "_sim" && parts[1] == "pay" && r.Method == http.MethodPost:
		code := 0
		f.mutate(nil, parts[2], func(c *fakeCharge) string {
			if c.status != "pending" && c.status != "expire" {
				code = 409
				return ""
			}
			c.status = "settlement" // a late payment still settles at the bank
			return ""
		})
		if code != 0 {
			http.Error(w, "not payable", code)
			return
		}
		f.notify(w, parts[2])
	case len(parts) == 3 && parts[0] == "_sim" && parts[1] == "notify" && r.Method == http.MethodPost:
		f.notify(w, parts[2])
	default:
		writeJSON(w, 404, Status{StatusCode: "404", StatusMessage: "not found"})
	}
}

func (f *Fake) charge(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Details struct {
			OrderID string `json:"order_id"`
			Amount  int64  `json:"gross_amount"`
		} `json:"transaction_details"`
		Expiry struct {
			Duration int `json:"expiry_duration"`
		} `json:"custom_expiry"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Details.OrderID == "" || req.Details.Amount <= 0 {
		writeJSON(w, 400, Status{StatusCode: "400", StatusMessage: "bad request"})
		return
	}
	f.mu.Lock()
	if _, dup := f.charges[req.Details.OrderID]; dup {
		f.mu.Unlock()
		writeJSON(w, 406, Status{StatusCode: "406", StatusMessage: "order_id has already been utilized"})
		return
	}
	f.charges[req.Details.OrderID] = &fakeCharge{amount: req.Details.Amount, status: "pending",
		expires: time.Now().Add(time.Duration(max(req.Expiry.Duration, 1)) * time.Minute),
		txID:    fmt.Sprintf("fake-%d", time.Now().UnixNano())}
	f.mu.Unlock()
	f.respond(w, req.Details.OrderID, "201")
}

func (f *Fake) mutate(w http.ResponseWriter, id string, fn func(*fakeCharge) string) {
	f.mu.Lock()
	c, ok := f.charges[id]
	code := ""
	if ok {
		code = fn(c)
	}
	f.mu.Unlock()
	if w == nil {
		return
	}
	if !ok {
		writeJSON(w, 404, Status{StatusCode: "404", StatusMessage: "transaction not found"})
		return
	}
	f.respond(w, id, code)
}

func (f *Fake) status(id string) (Status, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.charges[id]
	if !ok {
		return Status{StatusCode: "404", StatusMessage: "transaction not found"}, false
	}
	if c.status == "pending" && time.Now().After(c.expires) {
		c.status = "expire"
	}
	code := map[string]string{"pending": "201", "settlement": "200", "expire": "407", "cancel": "200", "refund": "200"}[c.status]
	st := Status{OrderID: id, TransactionID: c.txID, TransactionStatus: c.status, FraudStatus: "accept",
		StatusCode: code, GrossAmount: fmt.Sprintf("%d.00", c.amount), ExpiryTime: c.expires.Format("2006-01-02 15:04:05"),
		QRString: "00020101021226610016ID.CO.GOLAN.FAKE" + id + "5303360540" + fmt.Sprint(c.amount) + "6304FAKE"}
	if c.status == "settlement" {
		st.SettlementTime = time.Now().Format("2006-01-02 15:04:05")
	}
	return st, true
}

// respond writes the charge's status; code overrides status_code for
// endpoint-specific answers (201 created, 406 duplicate, 412 not allowed).
func (f *Fake) respond(w http.ResponseWriter, id, code string) {
	st, ok := f.status(id)
	if !ok {
		writeJSON(w, 404, st)
		return
	}
	if code != "" && code != "200" {
		st.StatusCode = code
	}
	httpCode := 200
	if code == "406" || code == "412" {
		httpCode = 200 // Midtrans reports these in the body with HTTP 200
	}
	writeJSON(w, httpCode, st)
}

func (f *Fake) notify(w http.ResponseWriter, id string) {
	st, ok := f.status(id)
	if !ok || f.WebhookURL == "" {
		http.Error(w, "unknown order or no webhook url", 404)
		return
	}
	st.StatusMessage = "midtrans payment notification"
	st.SignatureKey = Signature(st.OrderID, st.StatusCode, st.GrossAmount, f.ServerKey)
	b, _ := json.Marshal(st)
	hc := f.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := hc.Post(f.WebhookURL, "application/json", bytes.NewReader(b))
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	resp.Body.Close()
	w.WriteHeader(resp.StatusCode)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
