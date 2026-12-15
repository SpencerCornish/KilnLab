package firing

import "time"

// ── Kiln days (D64) ─────────────────────────────────────────────────────────
//
// A firing books its scheduled day and the next day on its kiln: it fires
// sometime that day and needs the following day to cool and unload. So two
// live firings on one kiln must be at least 2 calendar days apart.

// LiveForBooking are the statuses whose firings hold their kiln days. It is an
// explicit list on purpose: any status not named here (finished, cancelled, or
// added later) never blocks a day.
var LiveForBooking = []Status{Proposed, Scheduled, OnHold, Firing, Cooling}

// BookedDays is the inclusive range of calendar days a firing on day holds:
// the day itself and the next day.
func BookedDays(day time.Time) (start, end time.Time) {
	start = calendarDay(day)
	return start, start.AddDate(0, 0, 1)
}

// DayConflict reports the first of others that is within 1 calendar day of
// day (the same day, the day before or the day after), which means their
// booked days overlap. Days are compared as calendar dates, so the time of
// day, the time zone and DST changes don't matter. The caller leaves the
// firing being moved out of others.
func DayConflict(day time.Time, others []time.Time) (time.Time, bool) {
	start, end := BookedDays(day)
	for _, o := range others {
		oStart, oEnd := BookedDays(o)
		if !oStart.After(end) && !oEnd.Before(start) {
			return o, true
		}
	}
	return time.Time{}, false
}

// calendarDay is the date fields of t (in its own location) as UTC midnight.
func calendarDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
