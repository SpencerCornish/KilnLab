// Package firing is the pure domain logic for firings (spec §6, §7): the status
// state machine, the requests window, minimum notice, fullness, the
// compatibility check, and the profile-based phase timings. No I/O, so it is
// unit tested exhaustively.
package firing

import (
	"errors"
	"fmt"
	"slices"

	"github.com/spencercornish/kilnlab/internal/db"
	"github.com/spencercornish/kilnlab/internal/policy"
)

type Status = db.FiringStatus

const (
	Proposed  = db.FiringStatusProposed
	Scheduled = db.FiringStatusScheduled
	OnHold    = db.FiringStatusOnHold
	Firing    = db.FiringStatusFiring
	Cooling   = db.FiringStatusCooling
	Completed = db.FiringStatusCompleted
	Cancelled = db.FiringStatusCancelled
	Declined  = db.FiringStatusDeclined
)

// AllStatuses in display order.
var AllStatuses = []Status{
	Proposed, Scheduled, OnHold, Firing, Cooling, Completed, Cancelled, Declined,
}

var (
	reschedulable = []Status{Proposed, OnHold, Scheduled}
	// A proposal is declined, not held or cancelled (D60).
	holdable    = []Status{Scheduled}
	cancellable = []Status{OnHold, Scheduled}
	// Before the kiln starts, requests can still be approved/declined.
	decidable = []Status{Proposed, OnHold, Scheduled}
	// Anyone signed in may unload their work. Start is kiln-master only.
	memberTargets = []Status{Completed}
)

var (
	// ErrForbidden: the actor's roles don't allow this action.
	ErrForbidden = errors.New("not allowed")
	// ErrInvalidTransition: the action isn't possible from the current status.
	ErrInvalidTransition = errors.New("invalid status change")
)

// Actor is who is attempting an action on a particular firing.
type Actor struct {
	Roles policy.Roles
}

// State is the part of a firing the state machine needs.
type State struct {
	Status Status
}

func invalid(from Status, what string) error {
	return fmt.Errorf("%w: can't %s a firing that is %s", ErrInvalidTransition, what, Label(from))
}

func requireManager(a Actor) error {
	if !a.Roles.CanManageFirings() {
		return fmt.Errorf("%w: only kiln masters can do that", ErrForbidden)
	}
	return nil
}

// Claim: a kiln master takes responsibility. Taking a proposed firing accepts
// it (D59): it becomes scheduled. Any other live firing just gets an owner
// (after a drop, or a takeover).
func Claim(s State, a Actor) (Status, error) {
	if err := requireManager(a); err != nil {
		return "", err
	}
	switch s.Status {
	case Proposed:
		return Scheduled, nil
	case Scheduled, OnHold, Firing, Cooling:
		return s.Status, nil
	default:
		return "", invalid(s.Status, "claim")
	}
}

// Unclaim: the owner drops responsibility before the kiln starts. The status
// doesn't change (D63): an accepted firing stays accepted and announced. A
// proposal has no owner, so there's nothing to drop.
func Unclaim(s State) (Status, error) {
	switch s.Status {
	case Scheduled, OnHold:
		return s.Status, nil
	default:
		return "", invalid(s.Status, "unclaim")
	}
}

// Decline: a kiln master turns a proposal down (D60). Terminal.
func Decline(s State, a Actor) (Status, error) {
	if err := requireManager(a); err != nil {
		return "", err
	}
	if s.Status != Proposed {
		return "", invalid(s.Status, "decline")
	}
	return Declined, nil
}

// Hold: scheduled → on_hold.
func Hold(s State, a Actor) (Status, error) {
	if err := requireManager(a); err != nil {
		return "", err
	}
	if !slices.Contains(holdable, s.Status) {
		return "", invalid(s.Status, "hold")
	}
	return OnHold, nil
}

// Release: on_hold → scheduled. Only an accepted firing can be held, so it
// always goes back to scheduled.
func Release(s State, a Actor) (Status, error) {
	if err := requireManager(a); err != nil {
		return "", err
	}
	if s.Status != OnHold {
		return "", invalid(s.Status, "release")
	}
	return Scheduled, nil
}

// Cancel: scheduled/on_hold → cancelled. A proposal is declined instead.
func Cancel(s State, a Actor) (Status, error) {
	if err := requireManager(a); err != nil {
		return "", err
	}
	if !slices.Contains(cancellable, s.Status) {
		return "", invalid(s.Status, "cancel")
	}
	return Cancelled, nil
}

// Reschedule changes scheduled_date; the status is unchanged.
func Reschedule(s State, a Actor) error {
	if err := requireManager(a); err != nil {
		return err
	}
	if !slices.Contains(reschedulable, s.Status) {
		return invalid(s.Status, "reschedule")
	}
	return nil
}

// addable: a kiln master can work someone in from acceptance until the kiln
// is unloaded (D83). Proposals are private, so nobody is added to one.
var addable = []Status{Scheduled, OnHold, Firing, Cooling}

// AddParticipant: a kiln master adds someone's work directly, already
// approved, ignoring the requests window (D83). The status doesn't change.
func AddParticipant(s State, a Actor) error {
	if err := requireManager(a); err != nil {
		return err
	}
	if !slices.Contains(addable, s.Status) {
		return invalid(s.Status, "add someone to")
	}
	return nil
}

// CanDecideRequests reports whether approve/decline is possible in this status.
func CanDecideRequests(s Status) bool { return slices.Contains(decidable, s) }

// IsActive reports whether management edits that don't change the status
// (fullness override, requests window) are still possible.
func IsActive(s Status) bool { return s != Completed && s != Cancelled && s != Declined }

// Advance moves a firing forward along the lifecycle.
//   - Scheduled → Firing: only kiln masters/admins.
//   - Firing/Cooling → Completed: anyone signed in (the physical unload).
//
// Cooling itself is written by the jobs runner, not by users. Unloading early
// (from Firing) is allowed.
func Advance(s State, to Status, a Actor) error {
	if to != Firing && to != Completed {
		return fmt.Errorf("%w: %s is not a status you can move to directly", ErrInvalidTransition, Label(to))
	}
	switch to {
	case Firing:
		if !a.Roles.CanStartFiring() {
			return fmt.Errorf("%w: only kiln masters can start the kiln", ErrForbidden)
		}
		if s.Status != Scheduled {
			return fmt.Errorf("%w: can't start a firing that is %s", ErrInvalidTransition, Label(s.Status))
		}
	case Completed:
		if s.Status != Firing && s.Status != Cooling {
			return fmt.Errorf("%w: can't unload a firing that is %s", ErrInvalidTransition, Label(s.Status))
		}
	}
	return nil
}

// Label is the human name of a status.
func Label(s Status) string {
	switch s {
	case OnHold:
		return "on hold"
	case Scheduled:
		return "scheduled"
	case Declined:
		return "declined"
	default:
		return string(s)
	}
}
