package main

import "testing"

func TestMigrationTargetsUseConfiguredCentralAndProvinceDatabases(t *testing.T) {
	targets := migrationTargets("central-config", "province-config")
	if len(targets) != 2 {
		t.Fatalf("got %d migration targets, want 2", len(targets))
	}

	if targets[0].file != "01_create_core_schema.sql" ||
		targets[0].database != "central" || targets[0].url != "central-config" {
		t.Fatal("central schema is not routed to the central database")
	}
	if targets[1].file != "02_create_province_schema.sql" ||
		targets[1].database != "province" || targets[1].url != "province-config" {
		t.Fatal("province schema is not routed to the province database")
	}
}
