package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func migrate(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS contacts (
			id          SERIAL PRIMARY KEY,
			name        VARCHAR(255) NOT NULL,
			email       VARCHAR(255) NOT NULL,
			phone       VARCHAR(50) DEFAULT '',
			notes       TEXT DEFAULT '',
			created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`)
	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}
	return nil
}
