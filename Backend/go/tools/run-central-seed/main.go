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
	dbURL, err := config.Required("DATABASE_URL")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal("Unable to connect to the central database")
	}
	defer pool.Close()

	// Read and execute the central seed as a whole
	content, err := os.ReadFile("../../database/postgresql/seed-central.sql")
	if err != nil {
		log.Fatal("Unable to read central seed file")
	}

	log.Println("Running central seed...")
	_, err = pool.Exec(ctx, string(content))
	if err != nil {
		log.Fatal("Unable to execute central seed")
	}

	log.Println("Central seed completed successfully")
}
