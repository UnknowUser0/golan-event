// Package notify turns Golan facts into Novu notifications (spec §4, §8a).
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	notificationv1 "github.com/UnknowUser0/golan-event/gen/go/golan/notification/v1"
	"github.com/UnknowUser0/golan-event/pkg/jobs"
)

// Novu is a client for the few Novu API calls Golan needs.
type Novu struct {
	URL  string // e.g. http://novu-api:3000 or https://api.novu.co
	Key  string // the environment's secret key
	HTTP *http.Client
}

// HTTPError is a non-2xx answer from Novu.
type HTTPError struct {
	Status int
	Body   string
}

func (e *HTTPError) Error() string { return fmt.Sprintf("novu: HTTP %d: %s", e.Status, e.Body) }

func httpStatus(err error) int {
	var he *HTTPError
	if errors.As(err, &he) {
		return he.Status
	}
	return 0
}

func (n *Novu) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, n.URL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "ApiKey "+n.Key)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := n.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode/100 != 2 {
		if len(b) > 500 {
			b = b[:500]
		}
		return &HTTPError{Status: res.StatusCode, Body: string(b)}
	}
	if out == nil || len(b) == 0 {
		return nil
	}
	return json.Unmarshal(unwrap(b), out)
}

// unwrap strips Novu's {"data": ...} envelope; some endpoints and versions
// answer bare, so both shapes are accepted.
func unwrap(b []byte) []byte {
	var env map[string]json.RawMessage
	if json.Unmarshal(b, &env) == nil {
		if d, ok := env["data"]; ok && len(env) <= 2 { // data (+ maybe a meta key)
			return d
		}
	}
	return b
}

// Send triggers one workflow for one recipient. It is the NATS job handler:
// network errors, 429 and 5xx retry; other 4xx can't succeed on retry and
// drop the job (logged). A 409 means Novu already has this transaction id,
// i.e. an earlier delivery of the job got through.
func (n *Novu) Send(ctx context.Context, j *notificationv1.SendJob) error {
	to := map[string]string{"subscriberId": j.GetSubscriberId()}
	if j.GetEmail() != "" {
		to["email"] = j.GetEmail()
	}
	if j.GetFirstName() != "" {
		to["firstName"] = j.GetFirstName()
	}
	err := n.call(ctx, http.MethodPost, "/v1/events/trigger", map[string]any{
		"name": j.GetWorkflowId(), "to": to, "payload": j.GetPayload().AsMap(), "transactionId": j.GetTransactionId(),
	}, nil)
	switch st := httpStatus(err); {
	case err == nil, st == http.StatusConflict:
		return nil
	case st == http.StatusTooManyRequests || st >= 500 || st == 0:
		return err
	default:
		return fmt.Errorf("%w: workflow %s: %v", jobs.Permanent, j.GetWorkflowId(), err)
	}
}
