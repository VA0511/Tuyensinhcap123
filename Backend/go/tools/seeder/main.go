package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tuyensinhcap123/backend/tools/internal/config"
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
		centralURL := requiredEnv("DATABASE_URL")
		refuseSplitDatabaseSeed(centralURL)
		runSeed(centralURL)
	case "reset":
		centralURL := requiredEnv("DATABASE_URL")
		refuseSplitDatabaseSeed(centralURL)
		runMigrations(centralURL, centralURL)
		runSeed(centralURL)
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
	fmt.Println("  seed     - Run legacy single-database seeders")
	fmt.Println("  reset    - Run migrations and legacy single-database seeders")
}

func requiredEnv(key string) string {
	value, err := config.Required(key)
	if err != nil {
		log.Fatal(err)
	}
	return value
}

func refuseSplitDatabaseSeed(centralURL string) {
	provinceURL := strings.TrimSpace(os.Getenv("PROVINCE_DATABASE_URL"))
	if provinceURL != "" && provinceURL != centralURL {
		log.Fatal("The legacy seed/reset workflow does not support separate central and province databases")
	}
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

func runMigrations(centralURL, provinceURL string) {
	ctx := context.Background()
	for _, target := range migrationTargets(centralURL, provinceURL) {
		content, err := migrationsFS.ReadFile("migrations/" + target.file)
		if err != nil {
			log.Fatalf("Unable to read embedded migration %s", target.file)
		}

		pool, err := pgxpool.New(ctx, target.url)
		if err != nil {
			log.Fatalf("Invalid connection configuration for %s database", target.database)
		}
		if err := pool.Ping(ctx); err != nil {
			pool.Close()
			log.Fatalf("Unable to connect to %s database", target.database)
		}

		log.Printf("Applying %s to %s database", target.file, target.database)
		_, err = pool.Exec(ctx, string(content))
		pool.Close()
		if err != nil {
			log.Fatalf("Failed to apply %s to %s database", target.file, target.database)
		}
	}

	log.Println("All migrations completed successfully")
}

func runSeed(dbURL string) {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal("Unable to connect to the configured database")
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
		log.Print("Warning: Unable to read seed-central.sql")
		return
	}
	log.Printf("Read %d bytes from seed-central.sql", len(content))

	statements := splitSQLStatements(string(content))
	log.Printf("Found %d SQL statements", len(statements))
	executed := 0
	for statementNumber, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		_, err = pool.Exec(ctx, stmt)
		if err != nil {
			log.Printf("Warning: Central seed statement %d failed", statementNumber+1)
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
		log.Print("Warning: Unable to query active provinces")
		return
	}
	defer rows.Close()

	for rows.Next() {
		var provinceCode string
		if err := rows.Scan(&provinceCode); err != nil {
			log.Print("Warning: Unable to read an active province code")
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
			log.Printf("Warning: Unable to read the province seed file for %s", provinceCode)
			return
		}
	}

	// Replace province code placeholder if needed
	sqlContent := strings.ReplaceAll(string(content), "HN", provinceCode)

	statements := splitSQLStatements(sqlContent)
	for statementNumber, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		_, err = pool.Exec(ctx, stmt)
		if err != nil {
			log.Printf("Warning: Province seed statement %d failed for %s", statementNumber+1, provinceCode)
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
