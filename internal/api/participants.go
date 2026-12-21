package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/spencercornish/kilnlab/internal/db"
	"github.com/spencercornish/kilnlab/internal/firing"
	"github.com/spencercornish/kilnlab/internal/notify"
)

// ── Adding someone to a firing (D83) ────────────────────────────────────────

type personDTO struct {
	ID        int64        `json:"id"`
	Name      string       `json:"name"`
	AvatarURL *string      `json:"avatar_url"`
	Community db.Community `json:"community"`
}

// handleListPeople lists everyone who has signed in, for the kiln master's
// "Add someone" picker. Names only; no roles or accounts.
func (s *Server) handleListPeople(w http.ResponseWriter, r *http.Request) {
	if !userFromContext(r.Context()).Roles.CanManageFirings() {
		s.fail(w, r, forbidden("only kiln masters can add people to a firing"))
		return
	}
	rows, err := s.queries.ListPeople(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]personDTO, 0, len(rows))
	for _, p := range rows {
		out = append(out, personDTO{ID: p.ID, Name: p.DisplayName, AvatarURL: p.AvatarUrl, Community: p.Community})
	}
	writeJSON(w, http.StatusOK, out)
}

type addParticipantInput struct {
	UserID      int64  `json:"user_id"`
	SharePct    int32  `json:"share_pct"`
	Description string `json:"description"` // optional; defaults to "Added by <kiln master>"
	Cone        string `json:"cone"`        // optional; defaults to the firing's cone
	Glazed      *bool  `json:"glazed"`      // optional; defaults to true unless it's a bisque
}

// handleAddParticipant: a kiln master puts someone's work in the firing,
// already approved, even after requests close. They're DMed, and from then on
// get the same updates as everyone else in it.
func (s *Server) handleAddParticipant(w http.ResponseWriter, r *http.Request) {
	var in addParticipantInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		if err := firing.AddParticipant(stateOf(f), actorFor(u)); err != nil {
			return nil, err
		}
		if in.UserID == 0 {
			return nil, badRequest("choose who to add")
		}
		name, err := q.GetUserName(ctx, in.UserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, badRequest("that person hasn't signed in to KilnLab yet")
		} else if err != nil {
			return nil, err
		}
		if in.UserID == f.ProposedByUserID {
			return nil, conflict("%s proposed this firing, so their work is already in it", name)
		}
		if has, err := q.UserHasLiveRequest(ctx, db.UserHasLiveRequestParams{FiringID: f.ID, UserID: in.UserID}); err != nil {
			return nil, err
		} else if has {
			return nil, conflict("%s already has a request in this firing; approve it under Who's in instead", name)
		}

		st, err := q.GetSettings(ctx)
		if err != nil {
			return nil, err
		}
		if err := checkShare(in.SharePct); err != nil {
			return nil, err
		}
		cone := in.Cone
		if cone == "" {
			cone = f.Cone
		}
		if err := checkCone(st, cone); err != nil {
			return nil, err
		}
		desc := strings.TrimSpace(in.Description)
		if desc == "" {
			desc = "Added by " + u.DisplayName
		} else if desc, err = text("description", desc, maxDescription, true); err != nil {
			return nil, err
		}
		glazed := !strings.EqualFold(f.FiringType, "bisque")
		if in.Glazed != nil {
			glazed = *in.Glazed
		}
		var compat *string
		if c := firing.Compatibility(f.FiringType, f.Cone, cone, glazed); c != "" {
			compat = &c
		}

		approved, err := q.ApprovedShares(ctx, f.ID)
		if err != nil {
			return nil, err
		}
		var warnings []string
		if compat != nil {
			warnings = append(warnings, *compat)
		}
		if full := firing.ComputeFullness(f.ProposerSharePct, approved, nil); firing.WouldOverfill(full.Calculated, in.SharePct) {
			warnings = append(warnings, fmt.Sprintf("Approved work now adds up to %d%%.", full.Calculated+int(in.SharePct)))
		}

		if _, err := q.AddParticipantRequest(ctx, db.AddParticipantRequestParams{
			FiringID: f.ID, UserID: in.UserID, Description: desc, EstimatedSharePct: in.SharePct, Cone: cone,
			Glazed: glazed, CompatibilityWarning: compat, DecidedByUserID: &u.ID,
		}); err != nil {
			return nil, err
		}
		note := fmt.Sprintf("%s added %s (%d%%)", u.DisplayName, name, in.SharePct)
		if err := s.logEvent(ctx, q, f, u, firing.EventParticipantAdded, nil, nil, &note); err != nil {
			return nil, err
		}
		n.DM([]int64{in.UserID}, notify.DMAdded(f, s.studioLocation(ctx, q), u.DisplayName, in.SharePct,
			notify.FiringURL(s.cfg.AppBaseURL, f.ID)))
		return warnings, nil
	})
}
