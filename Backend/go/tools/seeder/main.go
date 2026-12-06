package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"

	"github.com/tuyensinhcap123/backend/tools/internal/config"
	"github.com/tuyensinhcap123/backend/tools/internal/seedutil"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func main() {
	if err := config.LoadDotEnv(); err != nil {
		log.Fatal("Unable to load the local environment file")
	}

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "migrate":
		runMigrations(requiredEnv("DATABASE_URL"), requiredEnv("PROVINCE_DATABASE_URL"))
	case "seed":
		if err := runSeed(requiredEnv("DATABASE_URL"), requiredEnv("PROVINCE_DATABASE_URL")); err != nil {
			log.Fatal(err)
		}
	case "reset":
		centralURL := requiredEnv("DATABASE_URL")
		provinceURL := requiredEnv("PROVINCE_DATABASE_URL")
		runMigrations(centralURL, provinceURL)
		if err := runSeed(centralURL, provinceURL); err != nil {
			log.Fatal(err)
		}
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: seeder <command>")
	fmt.Println("Commands:")
	fmt.Println("  migrate  - Run central and province migrations against their configured databases")
	fmt.Println("  seed     - Seed the configured central and province databases")
	fmt.Println("  reset    - Run migrations and seed both configured databases")
}

func requiredEnv(key string) string {
	value, err := config.Required(key)
	if err != nil {
		log.Fatal(err)
	}
	return value
}

type migrationTarget struct {
	file     string
	database string
	url      string
}

func migrationTargets(centralURL, provinceURL string) []migrationTarget {
	return []migrationTarget{
		{file: "01_create_core_schema.sql", database: "central", url: centralURL},
		{file: "02_create_province_schema.sql", database: "province", url: provinceURL},
		{file: "03_add_school_contact_email.sql", database: "province", url: provinceURL},
	}
}

type seedTarget struct {
	file     string
	database string
	url      string
}

func seedTargets(centralURL, provinceURL string) []seedTarget {
	return []seedTarget{
		{file: "../../database/postgresql/seed-central.sql", database: "central", url: centralURL},
		{file: "../../database/postgresql/seed-province-hanoi.sql", database: "province", url: provinceURL},
	}
}

func runMigrations(centralURL, provinceURL string) {
	ctx := context.Background()
	for _, target := range migrationTargets(centralURL, provinceURL) {
		content, err := migrationsFS.ReadFile("migrations/" + target.file)
		if err != nil {
			log.Fatalf("Unable to read embedded migration %s", target.file)
		}

		log.Printf("Applying %s to %s database", target.file, target.database)
		if err := seedutil.Execute(ctx, target.url, string(content)); err != nil {
			log.Fatalf("Failed to apply %s to %s database: %v", target.file, target.database, err)
		}
	}

	log.Println("All migrations completed successfully")
}

func runSeed(centralURL, provinceURL string) error {
	ctx := context.Background()
	for _, target := range seedTargets(centralURL, provinceURL) {
		content, err := os.ReadFile(target.file)
		if err != nil {
			return fmt.Errorf("read %s seed file: %w", target.database, err)
		}

		log.Printf("Seeding %s database...", target.database)
		if err := seedutil.Execute(ctx, target.url, string(content)); err != nil {
			return fmt.Errorf("seed %s database: %w", target.database, err)
		}
	}
	log.Println("All seeds completed successfully")
	return nil
}
