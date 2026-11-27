package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tuyensinhcap123/backend/tools/internal/config"
)

func main() {
	if err := config.LoadDotEnv(); err != nil {
		log.Fatal("Unable to load the local environment file")
	}
	dbURL, err := config.Required("PROVINCE_DATABASE_URL")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal("Unable to connect to the province database")
	}
	defer pool.Close()

	// Read and execute the province migration
	content, err := os.ReadFile("tools/seeder/migrations/02_create_province_schema.sql")
	if err != nil {
		log.Fatal("Unable to read the province migration")
	}

	log.Println("Running province migration...")
	_, err = pool.Exec(ctx, string(content))
	if err != nil {
		log.Fatal("Unable to execute the province migration")
	}

	log.Println("Province migration completed successfully")
}
