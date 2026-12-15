package notify

import (
	"github.com/spencercornish/kilnlab/internal/db"
	"github.com/spencercornish/kilnlab/internal/firing"
)

// ShouldPost decides whether a channel_upsert may send anything (D59, D61). A
// card that already exists is always kept up to date. A new card is posted
// only for an announced firing that a kiln master has accepted, so proposals,
// declined proposals and firings that were full at acceptance stay off the
// channel.
func ShouldPost(status db.FiringStatus, announce, hasMessage bool) bool {
	if hasMessage {
		return true
	}
	return announce && status != firing.Proposed && status != firing.Declined
}
