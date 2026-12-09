package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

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
		runMigrations(requiredEnv("DATABASE_URL"), requiredProvinceDatabaseURLs())
	case "seed":
		if err := runSeed(requiredEnv("DATABASE_URL"), requiredProvinceDatabaseURLs()); err != nil {
			log.Fatal(err)
		}
	case "reset":
		centralURL := requiredEnv("DATABASE_URL")
		provinceURLs := requiredProvinceDatabaseURLs()
		runMigrations(centralURL, provinceURLs)
		if err := runSeed(centralURL, provinceURLs); err != nil {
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
	fmt.Println("  migrate  - Run central and all configured province migrations")
	fmt.Println("  seed     - Seed the central and all configured province databases")
	fmt.Println("  reset    - Run migrations and seed the central and all configured province databases")
}

func requiredEnv(key string) string {
	value, err := config.Required(key)
	if err != nil {
		log.Fatal(err)
	}
	return value
}

func requiredProvinceDatabaseURLs() map[string]string {
	databaseURLs := make(map[string]string)
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if !ok || !strings.HasPrefix(key, "PROVINCE_DATABASE_URL_") || value == "" {
			continue
		}
		provinceCode := strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(key, "PROVINCE_DATABASE_URL_")))
		if provinceCode != "" {
			databaseURLs[provinceCode] = value
		}
	}

	if legacyURL := os.Getenv("PROVINCE_DATABASE_URL"); legacyURL != "" {
		if _, exists := databaseURLs["HN"]; !exists {
			databaseURLs["HN"] = legacyURL
		}
	}
	if len(databaseURLs) == 0 {
		log.Fatal("At least one PROVINCE_DATABASE_URL_<CODE> variable or PROVINCE_DATABASE_URL must be set")
	}
	return databaseURLs
}

type migrationTarget struct {
	file     string
	database string
	url      string
}

func migrationTargets(centralURL string, provinceURLs map[string]string) []migrationTarget {
	targets := []migrationTarget{
		{file: "01_create_core_schema.sql", database: "central", url: centralURL},
	}
	for _, code := range sortedProvinceCodes(provinceURLs) {
		url := provinceURLs[code]
		targets = append(targets,
			migrationTarget{file: "02_create_province_schema.sql", database: code, url: url},
			migrationTarget{file: "03_add_school_contact_email.sql", database: code, url: url},
		)
	}
	targets = append(targets,
		migrationTarget{file: "04_add_session_province_code.sql", database: "central", url: centralURL},
		migrationTarget{file: "05_add_database_nodes.sql", database: "central", url: centralURL},
		migrationTarget{file: "06_permission_matrix_and_preschool.sql", database: "central", url: centralURL},
	)
	for _, code := range sortedProvinceCodes(provinceURLs) {
		targets = append(targets,
			migrationTarget{file: "07_province_preschool_and_exam_stage.sql", database: code, url: provinceURLs[code]},
			migrationTarget{file: "08_remove_parent_role_province.sql", database: code, url: provinceURLs[code]},
		)
	}
	targets = append(targets,
		migrationTarget{file: "09_remove_parent_role_central.sql", database: "central", url: centralURL},
		migrationTarget{file: "10_shared_student_accounts_central.sql", database: "central", url: centralURL},
		migrationTarget{file: "11_menu_items_central.sql", database: "central", url: centralURL},
	)
	return targets
}

type seedTarget struct {
	file     string
	database string
	url      string
}

func seedTargets(centralURL string, provinceURLs map[string]string) []seedTarget {
	targets := []seedTarget{
		{file: "../../database/postgresql/seed-central.sql", database: "central", url: centralURL},
	}
	for _, code := range sortedProvinceCodes(provinceURLs) {
		seedFile, ok := provinceSeedFiles[code]
		if !ok {
			log.Fatalf("No province seed file is registered for %s", code)
		}
		targets = append(targets, seedTarget{
			file:     "../../database/postgresql/" + seedFile,
			database: code,
			url:      provinceURLs[code],
		})
	}
	return targets
}

var provinceSeedFiles = map[string]string{
	"HN":  "seed-province-hanoi.sql",
	"HCM": "seed-province-hcm.sql",
}

func sortedProvinceCodes(provinceURLs map[string]string) []string {
	codes := make([]string, 0, len(provinceURLs))
	for code := range provinceURLs {
		codes = append(codes, strings.ToUpper(code))
	}
	sort.Strings(codes)
	return codes
}

func runMigrations(centralURL string, provinceURLs map[string]string) {
	ctx := context.Background()
	for _, target := range migrationTargets(centralURL, provinceURLs) {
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

func runSeed(centralURL string, provinceURLs map[string]string) error {
	ctx := context.Background()
	for _, target := range seedTargets(centralURL, provinceURLs) {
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
