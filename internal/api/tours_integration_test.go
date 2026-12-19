package api

import (
	"context"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"

	"github.com/spencercornish/kilnlab/internal/db"
)

func toursSeen(t *testing.T, c *apiClient) []string {
	t.Helper()
	me := c.mustDo("GET", "/api/me", nil, http.StatusOK)
	raw, ok := me["tours_seen"].([]any)
	if !ok {
		t.Fatalf("tours_seen missing or not an array: %v", me["tours_seen"])
	}
	out := []string{}
	for _, v := range raw {
		out = append(out, v.(string))
	}
	return out
}

func TestToursMarkIdempotentReset(t *testing.T) {
	e := newFiringEnv(t)
	alice := e.login("Alice", false)
	bob := e.login("Bob", false)

	if got := toursSeen(t, alice); len(got) != 0 {
		t.Fatalf("fresh user tours_seen = %v, want empty array", got)
	}
	alice.mustDo("POST", "/api/me/tours/member-v1", nil, http.StatusNoContent)
	alice.mustDo("POST", "/api/me/tours/member-v1", nil, http.StatusNoContent) // idempotent
	alice.mustDo("POST", "/api/me/tours/km-v1", nil, http.StatusNoContent)
	if got := toursSeen(t, alice); !slices.Equal(got, []string{"km-v1", "member-v1"}) {
		t.Fatalf("tours_seen = %v", got)
	}
	// Per user.
	if got := toursSeen(t, bob); len(got) != 0 {
		t.Fatalf("bob tours_seen = %v", got)
	}
	alice.mustDo("DELETE", "/api/me/tours/member-v1", nil, http.StatusNoContent)
	alice.mustDo("DELETE", "/api/me/tours/member-v1", nil, http.StatusNoContent) // idempotent
	if got := toursSeen(t, alice); !slices.Equal(got, []string{"km-v1"}) {
		t.Fatalf("after reset tours_seen = %v", got)
	}
}

func TestToursInvalidKeyAndSignedOut(t *testing.T) {
	e := newFiringEnv(t)
	alice := e.login("Alice", false)
	for _, key := range []string{"Member", "has_underscore", "has.dot", strings.Repeat("a", 41)} {
		alice.mustDo("POST", "/api/me/tours/"+key, nil, http.StatusBadRequest)
		alice.mustDo("DELETE", "/api/me/tours/"+key, nil, http.StatusBadRequest)
	}
	anon := &apiClient{e: e, c: newClient(t)}
	anon.mustDo("POST", "/api/me/tours/member-v1", nil, http.StatusUnauthorized)
	anon.mustDo("DELETE", "/api/me/tours/member-v1", nil, http.StatusUnauthorized)
}

// A database that only has the 001 baseline (as the deployed one does) must migrate up to 002.
func TestMigrateFrom001To002(t *testing.T) {
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("set TEST_DATABASE_URL")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)
	const name = "kilnlab_migrate_002_test"
	if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS "+name); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)") })

	i := strings.LastIndex(base, "/")
	q := ""
	if j := strings.Index(base[i:], "?"); j >= 0 {
		q = base[i+j:]
	}
	dsn := base[:i+1] + name + q

	src, err := iofs.New(db.MigrationsFS(), "migrations")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(dsn, "://")
	m, err := migrate.NewWithSourceInstance("iofs", src, "pgx5://"+rest)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Migrate(1); err != nil {
		t.Fatalf("migrate to 001: %v", err)
	}
	m.Close()

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	_ = conn.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_name = 'user_tours'`).Scan(&n)
	conn.Close(ctx)
	if n != 0 {
		t.Fatal("user_tours exists before 002")
	}

	// The normal startup path applies the pending 002 on top of the existing 001 database.
	pool, err := db.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("db.Connect on a 001-only database: %v", err)
	}
	defer pool.Close()
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_name = 'user_tours'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("user_tours after migrate: n=%d err=%v", n, err)
	}
}
