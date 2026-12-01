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

	for _, migration := range []string{
		"02_create_province_schema.sql",
		"03_add_school_contact_email.sql",
	} {
		path := "tools/seeder/migrations/" + migration
		content, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("Unable to read province migration %s", migration)
		}
		log.Printf("Applying %s...", migration)
		if _, err := pool.Exec(ctx, string(content)); err != nil {
			log.Fatalf("Unable to execute province migration %s", migration)
		}
	}

	log.Println("Province migration completed successfully")
}
