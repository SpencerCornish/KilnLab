package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/spencercornish/kilnlab/internal/db"
	"github.com/spencercornish/kilnlab/internal/firing"
	"github.com/spencercornish/kilnlab/internal/notify"
)

// ── Errors ──────────────────────────────────────────────────────────────────

// apiError is a client-facing error with an HTTP status.
type apiError struct {
	status int
	msg    string
}

func (e *apiError) Error() string { return e.msg }

func badRequest(format string, args ...any) error {
	return &apiError{http.StatusBadRequest, fmt.Sprintf(format, args...)}
}
func conflict(format string, args ...any) error {
	return &apiError{http.StatusConflict, fmt.Sprintf(format, args...)}
}
func forbidden(msg string) error { return &apiError{http.StatusForbidden, msg} }

var errNotFound = &apiError{http.StatusNotFound, "not found"}

// fail maps domain/db errors to HTTP responses.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var ae *apiError
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &ae):
		s.writeError(w, r, ae.status, ae.msg, nil)
	case errors.Is(err, firing.ErrForbidden):
		s.writeError(w, r, http.StatusForbidden, strings.TrimPrefix(err.Error(), firing.ErrForbidden.Error()+": "), nil)
	case errors.Is(err, firing.ErrInvalidTransition):
		s.writeError(w, r, http.StatusConflict, strings.TrimPrefix(err.Error(), firing.ErrInvalidTransition.Error()+": "), nil)
	case errors.Is(err, pgx.ErrNoRows):
		s.writeError(w, r, http.StatusNotFound, "not found", nil)
	case errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "firing_requests_one_live_per_user_idx":
		s.writeError(w, r, http.StatusConflict, "you already have a request in this firing", nil)
	case errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "firing_profiles_kiln_id_name_key":
		s.writeError(w, r, http.StatusConflict, "a profile with that name already exists for this kiln", nil)
	default:
		s.writeError(w, r, http.StatusInternalServerError, "something went wrong", err)
	}
}

func idParam(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id <= 0 {
		return 0, errNotFound
	}
	return id, nil
}

// ── Input validation ────────────────────────────────────────────────────────

const (
	maxTitle       = 120
	maxDescription = 1000
	maxNotes       = 2000
	maxClayBody    = 120
	maxReason      = 500
	maxProfileName = 120
	maxDurationMin = 7 * 24 * 60
)

// text trims s and checks its length. required rejects empty.
func text(field, s string, maxLen int, required bool) (string, error) {
	s = strings.TrimSpace(s)
	if required && s == "" {
		return "", badRequest("%s is required", field)
	}
	if utf8.RuneCountInString(s) > maxLen {
		return "", badRequest("%s is too long (max %d characters)", field, maxLen)
	}
	return s, nil
}

// optText is text() returning nil for empty.
func optText(field string, s *string, maxLen int) (*string, error) {
	if s == nil {
		return nil, nil
	}
	v, err := text(field, *s, maxLen, false)
	if err != nil || v == "" {
		return nil, err
	}
	return &v, nil
}

func checkShare(pct int32) error {
	if pct < 1 || pct > 100 {
		return badRequest("share must be between 1 and 100%%")
	}
	return nil
}

func checkCone(settings db.Setting, cone string) error {
	if !slices.Contains(settings.Cones, cone) {
		return badRequest("unknown cone %q", cone)
	}
	return nil
}

func checkFiringType(settings db.Setting, typ string) error {
	if !slices.Contains(settings.FiringTypes, typ) {
		return badRequest("unknown firing type %q", typ)
	}
	return nil
}

// ── Profiles ────────────────────────────────────────────────────────────────

type profileDTO struct {
	ID              int64  `json:"id"`
	KilnID          int64  `json:"kiln_id"`
	Name            string `json:"name"`
	FiringType      string `json:"firing_type"`
	Cone            string `json:"cone"`
	FiringMinutes   int32  `json:"firing_minutes"`
	CooldownMinutes int32  `json:"cooldown_minutes"`
	Active          bool   `json:"active"`
}

