-- Central database schema.
-- Target: PostgreSQL 13+.
-- Connect to the central database (for example: admissions_main) before running.

CREATE SCHEMA IF NOT EXISTS core;

CREATE TABLE IF NOT EXISTS core.provinces (
    province_code    VARCHAR(20) PRIMARY KEY,
    province_name   VARCHAR(200) NOT NULL,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT provinces_code_not_blank CHECK (BTRIM(province_code) <> ''),
    CONSTRAINT provinces_name_not_blank CHECK (BTRIM(province_name) <> '')
);

CREATE TABLE IF NOT EXISTS core.province_databases (
    province_code           VARCHAR(20) PRIMARY KEY
                            REFERENCES core.provinces (province_code),
    database_name           VARCHAR(63) NOT NULL UNIQUE,
    connection_secret_ref   TEXT NOT NULL,
    status                  VARCHAR(20) NOT NULL DEFAULT 'provisioning',
    schema_version          INTEGER NOT NULL DEFAULT 1,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT province_databases_status_check
        CHECK (status IN ('provisioning', 'active', 'maintenance', 'disabled')),
    CONSTRAINT province_databases_schema_version_check CHECK (schema_version > 0),
    CONSTRAINT province_databases_province_database_unique
        UNIQUE (province_code, database_name),
    CONSTRAINT province_databases_name_not_blank CHECK (BTRIM(database_name) <> ''),
    CONSTRAINT province_databases_secret_ref_not_blank
        CHECK (BTRIM(connection_secret_ref) <> '')
);

