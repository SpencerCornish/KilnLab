package db

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
)

// migrateSchema gives a test its own schema in the test database, so it can
// walk migrations up from scratch without touching the shared tables. It
// returns a DSN whose search_path points at the schema.
func migrateSchema(t *testing.T, name string) (string, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run migration tests")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	if _, err := admin.Exec(ctx, `DROP SCHEMA IF EXISTS `+name+` CASCADE; CREATE SCHEMA `+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		a, err := pgxpool.New(context.Background(), dsn)
		if err == nil {
			_, _ = a.Exec(context.Background(), `DROP SCHEMA IF EXISTS `+name+` CASCADE`)
			a.Close()
		}
	})
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return u.String(), pool
}

func migrateTo(t *testing.T, dsn string, version uint) {
	t.Helper()
	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(dsn, "://")
	m, err := migrate.NewWithSourceInstance("iofs", src, "pgx5://"+rest)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.Migrate(version); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("migrate to %d: %v", version, err)
	}
}

// 003 adds audit_log and indexes on firing_events; existing firings and
// their events must come through untouched, and down must undo it.
func TestMigration003AuditLog(t *testing.T) {
	dsn, pool := migrateSchema(t, "migrate_test_003")
	ctx := context.Background()

	migrateTo(t, dsn, 2)
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (display_name, community) VALUES ('Kim', 'artlab');
		INSERT INTO firings (kiln_id, title, firing_type, cone, firing_minutes, cooldown_minutes, scheduled_date,
			requests_close_at, proposed_by_user_id, proposer_share_pct, proposer_description, proposer_cone)
		SELECT k.id, 'Bisque', 'bisque', '04', 480, 720, current_date + 7, now() + interval '6 days', u.id, 30, 'tiles', '04'
		FROM kilns k, users u LIMIT 1;
		INSERT INTO firing_events (firing_id, actor_user_id, type, to_status)
		SELECT f.id, f.proposed_by_user_id, 'created', 'proposed' FROM firings f`); err != nil {
		t.Fatalf("seed at version 2: %v", err)
	}

	migrateTo(t, dsn, 3)
	var events int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM firing_events e JOIN firings f ON f.id = e.firing_id WHERE f.title = 'Bisque'`).Scan(&events); err != nil || events != 1 {
		t.Fatalf("firing events after 003 = %d (%v), want 1", events, err)
	}
	q := New(pool)
	if err := q.InsertAuditLog(ctx, InsertAuditLogParams{
		Action: "settings.updated", Summary: "test", Details: []byte(`{}`), Source: EventSourceWeb,
	}); err != nil {
		t.Fatalf("insert audit row: %v", err)
	}
	rows, err := q.ListFiringActivity(ctx, ListFiringActivityParams{MaxRows: 10})
	if err != nil || len(rows) != 1 || rows[0].FiringTitle != "Bisque" || rows[0].ActorName == nil || *rows[0].ActorName != "Kim" {
		t.Fatalf("ListFiringActivity = %+v, %v", rows, err)
	}

	migrateTo(t, dsn, 2)
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT to_regclass('audit_log') IS NOT NULL`).Scan(&exists); err != nil || exists {
		t.Fatalf("audit_log after down = %v (%v), want gone", exists, err)
	}
}
