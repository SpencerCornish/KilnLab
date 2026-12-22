package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spencercornish/kilnlab/internal/audit"
	"github.com/spencercornish/kilnlab/internal/db"
	"github.com/spencercornish/kilnlab/internal/firing"
	"github.com/spencercornish/kilnlab/internal/notify"
)

// ── Status changes (start … unload) ─────────────────────────────────────────

type advanceInput struct {
	To         db.FiringStatus `json:"to"`
	OccurredAt *time.Time      `json:"occurred_at"` // back-dating; kiln masters only
	Note       *string         `json:"note"`
	Source     db.EventSource  `json:"source"` // web | kiln_qr
}

func timestampsOf(f db.Firing) firing.Timestamps {
	return firing.Timestamps{
		StartedAt: f.StartedAt, CoolingAt: f.CoolingAt, UnloadedAt: f.UnloadedAt,
		FiringEndsAt: f.FiringEndsAt, UnloadableAt: f.UnloadableAt,
	}
}

// occurredAt resolves when a change happened: now, or a back-dated time for
// users allowed to correct timestamps.
func (s *Server) occurredAt(u *currentUser, at *time.Time) (time.Time, error) {
	now := s.now()
	if at == nil {
		return now, nil
	}
	t := at.UTC()
	if !u.Roles.CanCorrectTimestamps() {
		if d := t.Sub(now); d > firing.ClockSkew || d < -firing.ClockSkew {
			return now, forbidden("only kiln masters can set a different time")
		}
		return now, nil
	}
	if err := firing.CheckOccurredAt(t, now); err != nil {
		return now, badRequest("%s", strings.TrimPrefix(err.Error(), firing.ErrBadTime.Error()+": "))
	}
	return t, nil
}

func (s *Server) handleAdvance(w http.ResponseWriter, r *http.Request) {
	var in advanceInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		if !in.To.Valid() {
			return nil, badRequest("unknown status")
		}
		if err := firing.Advance(stateOf(f), in.To, actorFor(u)); err != nil {
			return nil, err
		}
		source := db.EventSourceWeb
		if in.Source == db.EventSourceKilnQr {
			source = in.Source
		}
		at, err := s.occurredAt(u, in.OccurredAt)
		if err != nil {
			return nil, err
		}
		ts := timestampsOf(f)
		field := firing.TimestampField(in.To)
		if latest := ts.Latest(); latest != nil && at.Before(*latest) {
			return nil, badRequest("that time is before the firing's last recorded step")
		}
		if field != "" {
			if err := ts.With(field, at).CheckOrder(); err != nil {
				return nil, badRequest("%s", err.Error())
			}
		}
		note, err := optText("note", in.Note, maxReason)
		if err != nil {
			return nil, err
		}

		p := db.AdvanceFiringParams{ID: f.ID, Status: in.To}
		var eventNote *string
		switch in.To {
		case firing.Firing:
			firingEnds, unloadable := firing.PlannedTimings(at, f.FiringMinutes, f.CooldownMinutes)
			p.StartedAt, p.FiringEndsAt, p.UnloadableAt = &at, &firingEnds, &unloadable
			ev := fmt.Sprintf("%s firing, %s cooldown", formatDuration(f.FiringMinutes), formatDuration(f.CooldownMinutes))
			if note != nil {
				ev += ". " + *note
			}
			eventNote = &ev
		case firing.Completed:
			p.UnloadedAt = &at
		}
		if eventNote == nil {
			eventNote = note
		}
		updated, err := q.AdvanceFiring(ctx, p)
		if err != nil {
			return nil, err
		}
		loc := s.studioLocation(ctx, q)
		switch in.To {
		case firing.Firing:
			n.ThreadReply(notify.ThreadStarted(updated, loc))
		case firing.Completed:
			n.ThreadReply(notify.ThreadReady())
			ids, err := q.ListParticipants(ctx, db.ListParticipantsParams{
				FiringID: f.ID, Statuses: []string{string(db.RequestStatusApproved)},
			})
			if err != nil {
				return nil, err
			}
			n.DM(ids, notify.DMReady(f, loc, notify.FiringURL(s.cfg.AppBaseURL, f.ID)))
		}
		from := f.Status
		return nil, q.InsertEvent(ctx, db.InsertEventParams{
			FiringID: f.ID, ActorUserID: &u.ID, Type: firing.EventStatusChange, FromStatus: &from, ToStatus: &in.To,
			OccurredAt: at, Note: eventNote, Source: source,
		})
	})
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

// ── Correcting timestamps after the fact ────────────────────────────────────

type correctInput struct {
	Field string    `json:"field"` // started_at | cooling_at | unloaded_at
	At    time.Time `json:"at"`
}

