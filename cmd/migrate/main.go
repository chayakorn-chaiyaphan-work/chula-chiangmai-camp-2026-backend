package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	if err := config.LoadDotEnv(); err != nil {
		fatal("load environment file: %v", err)
	}
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		fatal("DATABASE_URL is required")
	}
	direction := "up"
	if len(os.Args) > 1 {
		direction = strings.ToLower(strings.TrimSpace(os.Args[1]))
	}

	migration, err := migrate.New("file://migrations", databaseURL)
	if err != nil {
		fatal("initialize migrations: %v", err)
	}
	defer func() {
		sourceErr, databaseErr := migration.Close()
		if sourceErr != nil || databaseErr != nil {
			fmt.Fprintf(os.Stderr, "close migrations: source=%v database=%v\n", sourceErr, databaseErr)
		}
	}()

	switch direction {
	case "up":
		err = migration.Up()
	case "down":
		err = migration.Steps(-1)
	default:
		fatal("unsupported migration direction %q; use up or down", direction)
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		fatal("run migrations: %v", err)
	}
	fmt.Printf("migrations %s complete\n", direction)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
