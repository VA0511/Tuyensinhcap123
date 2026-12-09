-- Central database.
-- Student accounts are shared by every province. The student role becomes
-- global; the province is chosen when the student applies for admission.
--
-- core.student_identities keeps the personal details entered at registration
-- (date of birth, gender, guardian), so the student record can be created in
-- any province node without asking for them again. The admission records
-- themselves (student record, applications, results) stay in the nodes.
--
-- core.student_provinces lists the province nodes that hold a student record
-- of the account; sign-in reopens the province used last.

BEGIN;

CREATE TABLE IF NOT EXISTS core.student_identities (
    account_id            UUID PRIMARY KEY REFERENCES core.accounts (id) ON DELETE CASCADE,
    first_name            VARCHAR(120) NOT NULL,
    last_name             VARCHAR(120) NOT NULL,
    date_of_birth         DATE NOT NULL,
    gender                VARCHAR(20),
    -- Accounts registered before this migration may have no guardian.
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

-- Existing students keep the province they registered in.
INSERT INTO core.student_provinces (account_id, province_code, enrolled_at, last_used_at)
SELECT account_id, province_code, MIN(assigned_at), MAX(assigned_at)
FROM core.account_roles
WHERE role_code = 'student' AND province_code IS NOT NULL
GROUP BY account_id, province_code
ON CONFLICT (account_id, province_code) DO NOTHING;

-- Make the student role global: keep one role row per account.
ALTER TABLE core.account_roles DROP CONSTRAINT IF EXISTS account_roles_role_scope_fk;

DELETE FROM core.account_roles extra
USING core.account_roles keep
WHERE extra.role_code = 'student'
  AND keep.role_code = 'student'
  AND keep.account_id = extra.account_id
  AND (keep.assigned_at, keep.id) < (extra.assigned_at, extra.id);

UPDATE core.account_roles
SET scope = 'global', province_code = NULL
WHERE role_code = 'student';

UPDATE core.roles
SET scope = 'global',
    description = 'Shared self-registered account for every province; chooses the province when applying'
WHERE role_code = 'student';

ALTER TABLE core.account_roles
    ADD CONSTRAINT account_roles_role_scope_fk
    FOREIGN KEY (role_code, scope) REFERENCES core.roles (role_code, scope);

COMMIT;