func toProfileDTO(p db.FiringProfile) profileDTO {
	return profileDTO{ID: p.ID, KilnID: p.KilnID, Name: p.Name, FiringType: p.FiringType, Cone: p.Cone,
		FiringMinutes: p.FiringMinutes, CooldownMinutes: p.CooldownMinutes, Active: p.Active}
}

func profileDTOs(ps []db.FiringProfile) []profileDTO {
	out := make([]profileDTO, 0, len(ps))
	for _, p := range ps {
		out = append(out, toProfileDTO(p))
	}
	return out
}

// profileSnapshot is the subset of a profile a firing stores.
type profileSnapshot struct {
	ProfileID       *int64
	Title           string
	FiringType      string
	Cone            string
	FiringMinutes   int32
	CooldownMinutes int32
}

type profileValues struct {
	Name            string `json:"name"`
	FiringType      string `json:"firing_type"`
	Cone            string `json:"cone"`
	FiringMinutes   int32  `json:"firing_minutes"`
	CooldownMinutes int32  `json:"cooldown_minutes"`
}

func validateProfileValues(st db.Setting, in profileValues) (profileSnapshot, error) {
	name, err := text("firing name", in.Name, maxProfileName, true)
	if err != nil {
		return profileSnapshot{}, err
	}
	if err := checkFiringType(st, in.FiringType); err != nil {
		return profileSnapshot{}, err
	}
	if err := checkCone(st, in.Cone); err != nil {
		return profileSnapshot{}, err
	}
	if in.FiringMinutes < 1 || in.FiringMinutes > maxDurationMin {
		return profileSnapshot{}, badRequest("firing time must be between 1 minute and 7 days")
	}
	if in.CooldownMinutes < 0 || in.CooldownMinutes > maxDurationMin {
		return profileSnapshot{}, badRequest("cooldown time must be between 0 minutes and 7 days")
	}
	return profileSnapshot{
		Title: name, FiringType: in.FiringType, Cone: in.Cone,
		FiringMinutes: in.FiringMinutes, CooldownMinutes: in.CooldownMinutes,
	}, nil
}

// resolveProfile turns a profile id or custom values into the snapshot a firing
// stores. Exactly one of profileID/custom must be set.
func (s *Server) resolveProfile(ctx context.Context, q *db.Queries, kilnID int64, profileID *int64, custom *profileValues) (profileSnapshot, error) {
	if profileID != nil && custom != nil {
		return profileSnapshot{}, badRequest("choose a firing profile or custom values, not both")
	}
	if profileID != nil {
		p, err := q.GetProfile(ctx, *profileID)
		if err != nil {
			return profileSnapshot{}, err
		}
		if p.KilnID != kilnID || !p.Active {
			return profileSnapshot{}, badRequest("that firing profile isn't available for this kiln")
		}
		return profileSnapshot{
			ProfileID: &p.ID, Title: p.Name, FiringType: p.FiringType, Cone: p.Cone,
			FiringMinutes: p.FiringMinutes, CooldownMinutes: p.CooldownMinutes,
		}, nil
	}
	if custom == nil {
		return profileSnapshot{}, badRequest("choose a firing profile")
	}
	st, err := q.GetSettings(ctx)
	if err != nil {
		return profileSnapshot{}, err
	}
	return validateProfileValues(st, *custom)
}

// ── Response shapes ─────────────────────────────────────────────────────────

type userRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type firingDTO struct {
	ID                     int64           `json:"id"`
	KilnID                 int64           `json:"kiln_id"`
	Title                  string          `json:"title"`
	FiringType             string          `json:"firing_type"`
	Cone                   string          `json:"cone"`
	Notes                  string          `json:"notes"`
	ScheduledDate          Day             `json:"scheduled_date"`
	Status                 db.FiringStatus `json:"status"`
	HoldReason             *string         `json:"hold_reason"`
	CancelReason           *string         `json:"cancel_reason"`
	DeclineReason          *string         `json:"decline_reason"` // only the proposer and KMs can see a declined firing
	Announce               bool            `json:"announce"`
	Proposer               userRef         `json:"proposer"`
	ManagedBy              *userRef        `json:"managed_by"`
	ProposerDescription    string          `json:"proposer_description"`
	ProposerSharePct       int32           `json:"proposer_share_pct"`
	ProposerCone           string          `json:"proposer_cone"`
	ProposerClayBody       *string         `json:"proposer_clay_body"`
	Fullness               firing.Fullness `json:"fullness"`
	RequestsCloseAt        time.Time       `json:"requests_close_at"`
	RequestsClosedManually bool            `json:"requests_closed_manually"`
	RequestsOpen           bool            `json:"requests_open"`
	ProfileID              *int64          `json:"profile_id"`
	FiringMinutes          int32           `json:"firing_minutes"`
	CooldownMinutes        int32           `json:"cooldown_minutes"`
	StartedAt              *time.Time      `json:"started_at"`
	FiringEndsAt           *time.Time      `json:"firing_ends_at"`
	UnloadableAt           *time.Time      `json:"unloadable_at"`
	CoolingAt              *time.Time      `json:"cooling_at"`
	UnloadedAt             *time.Time      `json:"unloaded_at"`
	ReadyToUnload          bool            `json:"ready_to_unload"`
	AutoCompletedAt        *time.Time      `json:"auto_completed_at"` // completed by the system (D67)
	CreatedAt              time.Time       `json:"created_at"`
}

func (s *Server) toFiringDTO(f db.Firing, proposerName, ownerName string, approved []int32) firingDTO {
	var managed *userRef
	if f.ManagedByUserID != nil {
		managed = &userRef{ID: *f.ManagedByUserID, Name: ownerName}
	}
	return firingDTO{
		ID: f.ID, KilnID: f.KilnID, Title: f.Title, FiringType: f.FiringType, Cone: f.Cone, Notes: f.Notes,
		ScheduledDate: Day(f.ScheduledDate), Status: f.Status, HoldReason: f.HoldReason, CancelReason: f.CancelReason,
		DeclineReason: f.DeclineReason, Announce: f.Announce,
		Proposer:            userRef{f.ProposedByUserID, proposerName},
		ManagedBy:           managed,
		ProposerDescription: f.ProposerDescription, ProposerSharePct: f.ProposerSharePct,
		ProposerCone: f.ProposerCone, ProposerClayBody: f.ProposerClayBody,
		Fullness:        firing.ComputeFullness(f.ProposerSharePct, approved, f.FullnessOverridePct),
		RequestsCloseAt: f.RequestsCloseAt, RequestsClosedManually: f.RequestsClosedManually,
		RequestsOpen: firing.RequestsOpen(window(f), s.now()),
		ProfileID:    f.ProfileID, FiringMinutes: f.FiringMinutes, CooldownMinutes: f.CooldownMinutes,
		StartedAt: f.StartedAt, FiringEndsAt: f.FiringEndsAt, UnloadableAt: f.UnloadableAt,
		CoolingAt: f.CoolingAt, UnloadedAt: f.UnloadedAt, AutoCompletedAt: f.AutoCompletedAt,
		ReadyToUnload: firing.ReadyToUnload(f.Status, f.UnloadableAt, s.now()),
		CreatedAt:     f.CreatedAt,
	}
}

func window(f db.Firing) firing.Window {
	return firing.Window{Status: f.Status, CloseAt: f.RequestsCloseAt, ClosedManually: f.RequestsClosedManually, Announce: f.Announce}
}

type firingSummaryDTO struct {
	firingDTO
	ApprovedCount int32 `json:"approved_count"`
	PendingCount  int32 `json:"pending_count"`
	IsMine        bool  `json:"is_mine"` // I proposed it, have a live request in it, or run it
	// Everyone with work in it, biggest share first. Powers the list card.
	Participants []participantDTO `json:"participants"`
}

type participantDTO struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	SharePct int32  `json:"share_pct"`
}

