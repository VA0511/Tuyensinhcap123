-- Reusable schema for ONE province database.
-- Target: PostgreSQL 13+.
-- Create a separate database for each province, connect to it, then run this file.
-- No foreign keys in this file point to the central database.

CREATE SCHEMA IF NOT EXISTS admissions;

CREATE TABLE IF NOT EXISTS admissions.departments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    department_code VARCHAR(50) NOT NULL UNIQUE,
    department_name VARCHAR(250) NOT NULL,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT departments_code_not_blank CHECK (BTRIM(department_code) <> ''),
    CONSTRAINT departments_name_not_blank CHECK (BTRIM(department_name) <> '')
);

CREATE TABLE IF NOT EXISTS admissions.districts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    district_code   VARCHAR(50) NOT NULL UNIQUE,
    district_name   VARCHAR(250) NOT NULL,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT districts_code_not_blank CHECK (BTRIM(district_code) <> ''),
    CONSTRAINT districts_name_not_blank CHECK (BTRIM(district_name) <> '')
);

CREATE TABLE IF NOT EXISTS admissions.academic_years (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    year_code       VARCHAR(20) NOT NULL UNIQUE,
    display_name    VARCHAR(100) NOT NULL,
    starts_on       DATE NOT NULL,
    ends_on         DATE NOT NULL,
    is_current      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT academic_year_dates_check CHECK (ends_on >= starts_on),
    CONSTRAINT academic_year_code_not_blank CHECK (BTRIM(year_code) <> '')
);

CREATE UNIQUE INDEX IF NOT EXISTS academic_years_one_current_uidx
    ON admissions.academic_years (is_current)
    WHERE is_current = TRUE;

CREATE TABLE IF NOT EXISTS admissions.schools (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    district_id     UUID REFERENCES admissions.districts (id) ON DELETE RESTRICT,
    school_code     VARCHAR(50) NOT NULL UNIQUE,
    school_name     VARCHAR(250) NOT NULL,
    school_type     VARCHAR(40) NOT NULL DEFAULT 'secondary',
    address         TEXT,
    contact_email   VARCHAR(255),
    phone           VARCHAR(40),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT schools_type_check
        CHECK (school_type IN (
            'primary', 'secondary', 'lower_secondary', 'upper_secondary', 'combined', 'other'
        )),
    CONSTRAINT schools_code_not_blank CHECK (BTRIM(school_code) <> ''),
    CONSTRAINT schools_name_not_blank CHECK (BTRIM(school_name) <> '')
);

CREATE INDEX IF NOT EXISTS schools_district_idx
    ON admissions.schools (district_id);

CREATE TABLE IF NOT EXISTS admissions.classes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id       UUID NOT NULL REFERENCES admissions.schools (id) ON DELETE CASCADE,
    academic_year_id UUID NOT NULL
                    REFERENCES admissions.academic_years (id) ON DELETE RESTRICT,
    class_code      VARCHAR(50) NOT NULL,
    class_name      VARCHAR(150) NOT NULL,
    grade_level     SMALLINT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT classes_school_year_code_unique UNIQUE (school_id, academic_year_id, class_code),
    CONSTRAINT classes_grade_check CHECK (grade_level BETWEEN 1 AND 12)
);

-- Users authenticate centrally. These IDs deliberately have no cross-database FK.
CREATE TABLE IF NOT EXISTS admissions.local_account_assignments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id      UUID NOT NULL,
    role_code       VARCHAR(60) NOT NULL,
    department_id   UUID REFERENCES admissions.departments (id) ON DELETE CASCADE,
    district_id     UUID REFERENCES admissions.districts (id) ON DELETE CASCADE,
    school_id       UUID REFERENCES admissions.schools (id) ON DELETE CASCADE,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    assigned_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMPTZ,
    CONSTRAINT local_account_role_scope_check CHECK (
        (role_code = 'province_admin'
            AND department_id IS NULL AND district_id IS NULL AND school_id IS NULL)
        OR
        (role_code = 'department_admin'
            AND department_id IS NOT NULL AND district_id IS NULL AND school_id IS NULL)
        OR
        (role_code = 'district_admin'
            AND department_id IS NULL AND district_id IS NOT NULL AND school_id IS NULL)
        OR
        (role_code = 'school_admin'
            AND department_id IS NULL AND district_id IS NULL AND school_id IS NOT NULL)
        OR
        (role_code = 'teacher'
            AND department_id IS NULL AND district_id IS NULL AND school_id IS NOT NULL)
        OR
        (role_code = 'parent'
            AND department_id IS NULL AND district_id IS NULL AND school_id IS NOT NULL)
        OR
        (role_code = 'student'
            AND department_id IS NULL AND district_id IS NULL AND school_id IS NOT NULL)
    ),
    CONSTRAINT local_account_assignment_expiry_check
        CHECK (expires_at IS NULL OR expires_at > assigned_at)
);

