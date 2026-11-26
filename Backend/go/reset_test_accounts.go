package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:Vuanhhust2005@localhost:5432/central_db?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Delete test accounts
	testAccountIDs := []string{
		"30000000-0000-4000-8000-000000000001",
		"30000000-0000-4000-8000-000000000002",
		"30000000-0000-4000-8000-000000000003",
		"30000000-0000-4000-8000-000000000004",
		"30000000-0000-4000-8000-000000000005",
		"30000000-0000-4000-8000-000000000006",
	}

	for _, id := range testAccountIDs {
		_, err = pool.Exec(ctx, "DELETE FROM core.account_roles WHERE account_id = $1", id)
		if err != nil {
			log.Printf("Warning: Failed to delete account_roles for %s: %v", id, err)
		}
		_, err = pool.Exec(ctx, "DELETE FROM core.accounts WHERE id = $1", id)
		if err != nil {
			log.Printf("Warning: Failed to delete account %s: %v", id, err)
		}
	}
	log.Println("Deleted test accounts")

	// Re-run central seed
	content, err := os.ReadFile("../../database/postgresql/seed-central.sql")
	if err != nil {
		log.Fatalf("Failed to read seed file: %v", err)
	}

	log.Println("Running central seed...")
	_, err = pool.Exec(ctx, string(content))
	if err != nil {
		log.Fatalf("Failed to execute seed: %v", err)
	}

	log.Println("Central seed completed successfully")
}