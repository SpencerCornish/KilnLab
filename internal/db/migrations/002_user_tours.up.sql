-- Which guided tours a user has finished or skipped. One row per (user, tour key).
CREATE TABLE user_tours (
    user_id   BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    tour_key  TEXT        NOT NULL CHECK (tour_key ~ '^[a-z0-9-]{1,40}$'),
    seen_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, tour_key)
);