func (s *Server) handleCorrectTimestamp(w http.ResponseWriter, r *http.Request) {
	var in correctInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		if !u.Roles.CanCorrectTimestamps() {
			return nil, forbidden("only kiln masters can correct times")
		}
		if !slices.Contains(firing.CorrectableFields, in.Field) {
			return nil, badRequest("unknown time field")
		}
		ts := timestampsOf(f)
		old := ts.Get(in.Field)
		if old == nil {
			return nil, conflict("that step hasn't been recorded yet")
		}
		at := in.At.UTC()
		if at.After(s.now().Add(firing.ClockSkew)) {
			return nil, badRequest("that time is in the future")
		}
		ts = ts.With(in.Field, at)
		if in.Field == "started_at" {
			firingEnds, unloadable := firing.PlannedTimings(at, f.FiringMinutes, f.CooldownMinutes)
			ts.FiringEndsAt, ts.UnloadableAt = &firingEnds, &unloadable
		}
		if err := ts.CheckOrder(); err != nil {
			return nil, badRequest("%s", err.Error())
		}
		if _, err := q.CorrectTimestamps(ctx, db.CorrectTimestampsParams{
			ID: f.ID, StartedAt: ts.StartedAt, FiringEndsAt: ts.FiringEndsAt, UnloadableAt: ts.UnloadableAt,
			CoolingAt: ts.CoolingAt, UnloadedAt: ts.UnloadedAt,
		}); err != nil {
			return nil, err
		}
		// A later start pushes the ready-to-unload time back into the future:
		// re-arm the "cooled, ready to unload" notice (D66) and the missed-unload
		// reminder and escalation, which all count from that time.
		armed := f.UnloadReadySentAt != nil || f.MissedUnloadReminderSentAt != nil || f.MissedUnloadEscalatedAt != nil
		if armed && ts.UnloadableAt != nil && ts.UnloadableAt.After(s.now()) {
			if err := q.ClearUnloadMarkers(ctx, f.ID); err != nil {
				return nil, err
			}
		}
		loc := s.studioLocation(ctx, q)
		const layout = "Mon Jan 2, 3:04 PM"
		note := fmt.Sprintf("Corrected %s time from %s to %s", fieldNames[in.Field],
			old.In(loc).Format(layout), at.In(loc).Format(layout))
		return nil, s.logEvent(ctx, q, f, u, firing.EventTimestampCorrected, nil, nil, &note)
	})
}

var fieldNames = map[string]string{
	"started_at": "start", "cooling_at": "cooling", "unloaded_at": "unloaded",
}

