package notify

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
)

// Fake is an in-memory stand-in for the Novu API calls notification-svc
// makes. Tests use it, and compose's dev profile runs it (fake-novu) where
// the real Novu images aren't available. GET /fake/triggers lists what was
// sent, for e2e tests. It delivers nothing.
type Fake struct {
	Key string

	mu           sync.Mutex
	FailTriggers int // the next n triggers answer 503 (tests)
	Workflows    map[string]map[string]any
	Synced       map[string]string // workflowId → target environment
	Integrations []map[string]any
	Triggers     []map[string]any
	// Subscribers: id → {"subscriberId", "email", "channels": [...]}.
	Subscribers map[string]map[string]any
	seen        map[string]bool
}

func (f *Fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "ApiKey "+f.Key {
		http.Error(w, `{"message":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Workflows == nil {
		f.Workflows, f.Synced, f.seen = map[string]map[string]any{}, map[string]string{}, map[string]bool{}
		f.Subscribers = map[string]map[string]any{}
	}
	var in map[string]any
	if r.Body != nil && r.Method != http.MethodGet {
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, `{"message":"bad json"}`, http.StatusBadRequest)
			return
		}
	}
	reply := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(map[string]any{"data": v})
	}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /v2/workflows/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if f.Workflows[id] == nil {
			http.Error(w, `{"message":"workflow not found"}`, http.StatusNotFound)
			return
		}
		in["workflowId"] = id
		f.Workflows[id] = in
		reply(200, in)
	})
	mux.HandleFunc("POST /v2/workflows", func(w http.ResponseWriter, r *http.Request) {
		id, _ := in["workflowId"].(string)
		if id == "" || f.Workflows[id] != nil {
			http.Error(w, `{"message":"bad workflowId"}`, http.StatusConflict)
			return
		}
		f.Workflows[id] = in
		reply(201, in)
	})
	mux.HandleFunc("PUT /v2/workflows/{id}/sync", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		target, _ := in["targetEnvironmentId"].(string)
		if f.Workflows[id] == nil || target == "" {
			http.Error(w, `{"message":"bad sync"}`, http.StatusBadRequest)
			return
		}
		f.Synced[id] = target
		reply(200, map[string]string{"workflowId": id})
	})
	mux.HandleFunc("GET /v1/integrations", func(w http.ResponseWriter, r *http.Request) { reply(200, f.Integrations) })
	mux.HandleFunc("POST /v1/integrations", func(w http.ResponseWriter, r *http.Request) {
		in["_id"] = "int" + strconv.Itoa(len(f.Integrations)+1)
		f.Integrations = append(f.Integrations, in)
		reply(201, in)
	})
	mux.HandleFunc("PUT /v1/integrations/{id}", func(w http.ResponseWriter, r *http.Request) {
		for i, e := range f.Integrations {
			if e["_id"] == r.PathValue("id") {
				in["_id"] = e["_id"]
				f.Integrations[i] = in
				reply(200, in)
				return
			}
		}
		http.Error(w, `{"message":"integration not found"}`, http.StatusNotFound)
	})
	mux.HandleFunc("POST /v1/events/trigger", func(w http.ResponseWriter, r *http.Request) {
		if f.FailTriggers > 0 {
			f.FailTriggers--
			http.Error(w, `{"message":"unavailable"}`, http.StatusServiceUnavailable)
			return
		}
		name, _ := in["name"].(string)
		tx, _ := in["transactionId"].(string)
		switch {
		case f.Workflows[name] == nil:
			http.Error(w, `{"message":"workflow not found"}`, http.StatusUnprocessableEntity)
		case f.seen[tx]:
			http.Error(w, `{"message":"duplicate transactionId"}`, http.StatusConflict)
		default:
			f.seen[tx] = true
			f.Triggers = append(f.Triggers, in)
			reply(201, map[string]any{"acknowledged": true, "status": "processed", "transactionId": tx})
		}
	})
	// POST upserts, as Novu's does.
	mux.HandleFunc("POST /v1/subscribers", func(w http.ResponseWriter, r *http.Request) {
		id, _ := in["subscriberId"].(string)
		if id == "" {
			http.Error(w, `{"message":"subscriberId is required"}`, http.StatusBadRequest)
			return
		}
		s := f.Subscribers[id]
		if s == nil {
			s = map[string]any{"channels": []any{}}
			f.Subscribers[id] = s
		}
		for k, v := range in {
			s[k] = v
		}
		reply(201, s)
	})
	mux.HandleFunc("GET /v1/subscribers/{id}", func(w http.ResponseWriter, r *http.Request) {
		if s := f.Subscribers[r.PathValue("id")]; s != nil {
			reply(200, s)
			return
		}
		http.Error(w, `{"message":"subscriber not found"}`, http.StatusNotFound)
	})
	// PUT replaces the provider's device tokens, as Novu's does.
	mux.HandleFunc("PUT /v1/subscribers/{id}/credentials", func(w http.ResponseWriter, r *http.Request) {
		s := f.Subscribers[r.PathValue("id")]
		pid, _ := in["providerId"].(string)
		if s == nil || pid == "" {
			http.Error(w, `{"message":"subscriber or providerId missing"}`, http.StatusNotFound)
			return
		}
		chans := []any{map[string]any{"providerId": pid, "credentials": in["credentials"]}}
		for _, c := range s["channels"].([]any) {
			if c.(map[string]any)["providerId"] != pid {
				chans = append(chans, c)
			}
		}
		s["channels"] = chans
		reply(200, s)
	})
	mux.HandleFunc("GET /fake/subscribers/{id}", func(w http.ResponseWriter, r *http.Request) { reply(200, f.Subscribers[r.PathValue("id")]) })
	mux.HandleFunc("GET /fake/triggers", func(w http.ResponseWriter, r *http.Request) { reply(200, f.Triggers) })
	mux.ServeHTTP(w, r)
}
