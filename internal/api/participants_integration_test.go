package api

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spencercornish/kilnlab/internal/config"
)

// A kiln master works someone in (D83): their work goes in already approved,
// even after requests close, and they're DMed.
func TestAddParticipant(t *testing.T) {
	e, pool := newFiringEnvPool(t, func(c *config.Config) { c.NotificationsDryRun = true })
	alice := e.login("Alice", false) // proposer
	marin := e.login("Marin", false)
	bob := e.login("Bob", false)
	kim := e.login("Kim", true)
	id := func(c *apiClient) int64 {
		return int64(jget(c.mustDo("GET", "/api/me", nil, http.StatusOK), "id").(float64))
	}
	aliceID, marinID, bobID := id(alice), id(marin), id(bob)

	d := alice.mustDo("POST", "/api/firings", firingBody("glaze", "6", dayOf(e.now.Add(72*time.Hour)), "mugs", 30), http.StatusCreated)
	base := fmt.Sprintf("/api/firings/%d", int64(jget(d, "firing", "id").(float64)))
	add := func(c *apiClient, body map[string]any, want int) map[string]any {
		t.Helper()
		return c.mustDo("POST", base+"/participants", body, want)
	}

	// Nobody is added to a private proposal.
	add(kim, map[string]any{"user_id": marinID, "share_pct": 20}, http.StatusConflict)
	kim.mustDo("POST", base+"/claim", nil, http.StatusOK)
	drainOutbox(t, pool)

	// The picker and the action are for kiln masters only.
	alice.mustDo("GET", "/api/people", nil, http.StatusForbidden)
	people := kim.mustDo("GET", "/api/people", nil, http.StatusOK)["items"].([]any)
	if !slices.ContainsFunc(people, func(p any) bool { return p.(map[string]any)["name"] == "Marin" }) {
		t.Fatalf("people = %v", people)
	}
	if jget(alice.mustDo("GET", base, nil, http.StatusOK), "can", "add_people") != false {
		t.Fatal("members can't add people")
	}
	if jget(kim.mustDo("GET", base, nil, http.StatusOK), "can", "add_people") != true {
		t.Fatal("kiln masters can add people")
	}
	add(alice, map[string]any{"user_id": marinID, "share_pct": 20}, http.StatusForbidden)

	// Bad targets.
	add(kim, map[string]any{"user_id": aliceID, "share_pct": 20}, http.StatusConflict) // the proposer
	add(kim, map[string]any{"user_id": 999999, "share_pct": 20}, http.StatusBadRequest)
	add(kim, map[string]any{"user_id": marinID, "share_pct": 0}, http.StatusBadRequest)

	// Added: approved, counted in fullness, logged, and Marin is DMed.
	d = add(kim, map[string]any{"user_id": marinID, "share_pct": 20}, http.StatusOK)
	reqs := d["requests"].([]any)
	if len(reqs) != 1 {
		t.Fatalf("requests = %v", reqs)
	}
	r := reqs[0].(map[string]any)
	if jget(r, "user", "id") != float64(marinID) || r["status"] != "approved" || r["description"] != "Added by Kim" || r["cone"] != "6" {
		t.Fatalf("added request = %v", r)
	}
	if jget(d, "firing", "fullness", "calculated_pct") != 50.0 {
		t.Fatalf("fullness = %v", jget(d, "firing", "fullness"))
	}
	events := d["events"].([]any)
	last := events[len(events)-1].(map[string]any)
	if last["type"] != "participant_added" || last["note"] != "Kim added Marin (20%)" {
		t.Fatalf("last event = %v", last)
	}
	rows := drainOutbox(t, pool)
	if got := dmRecipients(rows); !slices.Equal(got, []int64{marinID}) {
		t.Fatalf("DMs = %v, want Marin", got)
	}
	for _, row := range rows {
		if row.kind == "dm" && !strings.Contains(row.text, "Kim added you to") {
			t.Fatalf("DM text = %q", row.text)
		}
	}
	if !slices.ContainsFunc(rows, func(r outboxRow) bool { return r.kind == "channel_upsert" }) {
		t.Fatal("the card should be refreshed")
	}
	if d = marin.mustDo("GET", base, nil, http.StatusOK); jget(d, "my_request", "status") != "approved" {
		t.Fatalf("Marin's view = %v", d["my_request"])
	}

	// Once in, they can't be added twice.
	add(kim, map[string]any{"user_id": marinID, "share_pct": 10}, http.StatusConflict)

	// After requests close, a kiln master can still work someone in, and is
	// warned if it overfills.
	kim.mustDo("PUT", base+"/requests-window", map[string]any{"closed": true}, http.StatusOK)
	d = add(kim, map[string]any{"user_id": bobID, "share_pct": 60, "description": "2 big platters"}, http.StatusOK)
	if w := d["warnings"].([]any); len(w) != 1 || !strings.Contains(w[0].(string), "adds up to 110%") {
		t.Fatalf("warnings = %v", w)
	}
	// Later, Bob (who is in it now) hears about changes like everyone else.
	drainOutbox(t, pool)
	kim.mustDo("POST", base+"/cancel", map[string]any{"reason": "kiln broke"}, http.StatusOK)
	if got := dmRecipients(drainOutbox(t, pool)); !slices.Contains(got, bobID) || !slices.Contains(got, marinID) {
		t.Fatalf("cancel DMs = %v, want Bob and Marin included", got)
	}

	// Not once it's over.
	carol := e.login("Carol", false)
	add(kim, map[string]any{"user_id": id(carol), "share_pct": 10}, http.StatusConflict)
}
