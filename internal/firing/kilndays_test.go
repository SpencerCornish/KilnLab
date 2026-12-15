package firing

import (
	"slices"
	"testing"
	"time"
)

func TestLiveForBooking(t *testing.T) {
	for _, s := range []Status{Proposed, Scheduled, OnHold, Firing, Cooling} {
		if !slices.Contains(LiveForBooking, s) {
			t.Errorf("%s should hold its kiln days", s)
		}
	}
	for _, s := range []Status{Completed, Cancelled, Status("declined"), Status("anything-new")} {
		if slices.Contains(LiveForBooking, s) {
			t.Errorf("%s should not hold kiln days", s)
		}
	}
}

func TestBookedDays(t *testing.T) {
	cases := []struct {
		name       string
		d          time.Time
		start, end time.Time
	}{
		{"mid month", day(2026, 11, 20), day(2026, 11, 20), day(2026, 11, 21)},
		{"month end", day(2026, 11, 30), day(2026, 11, 30), day(2026, 12, 1)},
		{"year end", day(2026, 12, 31), day(2026, 12, 31), day(2027, 1, 1)},
		{"feb in a leap year", day(2028, 2, 28), day(2028, 2, 28), day(2028, 2, 29)},
		{"feb in a common year", day(2027, 2, 28), day(2027, 2, 28), day(2027, 3, 1)},
		{"time of day ignored", day(2026, 11, 20).Add(23 * time.Hour), day(2026, 11, 20), day(2026, 11, 21)},
	}
	for _, c := range cases {
		s, e := BookedDays(c.d)
		if !s.Equal(c.start) || !e.Equal(c.end) {
			t.Errorf("%s: got %s..%s, want %s..%s", c.name, s.Format(DateLayout), e.Format(DateLayout),
				c.start.Format(DateLayout), c.end.Format(DateLayout))
		}
	}
}

func TestDayConflict(t *testing.T) {
	others := []time.Time{day(2026, 11, 20)}
	cases := []struct {
		name string
		d    time.Time
		want bool
	}{
		{"two days before", day(2026, 11, 18), false},
		{"day before (its cooling day is our firing day)", day(2026, 11, 19), true},
		{"same day", day(2026, 11, 20), true},
		{"day after (our cooling day)", day(2026, 11, 21), true},
		{"two days after", day(2026, 11, 22), false},
		{"far away", day(2026, 12, 25), false},
	}
	for _, c := range cases {
		got, ok := DayConflict(c.d, others)
		if ok != c.want {
			t.Errorf("%s: got %v, want %v", c.name, ok, c.want)
		}
		if ok && !got.Equal(others[0]) {
			t.Errorf("%s: reported %s, want the clashing firing's day", c.name, got.Format(DateLayout))
		}
	}

	if _, ok := DayConflict(day(2026, 11, 20), nil); ok {
		t.Error("no other firings means no conflict")
	}

	// The caller leaves the firing being moved out of others, so moving a
	// firing to its own day or the next one is fine.
	mine, theirs := day(2026, 11, 20), day(2026, 11, 24)
	if _, ok := DayConflict(mine.AddDate(0, 0, 1), []time.Time{theirs}); ok {
		t.Error("moving a firing next to its own old day should be allowed")
	}
	if _, ok := DayConflict(mine, []time.Time{theirs}); ok {
		t.Error("keeping a firing on its own day should be allowed")
	}

	// The first clash is reported when several are close.
	got, ok := DayConflict(day(2026, 11, 20), []time.Time{day(2026, 11, 1), day(2026, 11, 21), day(2026, 11, 19)})
	if !ok || !got.Equal(day(2026, 11, 21)) {
		t.Errorf("got (%s, %v), want the first clash (Nov 21)", got.Format(DateLayout), ok)
	}
}

func TestDayConflictAcrossMonthEnds(t *testing.T) {
	cases := []struct {
		name  string
		d, o  time.Time
		clash bool
	}{
		{"Nov 30 / Dec 1", day(2026, 11, 30), day(2026, 12, 1), true},
		{"Nov 30 / Dec 2", day(2026, 11, 30), day(2026, 12, 2), false},
		{"Dec 31 / Jan 1", day(2026, 12, 31), day(2027, 1, 1), true},
		{"Dec 30 / Jan 1", day(2026, 12, 30), day(2027, 1, 1), false},
		{"Feb 28 / Mar 1 (common year)", day(2027, 2, 28), day(2027, 3, 1), true},
		{"Feb 28 / Mar 1 (leap year)", day(2028, 2, 28), day(2028, 3, 1), false},
		{"Feb 29 / Mar 1 (leap year)", day(2028, 2, 29), day(2028, 3, 1), true},
		{"Jan 31 / Feb 1", day(2027, 1, 31), day(2027, 2, 1), true},
	}
	for _, c := range cases {
		if _, ok := DayConflict(c.d, []time.Time{c.o}); ok != c.clash {
			t.Errorf("%s: got %v, want %v", c.name, ok, c.clash)
		}
		// The rule is symmetric.
		if _, ok := DayConflict(c.o, []time.Time{c.d}); ok != c.clash {
			t.Errorf("%s (reversed): got %v, want %v", c.name, ok, c.clash)
		}
	}
}

// Kiln days are calendar days, not 24-hour spans: across a DST change two
// local midnights are 23 or 25 hours apart, and that must not change the
// answer.
func TestDayConflictAcrossDST(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("no tzdata: %v", err)
	}
	local := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, ny) }
	cases := []struct {
		name  string
		d, o  time.Time
		clash bool
	}{
		// Spring forward 2026-03-08: local midnights of the 8th and 9th are 23h apart.
		{"spring: adjacent (23h apart)", local(2026, 3, 8), local(2026, 3, 9), true},
		{"spring: two days (47h apart)", local(2026, 3, 7), local(2026, 3, 9), false},
		// Fall back 2026-11-01: local midnights of the 1st and 2nd are 25h apart.
		{"fall: adjacent (25h apart)", local(2026, 11, 1), local(2026, 11, 2), true},
		{"fall: two days (49h apart)", local(2026, 10, 31), local(2026, 11, 2), false},
		// Late in the day in the local zone is still that calendar day.
		{"fall: late evening", time.Date(2026, 11, 1, 23, 30, 0, 0, ny), local(2026, 11, 3), false},
	}
	for _, c := range cases {
		if _, ok := DayConflict(c.d, []time.Time{c.o}); ok != c.clash {
			t.Errorf("%s: got %v, want %v", c.name, ok, c.clash)
		}
		if _, ok := DayConflict(c.o, []time.Time{c.d}); ok != c.clash {
			t.Errorf("%s (reversed): got %v, want %v", c.name, ok, c.clash)
		}
	}

	// The studio-day helpers round-trip into the same answer.
	a := DayOf(DayStart(day(2026, 3, 8), ny), ny)
	b := DayOf(DayStart(day(2026, 3, 9), ny), ny)
	if _, ok := DayConflict(a, []time.Time{b}); !ok {
		t.Error("studio days either side of spring forward should clash")
	}
}
