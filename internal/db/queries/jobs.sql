-- ── Scheduled jobs ──────────────────────────────────────────────────────────

-- name: ListJobCandidates :many
-- Firings some job might act on. jobs.Due makes the final call (grace periods etc.).
SELECT id FROM firings
WHERE (status IN ('proposed', 'on_hold', 'scheduled') AND requests_close_handled_at IS NULL
       AND (requests_close_at <= sqlc.arg(now) OR requests_closed_manually))
   OR (status = 'scheduled' AND missed_start_reminder_sent_at IS NULL
       AND scheduled_date <= sqlc.arg(today))
   OR (status = 'scheduled' AND missed_start_reminder_sent_at IS NOT NULL
       AND missed_start_escalated_at IS NULL AND scheduled_date <= sqlc.arg(today))
   OR (status IN ('firing', 'cooling') AND missed_unload_reminder_sent_at IS NULL
       AND unloadable_at IS NOT NULL AND unloadable_at <= sqlc.arg(now))
   OR (status IN ('firing', 'cooling') AND missed_unload_reminder_sent_at IS NOT NULL
       AND missed_unload_escalated_at IS NULL AND unloadable_at IS NOT NULL AND unloadable_at <= sqlc.arg(now))
   OR (status IN ('proposed', 'on_hold', 'scheduled') AND day_reminder_sent_at IS NULL
       AND scheduled_date <= sqlc.arg(today))
   OR (status = 'firing' AND firing_ends_at IS NOT NULL AND firing_ends_at <= sqlc.arg(now))
   OR (status = 'proposed' AND scheduled_date <= sqlc.arg(today))
   OR (status IN ('firing', 'cooling') AND unloadable_at IS NOT NULL AND unloadable_at <= sqlc.arg(now))
ORDER BY id;

-- name: MarkJobsDone :one
-- NULL arguments leave a marker unchanged.
UPDATE firings
SET requests_close_handled_at = COALESCE(sqlc.narg(requests_close_handled_at), requests_close_handled_at),
    underfilled_alert_sent_at = COALESCE(sqlc.narg(underfilled_alert_sent_at), underfilled_alert_sent_at),
    missed_start_reminder_sent_at = COALESCE(sqlc.narg(missed_start_reminder_sent_at), missed_start_reminder_sent_at),
    missed_start_escalated_at = COALESCE(sqlc.narg(missed_start_escalated_at), missed_start_escalated_at),
    missed_unload_reminder_sent_at = COALESCE(sqlc.narg(missed_unload_reminder_sent_at), missed_unload_reminder_sent_at),
    missed_unload_escalated_at = COALESCE(sqlc.narg(missed_unload_escalated_at), missed_unload_escalated_at),
    day_reminder_sent_at = COALESCE(sqlc.narg(day_reminder_sent_at), day_reminder_sent_at),
    unload_ready_sent_at = COALESCE(sqlc.narg(unload_ready_sent_at), unload_ready_sent_at)
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: AutoCompleteFiring :one
-- D67: a firing nobody marked unloaded is assumed unloaded and completed.
UPDATE firings
SET status = 'completed',
    unloaded_at = sqlc.arg(now)::timestamptz,
    auto_completed_at = sqlc.arg(now)::timestamptz,
    updated_at = now()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: ClearUnloadMarkers :exec
-- Re-arms the "ready to unload" notice and the missed-unload reminder and
-- escalation after a correction moves unloadable_at into the future.
UPDATE firings
SET unload_ready_sent_at = NULL,
    missed_unload_reminder_sent_at = NULL,
    missed_unload_escalated_at = NULL
WHERE id = $1;
