package logto

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeLogto keeps just enough Management API state to prove Run is idempotent.
type fakeLogto struct {
	mu         sync.Mutex
	resources  []map[string]any
	apps       []map[string]any
	connectors []map[string]any
	signIn     map[string]any
	jwtScript  string
	creates    int
}

func (f *fakeLogto) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.URL.Path == "/oidc/token" {
		if id, _, _ := r.BasicAuth(); id != "m2m" || r.FormValue("resource") != managementResource {
			http.Error(w, "bad client", http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"access_token": "tok"})
		return
	}
	if r.Header.Get("Authorization") != "Bearer tok" {
		http.Error(w, "no token", http.StatusUnauthorized)
		return
	}
	var body map[string]any
	json.NewDecoder(r.Body).Decode(&body)
	out := func(v any) { json.NewEncoder(w).Encode(v) }
	switch {
	case r.Method == "GET" && r.URL.Path == "/api/resources":
		out(f.resources)
	case r.Method == "POST" && r.URL.Path == "/api/resources":
		f.creates++
		f.resources = append(f.resources, body)
		out(body)
	case r.Method == "GET" && r.URL.Path == "/api/applications":
		var l []map[string]any
		for _, a := range f.apps {
			if a["type"] == r.URL.Query().Get("types") {
				l = append(l, a)
			}
		}
		out(l)
	case r.Method == "POST" && r.URL.Path == "/api/applications":
		f.creates++
		body["id"] = "app" + string(rune('0'+len(f.apps)))
		body["secret"] = "s3cret"
		f.apps = append(f.apps, body)
		out(body)
	case r.Method == "PATCH" && strings.HasPrefix(r.URL.Path, "/api/applications/"):
		out(body)
	case r.Method == "PUT" && r.URL.Path == "/api/configs/jwt-customizer/access-token":
		f.jwtScript, _ = body["script"].(string)
		out(body)
	case r.Method == "GET" && r.URL.Path == "/api/connectors":
		out(f.connectors)
	case r.Method == "POST" && r.URL.Path == "/api/connectors":
		f.creates++
		body["id"] = "goog1"
		f.connectors = append(f.connectors, body)
		out(body)
	case r.Method == "PATCH" && strings.HasPrefix(r.URL.Path, "/api/connectors/"):
		out(body)
	case r.Method == "PATCH" && r.URL.Path == "/api/sign-in-exp":
		f.signIn = body
		out(body)
	default:
		http.Error(w, r.Method+" "+r.URL.Path, http.StatusNotFound)
	}
}

func cfg(url string, out *bytes.Buffer) Config {
	return Config{BaseURL: url, Endpoint: "http://logto.example", M2MID: "m2m", M2MKey: "k",
		APIResource: "https://api.golan.local", WebOrigin: "http://web.example",
		GoogleID: "gid", GoogleSecret: "gsec", Out: out}
}

func TestRunIsIdempotent(t *testing.T) {
	f := &fakeLogto{}
	ts := httptest.NewServer(f)
	defer ts.Close()

	var out bytes.Buffer
	if err := Run(context.Background(), cfg(ts.URL, &out)); err != nil {
		t.Fatal(err)
	}
	if f.creates != 4 { // resource, web, mobile, google
		t.Fatalf("first run created %d objects, want 4", f.creates)
	}
	if !strings.Contains(out.String(), "LOGTO_APP_SECRET=s3cret") || !strings.Contains(out.String(), "/callback/goog1") {
		t.Fatalf("missing printed secret or redirect URI:\n%s", out.String())
	}
	if f.signIn["socialSignInConnectorTargets"].([]any)[0] != "google" || f.signIn["signUp"].(map[string]any)["password"] != false {
		t.Fatalf("sign-in experience not Google-only: %v", f.signIn)
	}
	if !strings.Contains(f.jwtScript, "email_verified") {
		t.Fatal("access-token claims script not set")
	}

	out.Reset()
	if err := Run(context.Background(), cfg(ts.URL, &out)); err != nil {
		t.Fatal(err)
	}
	if f.creates != 4 {
		t.Fatalf("second run created more objects: %d", f.creates)
	}
	if strings.Contains(out.String(), "SECRET") {
		t.Fatal("secret printed again on a rerun")
	}
}

func TestRunChecklists(t *testing.T) {
	f := &fakeLogto{}
	ts := httptest.NewServer(f)
	defer ts.Close()
	var ce *ChecklistError

	c := cfg(ts.URL, &bytes.Buffer{})
	c.M2MID = ""
	if err := Run(context.Background(), c); !errors.As(err, &ce) || !strings.Contains(err.Error(), "Machine-to-machine") {
		t.Fatalf("want M2M checklist, got %v", err)
	}

	c = cfg(ts.URL, &bytes.Buffer{})
	c.GoogleID = ""
	if err := Run(context.Background(), c); !errors.As(err, &ce) || !strings.Contains(err.Error(), "GOOGLE_CLIENT_ID") {
		t.Fatalf("want Google checklist, got %v", err)
	}
	if f.signIn != nil {
		t.Fatal("sign-in must stay untouched until Google is configured")
	}

	c = cfg(ts.URL, &bytes.Buffer{})
	c.M2MID = "wrong"
	if err := Run(context.Background(), c); err == nil || errors.As(err, &ce) {
		t.Fatalf("bad credentials should be a plain error, got %v", err)
	}
}
