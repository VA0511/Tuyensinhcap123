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

	// Read and execute the central seed as a whole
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