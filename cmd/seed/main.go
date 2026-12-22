// Command seed fills the dev database with sample users and firings in
// various states. Users match the dev login form, so you can sign in as any
// of them by name: Kim (kiln master), Sam, Alice, Bob (BMS), Carol. Sam's
// cone 6 proposal is waiting for Kim to accept it, and Carol's cone 10 one was
// declined; only they (and Kim) can see those. Bob's cone 10 glaze is on hold
// waiting for more work: a cone 10 glaze proposal from anyone else joins it.
//
//	make seed           # refuses if firings already exist
//	go run ./cmd/seed -force
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/spencercornish/kilnlab/internal/db"
	"github.com/spencercornish/kilnlab/internal/firing"
)

type seedUser struct {
	name       string
	community  string // artlab | bms
	kilnMaster bool
}

var users = []seedUser{
	{"Kim", "artlab", true},
	{"Sam", "artlab", false},
	{"Alice", "artlab", false},
	{"Bob", "bms", false},
	{"Carol", "artlab", false},
}

type seedProfile struct {
	name     string
	typ      string
	cone     string
	firing   time.Duration
	cooldown time.Duration
}

var profiles = []seedProfile{
	{"Cone 06 Bisque — fast", "bisque", "06", 8 * time.Hour, 12 * time.Hour},
	{"Cone 6 Glaze — standard", "glaze", "6", 10 * time.Hour, 14 * time.Hour},
	{"Cone 10 Glaze — slow", "glaze", "10", 14 * time.Hour, 24 * time.Hour},
}

type seedRequest struct {
	user   string
	share  int32
	cone   string
	glazed bool
	desc   string
	status db.RequestStatus
}

type seedFiring struct {
	proposer   string
	profile    string
	in         time.Duration // from now
	share      int32
	desc       string
	status     db.FiringStatus
	owner      string // the KM who accepted it; empty = unclaimed (only for proposed/declined)
	holdReason string
	cancel     string
	decline    string        // declined proposals: the reason sent to the proposer
	startedAgo time.Duration // 0 = not started
	requests   []seedRequest
}

// Live firings on the kiln are at least 2 days apart: a firing books its day
// and the next (D64). seedOne refuses fixtures that break that.
var firings = []seedFiring{
	{
		proposer: "Alice", profile: "Cone 6 Glaze — standard", in: -4 * time.Hour, share: 60, desc: "Dinner plates",
		status: firing.Firing, owner: "Kim", startedAgo: 3 * time.Hour,
		requests: []seedRequest{{"Carol", 30, "6", true, "Mugs", db.RequestStatusApproved}},
	},
	{
		proposer: "Kim", profile: "Cone 06 Bisque — fast", in: 48 * time.Hour, share: 40, desc: "Greenware from the Tuesday class",
		status: firing.Scheduled, owner: "Kim",
		requests: []seedRequest{
			{"Alice", 30, "06", false, "6 bowls, 2 plates", db.RequestStatusApproved},
			{"Bob", 15, "06", false, "Tiles", db.RequestStatusPending},
		},
	},
	{
		proposer: "Alice", profile: "Cone 6 Glaze — standard", in: 5 * 24 * time.Hour, share: 30, desc: "4 mugs, 2 medium bowls",
		status: firing.Scheduled, owner: "Kim",
		requests: []seedRequest{
			{"Bob", 25, "6", true, "A planter and 3 cups", db.RequestStatusPending},
			{"Carol", 20, "5", true, "Small vases", db.RequestStatusPending}, // cone mismatch
		},
	},
	{
		proposer: "Bob", profile: "Cone 10 Glaze — slow", in: 8 * 24 * time.Hour, share: 15, desc: "Test tiles",
		status: firing.OnHold, owner: "Kim", holdReason: "Not enough cone 10 work yet",
	},
	{
		proposer: "Carol", profile: "Cone 6 Glaze — standard", in: 30 * time.Hour, share: 20, desc: "Bowls",
		status: firing.Cancelled, owner: "Kim", cancel: "Kiln element being replaced",
	},
	// Private: waiting for a kiln master to accept it (only Sam and Kim see it).
	{
		proposer: "Sam", profile: "Cone 6 Glaze — standard", in: 11 * 24 * time.Hour, share: 50, desc: "Dinnerware set",
		status: firing.Proposed,
	},
	// Declined: only Carol (and Kim) see it, with the reason.
	{
		proposer: "Carol", profile: "Cone 10 Glaze — slow", in: 3 * 24 * time.Hour, share: 25, desc: "Two large platters",
		status: firing.Declined, owner: "Kim", decline: "The cone 10 shelves are out for repair until next month",
	},
	// Full when accepted: booked on /upcoming as "Full", posted as full (D87), no requests.
	{
		proposer: "Sam", profile: "Cone 06 Bisque — fast", in: 14 * 24 * time.Hour, share: 100, desc: "A whole load of class greenware",
		status: firing.Scheduled, owner: "Kim",
	},
}

