package iris

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Fake is a local Iris for development and e2e tests. It moves no money.
// Approving a payout posts "processed" then "completed" notifications to
// NotifyURL, signed like Iris does. A payout to account 0000000000 fails.
type Fake struct {
	CreatorKey, ApproverKey, NotifyKey, NotifyURL string

	mu      sync.Mutex
	seq     int
	payouts map[string]*Details
}

func (f *Fake) key(r *http.Request) string {
	b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(r.Header.Get("Authorization"), "Basic "))
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(string(b), ":")
}

func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	k := f.key(r)
	creator, approver := k != "" && k == f.CreatorKey, k != "" && k == f.ApproverKey
	reply := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(v)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.payouts == nil {
		f.payouts = map[string]*Details{}
	}
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/api/v1/payouts":
		if !creator {
			reply(401, map[string]string{"error_message": "creator key required"})
			return
		}
		var in struct{ Payouts []Payout }
		if json.NewDecoder(r.Body).Decode(&in) != nil || len(in.Payouts) == 0 {
			reply(400, map[string]string{"error_message": "bad body"})
			return
		}
		var out []map[string]string
		for _, p := range in.Payouts {
			if p.Amount <= 0 || len(p.Notes) > 17 || p.BeneficiaryBank == "" || p.BeneficiaryName == "" {
				reply(400, map[string]string{"error_message": "invalid payout"})
				return
			}
			f.seq++
			ref := fmt.Sprintf("fake%08d", f.seq)
			st := "queued"
			if p.BeneficiaryAccount == "0000000000" {
				st = "doomed" // fails on approval
			}
			f.payouts[ref] = &Details{ReferenceNo: ref, Amount: Amount(p.Amount), Status: st}
			out = append(out, map[string]string{"status": "queued", "reference_no": ref})
		}
		reply(201, map[string]any{"payouts": out})
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/payouts/"):
		if !creator && !approver {
			reply(401, map[string]string{"error_message": "unauthorized"})
			return
		}
		p := f.payouts[strings.TrimPrefix(r.URL.Path, "/api/v1/payouts/")]
		if p == nil {
			reply(404, map[string]string{"error_message": "not found"})
			return
		}
		d := *p
		if d.Status == "doomed" {
			d.Status = "queued"
		}
		reply(200, d)
	case r.Method == http.MethodPost && (r.URL.Path == "/api/v1/payouts/approve" || r.URL.Path == "/api/v1/payouts/reject"):
		if !approver {
			reply(401, map[string]string{"error_message": "approver key required"})
			return
		}
		var in struct {
			ReferenceNos []string `json:"reference_nos"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		for _, ref := range in.ReferenceNos {
			p := f.payouts[ref]
			if p == nil || (p.Status != "queued" && p.Status != "doomed") {
				reply(400, map[string]string{"error_message": "payout " + ref + " is not queued"})
				return
			}
		}
		for _, ref := range in.ReferenceNos {
			p := f.payouts[ref]
			if r.URL.Path == "/api/v1/payouts/reject" {
				p.Status = "rejected"
				continue
			}
			final := "completed"
			if p.Status == "doomed" {
				final = "failed"
			}
			p.Status = "approved"
			go f.settle(ref, final)
		}
		reply(202, map[string]string{"status": "ok"})
	default:
		reply(404, map[string]string{"error_message": "not found"})
	}
}

// settle walks a payout to its final status and notifies, as Iris does
// after a bank transfer.
func (f *Fake) settle(ref, final string) {
	for _, st := range []string{"processed", final} {
		time.Sleep(300 * time.Millisecond)
		f.mu.Lock()
		p := f.payouts[ref]
		p.Status = st
		body, _ := json.Marshal(map[string]any{"reference_no": ref, "amount": fmt.Sprintf("%d.00", p.Amount), "status": st,
			"updated_at": time.Now().UTC().Format(time.RFC3339)})
		f.mu.Unlock()
		if f.NotifyURL == "" {
			continue
		}
		req, _ := http.NewRequest(http.MethodPost, f.NotifyURL, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Iris-Signature", Sign(body, f.NotifyKey))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			slog.Warn("fake iris: notification failed", "ref", ref, "err", err)
			continue
		}
		resp.Body.Close()
	}
}
