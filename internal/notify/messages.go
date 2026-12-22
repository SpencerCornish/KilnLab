package notify

import (
	"fmt"
	"time"

	"github.com/spencercornish/kilnlab/internal/db"
	"github.com/spencercornish/kilnlab/internal/firing"
)

// Texts for threaded replies and DMs. Plain text with a link; both platforms
// render URLs.

// ThreadEvents is open question 11: which moments get a threaded reply.
// Default: started, ready for pickup, cancelled, rescheduled.

func ThreadStarted(f db.Firing, loc *time.Location) string {
	s := "🔥 Firing started"
	if f.StartedAt != nil {
		s += " " + f.StartedAt.In(loc).Format(timeLayout)
	}
	if f.FiringEndsAt != nil {
		s += " · est. cool " + f.FiringEndsAt.In(loc).Format(whenLayout)
	}
	if f.UnloadableAt != nil {
		s += " · ready to unload " + f.UnloadableAt.In(loc).Format(whenLayout)
	}
	return s
}

func ThreadReady() string { return "✅ Ready for pickup!" }

func ThreadCancelled(reason string) string { return "❌ Cancelled — " + reason }

func ThreadRescheduled(newDay time.Time) string {
	return "📅 Moved to " + firing.DayLabel(newDay)
}

func withNote(s string, note *string) string {
	if note != nil && *note != "" {
		s += fmt.Sprintf("\nNote from the kiln master: “%s”", *note)
	}
	return s
}

func DMApproved(f db.Firing, loc *time.Location, note *string, url string) string {
	return withNote(fmt.Sprintf("✅ Your request in %s was approved.", Describe(f, loc)), note) + "\n" + url
}

func DMDeclined(f db.Firing, loc *time.Location, note *string, url string) string {
	return withNote(fmt.Sprintf("Your request in %s was declined.", Describe(f, loc)), note) + "\n" + url
}

// DMAdded tells someone a kiln master put their work in a firing (D83). From
// now on they get the same updates as everyone else in it.
func DMAdded(f db.Firing, loc *time.Location, kmName string, share int32, url string) string {
	return fmt.Sprintf("➕ %s added you to %s with %d%% of the kiln. You'll get updates about it here.\n%s",
		kmName, Describe(f, loc), share, url)
}

func DMRescheduled(f db.Firing, newDay time.Time, url string) string {
	return fmt.Sprintf("📅 %s was moved from %s to %s.\n%s", Title(f),
		firing.DayLabel(f.ScheduledDate), firing.DayLabel(newDay), url)
}

func DMCancelled(f db.Firing, loc *time.Location, reason, url string) string {
	return fmt.Sprintf("❌ %s was cancelled: %s\n%s", Describe(f, loc), reason, url)
}

func DMOnHold(f db.Firing, loc *time.Location, reason, url string) string {
	return fmt.Sprintf("⏸ %s is on hold: %s\n%s", Describe(f, loc), reason, url)
}

func DMReady(f db.Firing, loc *time.Location, url string) string {
	return fmt.Sprintf("✅ %s is ready for pickup!\n%s", Describe(f, loc), url)
}

func DMTakenOver(f db.Firing, loc *time.Location, actorName, url string) string {
	return fmt.Sprintf("🙋 %s is now being run by %s.\n%s", Describe(f, loc), actorName, url)
}

func AlertUnclaimed(f db.Firing, loc *time.Location, actorName, url string) string {
	return fmt.Sprintf("🙋 %s was dropped by %s and needs a kiln master.\n%s", Describe(f, loc), actorName, url)
}

// ── Kiln-master alerts ──────────────────────────────────────────────────────

// AlertRequestReceived tells the responsible kiln master(s) someone asked to join.
func AlertRequestReceived(f db.Firing, loc *time.Location, requester string, share int32, url string) string {
	return fmt.Sprintf("📩 %s requested %d%% in %s.\n%s", requester, share, Describe(f, loc), url)
}

func AlertUnderfilled(f db.Firing, loc *time.Location, pct int, needsOwner bool, url string) string {
	s := fmt.Sprintf("⚠️ %s is only %d%% full and requests are closed", Describe(f, loc), pct)
	if needsOwner {
		s += " and no one has taken it"
	}
	return s + ".\nRun it anyway, postpone it, reopen requests or cancel:\n" + url
}

func AlertNeedsOwner(f db.Firing, loc *time.Location, pct int, url string) string {
	return fmt.Sprintf("🙋 %s is ~%d%% full and no kiln master has taken it yet.\n%s",
		Describe(f, loc), pct, url)
}

