package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func splitSQLStatements(sql string) []string {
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

	// Read and execute the province seed
	content, err := os.ReadFile("../../database/postgresql/seed-province-hanoi.sql")
	if err != nil {
		log.Fatalf("Failed to read seed file: %v", err)
	}

	log.Println("Running province seed...")
	sqlContent := strings.ReplaceAll(string(content), "HN", "HN")

	statements := splitSQLStatements(sqlContent)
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
	log.Println("Province seed completed")
}