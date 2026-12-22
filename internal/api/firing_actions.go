package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/spencercornish/kilnlab/internal/db"
	"github.com/spencercornish/kilnlab/internal/firing"
	"github.com/spencercornish/kilnlab/internal/notify"
)

// mutationResponse is the fresh firing detail plus any non-blocking warnings.
type mutationResponse struct {
	*firingDetailDTO
	Warnings []string `json:"warnings"`
}

type mutateFn func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) (warnings []string, err error)

// mutateFiring locks the firing in {id} for the length of a transaction, runs
// fn, enqueues notifications (main message refresh plus whatever fn added to
// the batch) in the same transaction, and responds with the updated detail.
func (s *Server) mutateFiring(w http.ResponseWriter, r *http.Request, fn mutateFn) {
	id, err := idParam(r, "id")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	u := userFromContext(r.Context())
	var warnings []string
	err = db.InTx(r.Context(), s.pool, func(q *db.Queries) error {
		f, err := q.GetFiringForUpdate(r.Context(), id)
		if err != nil {
			return err
		}
		if !canSeeFiring(f, u) {
			return errNotFound
		}
		var batch notify.Batch
		if warnings, err = fn(r.Context(), q, f, u, &batch); err != nil {
			return err
		}
		return notify.Enqueue(r.Context(), q, s.notifyCfg, f.ID, u.ID, &batch)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.notifier.Kick()
	d, err := s.firingDetail(r.Context(), s.queries, id, u)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if warnings == nil {
		warnings = []string{}
	}
	writeJSON(w, http.StatusOK, mutationResponse{d, warnings})
}

// responsibleKMs returns the DMs a kiln-master alert should reach: the owner
// if someone has taken the firing and is still a KM, otherwise every KM.
func (s *Server) responsibleKMs(ctx context.Context, q *db.Queries, f db.Firing) ([]int64, string, error) {
	if f.ManagedByUserID != nil {
		if ok, err := q.UserIsKilnMaster(ctx, *f.ManagedByUserID); err != nil {
			return nil, "", err
		} else if ok {
			name, err := q.GetUserName(ctx, *f.ManagedByUserID)
			if err != nil {
				return nil, "", err
			}
			return []int64{*f.ManagedByUserID}, name, nil
		}
	}
	ids, err := q.ListKilnMasterIDs(ctx)
	return ids, "", err
}

// ── Requests ────────────────────────────────────────────────────────────────

type requestInput struct {
	Description string  `json:"description"`
	SharePct    int32   `json:"share_pct"`
	Cone        string  `json:"cone"`
	ClayBody    *string `json:"clay_body"`
	Glazed      bool    `json:"glazed"`
}

type validRequest struct {
	description string
	clayBody    *string
	compat      *string
}

func (s *Server) validateRequest(ctx context.Context, q *db.Queries, f db.Firing, in requestInput) (validRequest, error) {
	var v validRequest
	st, err := q.GetSettings(ctx)
	if err != nil {
		return v, err
	}
	if err := checkShare(in.SharePct); err != nil {
		return v, err
	}
	if err := checkCone(st, in.Cone); err != nil {
		return v, err
	}
	if v.description, err = text("description", in.Description, maxDescription, true); err != nil {
		return v, err
	}
	if v.clayBody, err = optText("clay body", in.ClayBody, maxClayBody); err != nil {
		return v, err
	}
	if c := firing.Compatibility(f.FiringType, f.Cone, in.Cone, in.Glazed); c != "" {
		v.compat = &c
	}
	return v, nil
}

// requestWarnings: compatibility and "may not fit", shown to the requester.
func requestWarnings(f db.Firing, approved []int32, share int32, compat *string) []string {
	var out []string
	if compat != nil {
		out = append(out, *compat+" The kiln master will decide.")
	}
	full := firing.ComputeFullness(f.ProposerSharePct, approved, nil)
	if firing.WouldOverfill(full.Calculated, share) {
		out = append(out, "This may not fit. The kiln master will decide.")
	}
	return out
}

func requireRequestsOpen(s *Server, f db.Firing) error {
	if !firing.RequestsOpen(window(f), s.now()) {
		return conflict("requests are closed for this firing")
	}
	return nil
}

func (s *Server) handleCreateRequest(w http.ResponseWriter, r *http.Request) {
	var in requestInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		if f.ProposedByUserID == u.ID {
			return nil, conflict("you proposed this firing, so your work is already in it")
		}
		if err := requireRequestsOpen(s, f); err != nil {
			return nil, err
		}
		if has, err := q.UserHasLiveRequest(ctx, db.UserHasLiveRequestParams{FiringID: f.ID, UserID: u.ID}); err != nil {
			return nil, err
		} else if has {
			return nil, conflict("you already have a request in this firing")
		}
		v, err := s.validateRequest(ctx, q, f, in)
		if err != nil {
			return nil, err
		}
		approved, err := q.ApprovedShares(ctx, f.ID)
		if err != nil {
			return nil, err
		}
		if _, err := q.CreateRequest(ctx, db.CreateRequestParams{
			FiringID: f.ID, UserID: u.ID, Description: v.description, EstimatedSharePct: in.SharePct,
			Cone: in.Cone, ClayBody: v.clayBody, Glazed: in.Glazed, CompatibilityWarning: v.compat,
		}); err != nil {
			return nil, err
		}
		note := fmt.Sprintf("%s requested %d%%", u.DisplayName, in.SharePct)
		if err := s.logEvent(ctx, q, f, u, firing.EventRequestSubmitted, nil, nil, &note); err != nil {
			return nil, err
		}
		// Tell the owner (or every KM while unclaimed) someone asked to join.
		kms, _, err := s.responsibleKMs(ctx, q, f)
		if err != nil {
			return nil, err
		}
		n.DM(kms, notify.AlertRequestReceived(f, s.studioLocation(ctx, q), u.DisplayName, in.SharePct,
			notify.FiringURL(s.cfg.AppBaseURL, f.ID)))
		return requestWarnings(f, approved, in.SharePct, v.compat), nil
	})
}

