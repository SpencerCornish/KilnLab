package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/spencercornish/kilnlab/internal/db"
	"github.com/spencercornish/kilnlab/internal/firing"
	"github.com/spencercornish/kilnlab/internal/notify"
)

// ── Waiting firings (D65) ───────────────────────────────────────────────────
//
// A new proposal for the same kiln, firing type and cone as an on-hold firing
// joins it instead of starting a new one: the waiting firing takes the
// proposal's day, goes back to scheduled, and the proposer's work becomes an
// approved request. It happens automatically; the proposer isn't asked.

// findWaiting locks the oldest on-hold firing a proposal by userID for snap on
// kilnID would join, if there is one. Firings the proposer is already in are
// skipped, so they get a normal proposal instead.
func findWaiting(ctx context.Context, q *db.Queries, kilnID int64, snap profileSnapshot, userID int64) (db.Firing, bool, error) {
	f, err := q.FindWaitingFiring(ctx, db.FindWaitingFiringParams{
		KilnID: kilnID, FiringType: snap.FiringType, Cone: snap.Cone, UserID: userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Firing{}, false, nil
	}
	if err != nil {
		return db.Firing{}, false, err
	}
	// The query is the SQL form of the rule; hold it to the pure version too.
	held := firing.Held{Status: f.Status, KilnID: f.KilnID, FiringType: f.FiringType, Cone: f.Cone}
	if !firing.MatchesWaiting(held, kilnID, snap.FiringType, snap.Cone) {
		return db.Firing{}, false, nil
	}
	return f, true, nil
}

// joinWork is the proposer's work, already validated by handleCreateFiring.
type joinWork struct {
	description string // the proposal's description with its notes appended
	share       int32
	cone        string
	clayBody    *string
}

// joinDescription appends the proposal's notes to its description, since a
// request has no separate notes, and keeps it within a request's limit.
func joinDescription(description, notes string) string {
	if notes == "" {
		return description
	}
	s := description + "\n\nNotes: " + notes
	if r := []rune(s); len(r) > maxDescription {
		s = string(r[:maxDescription-1]) + "…"
	}
	return s
}

// joinWaiting moves held to day, puts it back on, and adds u's work as an
// approved request, all in the caller's transaction. The owner and profile
// stay as they are, and so does the announce flag (D61 never recomputes it).
// handleCreateFiring has already checked the day against minimum notice,
// blackouts and the kiln's other firings.
func (s *Server) joinWaiting(ctx context.Context, q *db.Queries, held db.Firing, u *currentUser, day time.Time, w joinWork) error {
	to, err := firing.Join(stateOf(held))
	if err != nil {
		return err
	}
	// Everyone already in it, before the joiner is added.
	participants, err := q.ListParticipants(ctx, db.ListParticipantsParams{
		FiringID: held.ID, Statuses: []string{string(db.RequestStatusPending), string(db.RequestStatusApproved)},
	})
	if err != nil {
		return err
	}
	// The same move a reschedule makes: requests cutoff and job markers re-arm.
	if !day.Equal(held.ScheduledDate) {
		if err := s.moveDay(ctx, q, held, u, day, nil); err != nil {
			return err
		}
	}
	back := fmt.Sprintf("Back on: %s's proposal joined it", u.DisplayName)
	if _, err := s.changeStatus(ctx, q, held, u, to, nil, nil, &back); err != nil {
		return err
	}

	glazed := firing.JoinGlazed(held.FiringType)
	var compat *string
	if c := firing.Compatibility(held.FiringType, held.Cone, w.cone, glazed); c != "" {
		compat = &c
	}
	if _, err := q.CreateApprovedRequest(ctx, db.CreateApprovedRequestParams{
		FiringID: held.ID, UserID: u.ID, Description: w.description, EstimatedSharePct: w.share,
		Cone: w.cone, ClayBody: w.clayBody, Glazed: glazed, CompatibilityWarning: compat,
	}); err != nil {
		return err
	}
	note := fmt.Sprintf("%s joined with %d%%", u.DisplayName, w.share)
	if err := s.logEvent(ctx, q, held, u, firing.EventJoined, nil, nil, &note); err != nil {
		return err
	}

	f, err := q.GetFiring(ctx, held.ID)
	if err != nil {
		return err
	}
	url := notify.FiringURL(s.cfg.AppBaseURL, f.ID)
	// The owner, or every kiln master if no one runs it (D63). Queued first:
	// someone who is both owner and participant gets the fuller alert.
	kms, _, err := s.responsibleKMs(ctx, q, f)
	if err != nil {
		return err
	}
	var batch notify.Batch // card edit, posted only if it was announced
	batch.ThreadReply(notify.ThreadBackOn(f.ScheduledDate))
	batch.DM(kms, notify.AlertJoined(f, u.DisplayName, w.share, url))
	batch.DM(participants, notify.DMBackOn(f, url))
	return notify.Enqueue(ctx, q, s.notifyCfg, f.ID, u.ID, &batch)
}

// waitingDTO is an on-hold firing a proposal could join, for the propose form.
// No id, title or names: just enough to say a proposal will join one.
type waitingDTO struct {
	KilnID        int64  `json:"kiln_id"`
	FiringType    string `json:"firing_type"`
	Cone          string `json:"cone"`
	ScheduledDate Day    `json:"scheduled_date"`
}

// waitingFor lists the on-hold firings a proposal by userID could join,
// oldest first, matching what handleCreateFiring would pick.
func (s *Server) waitingFor(ctx context.Context, userID int64) ([]waitingDTO, error) {
	rows, err := s.queries.ListWaitingFirings(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]waitingDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, waitingDTO{KilnID: r.KilnID, FiringType: r.FiringType, Cone: r.Cone, ScheduledDate: Day(r.ScheduledDate)})
	}
	return out, nil
}
