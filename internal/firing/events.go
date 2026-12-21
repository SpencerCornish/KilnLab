package firing

// Event types written to firing_events.type. Every change to a firing or its
// requests writes one (spec §6). M3 notifications key off these too.
const (
	EventCreated            = "created"
	EventClaimed            = "claimed"
	EventUnclaimed          = "unclaimed"
	EventProfileChanged     = "profile_changed"
	EventStatusChange       = "status_change"
	EventRescheduled        = "rescheduled"
	EventRequestSubmitted   = "request_submitted"
	EventRequestUpdated     = "request_updated"
	EventRequestWithdrawn   = "request_withdrawn"
	EventRequestApproved    = "request_approved"
	EventRequestDeclined    = "request_declined"
	EventFullnessOverride   = "fullness_override"
	EventRequestsClosed     = "requests_closed"
	EventRequestsReopened   = "requests_reopened"
	EventTimestampCorrected = "timestamp_corrected"
	// A kiln master added someone's work directly, already approved (D83).
	EventParticipantAdded = "participant_added"
)

// EventAlertSent records a kiln-master alert or reminder from the scheduled
// jobs (source = system); the note says which.
const EventAlertSent = "alert_sent"

// EventDeclined records a proposal being turned down (by a kiln master, or by
// the expiry job with source = system). The reason goes only to the proposer.
const EventDeclined = "declined"

// AutoDeclineReason is what the proposer is told when no kiln master took or
// declined their proposal by the end of its day (D62).
const AutoDeclineReason = "No kiln master took this firing in time"

// EventJoined records a new proposal joining a waiting (on-hold) firing
// instead of starting its own (D65). The proposer is the actor.
const EventJoined = "joined"
