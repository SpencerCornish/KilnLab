package api

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/spencercornish/kilnlab/internal/config"
)

// M5c: a new proposal joins a matching waiting (on-hold) firing (D65).

// waitingEnv is a dry-run notification env with helpers for these tests.
type waitingEnv struct {
	*firingEnv
	pool *pgxpool.Pool
	t    *testing.T
}

func newWaitingEnv(t *testing.T) *waitingEnv {
	e, pool := newFiringEnvPool(t, func(c *config.Config) { c.NotificationsDryRun = true })
	return &waitingEnv{e, pool, t}
}

func (w *waitingEnv) at(days int) string {
	return dayOf(w.now.Add(time.Duration(days) * 24 * time.Hour))
}

func firingPath(d map[string]any) string {
	return fmt.Sprintf("/api/firings/%d", int64(jget(d, "firing", "id").(float64)))
}

// held proposes a firing, has km accept it and puts it on hold.
func (w *waitingEnv) held(proposer, km *apiClient, body map[string]any) string {
	w.t.Helper()
	p := firingPath(proposer.mustDo("POST", "/api/firings", body, http.StatusCreated))
	km.mustDo("POST", p+"/claim", nil, http.StatusOK)
	km.mustDo("POST", p+"/hold", map[string]any{"reason": "needs more work"}, http.StatusOK)
	return p
}

func eventTypes(d map[string]any) []string {
	var out []string
	for _, e := range d["events"].([]any) {
		out = append(out, e.(map[string]any)["type"].(string))
	}
	return out
}

func TestJoinWaitingFiring(t *testing.T) {
	w := newWaitingEnv(t)
	alice := w.login("Alice", false)
	bob := w.login("Bob", false)
	carol := w.login("Carol", false)
	km := w.login("Kim", true)
	w.login("Ken", true) // another kiln master: the owner is told, not every KM
	aliceID, bobID, kimID := userID(alice), userID(bob), userID(km)

	a := w.held(alice, km, firingBody("glaze", "6", w.at(5), "mugs", 30))
	d := bob.mustDo("POST", a+"/requests", map[string]any{"description": "bowls", "share_pct": 20, "cone": "6"}, http.StatusOK)
	km.mustDo("POST", fmt.Sprintf("%s/requests/%d/decide", a, int64(jget(d, "my_request", "id").(float64))),
		map[string]any{"decision": "approve"}, http.StatusOK)
	// A reminder already went out for the old day; the move must re-arm it.
	if _, err := w.pool.Exec(context.Background(), `UPDATE firings SET day_reminder_sent_at = now() WHERE id = $1`,
		strings.TrimPrefix(a, "/api/firings/")); err != nil {
		t.Fatal(err)
	}
	before := km.mustDo("GET", a, nil, http.StatusOK)
	drainOutbox(t, w.pool)

	// Carol proposes the same kiln, type and cone on another day: it joins.
	body := firingBody("glaze", "6", w.at(10), "plates", 25)
	body["notes"] = "lids off"
	body["clay_body"] = "B-mix"
	d = carol.mustDo("POST", "/api/firings", body, http.StatusCreated)
	if d["joined"] != true || firingPath(d) != a {
		t.Fatalf("joined = %v, firing %s; want firing %s", d["joined"], firingPath(d), a)
	}
	f := d["firing"].(map[string]any)
	if f["status"] != "scheduled" || f["scheduled_date"] != w.at(10) || f["hold_reason"] != nil {
		t.Fatalf("after join: status %v, day %v, hold %v", f["status"], f["scheduled_date"], f["hold_reason"])
	}
	// Owner, profile and the announce flag stay as they were.
	if jget(d, "firing", "managed_by", "id").(float64) != float64(kimID) || f["title"] != "Cone 6 glaze" ||
		f["announce"] != true {
		t.Fatalf("owner/profile/announce changed: %v", f)
	}
	// Requests cutoff moved with the day, and requests are open again.
	if f["requests_close_at"] == jget(before, "firing", "requests_close_at") || f["requests_open"] != true {
		t.Fatalf("requests window: close %v (was %v), open %v", f["requests_close_at"],
			jget(before, "firing", "requests_close_at"), f["requests_open"])
	}
	// Carol's work is an approved request, notes appended, glazed (not a bisque).
	my := d["my_request"].(map[string]any)
	if my["status"] != "approved" || my["estimated_share_pct"] != float64(25) || my["cone"] != "6" ||
		my["clay_body"] != "B-mix" || my["glazed"] != true || my["description"] != "plates\n\nNotes: lids off" ||
		my["compatibility_warning"] != nil {
		t.Fatalf("joined request = %v", my)
	}
	if got := jget(d, "firing", "fullness", "calculated_pct"); got != float64(75) {
		t.Fatalf("fullness = %v, want 75", got)
	}
	// History: moved, back on, joined.
	if ev := eventTypes(d); !slices.Contains(ev, "rescheduled") || !slices.Contains(ev, "status_change") ||
		!slices.Contains(ev, "joined") {
		t.Fatalf("events = %v", ev)
	}
	var marker *time.Time
	if err := w.pool.QueryRow(context.Background(), `SELECT day_reminder_sent_at FROM firings WHERE id = $1`,
		strings.TrimPrefix(a, "/api/firings/")).Scan(&marker); err != nil || marker != nil {
		t.Fatalf("day reminder marker = %v, %v; want cleared", marker, err)
	}

	// Card edit with "back on" thread; the owner gets AlertJoined, the people
	// already in it get DMBackOn, and no one is asked to accept a proposal.
	rows := drainOutbox(t, w.pool)
	if got := threadOf(rows); !strings.HasPrefix(got, "🔥 Back on for ") {
		t.Fatalf("thread = %q", got)
	}
	if got := dmRecipients(rows); !slices.Equal(got, []int64{aliceID, bobID, kimID}) {
		t.Fatalf("DMs to %v, want Alice, Bob and Kim", got)
	}
	for _, r := range rows {
		if r.kind != "dm" {
			continue
		}
		if strings.Contains(r.text, "proposed") {
			t.Fatalf("a join sent a proposal alert: %q", r.text)
		}
		want := "is back on for"
		if r.userID == kimID {
			want = "Carol joined"
		}
		if !strings.Contains(r.text, want) {
			t.Fatalf("DM to %d = %q, want %q", r.userID, r.text, want)
		}
	}

	// Carol is in it now, so her next matching proposal is a normal one.
	d = carol.mustDo("POST", "/api/firings", firingBody("glaze", "6", w.at(20), "more", 10), http.StatusCreated)
	if d["joined"] != false || jget(d, "firing", "status") != "proposed" {
		t.Fatalf("second proposal: joined %v, status %v", d["joined"], jget(d, "firing", "status"))
	}
}

