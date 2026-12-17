package payout

import (
	"testing"
	"time"
)

func TestNextPayout(t *testing.T) {
	jkt, _ := time.LoadLocation("Asia/Jakarta")
	p := Policy{Day: 5, Cutoff: "10:00", TZ: "Asia/Jakarta", Shift: true}
	cases := []struct {
		name   string
		now    time.Time
		closed bool
		period string
		at     time.Time
	}{
		{"before cutoff", time.Date(2027, 1, 5, 9, 59, 0, 0, jkt), false, "2027-01", time.Date(2027, 1, 5, 10, 0, 0, 0, jkt)},
		{"at cutoff rolls over", time.Date(2027, 1, 5, 10, 0, 0, 0, jkt), false, "2027-02", time.Date(2027, 2, 5, 10, 0, 0, 0, jkt)},
		{"batch already built", time.Date(2027, 1, 2, 8, 0, 0, 0, jkt), true, "2027-02", time.Date(2027, 2, 5, 10, 0, 0, 0, jkt)},
		// 5 June 2027 is a Saturday: paid Monday the 7th.
		{"weekend shifts", time.Date(2027, 6, 1, 0, 0, 0, 0, jkt), false, "2027-06", time.Date(2027, 6, 7, 10, 0, 0, 0, jkt)},
		{"december wraps", time.Date(2027, 12, 20, 0, 0, 0, 0, jkt), false, "2028-01", time.Date(2028, 1, 5, 10, 0, 0, 0, jkt)},
		// 04:00 UTC on the 5th is 11:00 WIB: past the cutoff in Jakarta.
		{"timezone decides", time.Date(2027, 1, 5, 4, 0, 0, 0, time.UTC), false, "2027-02", time.Date(2027, 2, 5, 10, 0, 0, 0, jkt)},
	}
	for _, c := range cases {
		period, at, err := p.Next(c.now, c.closed)
		if err != nil || period != c.period || !at.Equal(c.at) {
			t.Errorf("%s: got %s %v %v, want %s %v", c.name, period, at, err, c.period, c.at)
		}
	}
	noShift := p
	noShift.Shift = false
	if _, at, _ := noShift.Next(time.Date(2027, 6, 1, 0, 0, 0, 0, jkt), false); at.Day() != 5 {
		t.Errorf("without shift the payout stays on the 5th, got %v", at)
	}
}