type requestDTO struct {
	ID                   int64            `json:"id"`
	User                 userRef          `json:"user"`
	UserAvatarURL        *string          `json:"user_avatar_url"`
	UserCommunity        db.Community     `json:"user_community"`
	Description          string           `json:"description"`
	EstimatedSharePct    int32            `json:"estimated_share_pct"`
	Cone                 string           `json:"cone"`
	ClayBody             *string          `json:"clay_body"`
	Glazed               bool             `json:"glazed"`
	Status               db.RequestStatus `json:"status"`
	DecisionNote         *string          `json:"decision_note,omitempty"`
	DecidedAt            *time.Time       `json:"decided_at"`
	CompatibilityWarning *string          `json:"compatibility_warning,omitempty"`
	CreatedAt            time.Time        `json:"created_at"`
	Can                  requestPermsDTO  `json:"can"`
}

type requestPermsDTO struct {
	Edit     bool `json:"edit"`
	Withdraw bool `json:"withdraw"`
	Decide   bool `json:"decide"`
}

type eventDTO struct {
	ID         int64            `json:"id"`
	Type       string           `json:"type"`
	Actor      *userRef         `json:"actor"`
	FromStatus *db.FiringStatus `json:"from_status"`
	ToStatus   *db.FiringStatus `json:"to_status"`
	OccurredAt time.Time        `json:"occurred_at"`
	Note       *string          `json:"note"`
	Source     db.EventSource   `json:"source"`
}

// firingPermsDTO tells the SPA which controls to show. The server re-checks
// every action anyway.
type firingPermsDTO struct {
	Request       bool `json:"request"`
	Manage        bool `json:"manage"` // override fullness, close/reopen requests
	Claim         bool `json:"claim"`
	Unclaim       bool `json:"unclaim"`
	ChangeProfile bool `json:"change_profile"`
	Hold          bool `json:"hold"`
	Release       bool `json:"release"`
	Reschedule    bool `json:"reschedule"`
	Cancel        bool `json:"cancel"`
	Decline       bool `json:"decline"`
	AddPeople     bool `json:"add_people"` // work someone in, already approved (D83)

	// Lifecycle.
	NextSteps         []db.FiringStatus `json:"next_steps"`     // buttons to offer, in order
	BlockedReason     string            `json:"blocked_reason"` // why there are none, if relevant
	Backdate          bool              `json:"backdate"`       // may set an earlier time on a step
	CorrectTimestamps bool              `json:"correct_timestamps"`
}

type firingDetailDTO struct {
	Firing    firingDTO      `json:"firing"`
	Requests  []requestDTO   `json:"requests"`
	MyRequest *requestDTO    `json:"my_request"`
	Events    []eventDTO     `json:"events"`
	Can       firingPermsDTO `json:"can"`
}

