package firing

import (
	"errors"
	"testing"
)

func TestMatchesWaiting(t *testing.T) {
	held := Held{Status: OnHold, KilnID: 1, FiringType: "glaze", Cone: "6"}
	cases := []struct {
		name  string
		held  Held
		kiln  int64
		typ   string
		cone  string
		match bool
	}{
		{"same kiln, type and cone", held, 1, "glaze", "6", true},
		{"type ignores case", held, 1, "Glaze", "6", true},
		{"type ignores case both ways", Held{OnHold, 1, "GLAZE", "6"}, 1, "glaze", "6", true},
		{"different kiln", held, 2, "glaze", "6", false},
		{"different type", held, 1, "bisque", "6", false},
		{"different cone", held, 1, "glaze", "10", false},
		{"cone is exact", Held{OnHold, 1, "bisque", "06"}, 1, "bisque", "6", false},
		{"type isn't trimmed or fuzzy", held, 1, "glaze ", "6", false},
		{"scheduled isn't waiting", Held{Scheduled, 1, "glaze", "6"}, 1, "glaze", "6", false},
		{"proposed isn't waiting", Held{Proposed, 1, "glaze", "6"}, 1, "glaze", "6", false},
		{"cancelled isn't waiting", Held{Cancelled, 1, "glaze", "6"}, 1, "glaze", "6", false},
		{"declined isn't waiting", Held{Declined, 1, "glaze", "6"}, 1, "glaze", "6", false},
		{"firing isn't waiting", Held{Firing, 1, "glaze", "6"}, 1, "glaze", "6", false},
	}
	for _, c := range cases {
		if got := MatchesWaiting(c.held, c.kiln, c.typ, c.cone); got != c.match {
			t.Errorf("%s: MatchesWaiting = %v, want %v", c.name, got, c.match)
		}
	}
}

func TestJoin(t *testing.T) {
	if to, err := Join(State{Status: OnHold}); err != nil || to != Scheduled {
		t.Fatalf("Join(on_hold) = %q, %v; want scheduled", to, err)
	}
	for _, s := range AllStatuses {
		if s == OnHold {
			continue
		}
		if _, err := Join(State{Status: s}); !errors.Is(err, ErrInvalidTransition) {
			t.Errorf("Join(%s) err = %v, want an invalid transition", s, err)
		}
	}
}

func TestJoinGlazed(t *testing.T) {
	for typ, want := range map[string]bool{"glaze": true, "Glaze": true, "raku": true, "bisque": false, "Bisque": false} {
		if got := JoinGlazed(typ); got != want {
			t.Errorf("JoinGlazed(%q) = %v, want %v", typ, got, want)
		}
	}
}
