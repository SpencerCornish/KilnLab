package api

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/spencercornish/kilnlab/internal/config"
	"github.com/spencercornish/kilnlab/internal/jobs"
)

// endOfFiringSetup signs people in and returns a ticker that checks how many
// firings the jobs acted on and drains what they queued.
func endOfFiringSetup(t *testing.T) (*firingEnv, *pgxpool.Pool, func(want int) []outboxRow) {
	t.Helper()
	e, pool := newFiringEnvPool(t, func(c *config.Config) { c.NotificationsDryRun = true })
	runner := jobs.NewRunner(pool, NotifyConfig(&config.Config{AppBaseURL: "http://k", NotificationsDryRun: true}), nil,
		slog.New(slog.DiscardHandler))
	runner.Now = func() time.Time { e.mu.Lock(); defer e.mu.Unlock(); return e.now }
	tick := func(want int) []outboxRow {
		t.Helper()
		if n, err := runner.Tick(context.Background()); err != nil || n != want {
			t.Fatalf("tick: acted %d (want %d), err %v", n, want, err)
		}
		return drainOutbox(t, pool)
	}
	return e, pool, tick
}

func meID(c *apiClient) int64 {
	return int64(jget(c.mustDo("GET", "/api/me", nil, http.StatusOK), "id").(float64))
}

// startedFiring has proposer create a firing with the given rough timings,
// which km takes and starts now. It returns the firing's API path.
func startedFiring(t *testing.T, e *firingEnv, pool *pgxpool.Pool, proposer, km *apiClient, firingMin, cooldownMin int) string {
	t.Helper()
	body := firingBody("glaze", "6", dayOf(e.now.Add(72*time.Hour)), "mugs", 40)
	custom := body["custom"].(map[string]any)
	custom["firing_minutes"] = firingMin
	custom["cooldown_minutes"] = cooldownMin
	d := proposer.mustDo("POST", "/api/firings", body, http.StatusCreated)
	base := fmt.Sprintf("/api/firings/%d", int64(jget(d, "firing", "id").(float64)))
	km.mustDo("POST", base+"/claim", nil, http.StatusOK)
	km.mustDo("POST", base+"/status", map[string]any{"to": "firing"}, http.StatusOK)
	drainOutbox(t, pool)
	return base
}

func firstDMText(rows []outboxRow) string {
	for _, r := range rows {
		if r.kind == "dm" {
			return r.text
		}
	}
	return ""
}

