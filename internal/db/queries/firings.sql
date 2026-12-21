-- ── Firings ─────────────────────────────────────────────────────────────────

-- name: CreateFiring :one
INSERT INTO firings (
    kiln_id, proposed_by_user_id, profile_id, firing_type, cone, title, notes, scheduled_date,
    firing_minutes, cooldown_minutes, proposer_description, proposer_share_pct, proposer_cone,
    proposer_clay_body, requests_close_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15
)
RETURNING *;

-- name: GetFiring :one
SELECT * FROM firings WHERE id = $1;

-- name: GetFiringForUpdate :one
SELECT * FROM firings WHERE id = $1 FOR UPDATE;

-- name: ListFiringSummaries :many
-- Active firings, plus finished/cancelled/declined ones scheduled after `since`.
-- Proposals are private (D59): a proposed firing shows only to its proposer and
-- kiln masters, and a declined one only to its proposer.
SELECT sqlc.embed(f),
       u.display_name AS proposer_name,
       COALESCE(o.display_name, '')::text AS owner_name,
       COALESCE((SELECT sum(r.estimated_share_pct) FROM firing_requests r
                 WHERE r.firing_id = f.id AND r.status = 'approved'), 0)::int AS approved_share_pct,
       (SELECT count(*) FROM firing_requests r
         WHERE r.firing_id = f.id AND r.status = 'approved')::int AS approved_count,
       (SELECT count(*) FROM firing_requests r
         WHERE r.firing_id = f.id AND r.status = 'pending')::int AS pending_count,
       EXISTS (SELECT 1 FROM firing_requests r
               WHERE r.firing_id = f.id AND r.user_id = sqlc.arg(user_id)
                 AND r.status IN ('pending', 'approved')) AS has_my_request
FROM firings f
JOIN users u ON u.id = f.proposed_by_user_id
LEFT JOIN users o ON o.id = f.managed_by_user_id
WHERE (f.status NOT IN ('completed', 'cancelled', 'declined') OR f.scheduled_date >= sqlc.arg(since))
  AND (f.status NOT IN ('proposed', 'declined')
       OR f.proposed_by_user_id = sqlc.arg(user_id)
       OR (f.status = 'proposed' AND sqlc.arg(is_kiln_master)::bool))
ORDER BY f.scheduled_date, f.id;

-- name: ListFiringParticipants :many
-- Everyone with work in the listed firings: the proposer plus approved requests.
SELECT f.id AS firing_id,
       f.proposed_by_user_id AS user_id,
       u.display_name AS name,
       f.proposer_share_pct AS share_pct
FROM firings f
JOIN users u ON u.id = f.proposed_by_user_id
WHERE f.id = ANY(sqlc.arg(firing_ids)::bigint[])
UNION ALL
SELECT r.firing_id, r.user_id, u.display_name, r.estimated_share_pct
FROM firing_requests r
JOIN users u ON u.id = r.user_id
WHERE r.firing_id = ANY(sqlc.arg(firing_ids)::bigint[]) AND r.status = 'approved'
ORDER BY firing_id, share_pct DESC, user_id;

-- name: SetFiringStatus :one
UPDATE firings
SET status = sqlc.arg(status),
    hold_reason = sqlc.narg(hold_reason),
    cancel_reason = sqlc.narg(cancel_reason),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: ClaimFiring :one