// firingDetail loads everything the firing page shows, filtered for u.
func (s *Server) firingDetail(ctx context.Context, q *db.Queries, id int64, u *currentUser) (*firingDetailDTO, error) {
	f, err := q.GetFiring(ctx, id)
	if err != nil {
		return nil, err
	}
	if !canSeeFiring(f, u) {
		return nil, errNotFound
	}
	proposerName, err := q.GetUserName(ctx, f.ProposedByUserID)
	if err != nil {
		return nil, err
	}
	ownerName := ""
	if f.ManagedByUserID != nil {
		if ownerName, err = q.GetUserName(ctx, *f.ManagedByUserID); err != nil {
			return nil, err
		}
	}
	rows, err := q.ListRequestsForFiring(ctx, id)
	if err != nil {
		return nil, err
	}
	events, err := q.ListEventsForFiring(ctx, id)
	if err != nil {
		return nil, err
	}

	var approved []int32
	for _, row := range rows {
		if row.FiringRequest.Status == db.RequestStatusApproved {
			approved = append(approved, row.FiringRequest.EstimatedSharePct)
		}
	}
	d := &firingDetailDTO{Firing: s.toFiringDTO(f, proposerName, ownerName, approved), Requests: []requestDTO{}, Events: []eventDTO{}}

	open := d.Firing.RequestsOpen
	canDecide := u.Roles.CanDecideRequests(f.ProposedByUserID == u.ID) && firing.CanDecideRequests(f.Status)
	seeDetails := u.Roles.CanSeeRequestDetails()
	hasLive, myIdx := false, -1
	for _, row := range rows {
		rq := row.FiringRequest
		mine := rq.UserID == u.ID
		live := rq.Status == db.RequestStatusPending || rq.Status == db.RequestStatusApproved
		if mine && live {
			hasLive = true
		}
		// Members see live requests plus their own history; kiln masters see everything.
		if !seeDetails && !mine && !live {
			continue
		}
		dto := requestDTO{
			ID: rq.ID, User: userRef{rq.UserID, row.UserName}, UserAvatarURL: row.UserAvatarUrl,
			UserCommunity: row.UserCommunity, Description: rq.Description, EstimatedSharePct: rq.EstimatedSharePct,
			Cone: rq.Cone, ClayBody: rq.ClayBody, Glazed: rq.Glazed, Status: rq.Status, DecidedAt: rq.DecidedAt,
			CreatedAt: rq.CreatedAt,
			Can: requestPermsDTO{
				Edit:     mine && live && open,
				Withdraw: mine && live && open,
				Decide:   canDecide && rq.Status != db.RequestStatusWithdrawn,
			},
		}
		if mine || seeDetails {
			dto.DecisionNote = rq.DecisionNote
			dto.CompatibilityWarning = rq.CompatibilityWarning
		}
		if mine && live {
			myIdx = len(d.Requests)
		}
		d.Requests = append(d.Requests, dto)
	}
	if myIdx >= 0 {
		d.MyRequest = &d.Requests[myIdx]
	}

	for _, e := range events {
		dto := eventDTO{ID: e.ID, Type: e.Type, FromStatus: e.FromStatus, ToStatus: e.ToStatus,
			OccurredAt: e.OccurredAt, Note: e.Note, Source: e.Source}
		if e.ActorUserID != nil && e.ActorName != nil {
			dto.Actor = &userRef{*e.ActorUserID, *e.ActorName}
		}
		d.Events = append(d.Events, dto)
	}

	actor := firing.Actor{Roles: u.Roles}
	st := firing.State{Status: f.Status}
	ok := func(_ firing.Status, err error) bool { return err == nil }
	ownerMe := f.ManagedByUserID != nil && *f.ManagedByUserID == u.ID
	preStart := slices.Contains([]db.FiringStatus{firing.Proposed, firing.OnHold, firing.Scheduled}, f.Status)
	d.Can = firingPermsDTO{
		Request: open && !hasLive && f.ProposedByUserID != u.ID,
		Manage:  u.Roles.CanManageFirings() && firing.IsActive(f.Status),
		Claim:   u.Roles.CanManageFirings() && f.ManagedByUserID == nil && ok(firing.Claim(st, actor)),
		// D63 makes "scheduled, no owner" a real state: there's nothing to drop then.
		Unclaim:       f.ManagedByUserID != nil && (ownerMe || u.Roles.CanEditSettings()) && ok(firing.Unclaim(st)),
		ChangeProfile: (ownerMe || u.Roles.CanEditSettings()) && preStart,
		Hold:          ok(firing.Hold(st, actor)),
		Release:       ok(firing.Release(st, actor)),
		Reschedule:    firing.Reschedule(st, actor) == nil,
		Cancel:        ok(firing.Cancel(st, actor)),
		Decline:       ok(firing.Decline(st, actor)),
		AddPeople:     firing.AddParticipant(st, actor) == nil,

		NextSteps:         firing.NextSteps(st, actor),
		BlockedReason:     firing.BlockedReason(st, actor),
		Backdate:          u.Roles.CanCorrectTimestamps(),
		CorrectTimestamps: u.Roles.CanCorrectTimestamps(),
	}
	if d.Can.NextSteps == nil {
		d.Can.NextSteps = []db.FiringStatus{}
	}
	return d, nil
}

// ── Handlers ────────────────────────────────────────────────────────────────

