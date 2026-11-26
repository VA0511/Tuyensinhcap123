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

	rows, err := pool.Query(ctx, "SELECT username, password_hash, status FROM core.accounts WHERE username LIKE 'test_%'")
	if err != nil {
		log.Fatalf("Query failed: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var username, passwordHash, status string
		if err := rows.Scan(&username, &passwordHash, &status); err != nil {
			log.Printf("Scan failed: %v", err)
			continue
		}
		log.Printf("Account: %s, hash: %.50s..., status: %s", username, passwordHash, status)
	}
}