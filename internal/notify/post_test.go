package notify

import (
	"testing"

	"github.com/spencercornish/kilnlab/internal/firing"
)

func TestShouldPost(t *testing.T) {
	for _, s := range firing.AllStatuses {
		// An existing card is always edited.
		for _, announce := range []bool{false, true} {
			if !ShouldPost(s, announce, true) {
				t.Errorf("%s announce=%v with a message: should edit", s, announce)
			}
		}
		// Never posted without the announce flag.
		if ShouldPost(s, false, false) {
			t.Errorf("%s not announced: should not post", s)
		}
		// Announced: posted once it's past proposed.
		want := s != firing.Proposed && s != firing.Declined
		if got := ShouldPost(s, true, false); got != want {
			t.Errorf("%s announced, no message: got %v, want %v", s, got, want)
		}
	}
}