// lockOwnRequest loads request {rid} in firing f and checks u may change it.
func (s *Server) lockOwnRequest(ctx context.Context, r *http.Request, q *db.Queries, f db.Firing, u *currentUser) (db.FiringRequest, error) {
	rid, err := idParam(r, "rid")
	if err != nil {
		return db.FiringRequest{}, err
	}
	rq, err := q.GetRequestForUpdate(ctx, rid)
	if err != nil {
		return rq, err
	}
	if rq.FiringID != f.ID {
		return rq, errNotFound
	}
	if rq.UserID != u.ID {
		return rq, forbidden("that isn't your request")
	}
	if rq.Status != db.RequestStatusPending && rq.Status != db.RequestStatusApproved {
		return rq, conflict("this request is %s", rq.Status)
	}
	return rq, requireRequestsOpen(s, f)
}

func (s *Server) handleUpdateRequest(w http.ResponseWriter, r *http.Request) {
	var in requestInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		rq, err := s.lockOwnRequest(ctx, r, q, f, u)
		if err != nil {
			return nil, err
		}
		v, err := s.validateRequest(ctx, q, f, in)
		if err != nil {
			return nil, err
		}
		approved, err := q.ApprovedShares(ctx, f.ID)
		if err != nil {
			return nil, err
		}
		if rq.Status == db.RequestStatusApproved {
			// It's going back to pending, so it no longer counts towards fullness.
			approved = removeOne(approved, rq.EstimatedSharePct)
		}
		if _, err := q.UpdateRequest(ctx, db.UpdateRequestParams{
			ID: rq.ID, Description: v.description, EstimatedSharePct: in.SharePct, Cone: in.Cone,
			ClayBody: v.clayBody, Glazed: in.Glazed, CompatibilityWarning: v.compat,
		}); err != nil {
			return nil, err
		}
		warnings := requestWarnings(f, approved, in.SharePct, v.compat)
		if rq.Status == db.RequestStatusApproved {
			warnings = append(warnings, "Your request was approved before; it now needs approving again.")
		}
		note := fmt.Sprintf("%s updated their request (%d%%)", u.DisplayName, in.SharePct)
		return warnings, s.logEvent(ctx, q, f, u, firing.EventRequestUpdated, nil, nil, &note)
	})
}

