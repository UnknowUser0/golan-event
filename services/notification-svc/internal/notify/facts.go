package notify

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"
	_ "time/tzdata" // event time zones, whatever the base image ships

	eventv1 "github.com/UnknowUser0/golan-event/gen/go/golan/event/v1"
	notificationv1 "github.com/UnknowUser0/golan-event/gen/go/golan/notification/v1"
	orderv1 "github.com/UnknowUser0/golan-event/gen/go/golan/order/v1"
	ticketv1 "github.com/UnknowUser0/golan-event/gen/go/golan/ticket/v1"
	"github.com/UnknowUser0/golan-event/pkg/kafka"
)

// SubjectSend is the NATS subject of SendJob.
const SubjectSend = "jobs.notify.send"

// MaxAge: facts older than this are not notified. It keeps a first deploy
// (or a rebuilt consumer group, which starts at the beginning) from
// emailing everyone about last year's orders.
// ponytail: also drops mail after a >24 h outage of this service — alert
// on consumer lag before that happens.
const MaxAge = 24 * time.Hour

// Facts turns Kafka facts into SendJobs ("tolong kerjakan" goes to NATS,
// spec §2): the Kafka handler stays fast and Novu outages retry per job.
type Facts struct {
	Events    eventv1.EventServiceClient
	Enqueue   func(ctx context.Context, id string, j *notificationv1.SendJob) error
	WebOrigin string // links in emails, e.g. https://golan.id
	Now       func() time.Time
}

// Handle consumes order.events, ticket.events and event.events (reminders).
func (f *Facts) Handle(ctx context.Context, r *kgo.Record) error {
	if f.Now().Sub(r.Timestamp) > MaxAge {
		return nil
	}
	var j *notificationv1.SendJob
	var err error
	switch kafka.TypeOf(r) {
	case string(proto.MessageName(&orderv1.OrderIssued{})):
		var ev orderv1.OrderIssued
		if proto.Unmarshal(r.Value, &ev) != nil {
			slog.Error("notify: undecodable OrderIssued skipped")
			return nil
		}
		j, err = f.issued(ctx, &ev)
	case string(proto.MessageName(&orderv1.OrderRefunded{})):
		var ev orderv1.OrderRefunded
		if proto.Unmarshal(r.Value, &ev) != nil {
			slog.Error("notify: undecodable OrderRefunded skipped")
			return nil
		}
		j, err = f.refunded(&ev)
	case string(proto.MessageName(&eventv1.EventReminder{})):
		var ev eventv1.EventReminder
		if proto.Unmarshal(r.Value, &ev) != nil {
			slog.Error("notify: undecodable EventReminder skipped")
			return nil
		}
		j, err = f.reminder(ctx, &ev)
	case string(proto.MessageName(&ticketv1.TicketChanged{})):
		var ev ticketv1.TicketChanged
		if proto.Unmarshal(r.Value, &ev) != nil {
			slog.Error("notify: undecodable TicketChanged skipped")
			return nil
		}
		j, err = f.transfer(ctx, &ev)
	}
	if err != nil || j == nil {
		return err
	}
	return f.Enqueue(ctx, j.GetTransactionId(), j)
}

func (f *Facts) issued(ctx context.Context, ev *orderv1.OrderIssued) (*notificationv1.SendJob, error) {
	when, err := f.when(ctx, ev.GetEventId())
	if err != nil {
		return nil, err
	}
	return job("order-issued", "order-issued-"+ev.GetOrderId(), ev.GetUserId(), ev.GetBuyerEmail(), ev.GetBuyerName(), map[string]any{
		"eventTitle": ev.GetEventTitle(), "tierName": ev.GetTierName(), "quantity": float64(ev.GetQuantity()),
		"total": price(ev.GetTotal().GetIdr()), "when": when, "ticketsUrl": f.WebOrigin + "/tiket",
	})
}

func (f *Facts) refunded(ev *orderv1.OrderRefunded) (*notificationv1.SendJob, error) {
	if ev.GetBuyerEmail() == "" { // written before the field existed
		return nil, nil
	}
	return job("order-refunded", "order-refunded-"+ev.GetOrderId(), ev.GetUserId(), ev.GetBuyerEmail(), ev.GetBuyerName(), map[string]any{
		"eventTitle": ev.GetEventTitle(), "total": rupiah(ev.GetTotal().GetIdr()), "orderUrl": f.WebOrigin + "/pesanan/" + ev.GetOrderId(),
	})
}

