package main

import (
	"context"
	"log"
	"os"

	"github.com/tuyensinhcap123/backend/tools/internal/config"
	"github.com/tuyensinhcap123/backend/tools/internal/seedutil"
)

func main() {
	if err := config.LoadDotEnv(); err != nil {
		log.Fatal("Unable to load the local environment file")
	}
	dbURL, err := config.Required("PROVINCE_DATABASE_URL")
	if err != nil {
		log.Fatal(err)
	}

	content, err := os.ReadFile("../../database/postgresql/seed-province-hanoi.sql")
	if err != nil {
		log.Fatal("Unable to read province seed file")
	}

	log.Println("Running province seed...")
	if err := seedutil.Execute(context.Background(), dbURL, string(content)); err != nil {
		log.Fatalf("Unable to execute province seed: %v", err)
	}
	log.Println("Province seed completed successfully")
}
