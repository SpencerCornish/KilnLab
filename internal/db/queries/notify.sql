-- ── Outbox ──────────────────────────────────────────────────────────────────

-- name: EnqueueOutbox :exec
INSERT INTO notification_outbox (kind, platform, payload) VALUES ($1, $2, $3);

-- name: ClaimDueOutbox :one
-- One due row, locked for this transaction; other workers skip it.
SELECT * FROM notification_outbox
WHERE status = 'pending' AND next_attempt_at <= sqlc.arg(now)
ORDER BY next_attempt_at, id
LIMIT 1
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxSent :exec
-- detail says what was actually done (where it went, or why nothing was sent).
UPDATE notification_outbox
SET status = 'sent', attempts = attempts + 1, last_error = NULL, detail = sqlc.narg(detail)
WHERE id = sqlc.arg(id);

-- name: MarkOutboxRetry :exec
UPDATE notification_outbox
SET attempts = attempts + 1, last_error = sqlc.arg(last_error), next_attempt_at = sqlc.arg(next_attempt_at)
WHERE id = sqlc.arg(id);

-- name: MarkOutboxFailed :exec
UPDATE notification_outbox SET status = 'failed', attempts = attempts + 1, last_error = sqlc.arg(last_error)
WHERE id = sqlc.arg(id);

-- name: GetOutbox :one
SELECT * FROM notification_outbox WHERE id = $1;

-- name: EnqueueOutboxReturning :one
-- An admin resend: a fresh row, returned so the log can point at it.
INSERT INTO notification_outbox (kind, platform, payload) VALUES ($1, $2, $3)
RETURNING *;

-- name: ListOutbox :many
SELECT * FROM notification_outbox ORDER BY id DESC LIMIT sqlc.arg(max_rows);

-- name: ListOutboxLog :many
-- The admin notification log: each row with the firing it's about, the DM
-- recipient's name, and the channel/thread the firing's card lives in.
SELECT o.*,
       f.title          AS firing_title,
       u.display_name   AS recipient_name,
       m.channel_id     AS card_channel_id,
       m.thread_id      AS card_thread_id
FROM notification_outbox o
LEFT JOIN firings f ON f.id = (o.payload ->> 'firing_id')::bigint
LEFT JOIN users u ON o.kind = 'dm' AND u.id = (o.payload ->> 'user_id')::bigint
LEFT JOIN notification_messages m
       ON o.kind = 'channel_upsert' AND m.firing_id = f.id AND m.platform = o.platform
WHERE (sqlc.narg(status)::outbox_status IS NULL OR o.status = sqlc.narg(status)::outbox_status)
ORDER BY o.id DESC
LIMIT sqlc.arg(max_rows);

-- ── Channel messages (edit in place) ────────────────────────────────────────

-- name: GetNotificationMessage :one
SELECT * FROM notification_messages WHERE firing_id = $1 AND platform = $2;

-- name: UpsertNotificationMessage :exec
INSERT INTO notification_messages (firing_id, platform, channel_id, message_id, thread_id, last_rendered_hash)
VALUES (sqlc.arg(firing_id), sqlc.arg(platform), sqlc.arg(channel_id), sqlc.arg(message_id), sqlc.narg(thread_id), sqlc.arg(last_rendered_hash))
ON CONFLICT (firing_id, platform) DO UPDATE
SET channel_id = EXCLUDED.channel_id,
    message_id = EXCLUDED.message_id,
    thread_id = EXCLUDED.thread_id,
    last_rendered_hash = EXCLUDED.last_rendered_hash,
    updated_at = now();

-- ── Recipients ──────────────────────────────────────────────────────────────

-- name: ListParticipants :many
-- The proposer plus requesters whose request is in one of the given statuses.
SELECT f.proposed_by_user_id AS user_id FROM firings f WHERE f.id = sqlc.arg(firing_id)
UNION
SELECT r.user_id FROM firing_requests r
WHERE r.firing_id = sqlc.arg(firing_id) AND r.status::text = ANY (sqlc.arg(statuses)::text[]);

-- name: ListKilnMasterIDs :many
-- Kiln-master alerts go to everyone with the Discord role.
SELECT DISTINCT a.user_id FROM accounts a WHERE a.is_kiln_master;

-- name: ListEscalationIDs :many
-- Missed start/unload escalations reach every kiln master and admin.
SELECT DISTINCT user_id FROM (
    SELECT a.user_id FROM accounts a WHERE a.is_kiln_master
    UNION
    SELECT u.id AS user_id FROM users u WHERE u.is_admin
) ids
ORDER BY user_id;
