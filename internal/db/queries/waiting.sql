-- ── Waiting firings (D65) ───────────────────────────────────────────────────
-- A new proposal joins the oldest on-hold firing on the same kiln with the
-- same firing type (ignoring case) and cone (firing.MatchesWaiting).

-- name: FindWaitingFiring :one
-- The oldest matching on-hold firing, locked for the join. Firings the
-- proposer is already in (as proposer, or with a live request) are skipped:
-- they get a normal proposal instead.
SELECT f.*
FROM firings f
WHERE f.kiln_id = sqlc.arg(kiln_id)
  AND f.status = 'on_hold'
  AND lower(f.firing_type) = lower(sqlc.arg(firing_type)::text)
  AND f.cone = sqlc.arg(cone)::text
  AND f.proposed_by_user_id <> sqlc.arg(user_id)
  AND NOT EXISTS (
      SELECT 1 FROM firing_requests r
      WHERE r.firing_id = f.id AND r.user_id = sqlc.arg(user_id) AND r.status IN ('pending', 'approved'))
ORDER BY f.created_at, f.id
LIMIT 1
FOR UPDATE OF f;

-- name: ListWaitingFirings :many
-- On-hold firings a proposal by user_id could join, oldest first, for the
-- propose form. Kiln, type, cone and day only: no ids or names.
SELECT f.kiln_id, f.firing_type, f.cone, f.scheduled_date
FROM firings f
WHERE f.status = 'on_hold'
  AND f.proposed_by_user_id <> sqlc.arg(user_id)
  AND NOT EXISTS (
      SELECT 1 FROM firing_requests r
      WHERE r.firing_id = f.id AND r.user_id = sqlc.arg(user_id) AND r.status IN ('pending', 'approved'))
ORDER BY f.created_at, f.id;

-- name: CreateApprovedRequest :one
-- The work a proposer brings into a waiting firing. The firing was already
-- accepted, so it doesn't need a kiln master's approval; no one decided it.
INSERT INTO firing_requests (
    firing_id, user_id, description, estimated_share_pct, cone, clay_body, glazed, compatibility_warning,
    status, decided_at
) VALUES (
    sqlc.arg(firing_id), sqlc.arg(user_id), sqlc.arg(description), sqlc.arg(estimated_share_pct), sqlc.arg(cone),
    sqlc.narg(clay_body), sqlc.arg(glazed), sqlc.narg(compatibility_warning), 'approved', now()
)
RETURNING *;