-- The caller must be a kiln master/admin and the firing must still be unclaimed.
-- Claiming a proposed firing accepts it: it becomes scheduled and `announce` is
-- set once (the caller passes false when it's already full). Otherwise only the
-- owner changes.
UPDATE firings
SET managed_by_user_id = sqlc.arg(user_id),
    assigned_at = now(),
    status = CASE WHEN status = 'proposed' THEN 'scheduled'::firing_status ELSE status END,
    announce = CASE WHEN status = 'proposed' THEN sqlc.arg(announce)::bool ELSE announce END,
    updated_at = now()
WHERE id = sqlc.arg(id) AND managed_by_user_id IS NULL
RETURNING *;

-- name: ReassignFiring :one
-- A takeover by another kiln master/admin.
UPDATE firings
SET managed_by_user_id = sqlc.arg(user_id),
    assigned_at = now(),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: UnclaimFiring :one
-- Drops responsibility. The status is unchanged (D63): an accepted firing stays
-- scheduled and announced, just without an owner.
UPDATE firings
SET managed_by_user_id = NULL,
    assigned_at = NULL,
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: ClearManagedFirings :exec
-- A user who is no longer a kiln master shouldn't keep ownership of active firings.
UPDATE firings
SET managed_by_user_id = NULL,
    assigned_at = NULL,
    updated_at = now()
WHERE managed_by_user_id = sqlc.arg(user_id)
  AND status NOT IN ('completed', 'cancelled');

-- name: SetFiringProfile :one
-- Updates the profile snapshot. Callers recompute request compatibility when the
-- type/cone changes.
UPDATE firings
SET profile_id = sqlc.narg(profile_id),
    title = sqlc.arg(title),
    firing_type = sqlc.arg(firing_type),
    cone = sqlc.arg(cone),
    firing_minutes = sqlc.arg(firing_minutes),
    cooldown_minutes = sqlc.arg(cooldown_minutes),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: RescheduleFiring :one
-- Clears job idempotency markers so reminders fire again for the new time.
UPDATE firings
SET scheduled_date = sqlc.arg(scheduled_date),
    requests_close_at = sqlc.arg(requests_close_at),
    underfilled_alert_sent_at = NULL,
    missed_start_reminder_sent_at = NULL,
    missed_start_escalated_at = NULL,
    requests_close_handled_at = NULL,
    day_reminder_sent_at = NULL,
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: SetFullnessOverride :one
UPDATE firings SET fullness_override_pct = sqlc.narg(override_pct), updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: SetRequestsWindow :one
-- Clears the close job's markers so the next close (manual or at the cutoff) is handled again.
UPDATE firings
SET requests_closed_manually = sqlc.arg(closed_manually),
    requests_close_at = sqlc.arg(requests_close_at),
    requests_close_handled_at = NULL,
    underfilled_alert_sent_at = NULL,
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: ListRequestsForFiring :many
SELECT sqlc.embed(r), u.display_name AS user_name, u.avatar_url AS user_avatar_url, u.community AS user_community
FROM firing_requests r
JOIN users u ON u.id = r.user_id
WHERE r.firing_id = $1
ORDER BY r.created_at, r.id;

-- name: ApprovedShares :many
SELECT estimated_share_pct FROM firing_requests
WHERE firing_id = $1 AND status = 'approved';

-- name: GetRequestForUpdate :one
SELECT * FROM firing_requests WHERE id = $1 FOR UPDATE;

-- name: UserHasLiveRequest :one
SELECT EXISTS (
    SELECT 1 FROM firing_requests
    WHERE firing_id = $1 AND user_id = $2 AND status IN ('pending', 'approved')
);

-- name: CreateRequest :one
INSERT INTO firing_requests (
    firing_id, user_id, description, estimated_share_pct, cone, clay_body, glazed, compatibility_warning
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: AddParticipantRequest :one
-- A kiln master adds someone directly (working them in): it starts approved,
-- decided by that kiln master.
INSERT INTO firing_requests (
    firing_id, user_id, description, estimated_share_pct, cone, clay_body, glazed, compatibility_warning,
    status, decided_by_user_id, decided_at
) VALUES (
    sqlc.arg(firing_id), sqlc.arg(user_id), sqlc.arg(description), sqlc.arg(estimated_share_pct), sqlc.arg(cone),
    sqlc.narg(clay_body), sqlc.arg(glazed), sqlc.narg(compatibility_warning),
    'approved', sqlc.arg(decided_by_user_id), now()
)
RETURNING *;

-- name: UpdateRequest :one
-- Editing an approved request sends it back to pending for the kiln master.
UPDATE firing_requests
SET description = sqlc.arg(description),
    estimated_share_pct = sqlc.arg(estimated_share_pct),
    cone = sqlc.arg(cone),
    clay_body = sqlc.narg(clay_body),
    glazed = sqlc.arg(glazed),
    compatibility_warning = sqlc.narg(compatibility_warning),
    status = 'pending',
    decision_note = NULL,
    decided_by_user_id = NULL,
    decided_at = NULL,
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: WithdrawRequest :one
UPDATE firing_requests SET status = 'withdrawn', updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DecideRequest :one
UPDATE firing_requests
SET status = sqlc.arg(status),
    decision_note = sqlc.narg(decision_note),
    decided_by_user_id = sqlc.arg(decided_by_user_id),
    decided_at = now(),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: UpdateRequestCompatibility :exec
UPDATE firing_requests SET compatibility_warning = sqlc.narg(compatibility_warning), updated_at = now()
WHERE id = sqlc.arg(id);

-- ── Events ──────────────────────────────────────────────────────────────────

-- name: InsertEvent :exec
INSERT INTO firing_events (firing_id, actor_user_id, type, from_status, to_status, occurred_at, note, source)
VALUES (
    sqlc.arg(firing_id), sqlc.narg(actor_user_id), sqlc.arg(type), sqlc.narg(from_status),
    sqlc.narg(to_status), sqlc.arg(occurred_at), sqlc.narg(note), sqlc.arg(source)
);

-- name: ListEventsForFiring :many
SELECT e.*, u.display_name AS actor_name
FROM firing_events e
LEFT JOIN users u ON u.id = e.actor_user_id
WHERE e.firing_id = $1
ORDER BY e.occurred_at, e.id;

-- ── Users ───────────────────────────────────────────────────────────────────

-- name: GetUserName :one
SELECT display_name FROM users WHERE id = $1;

-- ── Lifecycle ───────────────────────────────────────────────────────────────

-- name: AdvanceFiring :one
-- Moves along the lifecycle. NULL arguments leave columns unchanged.
UPDATE firings
SET status = sqlc.arg(status),
    started_at = COALESCE(sqlc.narg(started_at), started_at),
    firing_ends_at = COALESCE(sqlc.narg(firing_ends_at), firing_ends_at),
    unloadable_at = COALESCE(sqlc.narg(unloadable_at), unloadable_at),
    cooling_at = COALESCE(sqlc.narg(cooling_at), cooling_at),
    unloaded_at = COALESCE(sqlc.narg(unloaded_at), unloaded_at),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: CorrectTimestamps :one
-- Sets the lifecycle timestamps at once (the caller changes one and validates order).
UPDATE firings
SET started_at = sqlc.narg(started_at),
    firing_ends_at = sqlc.narg(firing_ends_at),
    unloadable_at = sqlc.narg(unloadable_at),
    cooling_at = sqlc.narg(cooling_at),
    unloaded_at = sqlc.narg(unloaded_at),
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: ListKilnCandidates :many
-- Firings that might be relevant at the kiln; firing.RelevantAtKiln makes the final call.
-- kiln_id 0 means every kiln.
SELECT sqlc.embed(f), u.display_name AS proposer_name,
       COALESCE(o.display_name, '')::text AS owner_name
FROM firings f
JOIN users u ON u.id = f.proposed_by_user_id
LEFT JOIN users o ON o.id = f.managed_by_user_id
WHERE (sqlc.arg(kiln_id)::bigint = 0 OR f.kiln_id = sqlc.arg(kiln_id))
  AND (f.status IN ('firing', 'cooling')
       OR (f.status IN ('on_hold', 'scheduled')
           AND f.scheduled_date BETWEEN sqlc.arg(window_start) AND sqlc.arg(window_end)))
ORDER BY f.scheduled_date, f.id;

-- name: CountApprovedRequests :one
SELECT count(*)::int FROM firing_requests WHERE firing_id = $1 AND status = 'approved';

-- name: DeclineFiring :one
-- Turns a proposal down (D60, D62). Only a proposed firing can be declined, so
-- a concurrent claim or a second decline matches no row.
UPDATE firings
SET status = 'declined',
    decline_reason = sqlc.arg(reason),
    updated_at = now()
WHERE id = sqlc.arg(id) AND status = 'proposed'
RETURNING *;