CREATE TABLE IF NOT EXISTS core.academic_years (
    year_code       VARCHAR(20) PRIMARY KEY,
    display_name    VARCHAR(100) NOT NULL,
    starts_on       DATE NOT NULL,
    ends_on         DATE NOT NULL,
    is_current      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT core_academic_year_dates_check CHECK (ends_on >= starts_on),
    CONSTRAINT core_academic_year_code_not_blank CHECK (BTRIM(year_code) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS core_academic_years_one_current_uidx
    ON core.academic_years (is_current)
    WHERE is_current = TRUE;

-- Provincial database nodes managed by the system administrator. The
-- connection string is not stored: connection_env names the backend
-- environment variable that holds it.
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

-- Route each province and academic year to its database node.
CREATE TABLE IF NOT EXISTS core.province_year_routes (
    province_code       VARCHAR(20) NOT NULL
                        REFERENCES core.provinces (province_code),
    year_code           VARCHAR(20) NOT NULL
                        REFERENCES core.academic_years (year_code),
    node_code           VARCHAR(60) NOT NULL,
    database_name       VARCHAR(63),
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (province_code, year_code),
    CONSTRAINT province_year_routes_node_fk
        FOREIGN KEY (node_code) REFERENCES core.database_nodes (node_code),
    CONSTRAINT province_year_routes_node_not_blank CHECK (BTRIM(node_code) <> '')
);

CREATE INDEX IF NOT EXISTS province_year_routes_node_idx
    ON core.province_year_routes (node_code);

-- Canonical grade levels shared by provincial databases.
CREATE TABLE IF NOT EXISTS core.grade_levels (
    grade_level     SMALLINT PRIMARY KEY,
    grade_name      VARCHAR(40) NOT NULL,
    education_stage VARCHAR(40) NOT NULL,
    -- -2..0 are preschool (Mầm non): Lớp Mầm, Lớp Chồi, Lớp Lá.
    CONSTRAINT grade_levels_value_check CHECK (grade_level BETWEEN -2 AND 12)
);

-- A central directory of organizations for routing and high-level administration.
-- Organization-specific operational data remains in its province database.
CREATE TABLE IF NOT EXISTS core.organizations (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    province_code       VARCHAR(20) NOT NULL
                        REFERENCES core.provinces (province_code),
    organization_code   VARCHAR(50) NOT NULL,
    organization_type   VARCHAR(30) NOT NULL,
    organization_name   VARCHAR(250) NOT NULL,
    parent_id           UUID,
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT organizations_type_check
        CHECK (organization_type IN ('province_department', 'district', 'school')),
    CONSTRAINT organizations_code_unique UNIQUE (province_code, organization_code),
    CONSTRAINT organizations_province_id_unique UNIQUE (province_code, id),
    CONSTRAINT organizations_parent_same_province_fk
        FOREIGN KEY (province_code, parent_id)
        REFERENCES core.organizations (province_code, id),
    CONSTRAINT organizations_not_own_parent CHECK (parent_id IS NULL OR parent_id <> id),
    CONSTRAINT organizations_name_not_blank CHECK (BTRIM(organization_name) <> '')
);

CREATE INDEX IF NOT EXISTS organizations_parent_idx
    ON core.organizations (province_code, parent_id);

CREATE TABLE IF NOT EXISTS core.accounts (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username            VARCHAR(120) NOT NULL,
    email               VARCHAR(320),
    password_hash       TEXT NOT NULL,
    display_name        VARCHAR(200) NOT NULL,
    phone               VARCHAR(40),
    status              VARCHAR(20) NOT NULL DEFAULT 'active',
    email_verified_at   TIMESTAMPTZ,
    last_login_at       TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT accounts_status_check
        CHECK (status IN ('active', 'locked', 'disabled', 'pending')),
    CONSTRAINT accounts_username_not_blank CHECK (BTRIM(username) <> ''),
    CONSTRAINT accounts_display_name_not_blank CHECK (BTRIM(display_name) <> ''),
    CONSTRAINT accounts_password_hash_not_blank CHECK (BTRIM(password_hash) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS accounts_username_lower_uidx
    ON core.accounts (LOWER(username));
CREATE UNIQUE INDEX IF NOT EXISTS accounts_email_lower_uidx
    ON core.accounts (LOWER(email))
    WHERE email IS NOT NULL;

CREATE TABLE IF NOT EXISTS core.roles (
    role_code       VARCHAR(60) PRIMARY KEY,
    role_name       VARCHAR(150) NOT NULL,
    scope           VARCHAR(20) NOT NULL,
    description     TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT roles_scope_check CHECK (scope IN ('global', 'province')),
    CONSTRAINT roles_code_scope_unique UNIQUE (role_code, scope)
);

CREATE TABLE IF NOT EXISTS core.permissions (
    permission_code VARCHAR(100) PRIMARY KEY,
    permission_name VARCHAR(200) NOT NULL,
    description     TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS core.role_permissions (
    role_code       VARCHAR(60) NOT NULL REFERENCES core.roles (role_code) ON DELETE CASCADE,
    permission_code VARCHAR(100) NOT NULL
                    REFERENCES core.permissions (permission_code) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (role_code, permission_code)
);

CREATE TABLE IF NOT EXISTS core.account_roles (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id      UUID NOT NULL REFERENCES core.accounts (id) ON DELETE CASCADE,
    role_code       VARCHAR(60) NOT NULL,
    scope           VARCHAR(20) NOT NULL,
    province_code   VARCHAR(20) REFERENCES core.provinces (province_code),
    assigned_by     UUID REFERENCES core.accounts (id) ON DELETE SET NULL,
    assigned_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMPTZ,
    CONSTRAINT account_roles_role_scope_fk
        FOREIGN KEY (role_code, scope) REFERENCES core.roles (role_code, scope),
    CONSTRAINT account_roles_scope_province_check CHECK (
        (scope = 'global' AND province_code IS NULL)
        OR (scope = 'province' AND province_code IS NOT NULL)
    ),
    CONSTRAINT account_roles_expiry_check
        CHECK (expires_at IS NULL OR expires_at > assigned_at)
);

CREATE UNIQUE INDEX IF NOT EXISTS account_roles_global_uidx
    ON core.account_roles (account_id, role_code)
    WHERE province_code IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS account_roles_province_uidx
    ON core.account_roles (account_id, role_code, province_code)
    WHERE province_code IS NOT NULL;
CREATE INDEX IF NOT EXISTS account_roles_province_idx
    ON core.account_roles (province_code, role_code)
    WHERE province_code IS NOT NULL;
CREATE INDEX IF NOT EXISTS account_roles_account_scope_idx
    ON core.account_roles (account_id, scope);

-- Student accounts are shared by every province (global student role).
-- Personal details entered at registration; the student record, applications
-- and results live in the province nodes and are created from these details
-- when the student applies in a province.
CREATE TABLE IF NOT EXISTS core.student_identities (
    account_id            UUID PRIMARY KEY REFERENCES core.accounts (id) ON DELETE CASCADE,
    first_name            VARCHAR(120) NOT NULL,
    last_name             VARCHAR(120) NOT NULL,
    date_of_birth         DATE NOT NULL,
    gender                VARCHAR(20),
    guardian_full_name    VARCHAR(250),
    guardian_relationship VARCHAR(20),
    guardian_phone        VARCHAR(20),
    guardian_email        VARCHAR(320),
    guardian_occupation   VARCHAR(100),
    guardian_address      VARCHAR(500),
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT student_identities_gender_check
        CHECK (gender IS NULL OR gender IN ('female', 'male', 'other', 'unspecified')),
    CONSTRAINT student_identities_relationship_check
        CHECK (guardian_relationship IS NULL OR guardian_relationship IN ('mother', 'father', 'guardian', 'other'))
);

-- Province nodes holding a student record of the account (routing only).
CREATE TABLE IF NOT EXISTS core.student_provinces (
    account_id    UUID NOT NULL REFERENCES core.accounts (id) ON DELETE CASCADE,
    province_code VARCHAR(20) NOT NULL REFERENCES core.provinces (province_code),
    student_code  VARCHAR(50),
    enrolled_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (account_id, province_code)
);

CREATE INDEX IF NOT EXISTS student_provinces_last_used_idx
    ON core.student_provinces (account_id, last_used_at DESC);

-- Menu of each role; the gateway returns a session's menu from its roles and
-- permissions. The catalog is loaded by seed-central.sql.
CREATE TABLE IF NOT EXISTS core.menu_items (
    role_code       VARCHAR(60) NOT NULL REFERENCES core.roles (role_code) ON DELETE CASCADE,
    item_key        VARCHAR(60) NOT NULL,
    label           VARCHAR(150) NOT NULL,
    path            VARCHAR(200) NOT NULL,
    icon            VARCHAR(60),
    -- The item is shown only when the session holds this permission.
    permission_code VARCHAR(100) REFERENCES core.permissions (permission_code) ON DELETE CASCADE,
    sort_order      INTEGER NOT NULL DEFAULT 0,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    PRIMARY KEY (role_code, item_key),
    CONSTRAINT menu_items_path_check CHECK (path LIKE '/%')
);

CREATE TABLE IF NOT EXISTS core.sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id      UUID NOT NULL REFERENCES core.accounts (id) ON DELETE CASCADE,
    token_hash      BYTEA NOT NULL UNIQUE,
    province_code   VARCHAR(20) REFERENCES core.provinces (province_code),
    year_code       VARCHAR(20) REFERENCES core.academic_years (year_code),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMPTZ NOT NULL,
    revoked_at      TIMESTAMPTZ,
    ip_address      INET,
    user_agent      TEXT,
    CONSTRAINT sessions_expiry_check CHECK (expires_at > created_at),
    CONSTRAINT sessions_revocation_check
        CHECK (revoked_at IS NULL OR revoked_at >= created_at)
);

CREATE INDEX IF NOT EXISTS sessions_account_expiry_idx
    ON core.sessions (account_id, expires_at);

CREATE TABLE IF NOT EXISTS core.audit_logs (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    actor_account_id UUID REFERENCES core.accounts (id) ON DELETE SET NULL,
    province_code   VARCHAR(20) REFERENCES core.provinces (province_code),
    action          VARCHAR(120) NOT NULL,
    entity_type     VARCHAR(100),
    entity_id       TEXT,
    request_id      UUID,
    ip_address      INET,
    details         JSONB NOT NULL DEFAULT '{}'::JSONB,
    CONSTRAINT audit_logs_action_not_blank CHECK (BTRIM(action) <> '')
);

CREATE INDEX IF NOT EXISTS audit_logs_occurred_at_idx
    ON core.audit_logs (occurred_at DESC);
CREATE INDEX IF NOT EXISTS audit_logs_province_occurred_at_idx
    ON core.audit_logs (province_code, occurred_at DESC);
CREATE INDEX IF NOT EXISTS audit_logs_entity_idx
    ON core.audit_logs (entity_type, entity_id);

-- Transactional outbox for asynchronously publishing province events.
CREATE TABLE IF NOT EXISTS core.sync_outbox (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    province_code   VARCHAR(20) NOT NULL
                    REFERENCES core.provinces (province_code),
    event_type      VARCHAR(120) NOT NULL,
    aggregate_type  VARCHAR(100) NOT NULL,
    aggregate_id    UUID NOT NULL,
    payload         JSONB NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    attempts        INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    available_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    delivered_at    TIMESTAMPTZ,
    last_error      TEXT,
    CONSTRAINT sync_outbox_status_check
        CHECK (status IN ('pending', 'processing', 'delivered', 'failed')),
    CONSTRAINT sync_outbox_attempts_check CHECK (attempts >= 0),
    CONSTRAINT sync_outbox_event_not_blank CHECK (BTRIM(event_type) <> ''),
    CONSTRAINT sync_outbox_aggregate_not_blank CHECK (BTRIM(aggregate_type) <> '')
);

CREATE INDEX IF NOT EXISTS sync_outbox_pending_idx
    ON core.sync_outbox (available_at, created_at)
    WHERE status IN ('pending', 'failed');

-- Store only aggregated/reporting values here, not provincial student records.
CREATE TABLE IF NOT EXISTS core.province_metrics (
    province_code   VARCHAR(20) NOT NULL
                    REFERENCES core.provinces (province_code),
    metric_date     DATE NOT NULL,
    metric_code     VARCHAR(100) NOT NULL,
    dimension_key   VARCHAR(200) NOT NULL DEFAULT '',
    metric_value    NUMERIC(20, 4) NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (province_code, metric_date, metric_code, dimension_key),
    CONSTRAINT province_metrics_code_not_blank CHECK (BTRIM(metric_code) <> '')
);

CREATE INDEX IF NOT EXISTS province_metrics_date_code_idx
    ON core.province_metrics (metric_date, metric_code);

-- Seed the application's initial role catalog. Add permissions as features are defined.
INSERT INTO core.roles (role_code, role_name, scope, description)
VALUES
    ('system_admin', 'System administrator', 'global', 'Manages the central platform'),
    ('province_admin', 'Province administrator', 'province', 'Manages one province'),
    ('department_admin', 'Department administrator', 'province', 'Manages a province department'),
    ('district_admin', 'District administrator', 'province', 'Manages a district'),
    ('school_admin', 'School administrator', 'province', 'Manages a school'),
    ('teacher', 'Teacher', 'province', 'Manages assigned class and student workflows'),
    ('student', 'Student', 'global', 'Shared self-registered account for every province; chooses the province when applying')
ON CONFLICT (role_code) DO NOTHING;
