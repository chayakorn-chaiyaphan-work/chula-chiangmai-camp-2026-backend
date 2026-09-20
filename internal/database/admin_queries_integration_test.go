package database_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
)

func TestAdminReadQueriesAgainstPostgres(t *testing.T) {
	if os.Getenv("RUN_DATABASE_INTEGRATION_TEST") != "1" {
		t.Skip("set RUN_DATABASE_INTEGRATION_TEST=1 to run against PostgreSQL")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL is required for integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping database: %v", err)
	}

	queries := store.New(pool)
	checks := []struct {
		name string
		run  func(context.Context) error
	}{
		{"groups", func(ctx context.Context) error { _, err := queries.ListGroupsForAdmin(ctx); return err }},
		{"users", func(ctx context.Context) error { _, err := queries.ListUsersForAdmin(ctx); return err }},
		{"score events", func(ctx context.Context) error { _, err := queries.ListScoreEventsForAdmin(ctx); return err }},
		{"buddy generations", func(ctx context.Context) error { _, err := queries.ListBuddyGenerationMembers(ctx); return err }},
		{"activities", func(ctx context.Context) error { _, err := queries.ListAllActivities(ctx); return err }},
		{"announcements", func(ctx context.Context) error { _, err := queries.ListAllAnnouncements(ctx); return err }},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			if err := check.run(ctx); err != nil {
				t.Fatalf("query failed: %v", err)
			}
		})
	}
}
