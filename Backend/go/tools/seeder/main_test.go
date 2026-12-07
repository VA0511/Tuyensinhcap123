package main

import "testing"

func TestMigrationTargetsUseConfiguredProvinceDatabases(t *testing.T) {
	targets := migrationTargets("central-config", map[string]string{
		"HN":  "hanoi-config",
		"HCM": "hcm-config",
	})
	if len(targets) != 6 {
		t.Fatalf("got %d migration targets, want 6", len(targets))
	}

	if targets[0].file != "01_create_core_schema.sql" ||
		targets[0].database != "central" || targets[0].url != "central-config" {
		t.Fatal("central schema is not routed to the central database")
	}
	if targets[1].file != "02_create_province_schema.sql" ||
		targets[1].database != "HCM" || targets[1].url != "hcm-config" {
		t.Fatal("province schema is not routed to the HCM database")
	}
	if targets[2].file != "03_add_school_contact_email.sql" ||
		targets[2].database != "HCM" || targets[2].url != "hcm-config" {
		t.Fatal("school contact email migration is not routed to the HCM database")
	}
	if targets[3].database != "HN" || targets[3].url != "hanoi-config" ||
		targets[5].file != "04_add_session_province_code.sql" ||
		targets[5].database != "central" || targets[5].url != "central-config" {
		t.Fatal("migrations are not routed to the configured databases")
	}
}

func TestSeedTargetsUseConfiguredProvinceDatabases(t *testing.T) {
	targets := seedTargets("central-config", map[string]string{
		"HN":  "hanoi-config",
		"HCM": "hcm-config",
	})
	if len(targets) != 3 {
		t.Fatalf("got %d seed targets, want 3", len(targets))
	}

	if targets[0].file != "../../database/postgresql/seed-central.sql" ||
		targets[0].database != "central" || targets[0].url != "central-config" {
		t.Fatal("central seed is not routed to the central database")
	}
	if targets[1].file != "../../database/postgresql/seed-province-hcm.sql" ||
		targets[1].database != "HCM" || targets[1].url != "hcm-config" {
		t.Fatal("HCM seed is not routed to the HCM database")
	}
	if targets[2].file != "../../database/postgresql/seed-province-hanoi.sql" ||
		targets[2].database != "HN" || targets[2].url != "hanoi-config" {
		t.Fatal("Hanoi seed is not routed to the Hanoi database")
	}
}
