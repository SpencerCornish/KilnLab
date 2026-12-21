-- ── Audit log + admin activity feed ─────────────────────────────────────────

-- name: InsertAuditLog :exec
INSERT INTO audit_log (actor_user_id, action, target_type, target_id, summary, details, client_ip, source)
VALUES (
    sqlc.narg(actor_user_id), sqlc.arg(action), sqlc.narg(target_type), sqlc.narg(target_id),
    sqlc.arg(summary), sqlc.arg(details), sqlc.narg(client_ip), sqlc.arg(source)
);

-- The activity feed merges these two lists (newest first) in Go. Both page with
-- the same cursor: (at, kind, id) where kind is 'firing' or 'audit', so a page
-- boundary inside one transaction's rows (same timestamp) is still exact.

-- name: ListAuditActivity :many
-- category: auth (sign-ins), admin (people/settings/kilns/profiles/blackouts),
-- system (automatic); NULL for all.
SELECT a.*, u.display_name AS actor_name
FROM audit_log a
LEFT JOIN users u ON u.id = a.actor_user_id
WHERE (sqlc.narg(actor)::bigint IS NULL OR a.actor_user_id = sqlc.narg(actor))
  AND (sqlc.narg(category)::text IS NULL OR
       (CASE WHEN a.source = 'system' THEN 'system'
             WHEN a.action LIKE 'auth.%' THEN 'auth'
             ELSE 'admin' END) = sqlc.narg(category))
  AND (sqlc.narg(before_at)::timestamptz IS NULL OR
       (a.occurred_at, 'audit'::text, a.id) < (sqlc.narg(before_at), sqlc.narg(before_kind)::text, sqlc.narg(before_id)::bigint))
ORDER BY a.occurred_at DESC, a.id DESC
LIMIT sqlc.arg(max_rows);

-- name: ListFiringActivity :many
-- Every firing event, by when it was recorded. system_only keeps just the
-- scheduled jobs' events.
SELECT e.id, e.firing_id, e.actor_user_id, e.type, e.from_status, e.to_status,
       e.occurred_at, e.recorded_at, e.note, e.source,
       f.title AS firing_title, u.display_name AS actor_name
FROM firing_events e
JOIN firings f ON f.id = e.firing_id
LEFT JOIN users u ON u.id = e.actor_user_id
WHERE (sqlc.narg(actor)::bigint IS NULL OR e.actor_user_id = sqlc.narg(actor))
  AND (NOT sqlc.arg(system_only)::boolean OR e.source = 'system')
  AND (sqlc.narg(before_at)::timestamptz IS NULL OR
       (e.recorded_at, 'firing'::text, e.id) < (sqlc.narg(before_at), sqlc.narg(before_kind)::text, sqlc.narg(before_id)::bigint))
ORDER BY e.recorded_at DESC, e.id DESC
LIMIT sqlc.arg(max_rows);
