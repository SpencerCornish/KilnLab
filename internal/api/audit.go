package api

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/spencercornish/kilnlab/internal/audit"
	"github.com/spencercornish/kilnlab/internal/db"
)

// ── Audit log ───────────────────────────────────────────────────────────────

// auditEntry is one row for audit_log. Firing changes don't use this: they go
// to firing_events.
type auditEntry struct {
	Action     string // audit.*
	TargetType string // audit.Target*; "" for none
	TargetID   int64  // 0 for none
	Summary    string // what happened, in words, e.g. "Made Kim an admin"
	Details    any    // extra facts as JSON (diffs, provider, …); nil → {}
}

// audit records an action by the signed-in user. Call it inside the same
// transaction as the change, so the change and its record commit together.
func (s *Server) audit(ctx context.Context, q *db.Queries, r *http.Request, e auditEntry) error {
	var actor *int64
	if u := userFromContext(ctx); u != nil {
		actor = &u.ID
	}
	return s.auditAs(ctx, q, r, actor, e)
}

// auditAs records an action by a given user (nil: anonymous, e.g. a refused
// sign-in), with the caller's IP.
func (s *Server) auditAs(ctx context.Context, q *db.Queries, r *http.Request, actor *int64, e auditEntry) error {
	details, err := audit.Details(e.Details)
	if err != nil {
		return err
	}
	p := db.InsertAuditLogParams{
		ActorUserID: actor, Action: e.Action, Summary: e.Summary, Details: details, Source: db.EventSourceWeb,
	}
	if e.TargetType != "" {
		p.TargetType = &e.TargetType
	}
	if e.TargetID != 0 {
		p.TargetID = &e.TargetID
	}
	if r != nil {
		ip := s.clientIP(r)
		p.ClientIp = &ip
	}
	return q.InsertAuditLog(ctx, p)
}

// ── /api/admin/activity: everything that happened, newest first ─────────────

type activityActorDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type activityDTO struct {
	// Kind is the source table: "firing" (firing_events) or "audit" (audit_log).
	Kind string    `json:"kind"`
	ID   int64     `json:"id"`
	At   time.Time `json:"at"` // when it was recorded
	// Category is audit.Category* for audit rows; firing rows are always
	// "firing" (Source says whether a job did it).
	Category string            `json:"category"`
	Actor    *activityActorDTO `json:"actor"` // nil: automatic, or nobody signed in
	Action   string            `json:"action"`
	Source   db.EventSource    `json:"source"`
	// audit rows
	Summary    string          `json:"summary,omitempty"`
	TargetType *string         `json:"target_type,omitempty"`
	TargetID   *int64          `json:"target_id,omitempty"`
	Details    json.RawMessage `json:"details,omitempty"`
	ClientIP   *string         `json:"client_ip,omitempty"`
	// firing rows
	FiringID    *int64           `json:"firing_id,omitempty"`
	FiringTitle *string          `json:"firing_title,omitempty"`
	FromStatus  *db.FiringStatus `json:"from_status,omitempty"`
	ToStatus    *db.FiringStatus `json:"to_status,omitempty"`
	Note        *string          `json:"note,omitempty"`
	// When it happened, if more than a minute from At: back-dated by a kiln
	// master, or recorded by a job after the fact (e.g. automatic cooling).
	OccurredAt *time.Time `json:"occurred_at,omitempty"`
}

func (a activityDTO) cursor() audit.Cursor { return audit.Cursor{At: a.At, Kind: a.Kind, ID: a.ID} }

const activityPageSize = 100

func plural(n int64) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func actorDTO(id *int64, name *string) *activityActorDTO {
	if id == nil {
		return nil
	}
	a := &activityActorDTO{ID: *id, Name: "user #" + strconv.FormatInt(*id, 10)}
	if name != nil {
		a.Name = *name
	}
	return a
}

// handleListActivity is the admin activity feed: firing events and audit_log
// merged, newest first. Filters: ?category=firing|auth|admin|system,
// ?actor=<user id>; ?before=<cursor> pages back (the response's "next").
func (s *Server) handleListActivity(w http.ResponseWriter, r *http.Request) {
	if !userFromContext(r.Context()).Roles.CanEditSettings() {
		s.fail(w, r, forbidden("only admins can see the activity log"))
		return
	}
	q := r.URL.Query()
	category := q.Get("category")
	if !audit.ValidCategory(category) {
		s.fail(w, r, badRequest("category must be firing, auth, admin or system"))
		return
	}
	var actor *int64
	if v := q.Get("actor"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			s.fail(w, r, badRequest("actor must be a user id"))
			return
		}
		actor = &id
	}
	var beforeAt *time.Time
	var beforeKind *string
	var beforeID *int64
	if v := q.Get("before"); v != "" {
		c, err := audit.ParseCursor(v)
		if err != nil {
			s.fail(w, r, badRequest("invalid before cursor"))
			return
		}
		beforeAt, beforeKind, beforeID = &c.At, &c.Kind, &c.ID
	}

	// Ask each table for a full page, then merge and cut.
	var items []activityDTO
	ctx := r.Context()
	if category == "" || category == audit.CategoryFiring || category == audit.CategorySystem {
		rows, err := s.queries.ListFiringActivity(ctx, db.ListFiringActivityParams{
			Actor: actor, SystemOnly: category == audit.CategorySystem,
			BeforeAt: beforeAt, BeforeKind: beforeKind, BeforeID: beforeID, MaxRows: activityPageSize + 1,
		})
		if err != nil {
			s.fail(w, r, err)
			return
		}
		for _, e := range rows {
			d := activityDTO{
				Kind: audit.KindFiring, ID: e.ID, At: e.RecordedAt, Category: audit.CategoryFiring,
				Actor: actorDTO(e.ActorUserID, e.ActorName), Action: e.Type, Source: e.Source,
				FiringID: &e.FiringID, FiringTitle: &e.FiringTitle, FromStatus: e.FromStatus, ToStatus: e.ToStatus, Note: e.Note,
			}
			if e.OccurredAt.Sub(e.RecordedAt).Abs() > time.Minute {
				d.OccurredAt = &e.OccurredAt
			}
			items = append(items, d)
		}
	}
	if category != audit.CategoryFiring {
		var cat *string
		if category != "" {
			cat = &category
		}
		rows, err := s.queries.ListAuditActivity(ctx, db.ListAuditActivityParams{
			Actor: actor, Category: cat,
			BeforeAt: beforeAt, BeforeKind: beforeKind, BeforeID: beforeID, MaxRows: activityPageSize + 1,
		})
		if err != nil {
			s.fail(w, r, err)
			return
		}
		for _, a := range rows {
			items = append(items, activityDTO{
				Kind: audit.KindAudit, ID: a.ID, At: a.OccurredAt,
				Category: audit.Category(a.Action, a.Source == db.EventSourceSystem),
				Actor:    actorDTO(a.ActorUserID, a.ActorName), Action: a.Action, Source: a.Source,
				Summary: a.Summary, TargetType: a.TargetType, TargetID: a.TargetID, Details: a.Details, ClientIP: a.ClientIp,
			})
		}
	}
	slices.SortFunc(items, func(a, b activityDTO) int { return audit.Compare(a.cursor(), b.cursor()) })

	var next *string
	if len(items) > activityPageSize {
		items = items[:activityPageSize]
		c := items[len(items)-1].cursor().String()
		next = &c
	}
	if items == nil {
		items = []activityDTO{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "next": next})
}