// reminder turns "someone saved this event" into the mail and push text.
func (f *Facts) reminder(ctx context.Context, ev *eventv1.EventReminder) (*notificationv1.SendJob, error) {
	if ev.GetEmail() == "" {
		return nil, nil
	}
	res, err := f.Events.GetEvent(ctx, &eventv1.GetEventRequest{Id: ev.GetEventId()})
	if status.Code(err) == codes.NotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	when := formatWhen(ev.GetAt().AsTime(), res.GetEvent().GetTimezone())
	var headline, detail string
	switch ev.GetKind() {
	case "war_soon":
		headline, detail = "Penjualan tiket dibuka sebentar lagi", "Tiket mulai dijual "+when+". Masuk lebih awal supaya dapat tempat di antrean."
	case "low_stock":
		headline, detail = "Tiket hampir habis", "Tiketnya tinggal sedikit. Amankan sebelum kehabisan."
	case "day_before":
		headline, detail = "Acara dimulai kurang dari 24 jam lagi", "Mulai "+when+"."
	default:
		return nil, nil
	}
	return job("event-reminder", "event-reminder-"+ev.GetKind()+"-"+ev.GetEventId()+"-"+ev.GetUserId(), ev.GetUserId(), ev.GetEmail(), ev.GetName(), map[string]any{
		"eventTitle": ev.GetEventTitle(), "headline": headline, "detail": detail, "eventUrl": f.WebOrigin + "/acara/" + ev.GetEventId(),
	})
}

func (f *Facts) transfer(ctx context.Context, ev *ticketv1.TicketChanged) (*notificationv1.SendJob, error) {
	to := ev.GetTransferToEmail()
	if ev.GetStatus() != ticketv1.TicketStatus_TICKET_STATUS_TRANSFER_PENDING || to == "" {
		return nil, nil
	}
	when, err := f.when(ctx, ev.GetEventId())
	if err != nil {
		return nil, err
	}
	// version makes each transfer its own mail: cancel and resend notifies again.
	return job("ticket-transfer", fmt.Sprintf("ticket-transfer-%s-%d", ev.GetTicketId(), ev.GetVersion()), "email:"+to, to, "", map[string]any{
		"eventTitle": ev.GetEventTitle(), "tierName": ev.GetTierName(), "fromName": ev.GetHolderName(), "when": when,
		"acceptUrl": f.WebOrigin + "/tiket",
	})
}

func job(workflow, tx, subscriber, email, name string, payload map[string]any) (*notificationv1.SendJob, error) {
	p, err := structpb.NewStruct(payload)
	if err != nil {
		return nil, err
	}
	first, _, _ := strings.Cut(strings.TrimSpace(name), " ")
	return &notificationv1.SendJob{WorkflowId: workflow, SubscriberId: subscriber, Email: email, FirstName: first, Payload: p, TransactionId: tx}, nil
}

// when reads the event's start in its own time zone ("Sabtu, 20 Desember
// 2026, 19.00 WIB"). A gone event (NotFound) still gets its mail, undated.
func (f *Facts) when(ctx context.Context, id string) (string, error) {
	res, err := f.Events.GetEvent(ctx, &eventv1.GetEventRequest{Id: id})
	if status.Code(err) == codes.NotFound {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return formatWhen(res.GetEvent().GetStartsAt().AsTime(), res.GetEvent().GetTimezone()), nil
}

var (
	days   = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	months = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"}
)

func formatWhen(t time.Time, tz string) string {
	loc, err := time.LoadLocation(tz)
	if err != nil || tz == "" {
		loc, _ = time.LoadLocation("Asia/Jakarta")
	}
	t = t.In(loc)
	return fmt.Sprintf("%s, %d %s %d, %02d.%02d %s", days[t.Weekday()], t.Day(), months[t.Month()-1], t.Year(), t.Hour(), t.Minute(), t.Format("MST"))
}

// price is what a buyer reads: free orders say so.
func price(idr int64) string {
	if idr == 0 {
		return "Gratis"
	}
	return rupiah(idr)
}

// rupiah formats like Intl id-ID: Rp150.000.
func rupiah(idr int64) string {
	s := strconv.FormatInt(max(idr, -idr), 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if idr < 0 {
		return "-Rp" + b.String()
	}
	return "Rp" + b.String()
}