func removeOne(xs []int32, v int32) []int32 {
	for i, x := range xs {
		if x == v {
			return append(xs[:i:i], xs[i+1:]...)
		}
	}
	return xs
}

func (s *Server) handleWithdrawRequest(w http.ResponseWriter, r *http.Request) {
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		rq, err := s.lockOwnRequest(ctx, r, q, f, u)
		if err != nil {
			return nil, err
		}
		if _, err := q.WithdrawRequest(ctx, rq.ID); err != nil {
			return nil, err
		}
		note := fmt.Sprintf("%s withdrew their request", u.DisplayName)
		return nil, s.logEvent(ctx, q, f, u, firing.EventRequestWithdrawn, nil, nil, &note)
	})
}

type decideInput struct {
	Decision string  `json:"decision"` // approve | decline
	Note     *string `json:"note"`
}

func (s *Server) handleDecideRequest(w http.ResponseWriter, r *http.Request) {
	var in decideInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		if !u.Roles.CanDecideRequests(f.ProposedByUserID == u.ID) {
			return nil, forbidden("only kiln masters can approve or decline requests")
		}
		if !firing.CanDecideRequests(f.Status) {
			return nil, conflict("requests can't be changed once a firing is %s", firing.Label(f.Status))
		}
		var status db.RequestStatus
		var event string
		switch in.Decision {
		case "approve":
			status, event = db.RequestStatusApproved, firing.EventRequestApproved
		case "decline":
			status, event = db.RequestStatusDeclined, firing.EventRequestDeclined
		default:
			return nil, badRequest("decision must be approve or decline")
		}
		note, err := optText("note", in.Note, maxReason)
		if err != nil {
			return nil, err
		}
		rid, err := idParam(r, "rid")
		if err != nil {
			return nil, err
		}
		rq, err := q.GetRequestForUpdate(ctx, rid)
		if err != nil {
			return nil, err
		}
		if rq.FiringID != f.ID {
			return nil, errNotFound
		}
		if rq.Status == db.RequestStatusWithdrawn {
			return nil, conflict("this request was withdrawn")
		}

		var warnings []string
		if status == db.RequestStatusApproved && rq.Status != db.RequestStatusApproved {
			approved, err := q.ApprovedShares(ctx, f.ID)
			if err != nil {
				return nil, err
			}
			full := firing.ComputeFullness(f.ProposerSharePct, approved, nil)
			if firing.WouldOverfill(full.Calculated, rq.EstimatedSharePct) {
				warnings = append(warnings, fmt.Sprintf("Approved requests now add up to %d%%.", full.Calculated+int(rq.EstimatedSharePct)))
			}
		}
		if _, err := q.DecideRequest(ctx, db.DecideRequestParams{
			ID: rq.ID, Status: status, DecisionNote: note, DecidedByUserID: &u.ID,
		}); err != nil {
			return nil, err
		}
		// The timeline is visible to every member, so the decision note stays out of it.
		name, err := q.GetUserName(ctx, rq.UserID)
		if err != nil {
			return nil, err
		}
		loc, url := s.studioLocation(ctx, q), notify.FiringURL(s.cfg.AppBaseURL, f.ID)
		if status == db.RequestStatusApproved {
			n.DM([]int64{rq.UserID}, notify.DMApproved(f, loc, note, url))
		} else {
			n.DM([]int64{rq.UserID}, notify.DMDeclined(f, loc, note, url))
		}
		verb := map[db.RequestStatus]string{db.RequestStatusApproved: "Approved", db.RequestStatusDeclined: "Declined"}[status]
		ev := fmt.Sprintf("%s %s's request (%d%%)", verb, name, rq.EstimatedSharePct)
		return warnings, s.logEvent(ctx, q, f, u, event, nil, nil, &ev)
	})
}

// ── Ownership & profiles ────────────────────────────────────────────────────

func actorFor(u *currentUser) firing.Actor {
	return firing.Actor{Roles: u.Roles}
}

func stateOf(f db.Firing) firing.State {
	return firing.State{Status: f.Status}
}

