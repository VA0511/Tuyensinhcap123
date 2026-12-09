-- Database nodes managed by the system administrator.
-- A node is one provincial PostgreSQL database. Its connection string is never
-- stored here; connection_env names the backend environment variable that holds it.

CREATE TABLE IF NOT EXISTS core.database_nodes (
    node_code       VARCHAR(60) PRIMARY KEY,
    node_name       VARCHAR(200) NOT NULL,
    connection_env  VARCHAR(120) NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    description     TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT database_nodes_status_check
        CHECK (status IN ('active', 'maintenance', 'disabled')),
    CONSTRAINT database_nodes_code_not_blank CHECK (BTRIM(node_code) <> ''),
    CONSTRAINT database_nodes_name_not_blank CHECK (BTRIM(node_name) <> ''),
    CONSTRAINT database_nodes_env_format CHECK (connection_env ~ '^[A-Z_][A-Z0-9_]*$')
);

-- Existing routes keep working: each routed node reads the legacy
-- PROVINCE_DATABASE_URL_<PROVINCE> variable that the backend already uses.
INSERT INTO core.database_nodes (node_code, node_name, connection_env, status, description)
SELECT DISTINCT ON (route.node_code)
       route.node_code,
       route.node_code,
       'PROVINCE_DATABASE_URL_' || UPPER(route.province_code),
       'active',
       'Migrated from province_year_routes'
FROM core.province_year_routes route
ORDER BY route.node_code, route.province_code
ON CONFLICT (node_code) DO NOTHING;

-- A province may now use a different node for each academic year, so routes
-- reference nodes instead of the single legacy province_databases row.
ALTER TABLE core.province_year_routes
    DROP CONSTRAINT IF EXISTS province_year_routes_province_database_fk;
ALTER TABLE core.province_year_routes
    ALTER COLUMN database_name DROP NOT NULL;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'province_year_routes_node_fk'
    ) THEN
        ALTER TABLE core.province_year_routes
            ADD CONSTRAINT province_year_routes_node_fk
            FOREIGN KEY (node_code) REFERENCES core.database_nodes (node_code);
    END IF;
END $$;

-- Sessions remember the academic year selected at sign-in so refreshed tokens
-- keep routing to the same node.
ALTER TABLE core.sessions
    ADD COLUMN IF NOT EXISTS year_code VARCHAR(20)
    REFERENCES core.academic_years (year_code);