CREATE UNIQUE INDEX IF NOT EXISTS local_assignments_department_uidx
    ON admissions.local_account_assignments (account_id, role_code, department_id)
    WHERE department_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS local_assignments_district_uidx
    ON admissions.local_account_assignments (account_id, role_code, district_id)
    WHERE district_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS local_assignments_school_uidx
    ON admissions.local_account_assignments (account_id, role_code, school_id)
    WHERE school_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS local_assignments_parent_uidx
    ON admissions.local_account_assignments (account_id, role_code, school_id)
    WHERE role_code = 'parent' AND school_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS local_assignments_student_uidx
    ON admissions.local_account_assignments (account_id, role_code, school_id)
    WHERE role_code = 'student' AND school_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS local_assignments_account_idx
    ON admissions.local_account_assignments (account_id)
    WHERE is_active = TRUE;

-- Encrypt national ID values in the Go service; keep the encryption key outside
-- PostgreSQL. Use a keyed HMAC for national_id_lookup_hash to support exact lookup.
CREATE TABLE IF NOT EXISTS admissions.students (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id              UUID UNIQUE,
    student_code            VARCHAR(50) NOT NULL UNIQUE,
    first_name              VARCHAR(120) NOT NULL,
    last_name               VARCHAR(120) NOT NULL,
    date_of_birth           DATE NOT NULL,
    gender                  VARCHAR(20),
    national_id_ciphertext  BYTEA,
    national_id_lookup_hash BYTEA UNIQUE,
    current_school_id       UUID REFERENCES admissions.schools (id) ON DELETE SET NULL,
    current_class_id        UUID REFERENCES admissions.classes (id) ON DELETE SET NULL,
    address                 TEXT,
    status                  VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT students_gender_check
        CHECK (gender IS NULL OR gender IN ('female', 'male', 'other', 'unspecified')),
    CONSTRAINT students_status_check
        CHECK (status IN ('active', 'inactive', 'graduated', 'archived')),
    CONSTRAINT students_national_id_pair_check
        CHECK (
            (national_id_ciphertext IS NULL AND national_id_lookup_hash IS NULL)
            OR
            (national_id_ciphertext IS NOT NULL AND national_id_lookup_hash IS NOT NULL)
        ),
    CONSTRAINT students_code_not_blank CHECK (BTRIM(student_code) <> ''),
    CONSTRAINT students_name_not_blank
        CHECK (BTRIM(first_name) <> '' AND BTRIM(last_name) <> '')
);

CREATE INDEX IF NOT EXISTS students_name_idx
    ON admissions.students (last_name, first_name);
CREATE INDEX IF NOT EXISTS students_current_school_idx
    ON admissions.students (current_school_id);
CREATE INDEX IF NOT EXISTS students_current_class_idx
    ON admissions.students (current_class_id)
    WHERE current_class_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS admissions.guardians (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id      UUID UNIQUE,
    full_name       VARCHAR(250) NOT NULL,
    phone           VARCHAR(40),
    email           VARCHAR(320),
    id_number       VARCHAR(50),
    occupation      VARCHAR(100),
    address         TEXT,
    relationship    VARCHAR(30) NOT NULL DEFAULT 'guardian',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT guardians_name_not_blank CHECK (BTRIM(full_name) <> ''),
    CONSTRAINT guardians_relationship_check
        CHECK (relationship IN ('mother', 'father', 'guardian', 'other'))
);

