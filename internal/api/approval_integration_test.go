package api

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/spencercornish/kilnlab/internal/config"
	"github.com/spencercornish/kilnlab/internal/jobs"
	"github.com/spencercornish/kilnlab/internal/notify"
)

// M5a: the approval gate (D59–D63).

func userID(c *apiClient) int64 {
	return int64(jget(c.mustDo("GET", "/api/me", nil, http.StatusOK), "id").(float64))
}

func firingIDs(list map[string]any) []int64 {
	var ids []int64
	for _, f := range list["items"].([]any) {
		ids = append(ids, int64(f.(map[string]any)["id"].(float64)))
	}
	return ids
}

func publicBodies(t *testing.T, e *firingEnv) (upcoming, ics string) {
	t.Helper()
	anon := newClient(t)
	for _, path := range []string{"/api/public/upcoming", "/calendar.ics"} {
		resp, err := anon.Get(e.srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if path == "/calendar.ics" {
			ics = string(b)
		} else {
			upcoming = string(b)
		}
	}
	return upcoming, ics
}

// A proposal is private: only its proposer and kiln masters see it, it isn't
// on the public pages, kiln masters are DMed, and nothing goes to the channel.
func TestProposalIsPrivateUntilAccepted(t *testing.T) {
	e, pool := newFiringEnvPool(t, func(c *config.Config) { c.NotificationsDryRun = true })
	sam := e.login("Sam", false)
	alice := e.login("Alice", false)
	kim := e.login("Kim", true)
	lee := e.login("Lee", true)
	kimID, leeID := userID(kim), userID(lee)

	body := firingBody("glaze", "6", dayOf(e.now.Add(72*time.Hour)), "dinnerware", 30)
	body["custom"].(map[string]any)["name"] = "Sams secret glaze"
	d := sam.mustDo("POST", "/api/firings", body, http.StatusCreated)
	id := int64(jget(d, "firing", "id").(float64))
	base := fmt.Sprintf("/api/firings/%d", id)

	rows := drainOutbox(t, pool)
	if got := dmRecipients(rows); !slices.Equal(got, []int64{kimID, leeID}) {
		t.Fatalf("create DMs = %v, want every kiln master", got)
	}
	for _, r := range rows {
		if r.kind != "dm" {
			t.Fatalf("a proposal must not touch the channel: %+v", r)
		}
	}

	// Other members can't see it, request space in it, or find it in the list.
	alice.mustDo("GET", base, nil, http.StatusNotFound)
	alice.mustDo("POST", base+"/requests", map[string]any{"description": "x", "share_pct": 5, "cone": "6"}, http.StatusNotFound)
	if ids := firingIDs(alice.mustDo("GET", "/api/firings", nil, http.StatusOK)); slices.Contains(ids, id) {
		t.Fatalf("alice's list shows the proposal: %v", ids)
	}
	// The proposer and kiln masters do.
	for name, c := range map[string]*apiClient{"sam": sam, "kim": kim} {
		if ids := firingIDs(c.mustDo("GET", "/api/firings", nil, http.StatusOK)); !slices.Contains(ids, id) {
			t.Fatalf("%s's list is missing the proposal: %v", name, ids)
		}
	}
	// Requests stay closed while proposed, even for a kiln master who can see it.
	if d = kim.mustDo("GET", base, nil, http.StatusOK); jget(d, "can", "request") != false {
		t.Fatalf("KM can request on a proposal: %v", d["can"])
	}
	kim.mustDo("POST", base+"/requests", map[string]any{"description": "x", "share_pct": 5, "cone": "6"}, http.StatusConflict)

	// Not on /upcoming or the calendar.
	upcoming, ics := publicBodies(t, e)
	if strings.Contains(upcoming, "secret") || strings.Contains(ics, "secret") {
		t.Fatalf("proposal leaked to the public pages:\n%s\n%s", upcoming, ics)
	}

	// Accepting it makes it public, and the proposer is told it's on.
	kim.mustDo("POST", base+"/claim", nil, http.StatusOK)
	rows = drainOutbox(t, pool)
	if got := dmRecipients(rows); !slices.Equal(got, []int64{userID(sam)}) {
		t.Fatalf("accept DMs = %v, want only the proposer", got)
	}
	for _, r := range rows {
		if r.kind == "dm" && !strings.Contains(r.text, "Kim accepted your proposal") {
			t.Fatalf("accept DM = %q", r.text)
		}
	}
	alice.mustDo("GET", base, nil, http.StatusOK)

	// A kiln master who accepts their own proposal isn't DMed about it.
	own := kim.mustDo("POST", "/api/firings", firingBody("bisque", "04", dayOf(e.now.Add(7*24*time.Hour)), "tiles", 20), http.StatusCreated)
	drainOutbox(t, pool)
	kim.mustDo("POST", fmt.Sprintf("/api/firings/%d/claim", int64(jget(own, "firing", "id").(float64))), nil, http.StatusOK)
	if got := dmRecipients(drainOutbox(t, pool)); len(got) != 0 {
		t.Fatalf("self-accept DMs = %v, want none", got)
	}
	upcoming, ics = publicBodies(t, e)
	if !strings.Contains(upcoming, "Sams secret glaze") || !strings.Contains(ics, "Sams secret glaze") {
		t.Fatalf("accepted firing missing from the public pages:\n%s\n%s", upcoming, ics)
	}
}

// fakeDiscord records the paths the notification worker calls.
type fakeDiscord struct {
	mu    sync.Mutex
	calls []string
}

func (f *fakeDiscord) serve(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.calls = append(f.calls, r.Method+" "+r.URL.Path)
		f.mu.Unlock()
		if r.URL.Path == "/users/@me/channels" {
			_, _ = w.Write([]byte(`{"id":"dm1"}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"msg1"}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (f *fakeDiscord) channelPosts() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if c == "POST /channels/D-CHAN/messages" {
			n++
		}
	}
	f.calls = nil
	return n
}

// Accepting a proposal posts the channel card, full or not (D87). A firing
// that's already full is booked publicly as full and takes no requests (D61).
func TestAcceptAnnouncesFullFiringsWithoutRequests(t *testing.T) {
	cfg := func(c *config.Config) { c.DiscordBotToken = "dt" }
	e, pool := newFiringEnvPool(t, cfg)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE settings SET discord_channel_id = 'D-CHAN'`); err != nil {
		t.Fatal(err)
	}
	fake := &fakeDiscord{}
	worker := notify.NewWorker(pool, NotifyConfig(&config.Config{AppBaseURL: "http://localhost", DiscordBotToken: "dt"}),
		slog.New(slog.DiscardHandler), notify.WorkerOptions{
			DiscordBaseURL: fake.serve(t).URL, Now: func() time.Time { return time.Now().Add(time.Minute) },
		})
	run := func() {
		t.Helper()
		if _, err := worker.RunOnce(ctx); err != nil {
			t.Fatal(err)
		}
	}
	assertAllSent := func() {
		t.Helper()
		var pending int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM notification_outbox WHERE status <> 'sent'`).Scan(&pending); err != nil {
			t.Fatal(err)
		}
		if pending != 0 {
			t.Fatalf("%d outbox rows not sent", pending)
		}
	}

	sam := e.login("Sam", false)
	alice := e.login("Alice", false)
	kim := e.login("Kim", true)

	open := sam.mustDo("POST", "/api/firings", firingBody("glaze", "6", dayOf(e.now.Add(72*time.Hour)), "mugs", 40), http.StatusCreated)
	// Two days after the open one: a firing books its day and the next (D64).
	full := sam.mustDo("POST", "/api/firings", firingBody("bisque", "04", dayOf(e.now.Add(120*time.Hour)), "a whole load", 100), http.StatusCreated)
	openBase := fmt.Sprintf("/api/firings/%d", int64(jget(open, "firing", "id").(float64)))
	fullBase := fmt.Sprintf("/api/firings/%d", int64(jget(full, "firing", "id").(float64)))
	run()
	if n := fake.channelPosts(); n != 0 {
		t.Fatalf("proposals posted %d channel cards", n)
	}

	// The KM sees whether accepting will announce it.
	if d := kim.mustDo("GET", fullBase, nil, http.StatusOK); jget(d, "firing", "fullness", "display_pct") != 100.0 {
		t.Fatalf("full proposal = %v", d["firing"])
	}

	d := kim.mustDo("POST", openBase+"/claim", nil, http.StatusOK)
	if jget(d, "firing", "announce") != true {
		t.Fatalf("open firing not announced: %v", d["firing"])
	}
	run()
	if n := fake.channelPosts(); n != 1 {
		t.Fatalf("accepting posted %d channel cards, want 1", n)
	}
	assertAllSent()

	d = kim.mustDo("POST", fullBase+"/claim", nil, http.StatusOK)
	if jget(d, "firing", "announce") != false || jget(d, "firing", "status") != "scheduled" {
		t.Fatalf("full firing = %v", d["firing"])
	}
	run()
	if n := fake.channelPosts(); n != 1 {
		t.Fatalf("a full firing posted %d channel cards, want 1", n)
	}
	assertAllSent()

	// Lowering fullness later doesn't open requests: the flag is set once.
	d = kim.mustDo("PUT", fullBase+"/fullness-override", map[string]any{"override_pct": 50}, http.StatusOK)
	if jget(d, "firing", "requests_open") != false {
		t.Fatalf("full-at-acceptance firing opened requests: %v", d["firing"])
	}

	// Booked on /upcoming as full, with requests closed.
	code, up := (&apiClient{e: e, c: newClient(t)}).do("GET", "/api/public/upcoming", nil)
	if code != http.StatusOK {
		t.Fatalf("upcoming = %d", code)
	}
	byType := map[string]map[string]any{}
	for _, f := range up["firings"].([]any) {
		byType[f.(map[string]any)["firing_type"].(string)] = f.(map[string]any)
	}
	if f := byType["bisque"]; f == nil || f["full"] != true || f["requests_open"] != false {
		t.Fatalf("full firing on /upcoming = %v", f)
	}
	if f := byType["glaze"]; f == nil || f["full"] != false || f["requests_open"] != true {
		t.Fatalf("open firing on /upcoming = %v", f)
	}
	// The calendar feed says it's full instead of promising a requests cutoff.
	_, ics := publicBodies(t, e)
	for _, ev := range strings.Split(ics, "BEGIN:VEVENT")[1:] {
		unfolded := strings.ReplaceAll(ev, "\r\n ", "")
		isFull := strings.Contains(unfolded, "Cone 04 bisque")
		if isFull && (strings.Contains(unfolded, "Requests close") || !strings.Contains(unfolded, `\nFull`)) {
			t.Fatalf("full firing's calendar event:\n%s", unfolded)
		}
		if !isFull && !strings.Contains(unfolded, "Requests close") {
			t.Fatalf("open firing's calendar event lost its cutoff:\n%s", unfolded)
		}
	}
	alice.mustDo("POST", fullBase+"/requests", map[string]any{"description": "x", "share_pct": 5, "cone": "04"}, http.StatusConflict)
	alice.mustDo("POST", openBase+"/requests", map[string]any{"description": "x", "share_pct": 5, "cone": "6"}, http.StatusOK)
}

// Kiln masters can decline a proposal with a reason; only the proposer is told.
func TestDeclineProposal(t *testing.T) {
	e, pool := newFiringEnvPool(t, func(c *config.Config) { c.NotificationsDryRun = true })
	carol := e.login("Carol", false)
	alice := e.login("Alice", false)
	kim := e.login("Kim", true)
	carolID := userID(carol)

	d := carol.mustDo("POST", "/api/firings", firingBody("glaze", "10", dayOf(e.now.Add(72*time.Hour)), "platters", 25), http.StatusCreated)
	id := int64(jget(d, "firing", "id").(float64))
	base := fmt.Sprintf("/api/firings/%d", id)
	drainOutbox(t, pool)

	// Only kiln masters decline; other members can't even see it.
	carol.mustDo("POST", base+"/decline", map[string]any{"reason": "changed my mind"}, http.StatusForbidden)
	alice.mustDo("POST", base+"/decline", map[string]any{"reason": "no"}, http.StatusNotFound)
	kim.mustDo("POST", base+"/decline", map[string]any{"reason": "  "}, http.StatusBadRequest)
	kim.mustDo("POST", base+"/decline", map[string]any{"reason": strings.Repeat("x", 501)}, http.StatusBadRequest)

	reason := "The cone 10 shelves are out for repair"
	d = kim.mustDo("POST", base+"/decline", map[string]any{"reason": reason}, http.StatusOK)
	if jget(d, "firing", "status") != "declined" || jget(d, "firing", "decline_reason") != reason {
		t.Fatalf("declined = %v", d["firing"])
	}
	rows := drainOutbox(t, pool)
	if got := dmRecipients(rows); !slices.Equal(got, []int64{carolID}) {
		t.Fatalf("decline DMs = %v, want only the proposer", got)
	}
	for _, r := range rows {
		if r.kind != "dm" {
			t.Fatalf("a decline must not touch the channel: %+v", r)
		}
		if !strings.Contains(r.text, reason) {
			t.Fatalf("decline DM = %q", r.text)
		}
	}
	events := map[string]bool{}
	for _, ev := range d["events"].([]any) {
		events[ev.(map[string]any)["type"].(string)] = true
	}
	if !events["declined"] {
		t.Fatalf("no declined event: %v", d["events"])
	}

	// It's terminal.
	kim.mustDo("POST", base+"/decline", map[string]any{"reason": "again"}, http.StatusConflict)
	kim.mustDo("POST", base+"/claim", nil, http.StatusConflict)
	kim.mustDo("POST", base+"/reschedule", map[string]any{"scheduled_date": dayOf(e.now.Add(96 * time.Hour))}, http.StatusConflict)

	// The proposer sees it (with the reason) under recently finished; other
	// members don't, and kiln masters see it only on the firing page.
	if d = carol.mustDo("GET", base, nil, http.StatusOK); jget(d, "firing", "decline_reason") != reason {
		t.Fatalf("proposer view = %v", d["firing"])
	}
	if ids := firingIDs(carol.mustDo("GET", "/api/firings", nil, http.StatusOK)); !slices.Contains(ids, id) {
		t.Fatalf("proposer's list is missing the declined proposal: %v", ids)
	}
	alice.mustDo("GET", base, nil, http.StatusNotFound)
	for name, c := range map[string]*apiClient{"alice": alice, "kim": kim} {
		if ids := firingIDs(c.mustDo("GET", "/api/firings", nil, http.StatusOK)); slices.Contains(ids, id) {
			t.Fatalf("%s's list shows the declined proposal: %v", name, ids)
		}
	}
	kim.mustDo("GET", base, nil, http.StatusOK)
	upcoming, ics := publicBodies(t, e)
	if strings.Contains(upcoming, "Cone 10") || strings.Contains(ics, "Cone 10") {
		t.Fatal("declined proposal leaked to the public pages")
	}
}

func newApprovalRunner(e *firingEnv, pool *pgxpool.Pool) *jobs.Runner {
	r := jobs.NewRunner(pool, NotifyConfig(&config.Config{AppBaseURL: "http://k", NotificationsDryRun: true}), nil,
		slog.New(slog.DiscardHandler))
	r.Now = func() time.Time { e.mu.Lock(); defer e.mu.Unlock(); return e.now }
	return r
}

// A proposal nobody took or declined expires at the end of its day (D62).
func TestAutoDeclineAtDayEnd(t *testing.T) {
	e, pool := newFiringEnvPool(t, func(c *config.Config) { c.NotificationsDryRun = true })
	sam := e.login("Sam", false)
	kim := e.login("Kim", true)
	samID := userID(sam)
	runner := newApprovalRunner(e, pool)
	tick := func(want int) []outboxRow {
		t.Helper()
		if n, err := runner.Tick(context.Background()); err != nil || n != want {
			t.Fatalf("tick: acted %d (want %d), err %v", n, want, err)
		}
		return drainOutbox(t, pool)
	}

	dayRef := e.now.Add(72 * time.Hour)
	d := sam.mustDo("POST", "/api/firings", firingBody("glaze", "6", dayOf(dayRef), "mugs", 30), http.StatusCreated)
	base := fmt.Sprintf("/api/firings/%d", int64(jget(d, "firing", "id").(float64)))
	// An accepted firing on the same day isn't touched. It's on a second kiln,
	// since one kiln can't take two firings that close together (D64).
	var secondKiln int64
	if err := pool.QueryRow(context.Background(), `INSERT INTO kilns (name) VALUES ('Second kiln') RETURNING id`).Scan(&secondKiln); err != nil {
		t.Fatal(err)
	}
	otherBody := firingBody("bisque", "04", dayOf(dayRef), "tiles", 30)
	otherBody["kiln_id"] = secondKiln
	other := kim.mustDo("POST", "/api/firings", otherBody, http.StatusCreated)
	otherBase := fmt.Sprintf("/api/firings/%d", int64(jget(other, "firing", "id").(float64)))
	kim.mustDo("POST", otherBase+"/claim", nil, http.StatusOK)
	drainOutbox(t, pool)

	// The cutoff and the day-of reminder still go to every kiln master, and
	// it's never called under-filled.
	e.advance(dayStart(dayRef).Add(-12*time.Hour + time.Minute).Sub(e.now))
	rows := tick(2)
	for _, r := range rows {
		if r.kind == "dm" && strings.Contains(r.text, "Cone 6 glaze") && strings.Contains(r.text, "only") {
			t.Fatalf("under-filled alert for a proposal: %q", r.text)
		}
	}
	e.advance(dayStart(dayRef).Add(8 * time.Hour).Sub(e.now))
	tick(2) // day-of reminders for both

	// Just before the day ends: still waiting.
	dayEnd := dayStart(dayRef).AddDate(0, 0, 1)
	e.advance(dayEnd.Add(-time.Minute).Sub(e.now))
	tick(0)
	if d = sam.mustDo("GET", base, nil, http.StatusOK); jget(d, "firing", "status") != "proposed" {
		t.Fatalf("before day end = %v", jget(d, "firing", "status"))
	}

	e.advance(time.Minute)
	rows = tick(1)
	if got := dmRecipients(rows); !slices.Equal(got, []int64{samID}) {
		t.Fatalf("auto-decline DMs = %v, want the proposer", got)
	}
	for _, r := range rows {
		if r.kind != "dm" || !strings.Contains(r.text, "No kiln master took this firing in time") {
			t.Fatalf("auto-decline row = %+v", r)
		}
	}
	d = sam.mustDo("GET", base, nil, http.StatusOK)
	if jget(d, "firing", "status") != "declined" || jget(d, "firing", "decline_reason") != "No kiln master took this firing in time" {
		t.Fatalf("after day end = %v", d["firing"])
	}
	declined := false
	for _, ev := range d["events"].([]any) {
		if m := ev.(map[string]any); m["type"] == "declined" && m["source"] == "system" {
			declined = true
		}
	}
	if !declined {
		t.Fatalf("no system declined event: %v", d["events"])
	}
	if d = kim.mustDo("GET", otherBase, nil, http.StatusOK); jget(d, "firing", "status") != "scheduled" {
		t.Fatalf("accepted firing = %v", jget(d, "firing", "status"))
	}

	// Exactly once. (Past the 2h missed-start grace, so the accepted firing has something due.)
	e.advance(2*time.Hour + time.Minute)
	for _, r := range tick(1) { // the accepted firing's missed-start check is the only thing left
		if r.userID == samID {
			t.Fatalf("proposer DMed again: %+v", r)
		}
	}
}

// Dropping an accepted firing keeps it accepted, on hold too (D63).
func TestDropKeepsStatus(t *testing.T) {
	e, pool := newFiringEnvPool(t, func(c *config.Config) { c.NotificationsDryRun = true })
	sam := e.login("Sam", false)
	kim := e.login("Kim", true)
	d := sam.mustDo("POST", "/api/firings", firingBody("glaze", "6", dayOf(e.now.Add(72*time.Hour)), "mugs", 30), http.StatusCreated)
	base := fmt.Sprintf("/api/firings/%d", int64(jget(d, "firing", "id").(float64)))

	// A proposal has no owner to drop, and can't be held or cancelled.
	kim.mustDo("POST", base+"/unclaim", nil, http.StatusConflict)
	kim.mustDo("POST", base+"/hold", map[string]any{"reason": "x"}, http.StatusConflict)
	kim.mustDo("POST", base+"/cancel", map[string]any{"reason": "x"}, http.StatusConflict)

	kim.mustDo("POST", base+"/claim", nil, http.StatusOK)
	kim.mustDo("POST", base+"/hold", map[string]any{"reason": "waiting"}, http.StatusOK)
	d = kim.mustDo("POST", base+"/unclaim", nil, http.StatusOK)
	if jget(d, "firing", "status") != "on_hold" || jget(d, "firing", "managed_by") != nil || jget(d, "firing", "announce") != true {
		t.Fatalf("dropped while held = %v", d["firing"])
	}
	// With no owner there's nothing to drop, so not even an admin is offered it.
	admin := e.loginWith("Ada", map[string]any{"admin": true})
	if d := admin.mustDo("GET", base, nil, http.StatusOK); jget(d, "can", "unclaim") != false || jget(d, "can", "claim") != true {
		t.Fatalf("admin on an unowned firing: %v", d["can"])
	}
	admin.mustDo("POST", base+"/unclaim", nil, http.StatusConflict)
	// Release always goes back to scheduled.
	d = kim.mustDo("POST", base+"/release", map[string]any{}, http.StatusOK)
	if jget(d, "firing", "status") != "scheduled" || jget(d, "firing", "requests_open") != true {
		t.Fatalf("released = %v", d["firing"])
	}
	drainOutbox(t, pool)
}