// With no owner (dropped while held, D63), every kiln master hears about it.
func TestJoinUnownedWaitingFiringTellsEveryKM(t *testing.T) {
	w := newWaitingEnv(t)
	alice := w.login("Alice", false)
	carol := w.login("Carol", false)
	km := w.login("Kim", true)
	ken := w.login("Ken", true)

	a := w.held(alice, km, firingBody("bisque", "06", w.at(5), "greenware", 40))
	km.mustDo("POST", a+"/unclaim", nil, http.StatusOK)
	drainOutbox(t, w.pool)

	d := carol.mustDo("POST", "/api/firings", firingBody("bisque", "06", w.at(9), "tiles", 20), http.StatusCreated)
	if d["joined"] != true || jget(d, "firing", "managed_by") != nil {
		t.Fatalf("joined %v, managed_by %v", d["joined"], jget(d, "firing", "managed_by"))
	}
	// Bisque work isn't assumed glazed.
	if jget(d, "my_request", "glazed") != false {
		t.Fatalf("bisque join glazed = %v", jget(d, "my_request", "glazed"))
	}
	rows := drainOutbox(t, w.pool)
	want := []int64{userID(alice), userID(km), userID(ken)}
	slices.Sort(want)
	if got := dmRecipients(rows); !slices.Equal(got, want) {
		t.Fatalf("DMs to %v, want %v", got, want)
	}
	for _, r := range rows {
		if r.kind == "dm" && r.userID != userID(alice) && !strings.Contains(r.text, "Carol joined") {
			t.Fatalf("KM DM = %q", r.text)
		}
	}
}

