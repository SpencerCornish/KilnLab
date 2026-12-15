package firing

import "strings"

// ── Waiting firings (D65) ───────────────────────────────────────────────────
//
// A firing put on hold is usually waiting for more work. A new proposal for
// the same kiln, firing type and cone joins it instead of starting a new
// firing: the waiting firing moves to the proposal's day and is back on.

// Held is the part of a firing MatchesWaiting looks at.
type Held struct {
	Status     Status
	KilnID     int64
	FiringType string
	Cone       string
}

// MatchesWaiting reports whether a new proposal for kilnID, firingType and
// cone would join held: held is on hold, on the same kiln, with the same
// firing type (ignoring case) and the same cone. The caller picks the oldest
// match and skips firings the proposer is already in.
func MatchesWaiting(held Held, kilnID int64, firingType, cone string) bool {
	return held.Status == OnHold && held.KilnID == kilnID &&
		strings.EqualFold(held.FiringType, firingType) && held.Cone == cone
}

// Join is the transition a waiting firing takes when a proposal joins it:
// on_hold → scheduled. Anyone may trigger it by proposing; the firing was
// accepted by a kiln master before it was held.
func Join(s State) (Status, error) {
	if s.Status != OnHold {
		return "", invalid(s.Status, "join")
	}
	return Scheduled, nil
}

// JoinGlazed is the glazed flag for the work a proposer brings into a waiting
// firing: the propose form doesn't ask, so assume glazed unless it's a bisque.
func JoinGlazed(firingType string) bool { return !strings.EqualFold(firingType, "bisque") }
