//go:build e2e

// End-to-end flow against a running stack (spec §8a "required test"):
// super admin → organizer creates and publishes an event → a free ticket and
// a paid QRIS ticket are bought → tickets, oversell guard and ledger check out.
//
// It runs inside the compose network and talks to the services' gRPC ports
// with the identity header Envoy would forward after verifying a Logto JWT.
// Google sign-in itself can't be automated, so `make e2e` stands in for it:
//
//	make e2e   # = sign in (TestSignIn) → grant-superadmin → TestFlow
//
// Envoy is still exercised for the public read and the Midtrans webhook, which
// is the real path a payment takes (fake-midtrans → Envoy → payment-svc).
package e2e

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/UnknowUser0/golan-event/gen/go/golan/common/v1"
	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	ledgerv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ledger/v1"
	mediav1 "github.com/UnknowUser0/golan-event/gen/go/golan/media/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	ticketv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ticket/v1"
	userv1 "github.com/UnknowUser0/golan-event/gen/go/golan/user/v1"
	"github.com/UnknowUser0/golan-event/pkg/auth"
)

// Fixed identities, so a second run reuses the same accounts.
var (
	admin = auth.Claims{Sub: "e2e-admin", Email: "admin@e2e.golan.test", EmailVerified: true, Name: "E2E Admin"}
	owner = auth.Claims{Sub: "e2e-owner", Email: "owner@e2e.golan.test", EmailVerified: true, Name: "E2E Organizer"}
	buyer = auth.Claims{Sub: "e2e-buyer", Email: "buyer@e2e.golan.test", EmailVerified: true, Name: "E2E Buyer"}
	other = auth.Claims{Sub: "e2e-other", Email: "other@e2e.golan.test", EmailVerified: true, Name: "E2E Other"}
)

func env(t *testing.T, k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	if def == "" {
		t.Fatalf("%s is required", k)
	}
	return def
}

func dial(t *testing.T, addr string) *grpc.ClientConn {
	c, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

// base bounds every call: the whole run must finish within it.
var base context.Context

func TestMain(m *testing.M) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	base = ctx
	code := m.Run()
	cancel()
	os.Exit(code)
}

func as(c auth.Claims) context.Context {
	return metadata.AppendToOutgoingContext(base, auth.Header, auth.Encode(c))
}

// eventually retries f until it returns nil or the deadline passes: Kafka
// and job hops make issuance and bookings asynchronous.
func eventually(t *testing.T, what string, f func() error) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		err := f()
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: %v", what, err)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// TestSignIn creates the accounts, as a first Google login would.
func TestSignIn(t *testing.T) {
	users := userv1.NewUserServiceClient(dial(t, env(t, "USER_SVC_ADDR", "user-svc:9000")))
	for _, c := range []auth.Claims{admin, owner, buyer, other} {
		if _, err := users.GetMe(as(c), &userv1.GetMeRequest{}); err != nil {
			t.Fatalf("sign in %s: %v", c.Email, err)
		}
	}
}

