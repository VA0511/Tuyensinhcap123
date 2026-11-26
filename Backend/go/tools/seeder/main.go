package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	dbURL := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/admissions_main?sslmode=disable")

	switch command {
	case "migrate":
		runMigrations(dbURL)
	case "seed":
		runSeed(dbURL)
	case "reset":
		runMigrations(dbURL)
		runSeed(dbURL)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: seeder <command>")
	fmt.Println("Commands:")
	fmt.Println("  migrate  - Run database migrations")
	fmt.Println("  seed     - Run database seeders")
	fmt.Println("  reset    - Run migrations and seeders")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func runMigrations(dbURL string) {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Read migration files
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		log.Fatalf("Failed to read migrations directory: %v", err)
	}

	var migrationFiles []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".sql") {
			migrationFiles = append(migrationFiles, entry.Name())
		}
	}

	sort.Strings(migrationFiles)

	for _, file := range migrationFiles {
		content, err := migrationsFS.ReadFile("migrations/" + file)
		if err != nil {
			log.Fatalf("Failed to read migration %s: %v", file, err)
		}

		log.Printf("Running migration: %s", file)
		_, err = pool.Exec(ctx, string(content))
		if err != nil {
			log.Fatalf("Failed to execute migration %s: %v", file, err)
		}
	}

	log.Println("All migrations completed successfully")
}

func runSeed(dbURL string) {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Run central seeds
	log.Println("Seeding central database...")
	seedCentral(ctx, pool)

	// Run province seeds
	log.Println("Seeding provincial databases...")
	seedProvinces(ctx, pool)

	log.Println("All seeds completed successfully")
}

func seedCentral(ctx context.Context, pool *pgxpool.Pool) {
	// Read and execute seed-central.sql
	log.Println("Reading seed-central.sql...")
	content, err := os.ReadFile("../../database/postgresql/seed-central.sql")
	if err != nil {
		log.Printf("Warning: Could not read seed-central.sql: %v", err)
		return
	}
	log.Printf("Read %d bytes from seed-central.sql", len(content))

	statements := splitSQLStatements(string(content))
	log.Printf("Found %d SQL statements", len(statements))
	executed := 0
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		_, err = pool.Exec(ctx, stmt)
		if err != nil {
			log.Printf("Warning: Seed statement failed: %v", err)
		} else {
			executed++
		}
	}
	log.Printf("Executed %d seed statements", executed)
}

func seedProvinces(ctx context.Context, pool *pgxpool.Pool) {
	// Get list of provinces
	rows, err := pool.Query(ctx, "SELECT province_code FROM core.provinces WHERE is_active = true")
	if err != nil {
		log.Printf("Warning: Could not query provinces: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var provinceCode string
		if err := rows.Scan(&provinceCode); err != nil {
			log.Printf("Warning: Failed to scan province: %v", err)
			continue
		}

		log.Printf("Seeding province: %s", provinceCode)
		seedProvince(ctx, pool, provinceCode)
	}
}

func seedProvince(ctx context.Context, pool *pgxpool.Pool, provinceCode string) {
	// Read province-specific seed file
	seedFile := fmt.Sprintf("../../database/postgresql/seed-province-%s.sql", strings.ToLower(provinceCode))
	content, err := os.ReadFile(seedFile)
	if err != nil {
		// Try generic hanoi seed file
		content, err = os.ReadFile("../../database/postgresql/seed-province-hanoi.sql")
		if err != nil {
			log.Printf("Warning: Could not read seed file for %s: %v", provinceCode, err)
			return
		}
	}

	// Replace province code placeholder if needed
	sqlContent := strings.ReplaceAll(string(content), "HN", provinceCode)

	statements := splitSQLStatements(sqlContent)
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		_, err = pool.Exec(ctx, stmt)
		if err != nil {
			log.Printf("Warning: Seed statement failed for %s: %v", provinceCode, err)
		}
	}
}

func splitSQLStatements(sql string) []string {
	// Simple split by semicolon - in production use a proper SQL parser
	var statements []string
	var current strings.Builder
	inString := false
	stringChar := byte(0)

	for i := 0; i < len(sql); i++ {
		ch := sql[i]

		if !inString && (ch == '\'' || ch == '"' || ch == '`') {
			inString = true
			stringChar = ch
		} else if inString && ch == stringChar {
			// Check for escaped quote
			if i+1 < len(sql) && sql[i+1] == stringChar {
				current.WriteByte(ch)
				current.WriteByte(ch)
				i++
			} else {
				inString = false
				stringChar = 0
			}
		}

		if ch == ';' && !inString {
			statements = append(statements, current.String())
			current.Reset()
		} else {
			current.WriteByte(ch)
		}
	}

	if current.Len() > 0 {
		statements = append(statements, current.String())
	}

	return statements
}