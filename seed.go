package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func seed(ctx context.Context, db *pgxpool.Pool) error {
	var count int
	err := db.QueryRow(ctx, "SELECT COUNT(*) FROM contacts").Scan(&count)
	if err != nil {
		return fmt.Errorf("seed check failed: %w", err)
	}
	if count > 0 {
		return nil
	}

	contacts := []Contact{
		{Name: "Alice Johnson", Email: "alice@example.com", Phone: "555-0101", Notes: "Met at the Go conference"},
		{Name: "Bob Smith", Email: "bob@example.com", Phone: "555-0102", Notes: "Works on the backend team"},
		{Name: "Carol Williams", Email: "carol@example.com", Phone: "555-0103", Notes: "Project manager for Q1 launch"},
	}

	for _, c := range contacts {
		_, err := db.Exec(ctx,
			"INSERT INTO contacts (name, email, phone, notes) VALUES ($1, $2, $3, $4)",
			c.Name, c.Email, c.Phone, c.Notes)
		if err != nil {
			return fmt.Errorf("seed insert failed: %w", err)
		}
	}
	return nil
}