// The oldest waiting firing wins, and one the proposer is already in is skipped.
func TestJoinOldestWaitingFiring(t *testing.T) {
	w := newWaitingEnv(t)
	alice := w.login("Alice", false)
	bob := w.login("Bob", false)
	carol := w.login("Carol", false)
	dave := w.login("Dave", false)
	km := w.login("Kim", true)

	// Both are accepted before either is held: a proposal matching a held
	// firing would join it.
	older := firingPath(alice.mustDo("POST", "/api/firings", firingBody("glaze", "6", w.at(9), "mugs", 30), http.StatusCreated))
	newer := firingPath(bob.mustDo("POST", "/api/firings", firingBody("glaze", "6", w.at(5), "bowls", 30), http.StatusCreated))
	for _, p := range []string{newer, older} {
		km.mustDo("POST", p+"/claim", nil, http.StatusOK)
		km.mustDo("POST", p+"/hold", map[string]any{"reason": "needs more work"}, http.StatusOK)
	}

	d := carol.mustDo("POST", "/api/firings", firingBody("glaze", "6", w.at(14), "plates", 20), http.StatusCreated)
	if d["joined"] != true || firingPath(d) != older {
		t.Fatalf("carol joined %v %s, want the older firing %s", d["joined"], firingPath(d), older)
	}
	// Alice proposed the older one (now scheduled anyway); Bob's is the only
	// one waiting, and Bob is in it, so he gets a normal proposal.
	d = bob.mustDo("POST", "/api/firings", firingBody("glaze", "6", w.at(20), "more bowls", 20), http.StatusCreated)
	if d["joined"] != false || firingPath(d) == newer {
		t.Fatalf("bob joined %v %s", d["joined"], firingPath(d))
	}
	d = dave.mustDo("POST", "/api/firings", firingBody("glaze", "6", w.at(24), "cups", 20), http.StatusCreated)
	if d["joined"] != true || firingPath(d) != newer {
		t.Fatalf("dave joined %v %s, want %s", d["joined"], firingPath(d), newer)
	}
}

// Only the same kiln, type and cone match; anything else is a normal proposal.
// A proposer already in the waiting firing gets a normal proposal too.
func TestJoinNeedsAMatch(t *testing.T) {
	w := newWaitingEnv(t)
	admin := w.loginWith("Ada", map[string]any{"admin": true})
	alice := w.login("Alice", false)
	bob := w.login("Bob", false)
	carol := w.login("Carol", false)
	km := w.login("Kim", true)

	a := w.held(alice, km, firingBody("glaze", "6", w.at(5), "mugs", 30))
	bob.mustDo("POST", a+"/requests", map[string]any{"description": "bowls", "share_pct": 20, "cone": "6"}, http.StatusOK)

	k := admin.mustDo("POST", "/api/admin/kilns", map[string]any{"name": "Test kiln", "active": true,
		"shelf_count": 4, "share_per_shelf_pct": 25}, http.StatusCreated)
	otherKiln := firingBody("glaze", "6", w.at(10), "plates", 20)
	otherKiln["kiln_id"] = int64(k["id"].(float64))
	kilnID := int64(jget(km.mustDo("GET", a, nil, http.StatusOK), "firing", "kiln_id").(float64))
	onKiln := func(b map[string]any) map[string]any { b["kiln_id"] = kilnID; return b }

	for name, tc := range map[string]struct {
		c    *apiClient
		body map[string]any
	}{
		"different cone":       {carol, onKiln(firingBody("glaze", "10", w.at(10), "plates", 20))},
		"different type":       {carol, onKiln(firingBody("bisque", "6", w.at(14), "plates", 20))},
		"different kiln":       {carol, otherKiln},
		"proposer of the held": {alice, onKiln(firingBody("glaze", "6", w.at(18), "more mugs", 20))},
		"has a live request":   {bob, onKiln(firingBody("glaze", "6", w.at(22), "more bowls", 20))},
	} {
		d := tc.c.mustDo("POST", "/api/firings", tc.body, http.StatusCreated)
		if d["joined"] != false || firingPath(d) == a || jget(d, "firing", "status") != "proposed" {
			t.Fatalf("%s: joined %v, firing %s, status %v", name, d["joined"], firingPath(d), jget(d, "firing", "status"))
		}
	}
	if got := jget(km.mustDo("GET", a, nil, http.StatusOK), "firing", "status"); got != "on_hold" {
		t.Fatalf("held firing status = %v", got)
	}
}

