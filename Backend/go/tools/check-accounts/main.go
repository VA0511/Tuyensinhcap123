package main

import (
	"context"
	"log"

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

	rows, err := pool.Query(ctx, "SELECT username, status FROM core.accounts WHERE username LIKE 'test_%'")
	if err != nil {
		log.Fatal("Unable to query test account statuses")
	}
	defer rows.Close()

	for rows.Next() {
		var username, status string
		if err := rows.Scan(&username, &status); err != nil {
			log.Print("Unable to read a test account status")
			continue
		}
		log.Printf("Account: %s, status: %s", username, status)
	}
}