func main() {
	force := flag.Bool("force", false, "seed even if firings already exist")
	flag.Parse()
	_ = godotenv.Load()
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set (see .env)")
	}
	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM firings`).Scan(&n); err != nil {
		log.Fatal(err)
	}
	if n > 0 && !*force {
		log.Fatalf("%d firings already exist; run `make db-reset` first or pass -force", n)
	}

	ids := map[string]int64{}
	for _, u := range users {
		id, err := upsertUser(ctx, pool, u)
		if err != nil {
			log.Fatal(err)
		}
		ids[u.name] = id
	}

	err = db.InTx(ctx, pool, func(q *db.Queries) error {
		st, err := q.GetSettings(ctx)
		if err != nil {
			return err
		}
		kilns, err := q.ListKilns(ctx) // active first
		if err != nil {
			return err
		}
		kiln := kilns[0]
		profileIDs, err := ensureProfiles(ctx, q, kiln.ID)
		if err != nil {
			return err
		}
		loc, _ := time.LoadLocation(st.Timezone)
		for _, sf := range firings {
			if err := seedOne(ctx, q, ids, profileIDs, kiln.ID, st.RequestCutoffHours, loc, sf); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Seeded %d users and %d firings. Sign in with the dev login as: %s\n",
		len(users), len(firings), names())
}

func names() string {
	var out []string
	for _, u := range users {
		out = append(out, u.name)
	}
	return strings.Join(out, ", ")
}

// upsertUser creates the same user/account the dev login form would.
func upsertUser(ctx context.Context, pool *pgxpool.Pool, u seedUser) (int64, error) {
	provider := "discord"
	if u.community == "bms" {
		provider = "slack"
	}
	pid := "dev-" + strings.ToLower(u.name)
	var id int64
	err := pool.QueryRow(ctx, `SELECT user_id FROM accounts WHERE provider = $1 AND provider_user_id = $2`, provider, pid).Scan(&id)
	if !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	err = pool.QueryRow(ctx, `
		WITH u AS (
			INSERT INTO users (display_name, community) VALUES ($1, $2) RETURNING id
		)
		INSERT INTO accounts (user_id, provider, provider_user_id, provider_team_or_guild_id, is_kiln_master)
		SELECT id, $3, $4, '', $5 FROM u
		RETURNING user_id`,
		u.name, u.community, provider, pid, u.kilnMaster).Scan(&id)
	return id, err
}

func ensureProfiles(ctx context.Context, q *db.Queries, kilnID int64) (map[string]db.FiringProfile, error) {
	existing, err := q.ListProfiles(ctx)
	if err != nil {
		return nil, err
	}
	byName := map[string]db.FiringProfile{}
	for _, p := range existing {
		if p.KilnID == kilnID {
			byName[p.Name] = p
		}
	}
	for _, sp := range profiles {
		if _, ok := byName[sp.name]; ok {
			continue
		}
		p, err := q.CreateProfile(ctx, db.CreateProfileParams{
			KilnID: kilnID, Name: sp.name, FiringType: sp.typ, Cone: sp.cone,
			FiringMinutes: int32(sp.firing / time.Minute), CooldownMinutes: int32(sp.cooldown / time.Minute), Active: true,
		})
		if err != nil {
			return nil, err
		}
		byName[sp.name] = p
	}
	return byName, nil
}

func seedOne(ctx context.Context, q *db.Queries, ids map[string]int64, profiles map[string]db.FiringProfile, kilnID int64, cutoff int32, loc *time.Location, sf seedFiring) error {
	profile, ok := profiles[sf.profile]
	if !ok {
		return fmt.Errorf("unknown seed profile %q", sf.profile)
	}
	// Firings are booked by day: the studio-local day sf.in from now.
	day := firing.DayOf(time.Now().In(loc).Add(sf.in), loc)
	if slices.Contains(firing.LiveForBooking, sf.status) {
		booked, err := q.ListBookedDays(ctx, db.ListBookedDaysParams{KilnID: kilnID, Statuses: liveStatuses()})
		if err != nil {
			return err
		}
		days := make([]time.Time, len(booked))
		for i, b := range booked {
			days[i] = b.ScheduledDate
		}
		if other, clash := firing.DayConflict(day, days); clash {
			return fmt.Errorf("seed firing %q on %s clashes with the firing on %s (kiln days, D64)",
				sf.desc, firing.DayLabel(day), firing.DayLabel(other))
		}
	}
	created := time.Now().Add(-24 * time.Hour)
	f, err := q.CreateFiring(ctx, db.CreateFiringParams{
		KilnID: kilnID, ProposedByUserID: ids[sf.proposer], ProfileID: &profile.ID,
		FiringType: profile.FiringType, Cone: profile.Cone, Title: profile.Name,
		ScheduledDate: day, FiringMinutes: profile.FiringMinutes, CooldownMinutes: profile.CooldownMinutes,
		ProposerDescription: sf.desc, ProposerSharePct: sf.share, ProposerCone: profile.Cone,
		RequestsCloseAt: firing.RequestsCloseAt(firing.DayStart(day, loc), cutoff),
	})
	if err != nil {
		return err
	}
	event := func(actor string, typ string, from, to *db.FiringStatus, note string, at time.Time) error {
		var n *string
		if note != "" {
			n = &note
		}
		id := ids[actor]
		return q.InsertEvent(ctx, db.InsertEventParams{FiringID: f.ID, ActorUserID: &id, Type: typ,
			FromStatus: from, ToStatus: to, OccurredAt: at, Note: n, Source: db.EventSourceWeb})
	}
	proposed := firing.Proposed
	if err := event(sf.proposer, firing.EventCreated, nil, &proposed, "", created); err != nil {
		return err
	}

	// Proposals are private until a kiln master accepts (claims) or declines
	// them, so that comes first; requests only open on announced firings.
	at := created.Add(time.Hour)
	switch {
	case sf.status == firing.Declined:
		declined := firing.Declined
		if f, err = q.DeclineFiring(ctx, db.DeclineFiringParams{ID: f.ID, Reason: &sf.decline}); err != nil {
			return err
		}
		return event(sf.owner, firing.EventDeclined, &proposed, &declined, sf.decline, at)
	case sf.status == firing.Proposed:
		if len(sf.requests) > 0 || sf.owner != "" {
			return fmt.Errorf("a proposed firing can't have requests or an owner")
		}
		return nil
	case sf.owner == "":
		return fmt.Errorf("%s firing needs the kiln master who accepted it", sf.status)
	}
	owner := ids[sf.owner]
	announce := firing.AnnounceOnAccept(firing.ComputeFullness(sf.share, nil, nil).Display)
	if f, err = q.ClaimFiring(ctx, db.ClaimFiringParams{ID: f.ID, UserID: &owner, Announce: announce}); err != nil {
		return err
	}
	scheduled := firing.Scheduled
	note := fmt.Sprintf("%s accepted and took this firing", sf.owner)
	if !announce {
		note += " (full, so it won't take requests)"
	}
	if err := event(sf.owner, firing.EventClaimed, &proposed, &scheduled, note, at); err != nil {
		return err
	}
	if !announce && len(sf.requests) > 0 {
		return fmt.Errorf("a firing that was full when accepted can't have requests")
	}

	for i, r := range sf.requests {
		at := created.Add(time.Duration(i+2) * time.Hour)
		var compat *string
		if c := firing.Compatibility(profile.FiringType, profile.Cone, r.cone, r.glazed); c != "" {
			compat = &c
		}
		rq, err := q.CreateRequest(ctx, db.CreateRequestParams{
			FiringID: f.ID, UserID: ids[r.user], Description: r.desc, EstimatedSharePct: r.share,
			Cone: r.cone, Glazed: r.glazed, CompatibilityWarning: compat,
		})
		if err != nil {
			return err
		}
		if err := event(r.user, firing.EventRequestSubmitted, nil, nil, fmt.Sprintf("%s requested %d%%", r.user, r.share), at); err != nil {
			return err
		}
		if r.status == db.RequestStatusApproved {
			km := ids["Kim"]
			if _, err := q.DecideRequest(ctx, db.DecideRequestParams{ID: rq.ID, Status: r.status, DecidedByUserID: &km}); err != nil {
				return err
			}
			if err := event("Kim", firing.EventRequestApproved, nil, nil,
				fmt.Sprintf("Approved %s's request (%d%%)", r.user, r.share), at.Add(30*time.Minute)); err != nil {
				return err
			}
		}
	}

	at = created.Add(8 * time.Hour)
	setStatus := func(to db.FiringStatus, hold, cancel *string, note string) error {
		from := f.Status
		var err error
		f, err = q.SetFiringStatus(ctx, db.SetFiringStatusParams{ID: f.ID, Status: to, HoldReason: hold, CancelReason: cancel})
		if err != nil {
			return err
		}
		return event("Kim", firing.EventStatusChange, &from, &to, note, at)
	}
	switch sf.status {
	case firing.OnHold:
		if err := setStatus(firing.OnHold, &sf.holdReason, nil, sf.holdReason); err != nil {
			return err
		}
	case firing.Cancelled:
		if err := setStatus(firing.Cancelled, nil, &sf.cancel, sf.cancel); err != nil {
			return err
		}
	}
	if sf.status == firing.Firing {
		started := time.Now().Add(-sf.startedAgo).Truncate(time.Minute)
		firingEnds, unloadable := firing.PlannedTimings(started, profile.FiringMinutes, profile.CooldownMinutes)
		coolingAt := (*time.Time)(nil)
		if f.Status == firing.Cooling {
			coolingAt = &firingEnds
		}
		if _, err = q.AdvanceFiring(ctx, db.AdvanceFiringParams{ID: f.ID, Status: firing.Firing,
			StartedAt: &started, FiringEndsAt: &firingEnds, UnloadableAt: &unloadable, CoolingAt: coolingAt}); err != nil {
			return err
		}
		from, to := firing.Scheduled, firing.Firing
		if err := q.InsertEvent(ctx, db.InsertEventParams{FiringID: f.ID, ActorUserID: ptr(ids["Kim"]), Type: firing.EventStatusChange,
			FromStatus: &from, ToStatus: &to, OccurredAt: started,
			Note:   ptr(fmt.Sprintf("%s firing, %s cooldown", formatDuration(profile.FiringMinutes), formatDuration(profile.CooldownMinutes))),
			Source: db.EventSourceKilnQr}); err != nil {
			return err
		}
	}
	return nil
}

func formatDuration(min int32) string {
	h, m := min/60, min%60
	switch {
	case h == 0:
		return fmt.Sprintf("%dm", m)
	case m == 0:
		return fmt.Sprintf("%dh", h)
	default:
		return fmt.Sprintf("%dh %dm", h, m)
	}
}

func ptr[T any](v T) *T { return &v }

// liveStatuses is firing.LiveForBooking as the text values the queries take.
func liveStatuses() []string {
	out := make([]string, len(firing.LiveForBooking))
	for i, st := range firing.LiveForBooking {
		out[i] = string(st)
	}
	return out
}
