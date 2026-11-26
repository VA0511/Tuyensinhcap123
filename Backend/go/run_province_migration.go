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
		dbURL = "postgres://postgres:Vuanhhust2005@localhost:5432/Hanoi_testdb?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Read and execute the province migration
	content, err := os.ReadFile("tools/seeder/migrations/02_create_province_schema.sql")
	if err != nil {
		log.Fatalf("Failed to read migration: %v", err)
	}

	log.Println("Running province migration...")
	_, err = pool.Exec(ctx, string(content))
	if err != nil {
		log.Fatalf("Failed to execute migration: %v", err)
	}

	log.Println("Province migration completed successfully")
}