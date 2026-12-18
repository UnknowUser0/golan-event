// Package logto configures the Logto tenant through its Management API
// (spec §8a): API resource, web/mobile apps, Google as the only sign-in,
// and the access-token claims our services read. Safe to run any number of
// times: everything is found by name and updated, never duplicated.
//
// The one step Logto cannot automate is the first machine-to-machine app
// (it needs the admin console); Run reports it as a checklist instead.
package logto

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// managementResource is the Management API indicator of a self-hosted tenant.
const managementResource = "https://default.logto.app/api"

const (
	webAppName    = "Golan Web"
	mobileAppName = "Golan Mobile"
	// MobileRedirect is the Tauri app's deep link (apps/mobile registers it).
	MobileRedirect = "id.golan.app://callback"
	googleFactory  = "google-universal"
)

// claimsScript puts the profile into access tokens so services never call
// Logto per request. Logto only sets primaryEmail after verifying it (Google
// returns verified emails), hence email_verified.
const claimsScript = `const getCustomJwtClaims = async ({ token, context }) => {
  const u = context.user || {};
  return {
    email: u.primaryEmail || '',
    email_verified: Boolean(u.primaryEmail),
    name: u.name || '',
    picture: u.avatar || '',
  };
};`

type Config struct {
	// BaseURL reaches Logto from where the job runs (e.g. http://logto:3001).
	BaseURL       string
	Endpoint      string // public issuer base, for printed redirect URIs
	M2MID, M2MKey string
	APIResource   string
	WebOrigin     string
	GoogleID      string
	GoogleSecret  string
	HTTP          *http.Client
	Out           io.Writer
}

type client struct {
	cfg   Config
	token string
}

// Run applies the configuration. It returns an error listing the manual
// steps left when it can't finish on its own.
func Run(ctx context.Context, cfg Config) error {
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 15 * time.Second}
	}
	if cfg.M2MID == "" || cfg.M2MKey == "" {
		return checklist(
			"Open the Logto admin console (LOGTO_ADMIN_ENDPOINT, default http://localhost:3002) and create the admin account.",
			"Applications → Create application → Machine-to-machine, name it \"Golan Bootstrap\".",
			"In that app: Roles → assign \"Logto Management API access\".",
			"Copy its App ID and App secret into .env as LOGTO_M2M_APP_ID and LOGTO_M2M_APP_SECRET.",
			"Run this job again: docker compose run --rm logto-bootstrap",
		)
	}
	c := &client{cfg: cfg}
	if err := c.login(ctx); err != nil {
		return fmt.Errorf("management API token (check LOGTO_M2M_APP_ID/SECRET and its Management API role): %w", err)
	}
	if err := c.ensureResource(ctx); err != nil {
		return err
	}
	web := map[string]any{"redirectUris": []string{strings.TrimRight(cfg.WebOrigin, "/") + "/callback"}, "postLogoutRedirectUris": []string{cfg.WebOrigin}}
	webID, webSecret, err := c.ensureApp(ctx, webAppName, "Traditional", web)
	if err != nil {
		return err
	}
	mob := map[string]any{"redirectUris": []string{MobileRedirect}, "postLogoutRedirectUris": []string{MobileRedirect}}
	mobileID, _, err := c.ensureApp(ctx, mobileAppName, "Native", mob)
	if err != nil {
		return err
	}
	if err := c.put(ctx, "/api/configs/jwt-customizer/access-token", map[string]any{"script": claimsScript, "blockIssuanceOnError": true}, nil); err != nil {
		return fmt.Errorf("access-token claims: %w", err)
	}
	fmt.Fprintf(cfg.Out, "LOGTO_APP_ID=%s\nLOGTO_MOBILE_APP_ID=%s\n", webID, mobileID)
	if webSecret != "" {
		// Printed once, when the app is created; Logto keeps it afterwards.
		fmt.Fprintf(cfg.Out, "LOGTO_APP_SECRET=%s\n# ^ shown only now: put it in .env (never commit it)\n", webSecret)
	}

	if cfg.GoogleID == "" || cfg.GoogleSecret == "" {
		return checklist(
			"Google Cloud Console → APIs & Services → Credentials → Create OAuth client ID (Web application).",
			"Put the client ID and secret into .env as GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET.",
			"Run this job again; it prints the redirect URI to register in Google.",
		)
	}
	connID, err := c.ensureGoogle(ctx)
	if err != nil {
		return err
	}
	// Google only: no passwords, no email codes, sign-up happens through Google.
	if err := c.patch(ctx, "/api/sign-in-exp", map[string]any{
		"signInMode":                   "SignInAndRegister",
		"signUp":                       map[string]any{"identifiers": []string{}, "password": false, "verify": false},
		"signIn":                       map[string]any{"methods": []any{}},
		"socialSignInConnectorTargets": []string{"google"},
	}); err != nil {
		return fmt.Errorf("sign-in experience: %w", err)
	}
	fmt.Fprintf(cfg.Out, "# Google OAuth client must list this authorized redirect URI:\n#   %s/callback/%s\n", strings.TrimRight(cfg.Endpoint, "/"), connID)
	fmt.Fprintln(cfg.Out, "# Logto bootstrap complete.")
	return nil
}