CREATE TABLE IF NOT EXISTS admissions.student_guardians (
    student_id      UUID NOT NULL REFERENCES admissions.students (id) ON DELETE CASCADE,
    guardian_id     UUID NOT NULL REFERENCES admissions.guardians (id) ON DELETE CASCADE,
    is_primary      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (student_id, guardian_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS student_guardians_one_primary_uidx
    ON admissions.student_guardians (student_id)
    WHERE is_primary = TRUE;
CREATE INDEX IF NOT EXISTS student_guardians_guardian_idx
    ON admissions.student_guardians (guardian_id);
CREATE INDEX IF NOT EXISTS student_guardians_student_idx
    ON admissions.student_guardians (student_id);

CREATE TABLE IF NOT EXISTS admissions.entrance_exams (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    academic_year_id UUID NOT NULL
                    REFERENCES admissions.academic_years (id) ON DELETE RESTRICT,
    exam_code       VARCHAR(50) NOT NULL UNIQUE,
    exam_name       VARCHAR(250) NOT NULL,
    application_opens_at TIMESTAMPTZ,
    application_closes_at TIMESTAMPTZ,
    exam_date       DATE,
    status          VARCHAR(20) NOT NULL DEFAULT 'draft',
    created_by_account_id UUID,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT entrance_exams_status_check
        CHECK (status IN ('draft', 'published', 'open', 'closed', 'completed', 'cancelled')),
    CONSTRAINT entrance_exams_application_dates_check
        CHECK (
            application_closes_at IS NULL
            OR application_opens_at IS NULL
            OR application_closes_at > application_opens_at
        ),
    CONSTRAINT entrance_exams_code_not_blank CHECK (BTRIM(exam_code) <> ''),
    CONSTRAINT entrance_exams_name_not_blank CHECK (BTRIM(exam_name) <> '')
);

CREATE INDEX IF NOT EXISTS entrance_exams_year_status_idx
    ON admissions.entrance_exams (academic_year_id, status);

CREATE TABLE IF NOT EXISTS admissions.department_quotas (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    exam_id         UUID NOT NULL REFERENCES admissions.entrance_exams (id) ON DELETE CASCADE,
    department_id   UUID NOT NULL REFERENCES admissions.departments (id) ON DELETE RESTRICT,
    program_code    VARCHAR(50) NOT NULL,
    program_name    VARCHAR(200) NOT NULL,
    allocated_seats INTEGER NOT NULL,
    used_seats      INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT department_quotas_unique UNIQUE (exam_id, department_id, program_code),
    CONSTRAINT department_quotas_seats_check
        CHECK (allocated_seats >= 0 AND used_seats >= 0 AND used_seats <= allocated_seats)
);

CREATE TABLE IF NOT EXISTS admissions.school_quotas (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    exam_id         UUID NOT NULL REFERENCES admissions.entrance_exams (id) ON DELETE CASCADE,
    school_id       UUID NOT NULL REFERENCES admissions.schools (id) ON DELETE RESTRICT,
    program_code    VARCHAR(50) NOT NULL,
    program_name    VARCHAR(200) NOT NULL,
    allocated_seats INTEGER NOT NULL,
    used_seats      INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT school_quotas_unique UNIQUE (exam_id, school_id, program_code),
    CONSTRAINT school_quotas_seats_check
        CHECK (allocated_seats >= 0 AND used_seats >= 0 AND used_seats <= allocated_seats)
);

CREATE INDEX IF NOT EXISTS department_quotas_exam_idx
    ON admissions.department_quotas (exam_id, department_id);
CREATE INDEX IF NOT EXISTS school_quotas_exam_idx
    ON admissions.school_quotas (exam_id, school_id);

CREATE TABLE IF NOT EXISTS admissions.applications (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_no          VARCHAR(60) NOT NULL UNIQUE,
    exam_id                 UUID NOT NULL REFERENCES admissions.entrance_exams (id) ON DELETE RESTRICT,
    student_id              UUID NOT NULL REFERENCES admissions.students (id) ON DELETE RESTRICT,
    submitted_by_account_id UUID,
    status                  VARCHAR(24) NOT NULL DEFAULT 'draft',
    current_school_name     VARCHAR(250),
    submitted_at            TIMESTAMPTZ,
    reviewed_by_account_id  UUID,
    reviewed_at             TIMESTAMPTZ,
    review_note             TEXT,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT applications_exam_student_unique UNIQUE (exam_id, student_id),
    CONSTRAINT applications_status_check
        CHECK (status IN (
            'draft', 'submitted', 'under_review', 'needs_correction',
            'approved', 'rejected', 'withdrawn'
        )),
    CONSTRAINT applications_review_fields_check
        CHECK (reviewed_at IS NULL OR reviewed_by_account_id IS NOT NULL),
    CONSTRAINT applications_no_not_blank CHECK (BTRIM(application_no) <> '')
);

CREATE INDEX IF NOT EXISTS applications_exam_status_idx
    ON admissions.applications (exam_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS applications_student_created_idx
    ON admissions.applications (student_id, created_at DESC);
CREATE INDEX IF NOT EXISTS applications_submitted_by_idx
    ON admissions.applications (submitted_by_account_id, created_at DESC)
    WHERE submitted_by_account_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS admissions.application_choices (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id  UUID NOT NULL
                    REFERENCES admissions.applications (id) ON DELETE CASCADE,
    choice_number   SMALLINT NOT NULL,
    school_id       UUID NOT NULL REFERENCES admissions.schools (id) ON DELETE RESTRICT,
    program_code    VARCHAR(50),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT application_choices_number_check CHECK (choice_number > 0),
    CONSTRAINT application_choices_number_unique UNIQUE (application_id, choice_number),
    CONSTRAINT application_choices_school_unique UNIQUE (application_id, school_id)
);

CREATE INDEX IF NOT EXISTS application_choices_school_idx
    ON admissions.application_choices (school_id);

CREATE TABLE IF NOT EXISTS admissions.application_documents (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id  UUID NOT NULL
                    REFERENCES admissions.applications (id) ON DELETE CASCADE,
    document_type   VARCHAR(60) NOT NULL,
    object_key      TEXT NOT NULL,
    original_name   TEXT NOT NULL,
    content_type    VARCHAR(150),
    file_size_bytes BIGINT,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    checked_by_account_id UUID,
    checked_at      TIMESTAMPTZ,
    check_note      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT application_documents_status_check
        CHECK (status IN ('pending', 'accepted', 'rejected')),
    CONSTRAINT application_documents_size_check
        CHECK (file_size_bytes IS NULL OR file_size_bytes >= 0),
    CONSTRAINT application_documents_key_not_blank CHECK (BTRIM(object_key) <> ''),
    CONSTRAINT application_documents_name_not_blank CHECK (BTRIM(original_name) <> '')
);

CREATE INDEX IF NOT EXISTS application_documents_application_idx
    ON admissions.application_documents (application_id, status);

CREATE TABLE IF NOT EXISTS admissions.application_status_history (
    id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    application_id      UUID NOT NULL
                        REFERENCES admissions.applications (id) ON DELETE CASCADE,
    from_status         VARCHAR(24),
    to_status           VARCHAR(24) NOT NULL,
    changed_by_account_id UUID,
    note                TEXT,
    changed_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT application_history_to_status_check
        CHECK (to_status IN (
            'draft', 'submitted', 'under_review', 'needs_correction',
            'approved', 'rejected', 'withdrawn'
        )),
    CONSTRAINT application_history_from_status_check
        CHECK (
            from_status IS NULL
            OR from_status IN (
                'draft', 'submitted', 'under_review', 'needs_correction',
                'approved', 'rejected', 'withdrawn'
            )
        )
);

CREATE INDEX IF NOT EXISTS application_status_history_timeline_idx
    ON admissions.application_status_history (application_id, changed_at DESC);

CREATE TABLE IF NOT EXISTS admissions.admission_results (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id      UUID NOT NULL UNIQUE
                        REFERENCES admissions.applications (id) ON DELETE CASCADE,
    result_code         VARCHAR(20) NOT NULL,
    score               NUMERIC(7, 2),
    priority_score      NUMERIC(7, 2),
    total_score         NUMERIC(7, 2),
    admission_method    VARCHAR(60),
    priority_category   VARCHAR(60),
    admitted_school_id  UUID REFERENCES admissions.schools (id) ON DELETE RESTRICT,
    admitted_program_code VARCHAR(50),
    admitted_class_id   UUID REFERENCES admissions.classes (id) ON DELETE SET NULL,
    published_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT admission_results_code_check
        CHECK (result_code IN ('pending', 'admitted', 'waitlisted', 'not_admitted')),
    CONSTRAINT admission_results_score_check CHECK (score IS NULL OR score >= 0),
    CONSTRAINT admission_results_priority_score_check CHECK (priority_score IS NULL OR priority_score >= 0),
    CONSTRAINT admission_results_total_score_check CHECK (total_score IS NULL OR total_score >= 0),
    CONSTRAINT admission_results_admitted_school_check
        CHECK (result_code <> 'admitted' OR admitted_school_id IS NOT NULL),
    CONSTRAINT admission_results_method_check
        CHECK (admission_method IS NULL OR admission_method IN (
            'xet_tuyen_thang', 'xet_hoc_ba', 'thi_tuyen_sinh', 'xet_ket_hop', 'khac'
        )),
    CONSTRAINT admission_results_priority_check
        CHECK (priority_category IS NULL OR priority_category IN (
            'doi_tuong_uu_tien', 'doi_tuong_khuyen_khich', 'khong_uu_tien'
        ))
);

CREATE INDEX IF NOT EXISTS admission_results_school_idx
    ON admissions.admission_results (admitted_school_id, result_code);
CREATE INDEX IF NOT EXISTS admission_results_class_idx
    ON admissions.admission_results (admitted_class_id)
    WHERE admitted_class_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS admission_results_method_idx
    ON admissions.admission_results (admission_method)
    WHERE admission_method IS NOT NULL;

CREATE TABLE IF NOT EXISTS admissions.class_students (
    class_id        UUID NOT NULL REFERENCES admissions.classes (id) ON DELETE CASCADE,
    student_id      UUID NOT NULL REFERENCES admissions.students (id) ON DELETE CASCADE,
    enrolled_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (class_id, student_id)
);

CREATE INDEX IF NOT EXISTS class_students_student_idx
    ON admissions.class_students (student_id);

CREATE TABLE IF NOT EXISTS admissions.inspections (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id               UUID NOT NULL REFERENCES admissions.schools (id) ON DELETE RESTRICT,
    exam_id                 UUID REFERENCES admissions.entrance_exams (id) ON DELETE SET NULL,
    inspector_account_id    UUID,
    inspection_type         VARCHAR(60) NOT NULL,
    scheduled_at            TIMESTAMPTZ,
    completed_at            TIMESTAMPTZ,
    status                  VARCHAR(20) NOT NULL DEFAULT 'planned',
    findings                TEXT,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT inspections_status_check
        CHECK (status IN ('planned', 'in_progress', 'completed', 'cancelled')),
    CONSTRAINT inspections_dates_check
        CHECK (completed_at IS NULL OR scheduled_at IS NULL OR completed_at >= scheduled_at)
);

CREATE INDEX IF NOT EXISTS inspections_school_status_idx
    ON admissions.inspections (school_id, status, scheduled_at);

CREATE TABLE IF NOT EXISTS admissions.announcements (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title               VARCHAR(250) NOT NULL,
    body                TEXT NOT NULL,
    target_type         VARCHAR(20) NOT NULL DEFAULT 'all',
    target_id           UUID,
    author_account_id   UUID,
    published_at        TIMESTAMPTZ,
    expires_at          TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT announcements_target_check
        CHECK (target_type IN ('all', 'department', 'district', 'school')),
    CONSTRAINT announcements_expiry_check
        CHECK (expires_at IS NULL OR published_at IS NULL OR expires_at > published_at),
    CONSTRAINT announcements_target_id_check
        CHECK ((target_type = 'all' AND target_id IS NULL) OR
               (target_type <> 'all' AND target_id IS NOT NULL)),
    CONSTRAINT announcements_title_not_blank CHECK (BTRIM(title) <> '')
);

CREATE INDEX IF NOT EXISTS announcements_published_idx
    ON admissions.announcements (published_at DESC)
    WHERE published_at IS NOT NULL;

CREATE TABLE IF NOT EXISTS admissions.notifications (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    recipient_account_id UUID NOT NULL,
    recipient_role      VARCHAR(30) NOT NULL,
    title               VARCHAR(250) NOT NULL,
    body                TEXT NOT NULL,
    notification_type   VARCHAR(50) NOT NULL,
    related_entity_type VARCHAR(100),
    related_entity_id   UUID,
    read_at             TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT notifications_title_not_blank CHECK (BTRIM(title) <> ''),
    CONSTRAINT notifications_recipient_role_check
        CHECK (recipient_role IN ('student', 'parent', 'teacher', 'school_admin', 'district_admin', 'department_admin', 'province_admin'))
);

CREATE INDEX IF NOT EXISTS notifications_recipient_unread_idx
    ON admissions.notifications (recipient_account_id, created_at DESC)
    WHERE read_at IS NULL;
CREATE INDEX IF NOT EXISTS notifications_recipient_role_idx
    ON admissions.notifications (recipient_account_id, recipient_role, created_at DESC);

CREATE TABLE IF NOT EXISTS admissions.report_runs (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_type         VARCHAR(100) NOT NULL,
    requested_by_account_id UUID,
    parameters          JSONB NOT NULL DEFAULT '{}'::JSONB,
    status              VARCHAR(20) NOT NULL DEFAULT 'queued',
    result_object_key   TEXT,
    error_message       TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at        TIMESTAMPTZ,
    CONSTRAINT report_runs_status_check
        CHECK (status IN ('queued', 'running', 'completed', 'failed')),
    CONSTRAINT report_runs_completion_check
        CHECK (completed_at IS NULL OR completed_at >= created_at)
);

CREATE INDEX IF NOT EXISTS report_runs_requester_created_idx
    ON admissions.report_runs (requested_by_account_id, created_at DESC);

CREATE TABLE IF NOT EXISTS admissions.system_settings (
    setting_key     VARCHAR(120) PRIMARY KEY,
    setting_value   JSONB NOT NULL,
    description     TEXT,
    updated_by_account_id UUID,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT system_settings_key_not_blank CHECK (BTRIM(setting_key) <> '')
);

-- Events are copied to the central outbox by a worker; keep local business writes
-- and this outbox insert in the same transaction.
CREATE TABLE IF NOT EXISTS admissions.sync_outbox (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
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
    CONSTRAINT province_sync_outbox_status_check
        CHECK (status IN ('pending', 'processing', 'delivered', 'failed')),
    CONSTRAINT province_sync_outbox_attempts_check CHECK (attempts >= 0),
    CONSTRAINT province_sync_outbox_event_not_blank CHECK (BTRIM(event_type) <> '')
);

CREATE INDEX IF NOT EXISTS province_sync_outbox_pending_idx
    ON admissions.sync_outbox (available_at, created_at)
    WHERE status IN ('pending', 'failed');

CREATE TABLE IF NOT EXISTS admissions.audit_logs (
    id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    actor_account_id    UUID,
    action              VARCHAR(120) NOT NULL,
    entity_type         VARCHAR(100),
    entity_id           TEXT,
    request_id          UUID,
    ip_address          INET,
    details             JSONB NOT NULL DEFAULT '{}'::JSONB,
    CONSTRAINT province_audit_action_not_blank CHECK (BTRIM(action) <> '')
);

CREATE INDEX IF NOT EXISTS province_audit_logs_occurred_at_idx
    ON admissions.audit_logs (occurred_at DESC);
CREATE INDEX IF NOT EXISTS province_audit_logs_entity_idx
    ON admissions.audit_logs (entity_type, entity_id);