func TestFlow(t *testing.T) {
	users := userv1.NewUserServiceClient(dial(t, env(t, "USER_SVC_ADDR", "user-svc:9000")))
	orgs := orgv1.NewOrganizerServiceClient(dial(t, env(t, "ORGANIZER_SVC_ADDR", "organizer-svc:9000")))
	events := eventv1.NewEventServiceClient(dial(t, env(t, "EVENT_SVC_ADDR", "event-svc:9000")))
	media := mediav1.NewMediaServiceClient(dial(t, env(t, "MEDIA_SVC_ADDR", "media-svc:9000")))
	orders := orderv1.NewOrderServiceClient(dial(t, env(t, "ORDER_SVC_ADDR", "order-svc:9000")))
	tickets := ticketv1.NewTicketServiceClient(dial(t, env(t, "TICKET_SVC_ADDR", "ticket-svc:9000")))
	ledger := ledgerv1.NewLedgerServiceClient(dial(t, env(t, "LEDGER_SVC_ADDR", "ledger-svc:9000")))
	gateway := env(t, "E2E_GATEWAY_URL", "http://envoy:8080")
	midtrans := env(t, "E2E_FAKE_MIDTRANS_URL", "http://fake-midtrans:8080")

	// 1. The super admin exists (granted by `make e2e` after TestSignIn).
	me, err := users.GetMe(as(admin), &userv1.GetMeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	sa, err := users.IsSuperAdmin(as(admin), &userv1.IsSuperAdminRequest{UserId: me.GetUser().GetId()})
	if err != nil || !sa.GetSuperAdmin() {
		t.Fatalf("admin is not a super admin (%v): run `user-svc grant-superadmin --email %s`", err, admin.Email)
	}

	// 2. An organizer gets KYC-approved so it may sell paid tickets.
	run := time.Now().Unix()
	o, err := orgs.CreateOrganization(as(owner), &orgv1.CreateOrganizationRequest{Name: "E2E Organizer", Slug: fmt.Sprintf("e2e-%d", run)})
	if err != nil {
		t.Fatal(err)
	}
	orgID := o.GetOrganization().GetId()
	doc := uploadPDF(t, media)
	if _, err := orgs.SubmitKyc(as(owner), &orgv1.SubmitKycRequest{OrganizationId: orgID, LegalName: "PT E2E Golan", DocumentMediaId: doc}); err != nil {
		t.Fatal(err)
	}
	if _, err := orgs.ReviewKyc(as(admin), &orgv1.ReviewKycRequest{OrganizationId: orgID, Approve: true}); err != nil {
		t.Fatal(err)
	}

	// 3. An event with a free tier and a paid tier of 2 seats is published.
	now := time.Now()
	start, end := now.Add(48*time.Hour), now.Add(51*time.Hour)
	ev, err := events.CreateEvent(as(owner), &eventv1.CreateEventRequest{OrganizationId: orgID, Event: &eventv1.Event{
		Title: "E2E Konser", Summary: "e2e", Category: "music", Timezone: "Asia/Jakarta",
		StartsAt: timestamppb.New(start), EndsAt: timestamppb.New(end),
		Venue: &eventv1.Venue{Name: "GBK", City: "Jakarta"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	eventID := ev.GetEvent().GetId()
	tier := func(name string, idr int64, quota int32) string {
		r, err := events.UpsertTier(as(owner), &eventv1.UpsertTierRequest{EventId: eventID, Tier: &eventv1.Tier{
			Name: name, Price: &commonv1.Money{Idr: idr}, Quota: quota,
			SaleStartsAt: timestamppb.New(now.Add(-time.Minute)), SaleEndsAt: timestamppb.New(start),
		}})
		if err != nil {
			t.Fatal(err)
		}
		return r.GetTier().GetId()
	}
	free, paid := tier("Gratis", 0, 5), tier("Reguler", 50_000, 2)
	if _, err := events.PublishEvent(as(owner), &eventv1.PublishEventRequest{Id: eventID}); err != nil {
		t.Fatal(err)
	}
	if code := httpStatus(t, http.MethodGet, gateway+"/api/public/v1/events/"+eventID); code != 200 {
		t.Fatalf("public event page through Envoy: %d", code)
	}

	// 4. A free ticket is issued at once.
	fo, err := orders.CreateOrder(as(buyer), &orderv1.CreateOrderRequest{TierId: free, Quantity: 1, IdempotencyKey: uuid.NewString()})
	if err != nil {
		t.Fatal(err)
	}
	if fo.GetOrder().GetStatus() != orderv1.OrderStatus_ORDER_STATUS_ISSUED {
		t.Fatalf("free order: %v", fo.GetOrder().GetStatus())
	}

	// 5. A paid ticket: QRIS, paid in the simulator, webhook through Envoy.
	key := uuid.NewString()
	po, err := orders.CreateOrder(as(buyer), &orderv1.CreateOrderRequest{TierId: paid, Quantity: 1, IdempotencyKey: key})
	if err != nil {
		t.Fatal(err)
	}
	ord := po.GetOrder()
	if ord.GetStatus() != orderv1.OrderStatus_ORDER_STATUS_PENDING_PAYMENT || ord.GetCharge().GetQrString() == "" {
		t.Fatalf("paid order: %v, qr %q", ord.GetStatus(), ord.GetCharge().GetQrString())
	}
	if ord.GetTotal().GetIdr() != 50_000 {
		t.Fatalf("buyer pays %d, want 50000 (no surcharge)", ord.GetTotal().GetIdr())
	}
	// A double-tapped "Pay" returns the same order.
	if again, err := orders.CreateOrder(as(buyer), &orderv1.CreateOrderRequest{TierId: paid, Quantity: 1, IdempotencyKey: key}); err != nil || again.GetOrder().GetId() != ord.GetId() {
		t.Fatalf("retry made a new order: %v", err)
	}
	if code := httpStatus(t, http.MethodPost, midtrans+"/_sim/pay/"+ord.GetId()); code/100 != 2 {
		t.Fatalf("simulated payment: %d", code)
	}
	// Midtrans retries notifications; a duplicate must change nothing.
	httpStatus(t, http.MethodPost, midtrans+"/_sim/notify/"+ord.GetId())
	eventually(t, "paid order issued", func() error {
		g, err := orders.GetOrder(as(buyer), &orderv1.GetOrderRequest{Id: ord.GetId()})
		if err != nil {
			return err
		}
		if g.GetOrder().GetStatus() != orderv1.OrderStatus_ORDER_STATUS_ISSUED {
			return fmt.Errorf("status %v", g.GetOrder().GetStatus())
		}
		return nil
	})

	// 6. Both tickets reach the buyer's wallet.
	eventually(t, "tickets issued", func() error {
		l, err := tickets.ListMyTickets(as(buyer), &ticketv1.ListMyTicketsRequest{})
		if err != nil {
			return err
		}
		n := 0
		for _, tk := range l.GetTickets() {
			if tk.GetEventId() == eventID && tk.GetStatus() == ticketv1.TicketStatus_TICKET_STATUS_VALID {
				n++
			}
		}
		if n != 2 {
			return fmt.Errorf("%d tickets, want 2", n)
		}
		return nil
	})

	// 7. One paid seat is left: asking for two is refused, never oversold.
	_, err = orders.CreateOrder(as(other), &orderv1.CreateOrderRequest{TierId: paid, Quantity: 2, IdempotencyKey: uuid.NewString()})
	if status.Code(err) != codes.ResourceExhausted {
		t.Fatalf("oversell guard: got %v, want ResourceExhausted", err)
	}

	// 8. The organizer's books: 50.000 sold minus the platform fee, pending.
	eventually(t, "ledger booking", func() error {
		b, err := ledger.GetBalance(as(owner), &ledgerv1.GetBalanceRequest{OrganizationId: orgID})
		if err != nil {
			return err
		}
		if p := b.GetPending().GetIdr(); p <= 0 || p > 50_000 || p != 50_000-ord.GetPlatformFee().GetIdr() {
			return fmt.Errorf("pending %d, fee %d", p, ord.GetPlatformFee().GetIdr())
		}
		return nil
	})
}

// uploadPDF stores a tiny PDF as a private document and waits for the scan.
func uploadPDF(t *testing.T, media mediav1.MediaServiceClient) string {
	pdf := []byte("%PDF-1.4\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF")
	cu, err := media.CreateUpload(as(owner), &mediav1.CreateUploadRequest{Purpose: mediav1.Purpose_PURPOSE_PRIVATE_DOCUMENT, ContentType: "application/pdf", SizeBytes: int64(len(pdf))})
	if err != nil {
		t.Fatal(err)
	}
	// The presigned URL names the browser-facing S3 host; inside the network
	// we dial the container but keep the signed Host header.
	u, err := url.Parse(cu.GetUploadUrl())
	if err != nil {
		t.Fatal(err)
	}
	signedHost := u.Host
	if in := os.Getenv("E2E_S3_INTERNAL_HOST"); in != "" {
		u.Host = in
	}
	req, _ := http.NewRequest(http.MethodPut, u.String(), bytes.NewReader(pdf))
	req.Host = signedHost
	req.Header.Set("Content-Type", "application/pdf")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode/100 != 2 {
		t.Fatalf("upload: %d", res.StatusCode)
	}
	id := cu.GetMedia().GetId()
	if _, err := media.CompleteUpload(as(owner), &mediav1.CompleteUploadRequest{Id: id}); err != nil {
		t.Fatal(err)
	}
	eventually(t, "document scanned", func() error {
		m, err := media.GetMedia(as(owner), &mediav1.GetMediaRequest{Id: id})
		if err != nil {
			return err
		}
		if m.GetMedia().GetStatus() != mediav1.Status_STATUS_READY {
			return fmt.Errorf("status %v", m.GetMedia().GetStatus())
		}
		return nil
	})
	return id
}

func httpStatus(t *testing.T, method, u string) int {
	req, _ := http.NewRequest(method, u, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}
