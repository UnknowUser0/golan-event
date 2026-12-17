package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Endpoint is a dependency reached over HTTP: Meilisearch, Qdrant or the
// embedding API. Each takes its key in a different header.
type Endpoint struct {
	URL       string
	Key       string
	keyHeader string // "Authorization" (Bearer) or Qdrant's "api-key"
}

func Meili(url, key string) Endpoint  { return Endpoint{url, key, "Authorization"} }
func Qdrant(url, key string) Endpoint { return Endpoint{url, key, "api-key"} }
func Embed(url, key string) Endpoint  { return Endpoint{url, key, "Authorization"} }

// HTTPError keeps the status so callers can treat 404 as "not there".
type HTTPError struct {
	Status int
	Body   string
}

func (e *HTTPError) Error() string { return fmt.Sprintf("HTTP %d: %s", e.Status, e.Body) }

func notFound(err error) bool {
	he, ok := err.(*HTTPError)
	return ok && he.Status == http.StatusNotFound
}

// call sends JSON and decodes JSON. A non-2xx answer is an *HTTPError.
func call(ctx context.Context, hc *http.Client, ep Endpoint, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, ep.URL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if ep.Key != "" {
		v := ep.Key
		if ep.keyHeader == "Authorization" {
			v = "Bearer " + v
		}
		req.Header.Set(ep.keyHeader, v)
	}
	res, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return &HTTPError{res.StatusCode, string(b)}
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, res.Body)
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}
