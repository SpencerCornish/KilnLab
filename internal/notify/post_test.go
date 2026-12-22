package notify

import (
	"testing"

	"github.com/spencercornish/kilnlab/internal/firing"
)

func TestShouldPost(t *testing.T) {
	for _, s := range firing.AllStatuses {
		// An existing card is always edited.
		if !ShouldPost(s, true) {
			t.Errorf("%s with a message: should edit", s)
		}
		// A new card for anything a kiln master accepted, full or not (D87).
		want := s != firing.Proposed && s != firing.Declined
		if got := ShouldPost(s, false); got != want {
			t.Errorf("%s, no message: got %v, want %v", s, got, want)
		}
	}
}
