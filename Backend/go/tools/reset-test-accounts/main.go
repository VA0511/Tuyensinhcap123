package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tuyensinhcap123/backend/tools/internal/config"
)

func main() {
	confirm := flag.Bool("confirm", false, "confirm deleting the seeded test accounts")
	flag.Parse()
	if !*confirm {
		log.Fatal("Refusing to delete test accounts without -confirm")
	}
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

	// Delete test accounts
	testAccountIDs := []string{
		"30000000-0000-4000-8000-000000000001",
		"30000000-0000-4000-8000-000000000002",
		"30000000-0000-4000-8000-000000000003",
		"30000000-0000-4000-8000-000000000004",
		"30000000-0000-4000-8000-000000000005",
		"30000000-0000-4000-8000-000000000006",
		"30000000-0000-4000-8000-000000000007",
		"30000000-0000-4000-8000-000000000008",
	}

	for _, id := range testAccountIDs {
		_, err = pool.Exec(ctx, "DELETE FROM core.account_roles WHERE account_id = $1", id)
		if err != nil {
			log.Printf("Warning: Failed to delete roles for seeded test account %s", id)
		}
		_, err = pool.Exec(ctx, "DELETE FROM core.accounts WHERE id = $1", id)
		if err != nil {
			log.Printf("Warning: Failed to delete seeded test account %s", id)
		}
	}
	log.Println("Deleted test accounts")

	// Re-run central seed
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