// The new day passes the usual checks: another firing's kiln days still
// block it (its own old days don't), and members still need minimum notice.
func TestJoinChecksTheDay(t *testing.T) {
	w := newWaitingEnv(t)
	alice := w.login("Alice", false)
	bob := w.login("Bob", false)
	carol := w.login("Carol", false)
	km := w.login("Kim", true)

	a := w.held(alice, km, firingBody("glaze", "6", w.at(5), "mugs", 30))
	bob.mustDo("POST", "/api/firings", firingBody("glaze", "10", w.at(12), "bowls", 30), http.StatusCreated)
	drainOutbox(t, w.pool)

	// Next to Bob's firing: refused, and nothing changed.
	code, out := carol.do("POST", "/api/firings", firingBody("glaze", "6", w.at(13), "plates", 20))
	if msg, _ := out["error"].(string); code != http.StatusConflict || !strings.Contains(msg, "is booked") {
		t.Fatalf("clash = %d %v", code, out)
	}
	// Too soon for a member.
	carol.mustDo("POST", "/api/firings", firingBody("glaze", "6", w.at(1), "plates", 20), http.StatusBadRequest)
	if got := jget(km.mustDo("GET", a, nil, http.StatusOK), "firing", "status"); got != "on_hold" {
		t.Fatalf("after refused joins, status = %v", got)
	}
	if rows := drainOutbox(t, w.pool); len(rows) != 0 {
		t.Fatalf("refused joins queued notifications: %+v", rows)
	}

	// The day after its own old day is fine: those days move with it.
	d := carol.mustDo("POST", "/api/firings", firingBody("glaze", "6", w.at(6), "plates", 20), http.StatusCreated)
	if d["joined"] != true || jget(d, "firing", "scheduled_date") != w.at(6) {
		t.Fatalf("joined %v, day %v", d["joined"], jget(d, "firing", "scheduled_date"))
	}
}

// Joining keeps a firing that was full at acceptance unannounced (D61), and
// a held firing on the same day just comes back on without moving.
func TestJoinKeepsAnnounceAndSameDay(t *testing.T) {
	w := newWaitingEnv(t)
	alice := w.login("Alice", false)
	carol := w.login("Carol", false)
	km := w.login("Kim", true)

	a := w.held(alice, km, firingBody("glaze", "6", w.at(5), "mugs", 30))
	if _, err := w.pool.Exec(context.Background(), `UPDATE firings SET announce = false WHERE id = $1`,
		strings.TrimPrefix(a, "/api/firings/")); err != nil {
		t.Fatal(err)
	}
	d := carol.mustDo("POST", "/api/firings", firingBody("glaze", "6", w.at(5), "plates", 20), http.StatusCreated)
	if d["joined"] != true || jget(d, "firing", "announce") != false || jget(d, "firing", "status") != "scheduled" {
		t.Fatalf("joined %v, announce %v, status %v", d["joined"], jget(d, "firing", "announce"), jget(d, "firing", "status"))
	}
	if ev := eventTypes(d); slices.Contains(ev, "rescheduled") {
		t.Fatalf("same-day join logged a move: %v", ev)
	}
}

// The propose form hears which waiting firings a proposal would join: kiln,
// type, cone and day only, and none the caller is already in.
func TestOptionsListWaitingFirings(t *testing.T) {
	w := newWaitingEnv(t)
	alice := w.login("Alice", false)
	bob := w.login("Bob", false)
	carol := w.login("Carol", false)
	km := w.login("Kim", true)

	w.held(alice, km, firingBody("glaze", "6", w.at(5), "mugs", 30))
	a2 := w.held(alice, km, firingBody("bisque", "06", w.at(9), "greenware", 30))
	bob.mustDo("POST", a2+"/requests", map[string]any{"description": "tiles", "share_pct": 20, "cone": "06"}, http.StatusOK)
	carol.mustDo("POST", "/api/firings", firingBody("glaze", "10", w.at(14), "plates", 20), http.StatusCreated) // proposed, not waiting

	waiting := func(c *apiClient) []any {
		v, _ := c.mustDo("GET", "/api/options", nil, http.StatusOK)["waiting"].([]any)
		return v
	}
	got := waiting(carol)
	if len(got) != 2 {
		t.Fatalf("carol's waiting = %v", got)
	}
	first := got[0].(map[string]any)
	if first["firing_type"] != "glaze" || first["cone"] != "6" || first["scheduled_date"] != w.at(5) || first["kiln_id"] == nil {
		t.Fatalf("first waiting = %v (want the oldest first)", first)
	}
	for _, x := range got {
		for _, k := range []string{"id", "title", "proposer", "proposer_name", "managed_by"} {
			if _, ok := x.(map[string]any)[k]; ok {
				t.Fatalf("waiting entry leaks %q: %v", k, x)
			}
		}
	}
	if got := waiting(alice); len(got) != 0 {
		t.Fatalf("alice proposed both, waiting = %v", got)
	}
	if got := waiting(bob); len(got) != 1 || got[0].(map[string]any)["cone"] != "6" {
		t.Fatalf("bob is in the bisque, waiting = %v", got)
	}
}