func (s *Server) studioLocation(ctx context.Context, q *db.Queries) *time.Location {
	st, err := q.GetSettings(ctx)
	if err != nil {
		return time.UTC
	}
	loc, err := time.LoadLocation(st.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// ── Kiln QR (§9B) ───────────────────────────────────────────────────────────

type kilnFiringDTO struct {
	ID            int64           `json:"id"`
	KilnID        int64           `json:"kiln_id"`
	Title         string          `json:"title"`
	FiringType    string          `json:"firing_type"`
	Cone          string          `json:"cone"`
	ScheduledDate Day             `json:"scheduled_date"`
	Status        db.FiringStatus `json:"status"`
	ProposerName  string          `json:"proposer_name"`
	OwnerName     string          `json:"owner_name"`
}

type kilnViewDTO struct {
	Kiln    *kilnDTO        `json:"kiln"` // nil when no ?k= was given
	Firings []kilnFiringDTO `json:"firings"`
}

// handleKiln lists the firings relevant at the kiln right now: in progress, or
// pre-start within ±24h. Unclaimed firings appear so a KM can take them.
// ?k=<kiln id> narrows to one kiln (each kiln's QR code carries its id).
func (s *Server) handleKiln(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var out kilnViewDTO
	var kilnID int64
	if k := r.URL.Query().Get("k"); k != "" {
		id, err := strconv.ParseInt(k, 10, 64)
		if err != nil {
			s.fail(w, r, errNotFound)
			return
		}
		kiln, err := s.queries.GetKiln(ctx, id)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		dto := toKilnDTO(kiln)
		out.Kiln, kilnID = &dto, id
	}
	now := s.now()
	loc := s.studioLocation(ctx, s.queries)
	rows, err := s.queries.ListKilnCandidates(ctx, db.ListKilnCandidatesParams{
		KilnID: kilnID, WindowStart: firing.DayOf(now.Add(-firing.KilnRelevanceWindow-24*time.Hour), loc),
		WindowEnd: firing.DayOf(now.Add(firing.KilnRelevanceWindow+24*time.Hour), loc),
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out.Firings = []kilnFiringDTO{}
	for _, row := range rows {
		f := row.Firing
		if !firing.RelevantAtKiln(f.Status, firing.DayStart(f.ScheduledDate, loc), now) {
			continue
		}
		out.Firings = append(out.Firings, kilnFiringDTO{ID: f.ID, KilnID: f.KilnID, Title: f.Title,
			FiringType: f.FiringType, Cone: f.Cone, ScheduledDate: Day(f.ScheduledDate), Status: f.Status,
			ProposerName: row.ProposerName, OwnerName: row.OwnerName})
	}
	writeJSON(w, http.StatusOK, out)
}

// ── People (/admin/users) ───────────────────────────────────────────────────

type adminUserDTO struct {
	ID           int64           `json:"id"`
	DisplayName  string          `json:"display_name"`
	AvatarURL    *string         `json:"avatar_url"`
	Community    db.Community    `json:"community"`
	Provider     db.AuthProvider `json:"provider"`
	IsKilnMaster bool            `json:"is_kiln_master"`
	IsAdmin      bool            `json:"is_admin"`
	LastLoginAt  time.Time       `json:"last_login_at"`
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	if !userFromContext(r.Context()).Roles.CanEditSettings() {
		s.fail(w, r, forbidden("only admins can manage people"))
		return
	}
	rows, err := s.queries.ListUsers(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]adminUserDTO, 0, len(rows))
	for _, u := range rows {
		out = append(out, adminUserDTO{ID: u.ID, DisplayName: u.DisplayName, AvatarURL: u.AvatarUrl,
			Community: u.Community, Provider: u.Provider,
			IsKilnMaster: u.IsKilnMaster, IsAdmin: u.IsAdmin, LastLoginAt: u.LastLoginAt})
	}
	writeJSON(w, http.StatusOK, out)
}

type updateUserInput struct {
	Admin *bool `json:"admin"`
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	var in updateUserInput
	if !s.readJSON(w, r, &in) {
		return
	}
	me := userFromContext(r.Context())
	err := func() error {
		id, err := idParam(r, "id")
		if err != nil {
			return err
		}
		if in.Admin != nil {
			if !me.Roles.CanEditSettings() {
				return forbidden("only admins can change admins")
			}
			if id == me.ID && !*in.Admin {
				return conflict("you can't remove your own admin access")
			}
		}
		return db.InTx(r.Context(), s.pool, func(q *db.Queries) error {
			target, err := q.GetUser(r.Context(), id)
			if err != nil {
				return err
			}
			if in.Admin != nil && *in.Admin != target.IsAdmin {
				if _, err := q.SetUserAdmin(r.Context(), db.SetUserAdminParams{ID: id, IsAdmin: *in.Admin}); err != nil {
					return err
				}
				e := auditEntry{Action: audit.UserAdminGranted, TargetType: audit.TargetUser, TargetID: id,
					Summary: "Made " + target.DisplayName + " an admin"}
				if !*in.Admin {
					e.Action, e.Summary = audit.UserAdminRevoked, "Removed admin access from "+target.DisplayName
				}
				return s.audit(r.Context(), q, r, e)
			}
			return nil
		})
	}()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleSignOutUser ends all of a user's sessions. They can sign in again if
// Discord/Slack still lets them; to keep someone out, remove them there.
func (s *Server) handleSignOutUser(w http.ResponseWriter, r *http.Request) {
	me := userFromContext(r.Context())
	if !me.Roles.CanEditSettings() {
		s.fail(w, r, forbidden("only admins can sign people out"))
		return
	}
	id, err := idParam(r, "id")
	var n int64
	if err == nil {
		err = db.InTx(r.Context(), s.pool, func(q *db.Queries) error {
			target, err := q.GetUser(r.Context(), id)
			if err != nil {
				return err
			}
			if n, err = q.DeleteUserSessions(r.Context(), id); err != nil {
				return err
			}
			return s.audit(r.Context(), q, r, auditEntry{
				Action: audit.UserSignedOut, TargetType: audit.TargetUser, TargetID: id,
				Summary: fmt.Sprintf("Signed %s out everywhere (%d session%s)", target.DisplayName, n, plural(n)),
				Details: map[string]int64{"sessions": n},
			})
		})
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.logger.Info("user signed out by admin", "user", id, "by", me.ID, "sessions", n)
	w.WriteHeader(http.StatusNoContent)
}

// ── Notification log (/admin) ───────────────────────────────────────────────

type outboxDTO struct {
	ID            int64           `json:"id"`
	Kind          db.OutboxKind   `json:"kind"`
	Platform      db.AuthProvider `json:"platform"`
	Status        db.OutboxStatus `json:"status"`
	Attempts      int32           `json:"attempts"`
	LastError     *string         `json:"last_error"`
	NextAttemptAt time.Time       `json:"next_attempt_at"`
	CreatedAt     time.Time       `json:"created_at"`
	Payload       json.RawMessage `json:"payload"`
	// What the worker did: where it went, or why nothing was sent. Null until
	// sent, and for rows sent before this was recorded.
	Detail        *string `json:"detail"`
	FiringTitle   *string `json:"firing_title"`
	RecipientName *string `json:"recipient_name"` // DMs
	// The channel and thread holding the firing's card, once it's been posted.
	CardChannelID *string `json:"card_channel_id"`
	CardThreadID  *string `json:"card_thread_id"`
}

// handleListOutbox shows recent notifications so admins can see who was told
// what, where, and spot failures. ?status=pending|sent|failed filters.
func (s *Server) handleListOutbox(w http.ResponseWriter, r *http.Request) {
	if !userFromContext(r.Context()).Roles.CanEditSettings() {
		s.fail(w, r, forbidden("only admins can see the notification log"))
		return
	}
	var status *db.OutboxStatus
	if v := r.URL.Query().Get("status"); v != "" {
		st := db.OutboxStatus(v)
		if !st.Valid() {
			s.fail(w, r, badRequest("status must be pending, sent or failed"))
			return
		}
		status = &st
	}
	rows, err := s.queries.ListOutboxLog(r.Context(), db.ListOutboxLogParams{Status: status, MaxRows: 100})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	settings, err := s.queries.GetSettings(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]outboxDTO, 0, len(rows))
	for _, o := range rows {
		out = append(out, outboxDTO{ID: o.ID, Kind: o.Kind, Platform: o.Platform, Status: o.Status, Attempts: o.Attempts,
			LastError: o.LastError, NextAttemptAt: o.NextAttemptAt, CreatedAt: o.CreatedAt, Payload: o.Payload,
			Detail: o.Detail, FiringTitle: o.FiringTitle, RecipientName: o.RecipientName,
			CardChannelID: o.CardChannelID, CardThreadID: o.CardThreadID})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"dry_run": s.notifyCfg.DryRun, "discord": s.notifyCfg.DiscordBotToken != "", "slack": s.notifyCfg.SlackBotToken != "",
		// Where new channel cards go right now (studio settings, else the env fallback).
		"channels": map[string]string{
			"discord": s.notifyCfg.Channel(settings, db.AuthProviderDiscord),
			"slack":   s.notifyCfg.Channel(settings, db.AuthProviderSlack),
		},
		"items": out,
	})
}

type resendInput struct {
	// Channel cards only: post a brand-new card in the channel configured now
	// instead of updating the existing one.
	Repost bool `json:"repost"`
}

// handleResendOutbox queues a copy of a sent or failed notification (D85). A
// DM is sent again as it was. A channel card is refreshed even if nothing
// changed, with its thread reply (if any) posted again; with repost, the old
// card is forgotten and a new one is posted. Payloads carry resend_of so the
// log can show where a row came from.
func (s *Server) handleResendOutbox(w http.ResponseWriter, r *http.Request) {
	if !userFromContext(r.Context()).Roles.CanEditSettings() {
		s.fail(w, r, forbidden("only admins can resend notifications"))
		return
	}
	id, err := idParam(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var in resendInput
	if !s.readOptionalJSON(w, r, &in) {
		return
	}
	row, err := s.queries.GetOutbox(r.Context(), id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if row.Status == db.OutboxStatusPending {
		s.fail(w, r, conflict("this notification is still queued; it will be sent shortly"))
		return
	}
	if in.Repost && row.Kind != db.OutboxKindChannelUpsert {
		s.fail(w, r, badRequest("only channel cards can be posted as a new card"))
		return
	}
	var payload map[string]any
	if err := json.Unmarshal(row.Payload, &payload); err != nil {
		s.fail(w, r, err)
		return
	}
	payload["resend_of"] = row.ID
	delete(payload, "repost")
	if row.Kind == db.OutboxKindChannelUpsert {
		payload["force"] = true
		if in.Repost {
			payload["repost"] = true
		}
	}
	raw, _ := json.Marshal(payload)
	created, err := s.queries.EnqueueOutboxReturning(r.Context(), db.EnqueueOutboxReturningParams{
		Kind: row.Kind, Platform: row.Platform, Payload: raw,
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.logger.Info("notification resent by admin", "from", row.ID, "new", created.ID,
		"by", userFromContext(r.Context()).ID, "repost", in.Repost)
	s.notifier.Kick()
	writeJSON(w, http.StatusCreated, map[string]any{"id": created.ID})
}
