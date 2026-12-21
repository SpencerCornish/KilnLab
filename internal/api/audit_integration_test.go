package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/spencercornish/kilnlab/internal/auth"
)

// activity fetches /api/admin/activity and returns its items.
func activity(t *testing.T, c *apiClient, query string) ([]map[string]any, any) {
	t.Helper()
	out := c.mustDo("GET", "/api/admin/activity"+query, nil, http.StatusOK)
	raw := out["items"].([]any)
	items := make([]map[string]any, len(raw))
	for i, v := range raw {
		items[i] = v.(map[string]any)
	}
	return items, out["next"]
}

func findAction(items []map[string]any, action string) map[string]any {
	for _, it := range items {
		if it["action"] == action {
			return it
		}
	}
	return nil
}

func TestActivityLogRecordsAdminActionsAndFirings(t *testing.T) {
	e := newFiringEnv(t)
	boss := e.loginWith("Boss", map[string]any{"admin": true})
	kim := e.login("Kim", true)
	mo := e.login("Mo", false)
	moID := jget(mo.mustDo("GET", "/api/me", nil, http.StatusOK), "id").(float64)
	bossID := jget(boss.mustDo("GET", "/api/me", nil, http.StatusOK), "id").(float64)

	// Admin only.
	mo.mustDo("GET", "/api/admin/activity", nil, http.StatusForbidden)
	kim.mustDo("GET", "/api/admin/activity", nil, http.StatusForbidden)
	boss.mustDo("GET", "/api/admin/activity?category=nope", nil, http.StatusBadRequest)
	boss.mustDo("GET", "/api/admin/activity?before=garbage", nil, http.StatusBadRequest)

	// Settings: only the changed fields are recorded; a no-op save records nothing.
	st := boss.mustDo("GET", "/api/admin/settings", nil, http.StatusOK)["settings"].(map[string]any)
	boss.mustDo("PUT", "/api/admin/settings", st, http.StatusOK)
	st["min_notice_hours"] = 24.0
	boss.mustDo("PUT", "/api/admin/settings", st, http.StatusOK)

	// People: granting twice records once; signing out is recorded.
	path := fmt.Sprintf("/api/admin/users/%v", moID)
	boss.mustDo("PATCH", path, map[string]any{"admin": true}, http.StatusNoContent)
	boss.mustDo("PATCH", path, map[string]any{"admin": true}, http.StatusNoContent)
	boss.mustDo("PATCH", path, map[string]any{"admin": false}, http.StatusNoContent)
	boss.mustDo("POST", path+"/sign-out", nil, http.StatusNoContent)

	// Kilns, profiles, blackouts.
	kiln := boss.mustDo("POST", "/api/admin/kilns", map[string]any{"name": "Big kiln", "active": true}, http.StatusCreated)
	kilnPath := fmt.Sprintf("/api/admin/kilns/%v", kiln["id"])
	boss.mustDo("PUT", kilnPath, map[string]any{"name": "Big kiln", "active": true, "shelf_count": 4}, http.StatusOK)
	prof := boss.mustDo("POST", "/api/admin/profiles", map[string]any{
		"kiln_id": kiln["id"], "name": "Bisque 04", "firing_type": "bisque", "cone": "04",
		"firing_minutes": 480, "cooldown_minutes": 720, "active": true,
	}, http.StatusCreated)
	boss.mustDo("DELETE", fmt.Sprintf("/api/admin/profiles/%v", prof["id"]), nil, http.StatusOK)
	day := dayOf(e.now.Add(30 * 24 * time.Hour))
	bo := boss.mustDo("POST", "/api/admin/blackouts", map[string]any{"kiln_id": kiln["id"], "start_date": day, "end_date": day, "reason": "elements"}, http.StatusCreated)
	boss.mustDo("DELETE", fmt.Sprintf("/api/admin/blackouts/%v", bo["id"]), nil, http.StatusNoContent)
	boss.mustDo("DELETE", fmt.Sprintf("/api/admin/blackouts/%v", bo["id"]), nil, http.StatusNotFound)

	// A firing change, from firing_events.
	body := firingBody("glaze", "6", dayOf(e.now.Add(72*time.Hour)), "mugs", 30)
	body["kiln_id"] = kiln["id"]
	f := kim.mustDo("POST", "/api/firings", body, http.StatusCreated)

	items, next := activity(t, boss, "")
	if next != nil {
		t.Fatalf("next = %v, want none for a short feed", next)
	}
	count := map[string]int{}
	for _, it := range items {
		count[it["action"].(string)]++
	}
	for action, want := range map[string]int{
		"auth.sign_in": 3, "settings.updated": 1, "user.admin_granted": 1, "user.admin_revoked": 1,
		"user.signed_out": 1, "kiln.created": 1, "kiln.updated": 1, "profile.created": 1,
		"profile.deactivated": 1, "blackout.created": 1, "blackout.deleted": 1, "created": 1,
	} {
		if count[action] != want {
			t.Errorf("%s: %d rows, want %d (all: %v)", action, count[action], want, count)
		}
	}

	// Newest first: the firing was the last thing done.
	if items[0]["kind"] != "firing" || items[0]["action"] != "created" || items[0]["firing_id"] != jget(f, "firing", "id") ||
		jget(items[0], "actor", "name") != "Kim" || items[0]["firing_title"] == nil {
		t.Fatalf("first item = %v", items[0])
	}

	set := findAction(items, "settings.updated")
	changes := jget(set, "details", "changes").([]any)
	if len(changes) != 1 || jget(changes[0].(map[string]any), "field") != "min_notice_hours" ||
		set["summary"] != "Changed studio settings: min notice hours" || jget(set, "actor", "name") != "Boss" ||
		set["category"] != "admin" || set["client_ip"] == nil {
		t.Fatalf("settings row = %v", set)
	}
	if s := findAction(items, "user.admin_granted")["summary"]; s != "Made Mo an admin" {
		t.Fatalf("grant summary = %v", s)
	}
	if s := findAction(items, "kiln.updated")["summary"]; s != "Changed kiln Big kiln: shelf count" {
		t.Fatalf("kiln summary = %v", s)
	}

	// Filters.
	auth, _ := activity(t, boss, "?category=auth")
	if len(auth) != 3 {
		t.Fatalf("auth category: %d items, want 3 sign-ins", len(auth))
	}
	firings, _ := activity(t, boss, "?category=firing")
	if len(firings) != 1 || firings[0]["kind"] != "firing" {
		t.Fatalf("firing category = %v", firings)
	}
	admin, _ := activity(t, boss, "?category=admin")
	for _, it := range admin {
		if it["category"] != "admin" {
			t.Fatalf("admin category returned %v", it)
		}
	}
	mine, _ := activity(t, boss, fmt.Sprintf("?actor=%v", moID))
	if len(mine) != 1 || mine[0]["action"] != "auth.sign_in" {
		t.Fatalf("Mo's activity = %v", mine)
	}
	bossOnly, _ := activity(t, boss, fmt.Sprintf("?actor=%v&category=firing", bossID))
	if len(bossOnly) != 0 {
		t.Fatalf("Boss made no firing changes, got %v", bossOnly)
	}
}