// AlertMorning is the day-of reminder: the firing is on today.
func AlertMorning(f db.Firing, loc *time.Location, needsOwner bool, url string) string {
	s := fmt.Sprintf("🌅 %s is today", Describe(f, loc))
	if needsOwner {
		s += " and still needs a kiln master"
	}
	return s + ".\n" + url
}

func AlertMissedStart(f db.Firing, loc *time.Location, url string) string {
	return fmt.Sprintf("⏰ %s hasn't been marked started yet.\n%s", Describe(f, loc), url)
}

func AlertMissedStartEscalation(f db.Firing, loc *time.Location, ownerName, url string) string {
	return fmt.Sprintf("⏰ %s still hasn't been marked started (run by %s).\n%s", Describe(f, loc), ownerName, url)
}

func AlertMissedUnload(f db.Firing, loc *time.Location, url string) string {
	when := ""
	if f.UnloadableAt != nil {
		when = " (ready to unload " + f.UnloadableAt.In(loc).Format(whenLayout) + ")"
	}
	return fmt.Sprintf("⏰ %s%s hasn't been unloaded yet.\n%s", Title(f), when, url)
}

func AlertMissedUnloadEscalation(f db.Firing, loc *time.Location, ownerName, url string) string {
	when := ""
	if f.UnloadableAt != nil {
		when = " (ready to unload " + f.UnloadableAt.In(loc).Format(whenLayout) + ")"
	}
	return fmt.Sprintf("⏰ %s%s still hasn't been unloaded (run by %s).\n%s", Title(f), when, ownerName, url)
}

// ── Proposals (D59, D60, D62) ───────────────────────────────────────────────

// AlertProposed tells every kiln master a new proposal is waiting for one of
// them to accept or decline it. Nobody else hears about it yet.
func AlertProposed(f db.Firing, loc *time.Location, proposer string, url string) string {
	return fmt.Sprintf("🆕 %s proposed %s. Accept it to run it, or decline it with a reason.\n%s",
		proposer, Describe(f, loc), url)
}

// DMProposalAccepted tells the proposer a kiln master accepted their proposal
// and will run it. A firing that was already full is posted as full and takes
// no requests (D61, D87).
func DMProposalAccepted(f db.Firing, loc *time.Location, kmName string, announced bool, url string) string {
	next := "It's been announced, so others can now request space."
	if !announced {
		next = "It's already full, so it's been announced as full and won't take requests."
	}
	return fmt.Sprintf("✅ %s accepted your proposal %s and will run it. %s\n%s", kmName, Describe(f, loc), next, url)
}

// DMProposalDeclined tells the proposer their proposal won't go ahead, and why.
func DMProposalDeclined(f db.Firing, loc *time.Location, reason, url string) string {
	return fmt.Sprintf("Your proposal %s was declined: %s\n%s", Describe(f, loc), reason, url)
}

// ── End of firing (D66) ─────────────────────────────────────────────────────

// ThreadUnloadReady is the thread reply once the estimated cooldown is over.
func ThreadUnloadReady() string { return "🧊 Cooled — ready to unload" }

// AlertUnloadReady tells the responsible kiln master(s) the kiln can be unloaded.
func AlertUnloadReady(f db.Firing, loc *time.Location, url string) string {
	return fmt.Sprintf("🧊 %s has cooled and is ready to unload.\n%s", Describe(f, loc), url)
}

// ── Waiting firings (D65) ───────────────────────────────────────────────────

// ThreadBackOn is the thread reply when a proposal joins a firing that was
// on hold, and it's back on for its new day.
func ThreadBackOn(day time.Time) string { return "🔥 Back on for " + firing.DayLabel(day) }

// DMBackOn tells the people already in a held firing it's back on. f is the
// firing after the join, on its new day.
func DMBackOn(f db.Firing, url string) string {
	return fmt.Sprintf("🔥 %s is back on for %s: more work joined it.\n%s", Title(f), firing.DayLabel(f.ScheduledDate), url)
}

// AlertJoined tells the owner (or every kiln master, if no one runs it) that
// a proposal joined their held firing, which is now back on for its new day.
func AlertJoined(f db.Firing, joiner string, share int32, url string) string {
	return fmt.Sprintf("🔥 %s joined %s with %d%%, so it's back on for %s.\n%s",
		joiner, Title(f), share, firing.DayLabel(f.ScheduledDate), url)
}
