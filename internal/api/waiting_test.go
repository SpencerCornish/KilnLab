package api

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestJoinDescription(t *testing.T) {
	if got := joinDescription("mugs", ""); got != "mugs" {
		t.Fatalf("no notes = %q", got)
	}
	if got := joinDescription("mugs", "lids off"); got != "mugs\n\nNotes: lids off" {
		t.Fatalf("with notes = %q", got)
	}
	// A request description is capped, so long notes are cut with an ellipsis.
	got := joinDescription(strings.Repeat("a", 900), strings.Repeat("é", 500))
	if n := utf8.RuneCountInString(got); n != maxDescription || !strings.HasSuffix(got, "…") {
		t.Fatalf("long = %d runes, suffix %q", n, got[len(got)-3:])
	}
}