func canChangeProfile(status db.FiringStatus) bool {
	return status == firing.Proposed || status == firing.OnHold || status == firing.Scheduled
}

type claimInput struct {
	Takeover bool `json:"takeover"`
}

func (s *Server) handleClaim(w http.ResponseWriter, r *http.Request) {
	var in claimInput
	if !s.readOptionalJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		if !u.Roles.CanManageFirings() {
			return nil, forbidden("only kiln masters can take a firing")
		}
		to, err := firing.Claim(stateOf(f), actorFor(u))
		if err != nil {
			return nil, err
		}
		note := fmt.Sprintf("%s took this firing", u.DisplayName)
		// Taking a proposal accepts it (D59) and posts it to the channel. It
		// takes requests unless it's already full (D61, D87); the flag is
		// never recomputed.
		announce := false
		if f.Status == firing.Proposed {
			approved, err := q.ApprovedShares(ctx, f.ID)
			if err != nil {
				return nil, err
			}
			announce = firing.AnnounceOnAccept(firing.ComputeFullness(f.ProposerSharePct, approved, f.FullnessOverridePct).Display)
			note = fmt.Sprintf("%s accepted and took this firing", u.DisplayName)
			if !announce {
				note += " (full, so it won't take requests)"
			}
		}
		var updated db.Firing
		if f.ManagedByUserID != nil {
			if !in.Takeover {
				name, _ := q.GetUserName(ctx, *f.ManagedByUserID)
				return nil, conflict("%s is already running this firing", name)
			}
			previous := *f.ManagedByUserID
			updated, err = q.ReassignFiring(ctx, db.ReassignFiringParams{ID: f.ID, UserID: &u.ID})
			if err != nil {
				return nil, err
			}
			note = fmt.Sprintf("%s took over this firing", u.DisplayName)
			url := notify.FiringURL(s.cfg.AppBaseURL, f.ID)
			n.DM([]int64{previous}, notify.DMTakenOver(f, s.studioLocation(ctx, q), u.DisplayName, url))
		} else {
			updated, err = q.ClaimFiring(ctx, db.ClaimFiringParams{ID: f.ID, UserID: &u.ID, Announce: announce})
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, conflict("another kiln master just took this firing")
			}
			if err != nil {
				return nil, err
			}
			if f.Status == firing.Proposed {
				// Tell the proposer it's on (skipped if they accepted their own).
				n.DM([]int64{f.ProposedByUserID}, notify.DMProposalAccepted(f, s.studioLocation(ctx, q), u.DisplayName,
					announce, notify.FiringURL(s.cfg.AppBaseURL, f.ID)))
			}
		}
		from, target := f.Status, to
		if updated.Status != f.Status {
			target = updated.Status
		}
		if err := s.logEvent(ctx, q, updated, u, firing.EventClaimed, &from, &target, &note); err != nil {
			return nil, err
		}
		return nil, nil
	})
}

func (s *Server) handleUnclaim(w http.ResponseWriter, r *http.Request) {
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		if f.ManagedByUserID == nil {
			return nil, conflict("no one has taken this firing")
		}
		if !u.Roles.CanEditSettings() && *f.ManagedByUserID != u.ID {
			return nil, forbidden("only the kiln master running this firing can drop it")
		}
		// The status stays as it is (D63): an accepted firing stays public.
		if _, err := firing.Unclaim(stateOf(f)); err != nil {
			return nil, err
		}
		updated, err := q.UnclaimFiring(ctx, f.ID)
		if err != nil {
			return nil, err
		}
		note := fmt.Sprintf("%s dropped responsibility", u.DisplayName)
		if err := s.logEvent(ctx, q, updated, u, firing.EventUnclaimed, nil, nil, &note); err != nil {
			return nil, err
		}
		kms, err := q.ListKilnMasterIDs(ctx)
		if err != nil {
			return nil, err
		}
		n.DM(kms, notify.AlertUnclaimed(f, s.studioLocation(ctx, q), u.DisplayName,
			notify.FiringURL(s.cfg.AppBaseURL, f.ID)))
		return nil, nil
	})
}

type profileChangeInput struct {
	ProfileID *int64         `json:"profile_id"`
	Custom    *profileValues `json:"custom"`
}

