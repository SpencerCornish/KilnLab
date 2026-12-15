package notify

import (
	"strings"
	"testing"
	"time"

	"github.com/spencercornish/kilnlab/internal/db"
)

func TestBackOnMessages(t *testing.T) {
	day := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	f := db.Firing{Title: "Cone 6 glaze", ScheduledDate: day}
	if got := ThreadBackOn(day); got != "🔥 Back on for Thu Dec 17" {
		t.Errorf("ThreadBackOn = %q", got)
	}
	if got := DMBackOn(f, "http://x/firings/1"); !strings.HasPrefix(got, "🔥 Cone 6 glaze is back on for Thu Dec 17") ||
		!strings.HasSuffix(got, "\nhttp://x/firings/1") {
		t.Errorf("DMBackOn = %q", got)
	}
	if got := AlertJoined(f, "Carol", 25, "http://x/firings/1"); !strings.HasPrefix(got, "🔥 Carol joined Cone 6 glaze with 25%, so it's back on for Thu Dec 17") {
		t.Errorf("AlertJoined = %q", got)
	}
}