func jtime(t *testing.T, v any) time.Time {
	t.Helper()
	s, ok := v.(string)
	if !ok {
		t.Fatalf("not a time: %v", v)
	}
	at, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

// D66 + D67: cooling starts silently, the owner hears once when it has cooled,
// the unload reminders run, and a firing nobody unloads completes silently.
func TestEndOfFiringNoticeAndAutoComplete(t *testing.T) {
	e, pool, tick := endOfFiringSetup(t)
	alice := e.login("Alice", false)
	km := e.login("Kim", true)
	kai := e.login("Kai", true)
	admin := e.loginWith("Ada", map[string]any{"admin": true})
	kimID, kaiID, adaID := meID(km), meID(kai), meID(admin)
	base := startedFiring(t, e, pool, alice, km, 60, 120)
	t0 := e.now
	unloadable := t0.Add(3 * time.Hour)

	// Cooling starts at the profile's firing end: only the card is edited.
	e.advance(61 * time.Minute)
	rows := tick(1)
	if len(rows) == 0 || threadOf(rows) != "" || len(dmRecipients(rows)) != 0 {
		t.Fatalf("cooling should only edit the card: %+v", rows)
	}

	// Ready to unload: a thread reply and a DM to the owner, once.
	e.advance(unloadable.Add(-time.Second).Sub(e.now))
	tick(0)
	e.advance(time.Second)
	rows = tick(1)
	if got := threadOf(rows); got != "🧊 Cooled — ready to unload" {
		t.Fatalf("ready thread = %q", got)
	}
	if got := dmRecipients(rows); !slices.Equal(got, []int64{kimID}) || !strings.Contains(firstDMText(rows), "ready to unload") {
		t.Fatalf("ready DMs = %v %q", got, firstDMText(rows))
	}
	tick(0)

	// The existing unload reminder and escalation still run.
	e.advance(unloadable.Add(3*time.Hour + time.Second).Sub(e.now))
	if got := dmRecipients(tick(1)); !slices.Equal(got, []int64{kimID}) {
		t.Fatalf("missed unload DMs = %v", got)
	}
	e.advance(2*time.Hour + time.Second)
	want := []int64{kimID, kaiID, adaID}
	slices.Sort(want)
	if got := dmRecipients(tick(1)); !slices.Equal(got, want) {
		t.Fatalf("escalation DMs = %v, want %v", got, want)
	}

	// Auto-complete at unloadable + 3h grace + 2h escalation + 24h, silently.
	autoAt := unloadable.Add(3*time.Hour + 2*time.Hour + 24*time.Hour)
	e.advance(autoAt.Add(-time.Second).Sub(e.now))
	tick(0)
	e.advance(time.Second)
	rows = tick(1)
	if len(rows) == 0 || threadOf(rows) != "" || len(dmRecipients(rows)) != 0 {
		t.Fatalf("auto-complete should only edit the card: %+v", rows)
	}
	tick(0)

	d := alice.mustDo("GET", base, nil, http.StatusOK)
	f := d["firing"].(map[string]any)
	if f["status"] != "completed" || !jtime(t, f["auto_completed_at"]).Equal(autoAt) || !jtime(t, f["unloaded_at"]).Equal(autoAt) {
		t.Fatalf("after auto-complete = %v", f)
	}
	evs := d["events"].([]any)
	last := evs[len(evs)-1].(map[string]any)
	if last["type"] != "status_change" || last["from_status"] != "cooling" || last["to_status"] != "completed" ||
		last["note"] != "Assumed unloaded" || last["source"] != "system" {
		t.Fatalf("last event = %v", last)
	}
}

// With no owner the ready notice goes to every kiln master, in the same tick
// as auto-cooling. A manual unload afterwards prevents the auto-complete.
func TestEndOfFiringUnclaimedAndManualUnload(t *testing.T) {
	e, pool, tick := endOfFiringSetup(t)
	alice := e.login("Alice", false)
	km := e.login("Kim", true)
	kai := e.login("Kai", true)
	sam := e.login("Sam", false)
	want := []int64{meID(km), meID(kai)}
	slices.Sort(want)
	base := startedFiring(t, e, pool, alice, km, 60, 0)
	// A firing whose owner went away (for example, lost the role) is unclaimed.
	if _, err := pool.Exec(context.Background(), `UPDATE firings SET managed_by_user_id = NULL`); err != nil {
		t.Fatal(err)
	}

	e.advance(time.Hour)
	rows := tick(1) // cooling and ready at once (no cooldown)
	if got := threadOf(rows); got != "🧊 Cooled — ready to unload" {
		t.Fatalf("ready thread = %q", got)
	}
	if got := dmRecipients(rows); !slices.Equal(got, want) {
		t.Fatalf("ready DMs = %v, want %v", got, want)
	}
	d := alice.mustDo("GET", base, nil, http.StatusOK)
	if jget(d, "firing", "status") != "cooling" {
		t.Fatalf("status = %v", jget(d, "firing", "status"))
	}

	sam.mustDo("POST", base+"/status", map[string]any{"to": "completed"}, http.StatusOK)
	drainOutbox(t, pool)
	e.advance(72 * time.Hour) // far past the auto-complete time
	tick(0)
	d = alice.mustDo("GET", base, nil, http.StatusOK)
	if f := d["firing"].(map[string]any); f["status"] != "completed" || f["auto_completed_at"] != nil {
		t.Fatalf("manual unload = %v", f)
	}
}

// Correcting the start to later moves the ready time into the future, which
// re-arms the ready notice.
func TestEndOfFiringCorrectionRearmsNotice(t *testing.T) {
	e, pool, tick := endOfFiringSetup(t)
	km := e.login("Kim", true)
	kimID := meID(km)
	base := startedFiring(t, e, pool, km, km, 60, 600)
	t0 := e.now

	e.advance(61 * time.Minute)
	tick(1) // cooling
	e.advance(t0.Add(11 * time.Hour).Sub(e.now))
	if got := dmRecipients(tick(1)); !slices.Equal(got, []int64{kimID}) {
		t.Fatalf("ready DMs = %v", got)
	}

	// Started an hour later than recorded: ready at t0+12h, which is ahead.
	km.mustDo("PUT", base+"/timestamps", map[string]any{"field": "started_at", "at": t0.Add(time.Hour)}, http.StatusOK)
	drainOutbox(t, pool)
	tick(0)
	e.advance(time.Hour - time.Second)
	tick(0)
	e.advance(time.Second)
	rows := tick(1)
	if threadOf(rows) != "🧊 Cooled — ready to unload" || !slices.Equal(dmRecipients(rows), []int64{kimID}) {
		t.Fatalf("re-armed notice = %+v", rows)
	}
	tick(0)

	// A correction that leaves the ready time in the past doesn't repeat it.
	km.mustDo("PUT", base+"/timestamps", map[string]any{"field": "started_at", "at": t0}, http.StatusOK)
	drainOutbox(t, pool)
	tick(0)
}

// The missed-unload reminder counts from the ready time too, so a correction
// that moves the ready time into the future re-arms it as well.
func TestEndOfFiringCorrectionRearmsMissedUnload(t *testing.T) {
	e, pool, tick := endOfFiringSetup(t)
	km := e.login("Kim", true)
	kimID := meID(km)
	base := startedFiring(t, e, pool, km, km, 60, 600) // ready to unload at t0+11h
	t0 := e.now

	e.advance(61 * time.Minute)
	tick(1) // cooling
	e.advance(t0.Add(11 * time.Hour).Sub(e.now))
	tick(1) // ready notice
	e.advance(t0.Add(14*time.Hour + time.Second).Sub(e.now))
	if rows := tick(1); !strings.Contains(firstDMText(rows), "hasn't been unloaded yet") {
		t.Fatalf("missed unload = %+v", rows)
	}

	// Started 4h later than recorded (cooling too): ready at t0+15h, an hour
	// from now. Correcting cooling alone doesn't move the ready time.
	km.mustDo("PUT", base+"/timestamps", map[string]any{"field": "cooling_at", "at": t0.Add(5 * time.Hour)}, http.StatusOK)
	drainOutbox(t, pool)
	tick(0)
	km.mustDo("PUT", base+"/timestamps", map[string]any{"field": "started_at", "at": t0.Add(4 * time.Hour)}, http.StatusOK)
	drainOutbox(t, pool)
	tick(0)
	e.advance(time.Hour)
	if rows := tick(1); threadOf(rows) != "🧊 Cooled — ready to unload" {
		t.Fatalf("re-armed ready notice = %+v", rows)
	}
	e.advance(3*time.Hour + time.Second)
	rows := tick(1)
	if !strings.Contains(firstDMText(rows), "hasn't been unloaded yet") || !slices.Equal(dmRecipients(rows), []int64{kimID}) {
		t.Fatalf("re-armed missed unload = %+v", rows)
	}
}
