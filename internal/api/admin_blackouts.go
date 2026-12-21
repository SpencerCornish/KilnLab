package api

import (
	"context"
	"net/http"
	"time"

	"github.com/spencercornish/kilnlab/internal/audit"
	"github.com/spencercornish/kilnlab/internal/db"
	"github.com/spencercornish/kilnlab/internal/firing"
)

// ── Kiln blackouts (admin-only availability blocks) ─────────────────────────

type blackoutDTO struct {
	ID        int64  `json:"id"`
	KilnID    int64  `json:"kiln_id"`
	StartDate Day    `json:"start_date"`
	EndDate   Day    `json:"end_date"`
	Reason    string `json:"reason"`
}

func toBlackoutDTO(b db.KilnBlackout) blackoutDTO {
	return blackoutDTO{ID: b.ID, KilnID: b.KilnID, StartDate: Day(b.StartDate), EndDate: Day(b.EndDate), Reason: b.Reason}
}

// blackoutForDay reports the blackout covering day for a kiln, if any.
func (s *Server) blackoutForDay(ctx context.Context, q *db.Queries, kilnID int64, day time.Time) (firing.Blackout, bool, error) {
	rows, err := q.ListBlackoutsForKiln(ctx, kilnID)
	if err != nil {
		return firing.Blackout{}, false, err
	}
	ranges := make([]firing.Blackout, len(rows))
	for i, b := range rows {
		ranges[i] = firing.Blackout{Start: b.StartDate, End: b.EndDate, Reason: b.Reason}
	}
	b, ok := firing.BlackoutForDay(day, ranges)
	return b, ok, nil
}

// requireAvailable rejects a day the kiln is blacked out. Blackouts are a hard
// block for everyone, including kiln masters; there is no override.
func (s *Server) requireAvailable(ctx context.Context, q *db.Queries, kilnID int64, day time.Time) error {
	b, blocked, err := s.blackoutForDay(ctx, q, kilnID, day)
	if err != nil {
		return err
	}
	if !blocked {
		return nil
	}
	if b.Reason != "" {
		return conflict("%s is unavailable (%s)", firing.DayLabel(day), b.Reason)
	}
	return conflict("%s is unavailable", firing.DayLabel(day))
}

// liveForBooking is firing.LiveForBooking as the text values the queries take.
func liveForBooking() []string {
	out := make([]string, len(firing.LiveForBooking))
	for i, s := range firing.LiveForBooking {
		out[i] = string(s)
	}
	return out
}

// checkKilnFree rejects a day whose kiln days (the day and the next) overlap
// another live firing on the kiln (D64). excludeID is the firing being moved,
// or 0 for a new one. Like blackouts it binds everyone, with no override. The
// message names the day and the firing's title only, never its proposer.
//
// It takes a per-kiln transaction lock first, so call it inside the
// transaction that books the day.
func (s *Server) checkKilnFree(ctx context.Context, q *db.Queries, kilnID int64, day time.Time, excludeID int64) error {
	// int32 is only the lock key: if an id ever wrapped, two kilns would share
	// a lock, which is slower but still correct.
	if err := q.LockKilnBooking(ctx, int32(kilnID)); err != nil {
		return err
	}
	rows, err := q.ListBookedDays(ctx, db.ListBookedDaysParams{
		KilnID: kilnID, ExcludeFiringID: excludeID, Statuses: liveForBooking(),
	})
	if err != nil {
		return err
	}
	days := make([]time.Time, len(rows))
	for i, r := range rows {
		days[i] = r.ScheduledDate
	}
	other, clash := firing.DayConflict(day, days)
	if !clash {
		return nil
	}
	for _, r := range rows {
		if r.ScheduledDate.Equal(other) {
			return conflict("%s is booked: %s needs %s to fire and the next day to cool",
				firing.DayLabel(day), r.Title, firing.DayLabel(r.ScheduledDate))
		}
	}
	return conflict("%s is booked", firing.DayLabel(day))
}

// bookedDTO is one live firing's kiln days, for the propose form. It carries
// no id or title, since proposals are private.
type bookedDTO struct {
	KilnID    int64 `json:"kiln_id"`
	StartDate Day   `json:"start_date"`
	EndDate   Day   `json:"end_date"`
}

