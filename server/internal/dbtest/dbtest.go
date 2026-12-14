// Package dbtest gives a test its own PostgreSQL schema with the migrations
// applied.
//
// Set AREA_TEST_DATABASE_URL to a database the test may create schemas in, for
// example "postgres://postgres:pw@localhost:54329/area" for a throw-away
// container. Without it, the tests that need a database are skipped.
package dbtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// New returns a pool whose search_path is a fresh schema, dropped when the test
// ends.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("AREA_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("AREA_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()

	var id [6]byte
	if _, err := rand.Read(id[:]); err != nil {
		t.Fatal(err)
	}
	schema := "t_" + hex.EncodeToString(id[:])

	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("dropping %s: %v", schema, err)
		}
	})

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	for _, up := range migrations(t) {
		if _, err := pool.Exec(ctx, up); err != nil {
			t.Fatalf("migration: %v", err)
		}
	}
	return pool
}

// migrations returns the "Up" half of each goose migration, in order, but the
// first: it sets up the database's roles, which a throw-away database lacks.
func migrations(t testing.TB) []string {
	_, here, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(here), "..", "..", "db", "migrations")
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations in %s: %v", dir, err)
	}
	sort.Strings(files)
	var ups []string
	for _, f := range files[1:] {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(b), "-- +goose Down")
		ups = append(ups, strings.Replace(up, "-- +goose Up", "", 1))
	}
	return ups
}