func (s *Server) handleChangeProfile(w http.ResponseWriter, r *http.Request) {
	var in profileChangeInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		if !u.Roles.CanEditSettings() && (f.ManagedByUserID == nil || *f.ManagedByUserID != u.ID) {
			return nil, forbidden("only the kiln master running this firing can change its profile")
		}
		if !canChangeProfile(f.Status) {
			return nil, conflict("the profile can't change once the kiln has started")
		}
		snap, err := s.resolveProfile(ctx, q, f.KilnID, in.ProfileID, in.Custom)
		if err != nil {
			return nil, err
		}
		if _, err := q.SetFiringProfile(ctx, db.SetFiringProfileParams{
			ID: f.ID, ProfileID: snap.ProfileID, Title: snap.Title, FiringType: snap.FiringType,
			Cone: snap.Cone, FiringMinutes: snap.FiringMinutes, CooldownMinutes: snap.CooldownMinutes,
		}); err != nil {
			return nil, err
		}
		var warnings []string
		rows, err := q.ListRequestsForFiring(ctx, f.ID)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			rq := row.FiringRequest
			if rq.Status == db.RequestStatusWithdrawn {
				continue
			}
			c := firing.Compatibility(snap.FiringType, snap.Cone, rq.Cone, rq.Glazed)
			var warning *string
			if c != "" {
				warning = &c
			}
			if err := q.UpdateRequestCompatibility(ctx, db.UpdateRequestCompatibilityParams{
				ID: rq.ID, CompatibilityWarning: warning,
			}); err != nil {
				return nil, err
			}
			if warning != nil && (rq.Status == db.RequestStatusPending || rq.Status == db.RequestStatusApproved) {
				warnings = append(warnings, fmt.Sprintf("%s's request may not fit: %s", row.UserName, c))
			}
		}
		note := fmt.Sprintf("Changed profile to %s (%s, cone %s, %s firing + %s cooldown)",
			snap.Title, snap.FiringType, snap.Cone, formatDuration(snap.FiringMinutes), formatDuration(snap.CooldownMinutes))
		if err := s.logEvent(ctx, q, f, u, firing.EventProfileChanged, nil, nil, &note); err != nil {
			return nil, err
		}
		return warnings, nil
	})
}

// ── Kiln master actions ─────────────────────────────────────────────────────

// changeStatus applies a state machine result and writes the event.
func (s *Server) changeStatus(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, to db.FiringStatus, holdReason, cancelReason, note *string) (db.Firing, error) {
	if to != firing.OnHold {
		holdReason = nil
	}
	updated, err := q.SetFiringStatus(ctx, db.SetFiringStatusParams{
		ID: f.ID, Status: to, HoldReason: holdReason, CancelReason: cancelReason,
	})
	if err != nil {
		return updated, err
	}
	return updated, s.logEvent(ctx, q, f, u, firing.EventStatusChange, &f.Status, &to, note)
}

type reasonInput struct {
	Reason string `json:"reason"`
}

func (s *Server) handleHold(w http.ResponseWriter, r *http.Request) {
	var in reasonInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		to, err := firing.Hold(stateOf(f), actorFor(u))
		if err != nil {
			return nil, err
		}
		reason, err := text("reason", in.Reason, maxReason, true)
		if err != nil {
			return nil, err
		}
		if _, err = s.changeStatus(ctx, q, f, u, to, &reason, nil, &reason); err != nil {
			return nil, err
		}
		return nil, s.dmParticipants(ctx, q, f, n, notify.DMOnHold(f, s.studioLocation(ctx, q), reason, notify.FiringURL(s.cfg.AppBaseURL, f.ID)))
	})
}

func (s *Server) handleCancel(w http.ResponseWriter, r *http.Request) {
	var in reasonInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		to, err := firing.Cancel(stateOf(f), actorFor(u))
		if err != nil {
			return nil, err
		}
		reason, err := text("reason", in.Reason, maxReason, true)
		if err != nil {
			return nil, err
		}
		if _, err = s.changeStatus(ctx, q, f, u, to, nil, &reason, &reason); err != nil {
			return nil, err
		}
		n.ThreadReply(notify.ThreadCancelled(reason))
		return nil, s.dmParticipants(ctx, q, f, n, notify.DMCancelled(f, s.studioLocation(ctx, q), reason, notify.FiringURL(s.cfg.AppBaseURL, f.ID)))
	})
}