type kilnDTO struct {
	ID               int64    `json:"id"`
	Name             string   `json:"name"`
	Active           bool     `json:"active"`
	InteriorWidthIn  *float64 `json:"interior_width_in"`
	InteriorDepthIn  *float64 `json:"interior_depth_in"`
	InteriorHeightIn *float64 `json:"interior_height_in"`
	ShelfCount       *int32   `json:"shelf_count"`
	SharePerShelfPct *int32   `json:"share_per_shelf_pct"`
}

func toKilnDTO(k db.Kiln) kilnDTO {
	return kilnDTO{ID: k.ID, Name: k.Name, Active: k.Active, InteriorWidthIn: k.InteriorWidthIn,
		InteriorDepthIn: k.InteriorDepthIn, InteriorHeightIn: k.InteriorHeightIn, ShelfCount: k.ShelfCount,
		SharePerShelfPct: k.SharePerShelfPct}
}

type optionsDTO struct {
	Timezone           string        `json:"timezone"`
	MinNoticeHours     int32         `json:"min_notice_hours"`
	RequestCutoffHours int32         `json:"request_cutoff_hours"`
	FiringTypes        []string      `json:"firing_types"`
	Cones              []string      `json:"cones"`
	Kilns              []kilnDTO     `json:"kilns"` // active first; inactive kept for old firings
	Profiles           []profileDTO  `json:"profiles"`
	Blackouts          []blackoutDTO `json:"blackouts"` // dates each kiln can't take new firings
	Booked             []bookedDTO   `json:"booked"`    // kiln days held by live firings (D64)
	Waiting            []waitingDTO  `json:"waiting"`   // on-hold firings a proposal would join, oldest first (D65)
}

