package notify

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	notificationv1 "github.com/UnknowUser0/golan-event/gen/go/golan/notification/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
)

// MaxDevices caps the tokens kept per subscriber and provider. Tokens of
// uninstalled apps are never reported back to us, so without a cap the list
// only grows.
const MaxDevices = 10

// Devices serves NotificationService: it keeps the signed-in user's push
// tokens on their Novu subscriber (the same id Send uses: the Logto sub).
type Devices struct {
	notificationv1.UnimplementedNotificationServiceServer
	Novu *Novu
}

func provider(p notificationv1.PushPlatform) (string, error) {
	switch p {
	case notificationv1.PushPlatform_PUSH_PLATFORM_ANDROID:
		return "fcm", nil
	case notificationv1.PushPlatform_PUSH_PLATFORM_IOS:
		return "apns", nil
	}
	return "", status.Error(codes.InvalidArgument, "platform must be android or ios")
}

func checkToken(t string) (string, error) {
	t = strings.TrimSpace(t)
	if t == "" || len(t) > 4096 {
		return "", status.Error(codes.InvalidArgument, "token is required (at most 4096 characters)")
	}
	return t, nil
}

func (d *Devices) RegisterPushDevice(ctx context.Context, req *notificationv1.RegisterPushDeviceRequest) (*notificationv1.RegisterPushDeviceResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	pid, err := provider(req.GetPlatform())
	if err != nil {
		return nil, err
	}
	tok, err := checkToken(req.GetToken())
	if err != nil {
		return nil, err
	}
	// Create or update the subscriber first: credentials can't be set on
	// one Novu hasn't seen, and a buyer may install the app before buying.
	sub := map[string]any{"subscriberId": c.Sub}
	if c.Email != "" && c.EmailVerified {
		sub["email"] = c.Email
	}
	if f, _, _ := strings.Cut(c.Name, " "); f != "" {
		sub["firstName"] = f
	}
	if err := d.Novu.call(ctx, http.MethodPost, "/v1/subscribers", sub, nil); err != nil {
		return nil, unavailable(err)
	}
	err = d.update(ctx, c.Sub, pid, func(ts []string) []string {
		ts = slices.DeleteFunc(ts, func(s string) bool { return s == tok })
		ts = append(ts, tok) // newest last, so the cap drops the oldest
		return ts[max(0, len(ts)-MaxDevices):]
	})
	return &notificationv1.RegisterPushDeviceResponse{}, err
}

func (d *Devices) UnregisterPushDevice(ctx context.Context, req *notificationv1.UnregisterPushDeviceRequest) (*notificationv1.UnregisterPushDeviceResponse, error) {
	c, err := auth.Require(ctx)
	if err != nil {
		return nil, err
	}
	pid, err := provider(req.GetPlatform())
	if err != nil {
		return nil, err
	}
	tok, err := checkToken(req.GetToken())
	if err != nil {
		return nil, err
	}
	err = d.update(ctx, c.Sub, pid, func(ts []string) []string {
		return slices.DeleteFunc(ts, func(s string) bool { return s == tok })
	})
	if status.Code(err) == codes.NotFound {
		err = nil // never registered: nothing to remove
	}
	return &notificationv1.UnregisterPushDeviceResponse{}, err
}

// update reads the subscriber's tokens for one provider, applies fn and
// writes the list back. Novu's PUT replaces the list, so this keeps the
// other devices.
// ponytail: read-modify-write, two devices registering in the same instant
// can drop one token until that app registers again on its next start —
// move tokens into our own table if that ever shows up.
func (d *Devices) update(ctx context.Context, subscriber, pid string, fn func([]string) []string) error {
	var s struct {
		Channels []struct {
			ProviderID  string `json:"providerId"`
			Credentials struct {
				DeviceTokens []string `json:"deviceTokens"`
			} `json:"credentials"`
		} `json:"channels"`
	}
	path := "/v1/subscribers/" + url.PathEscape(subscriber)
	if err := d.Novu.call(ctx, http.MethodGet, path, nil, &s); err != nil {
		if httpStatus(err) == http.StatusNotFound {
			return status.Error(codes.NotFound, "subscriber not found")
		}
		return unavailable(err)
	}
	var tokens []string
	for _, ch := range s.Channels {
		if ch.ProviderID == pid {
			tokens = append(tokens, ch.Credentials.DeviceTokens...)
		}
	}
	tokens = fn(tokens)
	if tokens == nil {
		tokens = []string{}
	}
	err := d.Novu.call(ctx, http.MethodPut, path+"/credentials",
		map[string]any{"providerId": pid, "credentials": map[string]any{"deviceTokens": tokens}}, nil)
	return unavailable(err)
}

// unavailable hides Novu's answer from the app (it may echo our key's
// environment) and tells it to try again later.
func unavailable(err error) error {
	if err == nil {
		return nil
	}
	slog.Warn("novu push registration failed", "err", err)
	return status.Errorf(codes.Unavailable, "push registration is unavailable right now")
}