type rescheduleInput struct {
	ScheduledDate *Day    `json:"scheduled_date"`
	Note          *string `json:"note"`
}

// reschedule moves a firing to another day (and the automatic requests cutoff
// with it). The start time isn't promised, so only the day is set.
func (s *Server) reschedule(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch, day time.Time, note *string) error {
	if err := s.moveDay(ctx, q, f, u, day, note); err != nil {
		return err
	}
	n.ThreadReply(notify.ThreadRescheduled(day))
	return s.dmParticipants(ctx, q, f, n, notify.DMRescheduled(f, day, notify.FiringURL(s.cfg.AppBaseURL, f.ID)))
}

// moveDay is reschedule without the notifications: it checks the new day,
// moves the firing and its requests cutoff, re-arms the job markers and logs
// the move. A join (D65) uses it and sends its own "back on" notices.
func (s *Server) moveDay(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, day time.Time, note *string) error {
	loc := s.studioLocation(ctx, q)
	if !firing.DayEnd(day, loc).After(s.now()) {
		return badRequest("that day has already passed")
	}
	if err := s.requireAvailable(ctx, q, f.KilnID, day); err != nil {
		return err
	}
	if err := s.checkKilnFree(ctx, q, f.KilnID, day, f.ID); err != nil {
		return err
	}
	st, err := q.GetSettings(ctx)
	if err != nil {
		return err
	}
	if _, err := q.RescheduleFiring(ctx, db.RescheduleFiringParams{
		ID: f.ID, ScheduledDate: day, RequestsCloseAt: firing.RequestsCloseAt(firing.DayStart(day, loc), st.RequestCutoffHours),
	}); err != nil {
		return err
	}
	ev := fmt.Sprintf("Moved from %s to %s", firing.DayLabel(f.ScheduledDate), firing.DayLabel(day))
	if note != nil {
		ev += ": " + *note
	}
	return s.logEvent(ctx, q, f, u, firing.EventRescheduled, nil, nil, &ev)
}

// handleRelease: on_hold → scheduled, optionally with a new day.
func (s *Server) handleRelease(w http.ResponseWriter, r *http.Request) {
	var in rescheduleInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		to, err := firing.Release(stateOf(f), actorFor(u))
		if err != nil {
			return nil, err
		}
		note, err := optText("note", in.Note, maxReason)
		if err != nil {
			return nil, err
		}
		if in.ScheduledDate != nil && !time.Time(*in.ScheduledDate).Equal(f.ScheduledDate) {
			if err := s.reschedule(ctx, q, f, u, n, time.Time(*in.ScheduledDate), nil); err != nil {
				return nil, err
			}
		}
		_, err = s.changeStatus(ctx, q, f, u, to, nil, nil, note)
		return nil, err
	})
}

func (s *Server) handleReschedule(w http.ResponseWriter, r *http.Request) {
	var in rescheduleInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		if err := firing.Reschedule(stateOf(f), actorFor(u)); err != nil {
			return nil, err
		}
		if in.ScheduledDate == nil {
			return nil, badRequest("new date is required")
		}
		note, err := optText("note", in.Note, maxReason)
		if err != nil {
			return nil, err
		}
		var warnings []string
		if f.RequestsClosedManually {
			warnings = append(warnings, "Requests are still closed; reopen them if you want more work.")
		}
		return warnings, s.reschedule(ctx, q, f, u, n, time.Time(*in.ScheduledDate), note)
	})
}

// requireManage: kiln master, and the firing hasn't finished.
func requireManage(f db.Firing, u *currentUser) error {
	if !u.Roles.CanManageFirings() {
		return forbidden("only kiln masters can do that")
	}
	if !firing.IsActive(f.Status) {
		return conflict("this firing is %s", firing.Label(f.Status))
	}
	return nil
}

type fullnessInput struct {
	OverridePct *int32 `json:"override_pct"` // null clears the override
}

