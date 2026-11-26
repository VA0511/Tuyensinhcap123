package main

import (
	"log"
	"os"
	"strings"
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
	content, err := os.ReadFile("../../database/postgresql/seed-central.sql")
	if err != nil {
		log.Fatalf("Failed to read seed file: %v", err)
	}

	statements := splitSQLStatements(string(content))
	log.Printf("Total statements: %d", len(statements))
	for i, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") {
			continue
		}
		log.Printf("Statement %d (len=%d): %.200s", i, len(stmt), stmt)
		log.Println("---")
	}
}