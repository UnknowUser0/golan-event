package payout

import (
	"fmt"
	"time"
)

// Policy is one row of payout_policies: the organizer's override, else the
// platform default.
type Policy struct {
	OrgID     string // empty for the default
	Day       int
	Cutoff    string // "HH:MM"
	TZ        string
	HoldDays  int
	Min       int64
	Shift     bool
	UpdatedAt time.Time
	UpdatedBy string
}

// Period names the month a batch belongs to.
func Period(y int, m time.Month) string { return fmt.Sprintf("%04d-%02d", y, int(m)) }

// PayoutAt is when the period (y, m) closes: its payout date at the cutoff
// time, moved past a weekend when the policy says so. Requests made before
// it are paid in that period.
//
// ponytail: business days skip Saturday and Sunday only, not Indonesian
// public holidays — add a holidays table the admin edits if a payout landing
// on a holiday is a problem (the bank then settles on the next working day).
func (p Policy) PayoutAt(y int, m time.Month) (time.Time, error) {
	loc, err := time.LoadLocation(p.TZ)
	if err != nil {
		return time.Time{}, err
	}
	var h, mi int
	if _, err := fmt.Sscanf(p.Cutoff, "%d:%d", &h, &mi); err != nil {
		return time.Time{}, fmt.Errorf("bad cutoff %q", p.Cutoff)
	}
	d := time.Date(y, m, p.Day, h, mi, 0, 0, loc)
	for p.Shift && (d.Weekday() == time.Saturday || d.Weekday() == time.Sunday) {
		d = d.AddDate(0, 0, 1)
	}
	return d, nil
}

// Next is the period, and its closing moment, that pays a request made at
// now. closed reports that this month's batch was already built, so the
// request waits for next month.
func (p Policy) Next(now time.Time, closed bool) (string, time.Time, error) {
	loc, err := time.LoadLocation(p.TZ)
	if err != nil {
		return "", time.Time{}, err
	}
	local := now.In(loc)
	y, m := local.Year(), local.Month()
	at, err := p.PayoutAt(y, m)
	if err != nil {
		return "", time.Time{}, err
	}
	if closed || !now.Before(at) {
		next := time.Date(y, m+1, 1, 0, 0, 0, 0, loc) // m+1 normalises December
		y, m = next.Year(), next.Month()
		if at, err = p.PayoutAt(y, m); err != nil {
			return "", time.Time{}, err
		}
	}
	return Period(y, m), at, nil
}
