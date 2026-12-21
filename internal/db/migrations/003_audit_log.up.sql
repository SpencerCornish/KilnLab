-- Audit log for everything that isn't a firing change: sign-ins, admin edits
-- (people, settings, kilns, profiles, blackouts) and the membership re-check.
-- Firing changes already have their own trail in firing_events; the admin
-- activity page shows both together. Rows are only ever inserted.
CREATE TABLE audit_log (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    actor_user_id BIGINT REFERENCES users (id), -- NULL for system or anonymous (refused sign-in)
    action        TEXT         NOT NULL,        -- e.g. settings.updated (internal/audit)
    target_type   TEXT,                         -- user, kiln, profile, blackout, settings
    target_id     BIGINT,
    summary       TEXT         NOT NULL,        -- human-readable, written at the time
    details       JSONB        NOT NULL DEFAULT '{}'::jsonb,
    client_ip     TEXT,
    source        event_source NOT NULL DEFAULT 'web'
);
CREATE INDEX audit_log_occurred_at_idx ON audit_log (occurred_at DESC, id DESC);
CREATE INDEX audit_log_actor_idx ON audit_log (actor_user_id, occurred_at DESC);

-- The activity feed pages through firing events by when they were recorded
-- (occurred_at can be back-dated).
CREATE INDEX firing_events_recorded_at_idx ON firing_events (recorded_at DESC, id DESC);
CREATE INDEX firing_events_actor_idx ON firing_events (actor_user_id, recorded_at DESC);
