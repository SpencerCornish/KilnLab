-- ── Kiln days (D64) ─────────────────────────────────────────────────────────
-- A firing books its day and the next day on its kiln.

-- name: ListBookedDays :many
-- Firings on a kiln that hold their kiln days (the statuses in
-- firing.LiveForBooking), leaving out the firing being moved.
SELECT id, title, scheduled_date
FROM firings
WHERE kiln_id = sqlc.arg(kiln_id)
  AND id <> sqlc.arg(exclude_firing_id)
  AND status::text = ANY (sqlc.arg(statuses)::text[])
ORDER BY scheduled_date, id;

-- name: ListUpcomingBookedDays :many
-- Every kiln's booked firing days from `since` to `until`, for the propose
-- form. No ids or titles: proposals are private.
SELECT kiln_id, scheduled_date
FROM firings
WHERE scheduled_date BETWEEN sqlc.arg(since) AND sqlc.arg(until)
  AND status::text = ANY (sqlc.arg(statuses)::text[])
ORDER BY kiln_id, scheduled_date;

-- name: LockKilnBooking :exec
-- Serialises kiln-day checks per kiln until the transaction ends, so two
-- bookings can't both pass the check and land next to each other.
SELECT pg_advisory_xact_lock(hashtext('kiln_booking'), sqlc.arg(kiln_id)::int);