func (s *Server) handleFullnessOverride(w http.ResponseWriter, r *http.Request) {
	var in fullnessInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		if err := requireManage(f, u); err != nil {
			return nil, err
		}
		if in.OverridePct != nil && (*in.OverridePct < 0 || *in.OverridePct > 100) {
			return nil, badRequest("fullness must be between 0 and 100%%")
		}
		if _, err := q.SetFullnessOverride(ctx, db.SetFullnessOverrideParams{ID: f.ID, OverridePct: in.OverridePct}); err != nil {
			return nil, err
		}
		note := "Cleared fullness override"
		if in.OverridePct != nil {
			note = fmt.Sprintf("Set fullness to %d%%", *in.OverridePct)
		}
		return nil, s.logEvent(ctx, q, f, u, firing.EventFullnessOverride, nil, nil, &note)
	})
}

type requestsWindowInput struct {
	Closed bool `json:"closed"`
}

func (s *Server) handleRequestsWindow(w http.ResponseWriter, r *http.Request) {
	var in requestsWindowInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		if err := requireManage(f, u); err != nil {
			return nil, err
		}
		closeAt, event := f.RequestsCloseAt, firing.EventRequestsClosed
		if !in.Closed {
			closeAt, event = firing.ReopenCloseAt(f.RequestsCloseAt, firing.DayStart(f.ScheduledDate, s.studioLocation(ctx, q)), s.now()), firing.EventRequestsReopened
		}
		updated, err := q.SetRequestsWindow(ctx, db.SetRequestsWindowParams{
			ID: f.ID, ClosedManually: in.Closed, RequestsCloseAt: closeAt,
		})
		if err != nil {
			return nil, err
		}
		var warnings []string
		switch {
		case in.Closed || firing.RequestsOpen(window(updated), s.now()):
		case f.Status == firing.Proposed:
			warnings = append(warnings, "Requests open once a kiln master accepts this firing.")
		case !f.Announce && (f.Status == firing.Scheduled || f.Status == firing.OnHold):
			warnings = append(warnings, "This firing was full when it was accepted, so it doesn't take requests.")
		default:
			warnings = append(warnings, fmt.Sprintf("Requests still can't be made while the firing is %s.", firing.Label(f.Status)))
		}
		return warnings, s.logEvent(ctx, q, f, u, event, nil, nil, nil)
	})
}

// dmParticipants DMs the proposer and everyone with a pending or approved request.
func (s *Server) dmParticipants(ctx context.Context, q *db.Queries, f db.Firing, n *notify.Batch, text string) error {
	ids, err := q.ListParticipants(ctx, db.ListParticipantsParams{
		FiringID: f.ID, Statuses: []string{string(db.RequestStatusPending), string(db.RequestStatusApproved)},
	})
	if err != nil {
		return err
	}
	n.DM(ids, text)
	return nil
}

// handleDecline: a kiln master turns a proposal down with a reason (D60). It
// was never announced, so nothing goes to the channel; only the proposer is
// told, by DM.
func (s *Server) handleDecline(w http.ResponseWriter, r *http.Request) {
	var in reasonInput
	if !s.readJSON(w, r, &in) {
		return
	}
	s.mutateFiring(w, r, func(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, n *notify.Batch) ([]string, error) {
		to, err := firing.Decline(stateOf(f), actorFor(u))
		if err != nil {
			return nil, err
		}
		reason, err := text("reason", in.Reason, maxReason, true)
		if err != nil {
			return nil, err
		}
		if _, err := q.DeclineFiring(ctx, db.DeclineFiringParams{ID: f.ID, Reason: &reason}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, conflict("this firing is no longer waiting for a kiln master")
			}
			return nil, err
		}
		if err := s.logEvent(ctx, q, f, u, firing.EventDeclined, &f.Status, &to, &reason); err != nil {
			return nil, err
		}
		n.SkipChannel = true
		n.DM([]int64{f.ProposedByUserID}, notify.DMProposalDeclined(f, s.studioLocation(ctx, q), reason,
			notify.FiringURL(s.cfg.AppBaseURL, f.ID)))
		return nil, nil
	})
}