// handleOptions returns the settings the propose/request forms need.
func (s *Server) handleOptions(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	st, err := s.queries.GetSettings(ctx)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	kilns, err := s.queries.ListKilns(ctx)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	profiles, err := s.queries.ListActiveProfiles(ctx)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	blackouts, err := s.queries.ListBlackouts(ctx)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := optionsDTO{
		Timezone: st.Timezone, MinNoticeHours: st.MinNoticeHours, RequestCutoffHours: st.RequestCutoffHours,
		FiringTypes: st.FiringTypes, Cones: st.Cones, Kilns: make([]kilnDTO, 0, len(kilns)),
		Profiles: profileDTOs(profiles), Blackouts: make([]blackoutDTO, 0, len(blackouts)),
	}
	for _, k := range kilns {
		out.Kilns = append(out.Kilns, toKilnDTO(k))
	}
	for _, b := range blackouts {
		out.Blackouts = append(out.Blackouts, toBlackoutDTO(b))
	}
	if out.Booked, err = s.upcomingBooked(ctx, st.PublicPageDaysAhead); err != nil {
		s.fail(w, r, err)
		return
	}
	if out.Waiting, err = s.waitingFor(ctx, userFromContext(ctx).ID); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// pickKiln resolves the kiln for a new firing. With a single active kiln the
// id may be omitted; with several it must be given.
func pickKiln(ctx context.Context, q *db.Queries, id int64) (db.Kiln, error) {
	if id != 0 {
		k, err := q.GetKiln(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !k.Active) {
			return k, badRequest("unknown kiln")
		}
		return k, err
	}
	kilns, err := q.ListKilns(ctx)
	if err != nil {
		return db.Kiln{}, err
	}
	var active []db.Kiln
	for _, k := range kilns {
		if k.Active {
			active = append(active, k)
		}
	}
	switch len(active) {
	case 0:
		return db.Kiln{}, conflict("there are no active kilns")
	case 1:
		return active[0], nil
	default:
		return db.Kiln{}, badRequest("choose a kiln")
	}
}

// recentFinishedWindow: completed/cancelled firings stay listed this long after their start.
const recentFinishedWindow = 3 * 24 * time.Hour

func (s *Server) handleListFirings(w http.ResponseWriter, r *http.Request) {
	u := userFromContext(r.Context())
	rows, err := s.queries.ListFiringSummaries(r.Context(), db.ListFiringSummariesParams{
		UserID: u.ID, Since: s.now().Add(-recentFinishedWindow), IsKilnMaster: u.Roles.CanManageFirings(),
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.Firing.ID)
	}
	participants, err := s.queries.ListFiringParticipants(r.Context(), ids)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	byFiring := make(map[int64][]participantDTO, len(rows))
	for _, p := range participants {
		byFiring[p.FiringID] = append(byFiring[p.FiringID], participantDTO{ID: p.UserID, Name: p.Name, SharePct: p.SharePct})
	}

	out := make([]firingSummaryDTO, 0, len(rows))
	for _, row := range rows {
		approved := []int32{row.ApprovedSharePct} // the sum is all fullness needs
		people := byFiring[row.Firing.ID]
		if people == nil {
			people = []participantDTO{} // always a list in JSON, never null
		}
		managedByMe := row.Firing.ManagedByUserID != nil && *row.Firing.ManagedByUserID == u.ID
		out = append(out, firingSummaryDTO{
			firingDTO:     s.toFiringDTO(row.Firing, row.ProposerName, row.OwnerName, approved),
			ApprovedCount: row.ApprovedCount, PendingCount: row.PendingCount,
			IsMine:       row.Firing.ProposedByUserID == u.ID || row.HasMyRequest || managedByMe,
			Participants: people,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleGetFiring(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r, "id")
	if err == nil {
		var d *firingDetailDTO
		d, err = s.firingDetail(r.Context(), s.queries, id, userFromContext(r.Context()))
		if err == nil {
			writeJSON(w, http.StatusOK, d)
			return
		}
	}
	s.fail(w, r, err)
}

type createFiringRequest struct {
	KilnID        int64          `json:"kiln_id"` // optional while only one kiln is active
	ProfileID     *int64         `json:"profile_id"`
	Custom        *profileValues `json:"custom"`
	ScheduledDate Day            `json:"scheduled_date"` // the day; no start time is promised
	Description   string         `json:"description"`
	SharePct      int32          `json:"share_pct"`
	ProposerCone  string         `json:"proposer_cone"` // defaults to the profile cone
	ClayBody      *string        `json:"clay_body"`
	Notes         string         `json:"notes"`
	SaveProfile   bool           `json:"save_profile"` // custom values only; KMs/admins
}

func (s *Server) handleCreateFiring(w http.ResponseWriter, r *http.Request) {
	var req createFiringRequest
	if !s.readJSON(w, r, &req) {
		return
	}
	u := userFromContext(r.Context())
	var id int64
	joined := false // the proposal joined a waiting firing (D65)
	err := db.InTx(r.Context(), s.pool, func(q *db.Queries) error {
		ctx := r.Context()
		st, err := q.GetSettings(ctx)
		if err != nil {
			return err
		}
		kiln, err := pickKiln(ctx, q, req.KilnID)
		if err != nil {
			return err
		}
		snap, err := s.resolveProfile(ctx, q, kiln.ID, req.ProfileID, req.Custom)
		if err != nil {
			return err
		}
		if req.SaveProfile {
			if req.Custom == nil {
				return badRequest("only custom values can be saved as a profile")
			}
			if !u.Roles.CanManageFirings() {
				return forbidden("only kiln masters can save firing profiles")
			}
			p, err := q.CreateProfile(ctx, db.CreateProfileParams{
				KilnID: kiln.ID, Name: snap.Title, FiringType: snap.FiringType, Cone: snap.Cone,
				FiringMinutes: snap.FiringMinutes, CooldownMinutes: snap.CooldownMinutes, Active: true,
			})
			if err != nil {
				return err
			}
			snap.ProfileID = &p.ID
		}

		day := time.Time(req.ScheduledDate)
		if day.IsZero() {
			return badRequest("date is required")
		}
		loc := s.studioLocation(ctx, q)
		if !firing.DayEnd(day, loc).After(s.now()) {
			return badRequest("that day has already passed")
		}
		if err := s.requireAvailable(ctx, q, kiln.ID, day); err != nil {
			return err
		}
		// A proposal joins the oldest matching waiting firing (D65). That
		// firing is moving to this day, so its own old days don't block it.
		held, joining, err := findWaiting(ctx, q, kiln.ID, snap, u.ID)
		if err != nil {
			return err
		}
		var excludeID int64
		if joining {
			excludeID = held.ID
		}
		if err := s.checkKilnFree(ctx, q, kiln.ID, day, excludeID); err != nil {
			return err
		}
		start := firing.DayStart(day, loc)
		if !u.Roles.CanBypassMinNotice() {
			if err := firing.CheckMinNotice(start, s.now(), st.MinNoticeHours); err != nil {
				return badRequest("%s", err.Error())
			}
		}
		if err := checkShare(req.SharePct); err != nil {
			return err
		}
		description, err := text("description", req.Description, maxDescription, true)
		if err != nil {
			return err
		}
		notes, err := text("notes", req.Notes, maxNotes, false)
		if err != nil {
			return err
		}
		clayBody, err := optText("clay body", req.ClayBody, maxClayBody)
		if err != nil {
			return err
		}
		proposerCone := snap.Cone
		if req.ProposerCone != "" {
			if err := checkCone(st, req.ProposerCone); err != nil {
				return err
			}
			proposerCone = req.ProposerCone
		}
		if joining {
			id, joined = held.ID, true
			return s.joinWaiting(ctx, q, held, u, day, joinWork{
				description: joinDescription(description, notes), share: req.SharePct,
				cone: proposerCone, clayBody: clayBody,
			})
		}

		f, err := q.CreateFiring(ctx, db.CreateFiringParams{
			KilnID: kiln.ID, ProposedByUserID: u.ID, ProfileID: snap.ProfileID,
			FiringType: snap.FiringType, Cone: snap.Cone, Title: snap.Title, Notes: notes,
			ScheduledDate: day, FiringMinutes: snap.FiringMinutes, CooldownMinutes: snap.CooldownMinutes,
			ProposerDescription: description, ProposerSharePct: req.SharePct, ProposerCone: proposerCone,
			ProposerClayBody: clayBody, RequestsCloseAt: firing.RequestsCloseAt(start, st.RequestCutoffHours),
		})
		if err != nil {
			return err
		}
		id = f.ID
		if err := s.logEvent(ctx, q, f, u, firing.EventCreated, nil, &f.Status, nil); err != nil {
			return err
		}
		// A proposal is private until a kiln master accepts it (D59): no
		// channel card, just a DM to every kiln master (the actor is skipped).
		kms, err := q.ListKilnMasterIDs(ctx)
		if err != nil {
			return err
		}
		batch := notify.Batch{SkipChannel: true}
		batch.DM(kms, notify.AlertProposed(f, loc, u.DisplayName, notify.FiringURL(s.cfg.AppBaseURL, f.ID)))
		return notify.Enqueue(ctx, q, s.notifyCfg, f.ID, u.ID, &batch)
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
	writeJSON(w, http.StatusCreated, createFiringResponse{d, joined})
}

// createFiringResponse is the new (or joined) firing's detail. Joined is true
// when the proposal joined a waiting firing instead of starting one (D65).
type createFiringResponse struct {
	*firingDetailDTO
	Joined bool `json:"joined"`
}

// logEvent writes a firing_events row stamped now, from the web UI.
func (s *Server) logEvent(ctx context.Context, q *db.Queries, f db.Firing, u *currentUser, typ string, from, to *db.FiringStatus, note *string) error {
	return q.InsertEvent(ctx, db.InsertEventParams{
		FiringID: f.ID, ActorUserID: &u.ID, Type: typ, FromStatus: from, ToStatus: to,
		OccurredAt: s.now(), Note: note, Source: db.EventSourceWeb,
	})
}

// canSeeFiring: proposals are private until a kiln master accepts them (D59),
// and a declined proposal stays between its proposer and the kiln masters.
func canSeeFiring(f db.Firing, u *currentUser) bool {
	if f.Status != firing.Proposed && f.Status != firing.Declined {
		return true
	}
	return f.ProposedByUserID == u.ID || u.Roles.CanManageFirings()
}