// ChecklistError carries the manual steps left.
type ChecklistError struct{ Steps []string }

func (e *ChecklistError) Error() string {
	var b strings.Builder
	b.WriteString("Logto needs manual steps that cannot be automated:\n")
	for i, s := range e.Steps {
		fmt.Fprintf(&b, "  %d. %s\n", i+1, s)
	}
	return b.String()
}

// DeleteUser removes one identity from Logto through the Management API.
func DeleteUser(ctx context.Context, cfg Config, sub string) error {
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 15 * time.Second}
	}
	c := &client{cfg: cfg}
	if err := c.login(ctx); err != nil {
		return err
	}
	return c.call(ctx, http.MethodDelete, "/api/users/"+url.PathEscape(sub), nil, nil)
}

func checklist(steps ...string) error { return &ChecklistError{steps} }

func (c *client) login(ctx context.Context) error {
	form := url.Values{"grant_type": {"client_credentials"}, "resource": {managementResource}, "scope": {"all"}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/oidc/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(url.QueryEscape(c.cfg.M2MID), url.QueryEscape(c.cfg.M2MKey))
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := c.do(req, &tok); err != nil {
		return err
	}
	c.token = tok.AccessToken
	return nil
}

func (c *client) do(req *http.Request, out any) error {
	resp, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s: %d %s", req.Method, req.URL.Path, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if out != nil && len(body) > 0 {
		return json.Unmarshal(body, out)
	}
	return nil
}

func (c *client) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.cfg.BaseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.do(req, out)
}

func (c *client) get(ctx context.Context, p string, out any) error {
	return c.call(ctx, http.MethodGet, p, nil, out)
}
func (c *client) post(ctx context.Context, p string, in, out any) error {
	return c.call(ctx, http.MethodPost, p, in, out)
}
func (c *client) put(ctx context.Context, p string, in, out any) error {
	return c.call(ctx, http.MethodPut, p, in, out)
}
func (c *client) patch(ctx context.Context, p string, in any) error {
	return c.call(ctx, http.MethodPatch, p, in, nil)
}

func (c *client) ensureResource(ctx context.Context) error {
	var list []struct{ ID, Indicator string }
	if err := c.get(ctx, "/api/resources?page_size=100", &list); err != nil {
		return err
	}
	for _, r := range list {
		if r.Indicator == c.cfg.APIResource {
			return nil
		}
	}
	return c.post(ctx, "/api/resources", map[string]any{"name": "Golan API", "indicator": c.cfg.APIResource, "accessTokenTtl": 3600}, nil)
}

// ensureApp returns the app id, and the secret only when it was just created.
func (c *client) ensureApp(ctx context.Context, name, typ string, oidc map[string]any) (string, string, error) {
	var list []struct{ ID, Name, Type string }
	if err := c.get(ctx, "/api/applications?page_size=100&types="+typ, &list); err != nil {
		return "", "", err
	}
	for _, a := range list {
		if a.Name == name {
			// Keep redirect URIs in step with WEB_ORIGIN.
			return a.ID, "", c.patch(ctx, "/api/applications/"+a.ID, map[string]any{"oidcClientMetadata": oidc})
		}
	}
	var created struct{ ID, Secret string }
	err := c.post(ctx, "/api/applications", map[string]any{"name": name, "type": typ, "oidcClientMetadata": oidc}, &created)
	return created.ID, created.Secret, err
}

func (c *client) ensureGoogle(ctx context.Context) (string, error) {
	cfg := map[string]any{"clientId": c.cfg.GoogleID, "clientSecret": c.cfg.GoogleSecret, "scope": "openid profile email"}
	var list []struct{ ID, ConnectorID string }
	if err := c.get(ctx, "/api/connectors", &list); err != nil {
		return "", err
	}
	for _, k := range list {
		if k.ConnectorID == googleFactory {
			return k.ID, c.patch(ctx, "/api/connectors/"+k.ID, map[string]any{"config": cfg})
		}
	}
	var created struct{ ID string }
	err := c.post(ctx, "/api/connectors", map[string]any{"connectorId": googleFactory, "config": cfg}, &created)
	return created.ID, err
}
