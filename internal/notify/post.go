package notify

import (
	"github.com/spencercornish/kilnlab/internal/db"
	"github.com/spencercornish/kilnlab/internal/firing"
)

// ShouldPost decides whether a channel_upsert may send anything. A card that
// already exists is always kept up to date. A new card is posted for any
// firing a kiln master has accepted, including one that was already full
// (D87; it shows as full and takes no requests). Proposals and declined
// proposals are private (D59), so they stay off the channel.
func ShouldPost(status db.FiringStatus, hasMessage bool) bool {
	if hasMessage {
		return true
	}
	return status != firing.Proposed && status != firing.Declined
}
