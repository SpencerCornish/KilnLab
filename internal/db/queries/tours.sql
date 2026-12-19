-- name: ListUserTours :many
SELECT tour_key FROM user_tours WHERE user_id = $1 ORDER BY tour_key;

-- name: MarkTourSeen :exec
INSERT INTO user_tours (user_id, tour_key) VALUES ($1, $2)
ON CONFLICT (user_id, tour_key) DO NOTHING;

-- name: ResetTour :exec
DELETE FROM user_tours WHERE user_id = $1 AND tour_key = $2;
