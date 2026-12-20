package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

const (
	connectAttempts = 5
	connectTimeout  = 5 * time.Second
	maxBackoff      = 8 * time.Second
)

func Connect(ctx context.Context, databaseURL string, log zerolog.Logger) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}
	cfg.MaxConns = 10
	// Supabase transaction pooler does not support named prepared statements.
	// Cache only type descriptions per connection, never statements or result data.
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheDescribe
	cfg.ConnConfig.DescriptionCacheCapacity = 64

	var lastErr error
	for attempt := 1; attempt <= connectAttempts; attempt++ {
		pool, err := pgxpool.NewWithConfig(ctx, cfg)
		if err == nil {
			pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
			err = pool.Ping(pingCtx)
			cancel()
			if err == nil {
				log.Info().Int32("max_connections", cfg.MaxConns).Msg("postgres connected")
				return pool, nil
			}
			pool.Close()
		}

		lastErr = err
		if attempt == connectAttempts {
			break
		}
		backoff := time.Second << (attempt - 1)
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
		log.Warn().Err(err).Int("attempt", attempt).Dur("backoff", backoff).Msg("postgres connection failed; retrying")
		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return nil, fmt.Errorf("connect postgres: %w", lastErr)
}
