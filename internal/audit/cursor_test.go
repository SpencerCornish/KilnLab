package audit

import (
	"slices"
	"testing"
	"time"
)

func TestCursorRoundTrip(t *testing.T) {
	c := Cursor{At: time.Date(2026, 12, 21, 10, 30, 0, 123456000, time.UTC), Kind: KindFiring, ID: 42}
	got, err := ParseCursor(c.String())
	if err != nil || got != c {
		t.Fatalf("round trip: got %+v, %v; want %+v", got, err, c)
	}
	for _, bad := range []string{"", "1.firing", "x.firing.1", "1.other.1", "1.audit.0", "1.audit.x", "1.audit.1.2"} {
		if _, err := ParseCursor(bad); err == nil {
			t.Errorf("ParseCursor(%q): want an error", bad)
		}
	}
}

func TestCompareOrdersNewestFirst(t *testing.T) {
	t0 := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	t1 := t0.Add(time.Second)
	rows := []Cursor{
		{t0, KindAudit, 1},
		{t1, KindAudit, 2},
		{t0, KindFiring, 5},
		{t0, KindFiring, 7},
		{t1, KindFiring, 3},
	}
	slices.SortFunc(rows, Compare)
	want := []Cursor{
		{t1, KindFiring, 3},
		{t1, KindAudit, 2},
		{t0, KindFiring, 7},
		{t0, KindFiring, 5},
		{t0, KindAudit, 1},
	}
	if !slices.Equal(rows, want) {
		t.Fatalf("got %v\nwant %v", rows, want)
	}
}
