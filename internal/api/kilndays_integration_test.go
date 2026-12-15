package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// A firing books its day and the next day on its kiln (D64), so live firings
// on one kiln must be at least 2 days apart. Like blackouts, it binds kiln
// masters too, and finished or cancelled firings don't block.
func TestKilnDays(t *testing.T) {
	e, pool := newFiringEnvPool(t)
	admin := e.loginWith("Ada", map[string]any{"admin": true})
	km := e.login("Kim", true)
	alice := e.login("Alice", false)
	bob := e.login("Bob", false)

	at := func(days int) string { return dayOf(e.now.Add(time.Duration(days) * 24 * time.Hour)) }
	idOf := func(d map[string]any) string {
		return fmt.Sprintf("/api/firings/%d", int64(jget(d, "firing", "id").(float64)))
	}
	opts := admin.mustDo("GET", "/api/options", nil, http.StatusOK)
	kilnID := int64(opts["kilns"].([]any)[0].(map[string]any)["id"].(float64))
	body := func(day string) map[string]any {
		b := firingBody("glaze", "6", day, "mugs", 20)
		b["kiln_id"] = kilnID
		return b
	}
	propose := func(c *apiClient, day string, want int) map[string]any {
		return c.mustDo("POST", "/api/firings", body(day), want)
	}

	// Alice books day 5 (and 6); Bob books day 8 (and 9).
	a := idOf(propose(alice, at(5), http.StatusCreated))
	b := idOf(propose(bob, at(8), http.StatusCreated))

	// The day before, the same day and the day after are all refused, for
	// members and kiln masters alike. Day 7 is the day before Bob's.
	for _, d := range []int{4, 5, 6, 7} {
		propose(bob, at(d), http.StatusConflict)
		propose(km, at(d), http.StatusConflict)
	}
	// The message names the day and the firing, never the proposer.
	code, out := bob.do("POST", "/api/firings", body(at(6)))
	msg, _ := out["error"].(string)
	if code != http.StatusConflict || !strings.Contains(msg, "is booked") ||
		!strings.Contains(msg, "Cone 6 glaze") || !strings.Contains(msg, "the next day to cool") {
		t.Fatalf("clash = %d %v", code, out)
	}
	if strings.Contains(msg, "Alice") {
		t.Fatalf("clash message names the proposer: %q", msg)
	}

	// Another kiln is free on the same day.
	k := admin.mustDo("POST", "/api/admin/kilns", map[string]any{"name": "Test kiln", "active": true,
		"shelf_count": 4, "share_per_shelf_pct": 25}, http.StatusCreated)
	other := firingBody("glaze", "6", at(5), "plates", 20)
	other["kiln_id"] = int64(k["id"].(float64))
	bob.mustDo("POST", "/api/firings", other, http.StatusCreated)

	// Rescheduling onto a booked neighbour is refused; moving a firing onto
	// its own day or next to its own old day is fine.
	km.mustDo("POST", b+"/reschedule", map[string]any{"scheduled_date": at(6)}, http.StatusConflict)
	km.mustDo("POST", a+"/reschedule", map[string]any{"scheduled_date": at(5)}, http.StatusOK)
	km.mustDo("POST", a+"/reschedule", map[string]any{"scheduled_date": at(6)}, http.StatusOK) // a: day 6

	// Releasing onto a clashing day is refused; releasing in place is fine.
	km.mustDo("POST", a+"/claim", nil, http.StatusOK) // proposals can't be held (D60)
	km.mustDo("POST", a+"/hold", map[string]any{"reason": "elements"}, http.StatusOK)
	km.mustDo("POST", a+"/release", map[string]any{"scheduled_date": at(9)}, http.StatusConflict)
	km.mustDo("POST", a+"/release", map[string]any{"scheduled_date": at(6)}, http.StatusOK)

	// The propose form gets each live firing's booked days, with no ids or titles.
	opts = alice.mustDo("GET", "/api/options", nil, http.StatusOK)
	booked, _ := opts["booked"].([]any)
	if len(booked) != 3 {
		t.Fatalf("options booked = %v", opts["booked"])
	}
	var sawA bool
	for _, x := range booked {
		m := x.(map[string]any)
		if _, ok := m["id"]; ok {
			t.Fatalf("booked range leaks an id: %v", m)
		}
		if _, ok := m["title"]; ok {
			t.Fatalf("booked range leaks a title: %v", m)
		}
		if m["start_date"] == at(6) && m["end_date"] == at(7) {
			sawA = true
		}
	}
	if !sawA {
		t.Fatalf("options booked is missing day 6–7: %v", booked)
	}

	// A cancelled firing frees its days.
	km.mustDo("POST", b+"/claim", nil, http.StatusOK) // proposals are declined, not cancelled (D60)
	km.mustDo("POST", b+"/cancel", map[string]any{"reason": "nope"}, http.StatusOK)
	c := idOf(propose(km, at(8), http.StatusCreated))

	// So does a completed one.
	if _, err := pool.Exec(context.Background(),
		`UPDATE firings SET status = 'completed' WHERE id = $1`, strings.TrimPrefix(c, "/api/firings/")); err != nil {
		t.Fatal(err)
	}
	propose(alice, at(9), http.StatusCreated)

	opts = alice.mustDo("GET", "/api/options", nil, http.StatusOK)
	if booked, _ := opts["booked"].([]any); len(booked) != 3 {
		t.Fatalf("cancelled and completed firings should not be booked: %v", booked)
	}

	// A declined proposal frees its days too.
	d := idOf(propose(alice, at(12), http.StatusCreated))
	km.mustDo("POST", d+"/decline", map[string]any{"reason": "no"}, http.StatusOK)
	propose(km, at(12), http.StatusCreated)
}

// Yesterday's firing is still cooling today, so the propose form hears about
// it; older firings don't.
func TestKilnDaysOptionsFromToday(t *testing.T) {
	e := newFiringEnv(t)
	alice := e.login("Alice", false)
	km := e.login("Kim", true)

	km.mustDo("POST", "/api/firings", firingBody("glaze", "6", dayOf(e.now.Add(48*time.Hour)), "mugs", 20), http.StatusCreated)
	km.mustDo("POST", "/api/firings", firingBody("glaze", "6", dayOf(e.now.Add(6*24*time.Hour)), "mugs", 20), http.StatusCreated)

	// Three days on, the first firing was yesterday: its cooling day is today.
	e.advance(72 * time.Hour)
	booked, _ := alice.mustDo("GET", "/api/options", nil, http.StatusOK)["booked"].([]any)
	if len(booked) != 2 || booked[0].(map[string]any)["end_date"] != dayOf(e.now) {
		t.Fatalf("booked = %v", booked)
	}

	// A day later it has gone.
	e.advance(24 * time.Hour)
	booked, _ = alice.mustDo("GET", "/api/options", nil, http.StatusOK)["booked"].([]any)
	if len(booked) != 1 {
		t.Fatalf("booked = %v", booked)
	}

	// The list stops at the public page's horizon (30 days by default), but a
	// clash further out is still refused.
	far := dayOf(e.now.Add(60 * 24 * time.Hour))
	km.mustDo("POST", "/api/firings", firingBody("glaze", "6", far, "mugs", 20), http.StatusCreated)
	booked, _ = alice.mustDo("GET", "/api/options", nil, http.StatusOK)["booked"].([]any)
	if len(booked) != 1 {
		t.Fatalf("booked past the horizon = %v", booked)
	}
	km.mustDo("POST", "/api/firings", firingBody("glaze", "6", far, "mugs", 20), http.StatusConflict)
}