// upcomingBooked lists the kiln days live firings hold from today (including a
// cooling day today from a firing yesterday) to the public page's horizon, so
// the list stays short. Clashes further out are still refused by checkKilnFree.
func (s *Server) upcomingBooked(ctx context.Context, daysAhead int32) ([]bookedDTO, error) {
	today := firing.DayOf(s.now(), s.studioLocation(ctx, s.queries))
	rows, err := s.queries.ListUpcomingBookedDays(ctx, db.ListUpcomingBookedDaysParams{
		Since: today.AddDate(0, 0, -1), Until: today.AddDate(0, 0, int(daysAhead)), Statuses: liveForBooking(),
	})
	if err != nil {
		return nil, err
	}
	out := make([]bookedDTO, 0, len(rows))
	for _, r := range rows {
		start, end := firing.BookedDays(r.ScheduledDate)
		out = append(out, bookedDTO{KilnID: r.KilnID, StartDate: Day(start), EndDate: Day(end)})
	}
	return out, nil
}

func (s *Server) handleListBlackouts(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	rows, err := s.queries.ListBlackouts(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]blackoutDTO, 0, len(rows))
	for _, b := range rows {
		out = append(out, toBlackoutDTO(b))
	}
	writeJSON(w, http.StatusOK, out)
}

type blackoutInput struct {
	KilnID    int64  `json:"kiln_id"`
	StartDate Day    `json:"start_date"`
	EndDate   Day    `json:"end_date"`
	Reason    string `json:"reason"`
}

func (s *Server) handleCreateBlackout(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	var in blackoutInput
	if !s.readJSON(w, r, &in) {
		return
	}
	start, end := time.Time(in.StartDate), time.Time(in.EndDate)
	if start.IsZero() || end.IsZero() {
		s.fail(w, r, badRequest("start and end dates are required"))
		return
	}
	if end.Before(start) {
		s.fail(w, r, badRequest("the end date must be on or after the start date"))
		return
	}
	reason, err := text("reason", in.Reason, maxReason, false)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if in.KilnID == 0 {
		s.fail(w, r, badRequest("choose a kiln"))
		return
	}
	kiln, err := s.queries.GetKiln(r.Context(), in.KilnID)
	if err != nil {
		s.fail(w, r, err) // pgx.ErrNoRows → 404
		return
	}
	u := userFromContext(r.Context())
	var b db.KilnBlackout
	err = db.InTx(r.Context(), s.pool, func(q *db.Queries) error {
		var err error
		b, err = q.CreateBlackout(r.Context(), db.CreateBlackoutParams{
			KilnID: in.KilnID, StartDate: start, EndDate: end, Reason: reason, CreatedBy: &u.ID,
		})
		if err != nil {
			return err
		}
		return s.audit(r.Context(), q, r, auditEntry{
			Action: audit.BlackoutCreated, TargetType: audit.TargetBlackout, TargetID: b.ID,
			Summary: "Blacked out " + kiln.Name + " " + blackoutRange(b), Details: toBlackoutDTO(b),
		})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBlackoutDTO(b))
}

func (s *Server) handleDeleteBlackout(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}
	id, err := idParam(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	err = db.InTx(r.Context(), s.pool, func(q *db.Queries) error {
		b, err := q.DeleteBlackout(r.Context(), id)
		if err != nil {
			return err // no rows → 404
		}
		kiln, err := q.GetKiln(r.Context(), b.KilnID)
		if err != nil {
			return err
		}
		return s.audit(r.Context(), q, r, auditEntry{
			Action: audit.BlackoutDeleted, TargetType: audit.TargetBlackout, TargetID: b.ID,
			Summary: "Removed the " + kiln.Name + " blackout " + blackoutRange(b), Details: toBlackoutDTO(b),
		})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// blackoutRange words a blackout's dates for the audit log, e.g.
// "Mon 5 Jan – Fri 9 Jan (maintenance)".
func blackoutRange(b db.KilnBlackout) string {
	out := firing.DayLabel(b.StartDate)
	if !b.EndDate.Equal(b.StartDate) {
		out += " – " + firing.DayLabel(b.EndDate)
	}
	if b.Reason != "" {
		out += " (" + b.Reason + ")"
	}
	return out
}
