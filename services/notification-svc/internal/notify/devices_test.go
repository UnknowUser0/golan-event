package notify

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	notificationv1 "github.com/UnknowUser0/golan-event/gen/go/golan/notification/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
)

func tokens(f *Fake, sub, pid string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, c := range f.Subscribers[sub]["channels"].([]any) {
		ch := c.(map[string]any)
		if ch["providerId"] == pid {
			for _, t := range ch["credentials"].(map[string]any)["deviceTokens"].([]any) {
				out = append(out, t.(string))
			}
		}
	}
	return out
}

func TestPushDevices(t *testing.T) {
	f, n := fake(t)
	d := &Devices{Novu: n}
	ctx := auth.WithClaims(context.Background(), auth.Claims{Sub: "u1", Email: "a@example.com", EmailVerified: true, Name: "Ana Putri"})
	android := notificationv1.PushPlatform_PUSH_PLATFORM_ANDROID
	reg := func(p notificationv1.PushPlatform, tok string) error {
		_, err := d.RegisterPushDevice(ctx, &notificationv1.RegisterPushDeviceRequest{Platform: p, Token: tok})
		return err
	}

	if _, err := d.RegisterPushDevice(context.Background(), &notificationv1.RegisterPushDeviceRequest{Platform: android, Token: "x"}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("anonymous: %v", err)
	}
	if err := reg(notificationv1.PushPlatform_PUSH_PLATFORM_UNSPECIFIED, "x"); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("no platform: %v", err)
	}
	if err := reg(android, "  "); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("blank token: %v", err)
	}

	// Two phones and a re-register: both kept, no duplicate.
	for _, tok := range []string{"phone-a", "phone-b", "phone-a"} {
		if err := reg(android, tok); err != nil {
			t.Fatal(err)
		}
	}
	if got := tokens(f, "u1", "fcm"); !slices.Equal(got, []string{"phone-b", "phone-a"}) {
		t.Fatalf("fcm tokens %v", got)
	}
	if f.Subscribers["u1"]["email"] != "a@example.com" || f.Subscribers["u1"]["firstName"] != "Ana" {
		t.Fatalf("subscriber %v", f.Subscribers["u1"])
	}
	// iOS tokens go to APNs and leave the FCM list alone.
	if err := reg(notificationv1.PushPlatform_PUSH_PLATFORM_IOS, "ios-1"); err != nil {
		t.Fatal(err)
	}
	if got := tokens(f, "u1", "apns"); !slices.Equal(got, []string{"ios-1"}) || len(tokens(f, "u1", "fcm")) != 2 {
		t.Fatalf("apns %v fcm %v", got, tokens(f, "u1", "fcm"))
	}

	// Sign-out removes only that phone.
	if _, err := d.UnregisterPushDevice(ctx, &notificationv1.UnregisterPushDeviceRequest{Platform: android, Token: "phone-a"}); err != nil {
		t.Fatal(err)
	}
	if got := tokens(f, "u1", "fcm"); !slices.Equal(got, []string{"phone-b"}) {
		t.Fatalf("after unregister %v", got)
	}
	// Unregister for someone Novu never saw is a no-op.
	other := auth.WithClaims(context.Background(), auth.Claims{Sub: "u2"})
	if _, err := d.UnregisterPushDevice(other, &notificationv1.UnregisterPushDeviceRequest{Platform: android, Token: "t"}); err != nil {
		t.Fatalf("unknown subscriber: %v", err)
	}

	// The list is capped, dropping the oldest.
	for i := range MaxDevices + 3 {
		if err := reg(android, fmt.Sprint("t", i)); err != nil {
			t.Fatal(err)
		}
	}
	got := tokens(f, "u1", "fcm")
	if len(got) != MaxDevices || got[len(got)-1] != fmt.Sprint("t", MaxDevices+2) || slices.Contains(got, "phone-b") {
		t.Fatalf("capped list %v", got)
	}

	// Novu down: the app gets Unavailable, not Novu's body.
	bad := &Devices{Novu: &Novu{URL: n.URL, Key: "wrong", HTTP: n.HTTP}}
	if _, err := bad.RegisterPushDevice(ctx, &notificationv1.RegisterPushDeviceRequest{Platform: android, Token: "z"}); status.Code(err) != codes.Unavailable {
		t.Fatalf("novu refused: %v", err)
	}
}
