#!/bin/sh
# Runs once, when the PostgreSQL volume is first created.
# Creates the gateway database (POSTGRES_DB) and one database per province
# node, then loads the schemas and development seed data.
set -eu

run_sql() {
    psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$1" --file "$2"
}

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<'EOSQL'
CREATE DATABASE admissions_hn;
CREATE DATABASE admissions_hcm;
EOSQL

# Gateway database: accounts, roles, permissions, nodes and province/year routes.
run_sql "$POSTGRES_DB" /sql/central.sql
run_sql "$POSTGRES_DB" /sql/seed-central.sql

# Province nodes: exams, applications and results.
run_sql admissions_hn /sql/province-template.sql
run_sql admissions_hn /sql/seed-province-hanoi.sql
run_sql admissions_hcm /sql/province-template.sql
run_sql admissions_hcm /sql/seed-province-hcm.sql
