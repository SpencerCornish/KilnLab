package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/spencercornish/kilnlab/internal/config"
)

// Admins can resend a sent or failed notification from the log (D85).
func TestResendNotification(t *testing.T) {
	e, pool := newFiringEnvPool(t, func(c *config.Config) { c.NotificationsDryRun = true })
	admin := e.loginWith("Ada", map[string]any{"admin": true})
	alice := e.login("Alice", false)
	kim := e.login("Kim", true)

	d := alice.mustDo("POST", "/api/firings", firingBody("glaze", "6", dayOf(e.now.Add(72*time.Hour)), "mugs", 30), http.StatusCreated)
	base := fmt.Sprintf("/api/firings/%d", int64(jget(d, "firing", "id").(float64)))
	drainOutbox(t, pool)
	kim.mustDo("POST", base+"/claim", nil, http.StatusOK) // two channel cards + a DM to Alice

	items := func(query string) []map[string]any {
		t.Helper()
		var out []map[string]any
		for _, it := range admin.mustDo("GET", "/api/admin/notifications"+query, nil, http.StatusOK)["items"].([]any) {
			out = append(out, it.(map[string]any))
		}
		return out
	}
	find := func(kind string) int64 {
		t.Helper()
		for _, it := range items("") {
			if it["kind"] == kind {
				return int64(it["id"].(float64))
			}
		}
		t.Fatalf("no %s row", kind)
		return 0
	}
	dmID, cardID := find("dm"), find("channel_upsert")
	resend := func(c *apiClient, id int64, body any, want int) map[string]any {
		t.Helper()
		return c.mustDo("POST", fmt.Sprintf("/api/admin/notifications/%d/resend", id), body, want)
	}

	// Still queued: nothing to resend yet.
	resend(admin, dmID, nil, http.StatusConflict)
	if _, err := pool.Exec(context.Background(), `UPDATE notification_outbox SET status = 'failed', last_error = 'Missing Access'`); err != nil {
		t.Fatal(err)
	}

	resend(kim, dmID, nil, http.StatusForbidden) // admins only
	resend(admin, 999999, nil, http.StatusNotFound)
	resend(admin, dmID, map[string]any{"repost": true}, http.StatusBadRequest) // DMs can't be "reposted"

	// A DM goes again, word for word, to the same person.
	newDM := int64(resend(admin, dmID, nil, http.StatusCreated)["id"].(float64))
	// A card is refreshed even if unchanged, or posted fresh with repost.
	newCard := int64(resend(admin, cardID, map[string]any{"repost": true}, http.StatusCreated)["id"].(float64))

	pending := items("?status=pending")
	if len(pending) != 2 {
		t.Fatalf("pending after resend = %v", pending)
	}
	byID := map[int64]map[string]any{}
	for _, it := range pending {
		byID[int64(it["id"].(float64))] = it
	}
	var orig map[string]any
	for _, it := range items("?status=failed") {
		if int64(it["id"].(float64)) == dmID {
			orig = it
		}
	}
	dm, card := byID[newDM], byID[newCard]
	if dm == nil || card == nil || orig == nil {
		t.Fatalf("rows: dm=%v card=%v orig=%v", dm, card, orig)
	}
	if jget(dm, "payload", "text") != jget(orig, "payload", "text") || jget(dm, "payload", "user_id") != jget(orig, "payload", "user_id") ||
		dm["recipient_name"] != "Alice" || jget(dm, "payload", "resend_of") != float64(dmID) || dm["platform"] != orig["platform"] {
		t.Fatalf("resent DM = %v (original %v)", dm, orig)
	}
	if jget(card, "payload", "force") != true || jget(card, "payload", "repost") != true || jget(card, "payload", "resend_of") != float64(cardID) {
		t.Fatalf("resent card payload = %v", card["payload"])
	}
}