func TestActivityLogPagesAcrossSameTimestamp(t *testing.T) {
	e, pool := newFiringEnvPool(t)
	boss := e.loginWith("Boss", map[string]any{"admin": true})
	// 250 rows in one statement share now(), so only (kind, id) separates them.
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO audit_log (action, summary, source)
		SELECT 'member.signed_out', 'row ' || g, 'system' FROM generate_series(1, 250) g`); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	pages, q := 0, ""
	for {
		items, next := activity(t, boss, q)
		pages++
		for _, it := range items {
			key := fmt.Sprintf("%v/%v", it["kind"], it["id"])
			if seen[key] {
				t.Fatalf("page %d repeats %s", pages, key)
			}
			seen[key] = true
		}
		if next == nil {
			break
		}
		q = "?before=" + url.QueryEscape(next.(string))
		if pages > 5 {
			t.Fatal("paging doesn't end")
		}
	}
	if len(seen) != 251 || pages != 3 { // 250 + Boss's sign-in
		t.Fatalf("saw %d rows over %d pages, want 251 over 3", len(seen), pages)
	}
	sys, _ := activity(t, boss, "?category=system")
	if len(sys) != activityPageSize || sys[0]["category"] != "system" || sys[0]["actor"] != nil {
		t.Fatalf("system category: %d items, first %v", len(sys), sys[0])
	}
}

func TestActivityLogRecordsRefusedSignInAndSignOut(t *testing.T) {
	env := newTestEnv(t)
	env.discord.reject = auth.RejectNotInGuild
	c := newClient(t)
	resp, err := c.Get(env.srv.URL + "/api/auth/discord/start")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	env.discord.reject = ""
	env.discord.ident = &auth.Identity{Provider: "discord", ProviderUserID: "owner", Community: "artlab", DisplayName: "Cody"}
	resp, err = c.Get(env.srv.URL + "/api/auth/discord/start")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	ctx := context.Background()
	rows, err := env.pool.Query(ctx, `SELECT action, coalesce(actor_user_id, 0), summary, details->>'code', details ? 'bootstrap_admin'
		FROM audit_log ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type row struct {
		action, summary string
		actor           int64
		code            *string
		bootstrap       bool
	}
	var got []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.action, &r.actor, &r.summary, &r.code, &r.bootstrap); err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	if len(got) != 2 {
		t.Fatalf("audit rows = %+v", got)
	}
	if got[0].action != "auth.sign_in_refused" || got[0].actor != 0 || got[0].code == nil || *got[0].code != "not_in_guild" ||
		got[0].summary != "Sign-in with Discord refused (not in the ArtLab Discord server)" {
		t.Fatalf("refused row = %+v", got[0])
	}
	if got[1].action != "auth.sign_in" || got[1].actor == 0 || !got[1].bootstrap ||
		got[1].summary != "Signed in with Discord for the first time" {
		t.Fatalf("sign-in row = %+v", got[1])
	}
}
