package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/tuyensinhcap123/backend/tools/internal/config"
	"github.com/tuyensinhcap123/backend/tools/internal/seedutil"
)

func main() {
	province := flag.String("province", "hanoi", "province seed to run: hanoi or hcm")
	flag.Parse()

	if err := config.LoadDotEnv(); err != nil {
		log.Fatal("Unable to load the local environment file")
	}
	dbURL, err := config.Required("PROVINCE_DATABASE_URL")
	if err != nil {
		log.Fatal(err)
	}

	seedFile := "../../database/postgresql/seed-province-hanoi.sql"
	switch *province {
	case "hanoi":
		seedFile = "../../database/postgresql/seed-province-hanoi.sql"
	case "hcm":
		seedFile = "../../database/postgresql/seed-province-hcm.sql"
	default:
		log.Fatalf("Unknown province %q; use hanoi or hcm", *province)
	}

	content, err := os.ReadFile(seedFile)
	if err != nil {
		log.Fatal("Unable to read province seed file")
	}

	log.Println("Running province seed...")
	if err := seedutil.Execute(context.Background(), dbURL, string(content)); err != nil {
		log.Fatalf("Unable to execute province seed: %v", err)
	}
	log.Println("Province seed completed successfully")
}
