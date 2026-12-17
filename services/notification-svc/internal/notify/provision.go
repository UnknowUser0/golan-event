package notify

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
)

// Workflow definitions live in the repo (GitOps, spec §8a): edit the JSON,
// deploy, and notification-svc pushes them to Novu on start.
//
//go:embed workflows/*.json
var workflowFS embed.FS

// Workflows returns the repo's workflow definitions, keyed by workflowId.
func Workflows() (map[string]map[string]any, error) {
	out := map[string]map[string]any{}
	err := fs.WalkDir(workflowFS, "workflows", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := workflowFS.ReadFile(p)
		if err != nil {
			return err
		}
		var w map[string]any
		if err := json.Unmarshal(b, &w); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		id, _ := w["workflowId"].(string)
		if id == "" {
			return fmt.Errorf("%s: workflowId missing", p)
		}
		out[id] = w
		return nil
	})
	return out, err
}

// Integration is a delivery provider Novu should have, from our env.
type Integration struct {
	Identifier  string // stable key we upsert by
	Name        string
	ProviderID  string // e.g. nodemailer, fcm
	Channel     string // email, push
	Credentials map[string]any
}

// Provision makes Novu match the repo and env: workflows (update, create
// on 404, then sync to syncTo if set) and integrations (update by
// identifier, else create). Safe to run on every start.
func (n *Novu) Provision(ctx context.Context, integrations []Integration, syncTo string) error {
	wfs, err := Workflows()
	if err != nil {
		return err
	}
	for id, w := range wfs {
		body := map[string]any{}
		for k, v := range w {
			if k != "workflowId" { // update takes it only for code-first workflows
				body[k] = v
			}
		}
		path := "/v2/workflows/" + url.PathEscape(id)
		err := n.call(ctx, http.MethodPut, path, body, nil)
		if httpStatus(err) == http.StatusNotFound {
			err = n.call(ctx, http.MethodPost, "/v2/workflows", w, nil)
		}
		if err != nil {
			return fmt.Errorf("workflow %s: %w", id, err)
		}
		if syncTo != "" {
			if err := n.call(ctx, http.MethodPut, path+"/sync", map[string]string{"targetEnvironmentId": syncTo}, nil); err != nil {
				return fmt.Errorf("sync workflow %s: %w", id, err)
			}
		}
	}
	if len(integrations) == 0 {
		return nil
	}
	var existing []struct {
		ID         string `json:"_id"`
		Identifier string `json:"identifier"`
	}
	if err := n.call(ctx, http.MethodGet, "/v1/integrations", nil, &existing); err != nil {
		return fmt.Errorf("list integrations: %w", err)
	}
	for _, in := range integrations {
		body := map[string]any{"name": in.Name, "identifier": in.Identifier, "providerId": in.ProviderID,
			"channel": in.Channel, "credentials": in.Credentials, "active": true, "check": false}
		var err error
		found := ""
		for _, e := range existing {
			if e.Identifier == in.Identifier {
				found = e.ID
			}
		}
		if found != "" {
			err = n.call(ctx, http.MethodPut, "/v1/integrations/"+url.PathEscape(found), body, nil)
		} else {
			err = n.call(ctx, http.MethodPost, "/v1/integrations", body, nil)
		}
		if err != nil {
			return fmt.Errorf("integration %s: %w", in.Identifier, err)
		}
		// ponytail: not marked primary — if the environment already has
		// another email or push provider, pick ours as primary in Novu once.
		slog.Info("novu integration provisioned", "identifier", in.Identifier, "provider", in.ProviderID)
	}
	return nil
}
