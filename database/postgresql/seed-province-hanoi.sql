-- Fictional development data for Hanoi_testdb.
-- Run after province-template.sql and seed-central.sql.
-- This file contains no national ID numbers or login credentials.

BEGIN;

INSERT INTO admissions.departments (id, department_code, department_name)
VALUES (
    '10000000-0000-4000-8000-000000000001',
    'HN-EDU', 'Sở Giáo dục và Đào tạo Hà Nội (mẫu)'
)
ON CONFLICT (department_code) DO NOTHING;

INSERT INTO admissions.districts (id, district_code, district_name)
VALUES (
    '10000000-0000-4000-8000-000000000002',
    'HN-BA-DINH', 'Quận Ba Đình (mẫu)'
)
ON CONFLICT (district_code) DO NOTHING;

INSERT INTO admissions.academic_years (
    id, year_code, display_name, starts_on, ends_on, is_current
)
VALUES (
    '11000000-0000-4000-8000-000000000001',
    '2026-2027', 'Năm học 2026-2027',
    DATE '2026-09-01', DATE '2027-08-31', TRUE
)
ON CONFLICT (year_code) DO NOTHING;

INSERT INTO admissions.schools (
    id, district_id, school_code, school_name, school_type, address
)
VALUES
    (
        '10000000-0000-4000-8000-000000000003',
        '10000000-0000-4000-8000-000000000002',
        'HN-SCH-001', 'Trường THCS Ba Đình (mẫu)', 'lower_secondary',
        'Địa chỉ dữ liệu mẫu, Ba Đình, Hà Nội'
    ),
    (
        '10000000-0000-4000-8000-000000000004',
        '10000000-0000-4000-8000-000000000002',
        'HN-SCH-002', 'Trường THPT Ba Đình (mẫu)', 'upper_secondary',
        'Địa chỉ dữ liệu mẫu, Ba Đình, Hà Nội'
    )
ON CONFLICT (school_code) DO NOTHING;

-- Seed account IDs match disabled placeholder accounts in the central database.
INSERT INTO admissions.local_account_assignments (
    account_id, role_code, department_id, is_active
)
VALUES (
    '20000000-0000-4000-8000-000000000003',
    'department_admin', '10000000-0000-4000-8000-000000000001', FALSE
)
ON CONFLICT DO NOTHING;

INSERT INTO admissions.local_account_assignments (
    account_id, role_code, district_id, is_active
)
VALUES (
    '20000000-0000-4000-8000-000000000004',
    'district_admin', '10000000-0000-4000-8000-000000000002', FALSE
)
ON CONFLICT DO NOTHING;

INSERT INTO admissions.local_account_assignments (
    account_id, role_code, district_id, is_active
)
VALUES (
    '30000000-0000-4000-8000-000000000007',
    'district_admin', '10000000-0000-4000-8000-000000000002', TRUE
)
ON CONFLICT DO NOTHING;

INSERT INTO admissions.local_account_assignments (
    account_id, role_code, school_id, is_active
)
VALUES
    (
        '20000000-0000-4000-8000-000000000005',
        'school_admin', '10000000-0000-4000-8000-000000000004', FALSE
    ),
    (
        '20000000-0000-4000-8000-000000000006',
        'teacher', '10000000-0000-4000-8000-000000000004', FALSE
    )
ON CONFLICT DO NOTHING;

-- Test account local assignments (match test accounts in seed-central.sql)
UPDATE admissions.local_account_assignments
SET is_active = CASE account_id
        WHEN '20000000-0000-4000-8000-000000000002' THEN FALSE
        ELSE TRUE
    END,
    department_id = NULL,
    district_id = NULL,
    school_id = NULL
WHERE role_code = 'province_admin'
  AND account_id IN (
      '20000000-0000-4000-8000-000000000002',
      '30000000-0000-4000-8000-000000000002'
  );

INSERT INTO admissions.local_account_assignments (
    account_id, role_code, is_active
)
SELECT account_id, 'province_admin', is_active
FROM (VALUES
    ('20000000-0000-4000-8000-000000000002'::UUID, FALSE),
    ('30000000-0000-4000-8000-000000000002'::UUID, TRUE)
) AS seeded_assignments(account_id, is_active)
WHERE NOT EXISTS (
    SELECT 1
    FROM admissions.local_account_assignments existing_assignment
    WHERE existing_assignment.account_id = seeded_assignments.account_id
      AND existing_assignment.role_code = 'province_admin'
);

INSERT INTO admissions.local_account_assignments (
    account_id, role_code, department_id, is_active
)
VALUES (
    '30000000-0000-4000-8000-000000000008',
    'department_admin', '10000000-0000-4000-8000-000000000001', TRUE
)
ON CONFLICT DO NOTHING;

INSERT INTO admissions.local_account_assignments (
    account_id, role_code, school_id, is_active
)
VALUES
    (
        '30000000-0000-4000-8000-000000000003',
        'school_admin', '10000000-0000-4000-8000-000000000004', TRUE
    ),
    (
        '30000000-0000-4000-8000-000000000004',
        'teacher', '10000000-0000-4000-8000-000000000004', TRUE
    ),
    (
        '30000000-0000-4000-8000-000000000005',
        'parent', '10000000-0000-4000-8000-000000000003', TRUE
    ),
    (
        '30000000-0000-4000-8000-000000000006',
        'student', '10000000-0000-4000-8000-000000000003', TRUE
    )
ON CONFLICT DO NOTHING;

INSERT INTO admissions.students (
    id, account_id, student_code, first_name, last_name, date_of_birth,
    gender, current_school_id, address
)
VALUES
    (
        '30000000-0000-4000-8000-000000000001',
        '20000000-0000-4000-8000-000000000008',
        'HN-2026-0001', 'An', 'Nguyễn', DATE '2012-04-15',
        'female', '10000000-0000-4000-8000-000000000003',
        'Địa chỉ dữ liệu mẫu, Ba Đình, Hà Nội'
    ),
    (
        '30000000-0000-4000-8000-000000000002',
        NULL,
        'HN-2026-0002', 'Bình', 'Trần', DATE '2012-09-22',
        'male', '10000000-0000-4000-8000-000000000003',
        'Địa chỉ dữ liệu mẫu, Ba Đình, Hà Nội'
    ),
    -- Test student linked to test_student account
    (
        '40000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000006',
        'HN-2026-TEST1', 'Test', 'Student', DATE '2012-01-15',
        'male', '10000000-0000-4000-8000-000000000003',
        'Địa chỉ test, Ba Đình, Hà Nội'
    )
ON CONFLICT DO NOTHING;

INSERT INTO admissions.guardians (id, account_id, full_name, phone, email)
VALUES (
    '40000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000007',
    'Mai Lê (phụ huynh mẫu)', '0900000000', 'parent@example.invalid'
)
ON CONFLICT DO NOTHING;

-- Test guardian linked to test_parent account
INSERT INTO admissions.guardians (
    id, account_id, full_name, phone, email, id_number, occupation, address, relationship
)
VALUES (
    '50000000-0000-4000-8000-000000000001',
    '30000000-0000-4000-8000-000000000005',
    'Test Parent Guardian', '0900000001', 'test-parent@example.com',
    '001234567890', 'Engineer', 'Địa chỉ test, Ba Đình, Hà Nội', 'father'
)
ON CONFLICT DO NOTHING;

INSERT INTO admissions.student_guardians (
    student_id, guardian_id, is_primary
)
VALUES
    (
        '30000000-0000-4000-8000-000000000001',
        '40000000-0000-4000-8000-000000000001', TRUE
    ),
    (
        '30000000-0000-4000-8000-000000000002',
        '40000000-0000-4000-8000-000000000001', TRUE
    ),
    -- Link test guardian to test student
    (
        '40000000-0000-4000-8000-000000000001',
        '50000000-0000-4000-8000-000000000001', TRUE
    )
ON CONFLICT (student_id, guardian_id) DO NOTHING;

INSERT INTO admissions.entrance_exams (
    id, academic_year_id, exam_code, exam_name, application_opens_at,
    application_closes_at, exam_date, status, created_by_account_id
)
VALUES (
    '50000000-0000-4000-8000-000000000001',
    '11000000-0000-4000-8000-000000000001',
    'HN-THPT-2027', 'Kỳ thi tuyển sinh lớp 10 Hà Nội (dữ liệu mẫu)',
    TIMESTAMPTZ '2026-11-01 00:00:00+07',
    TIMESTAMPTZ '2027-03-31 23:59:59+07',
    DATE '2027-06-05', 'open',
    '20000000-0000-4000-8000-000000000002'
)
ON CONFLICT (exam_code) DO NOTHING;

INSERT INTO admissions.department_quotas (
    exam_id, department_id, program_code, program_name, allocated_seats
)
VALUES (
    '50000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000001',
    'GRADE-10', 'Tuyển sinh lớp 10', 120
)
ON CONFLICT (exam_id, department_id, program_code) DO NOTHING;

INSERT INTO admissions.school_quotas (
    exam_id, school_id, program_code, program_name, allocated_seats
)
VALUES (
    '50000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000004',
    'GRADE-10', 'Tuyển sinh lớp 10', 50
)
ON CONFLICT (exam_id, school_id, program_code) DO NOTHING;

INSERT INTO admissions.applications (
    id, application_no, exam_id, student_id, submitted_by_account_id,
    status, submitted_at, reviewed_by_account_id, reviewed_at, review_note
)
VALUES
    (
        '60000000-0000-4000-8000-000000000001',
        'HN-APP-2027-0001',
        '50000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000001',
        '20000000-0000-4000-8000-000000000007',
        'submitted', TIMESTAMPTZ '2026-11-20 09:00:00+07', NULL, NULL, NULL
    ),
    (
        '60000000-0000-4000-8000-000000000002',
        'HN-APP-2027-0002',
        '50000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000002',
        '20000000-0000-4000-8000-000000000007',
        'under_review', TIMESTAMPTZ '2026-11-21 10:00:00+07',
        '20000000-0000-4000-8000-000000000003',
        TIMESTAMPTZ '2026-11-22 11:00:00+07',
        'Hồ sơ mẫu đang được kiểm tra'
    )
ON CONFLICT DO NOTHING;

INSERT INTO admissions.application_choices (
    id, application_id, choice_number, school_id, program_code
)
VALUES
    (
        '70000000-0000-4000-8000-000000000001',
        '60000000-0000-4000-8000-000000000001',
        1, '10000000-0000-4000-8000-000000000004', 'GRADE-10'
    ),
    (
        '70000000-0000-4000-8000-000000000002',
        '60000000-0000-4000-8000-000000000002',
        1, '10000000-0000-4000-8000-000000000004', 'GRADE-10'
    )
ON CONFLICT DO NOTHING;

INSERT INTO admissions.application_status_history (
    application_id, from_status, to_status, changed_by_account_id, note, changed_at
)
SELECT
    seed.application_id,
    seed.from_status,
    seed.to_status,
    seed.changed_by_account_id,
    seed.note,
    seed.changed_at
FROM (VALUES
    (
        '60000000-0000-4000-8000-000000000001'::UUID,
        NULL::VARCHAR(24), 'submitted'::VARCHAR(24),
        '20000000-0000-4000-8000-000000000007'::UUID,
        'Phụ huynh gửi hồ sơ mẫu', TIMESTAMPTZ '2026-11-20 09:00:00+07'
    ),
    (
        '60000000-0000-4000-8000-000000000002'::UUID,
        NULL::VARCHAR(24), 'submitted'::VARCHAR(24),
        '20000000-0000-4000-8000-000000000007'::UUID,
        'Phụ huynh gửi hồ sơ mẫu', TIMESTAMPTZ '2026-11-21 10:00:00+07'
    ),
    (
        '60000000-0000-4000-8000-000000000002'::UUID,
        'submitted'::VARCHAR(24), 'under_review'::VARCHAR(24),
        '20000000-0000-4000-8000-000000000003'::UUID,
        'Bắt đầu kiểm tra hồ sơ mẫu', TIMESTAMPTZ '2026-11-22 11:00:00+07'
    )
) AS seed(application_id, from_status, to_status, changed_by_account_id, note, changed_at)
WHERE NOT EXISTS (
    SELECT 1
    FROM admissions.application_status_history AS existing
    WHERE existing.application_id = seed.application_id
      AND existing.to_status = seed.to_status
      AND existing.changed_at = seed.changed_at
      AND existing.changed_by_account_id IS NOT DISTINCT FROM seed.changed_by_account_id
);

INSERT INTO admissions.admission_results (application_id, result_code)
VALUES
    ('60000000-0000-4000-8000-000000000001', 'pending'),
    ('60000000-0000-4000-8000-000000000002', 'pending')
ON CONFLICT (application_id) DO NOTHING;

INSERT INTO admissions.classes (
    id, school_id, academic_year_id, class_code, class_name, grade_level
)
VALUES (
    '90000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000003',
    '11000000-0000-4000-8000-000000000001',
    '9A', 'Lớp 9A (mẫu)', 9
)
ON CONFLICT (school_id, academic_year_id, class_code) DO NOTHING;

INSERT INTO admissions.class_students (class_id, student_id)
VALUES
    (
        '90000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000001'
    ),
    (
        '90000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000002'
    )
ON CONFLICT (class_id, student_id) DO NOTHING;

INSERT INTO admissions.inspections (
    id, school_id, exam_id, inspector_account_id, inspection_type,
    scheduled_at, status, findings
)
VALUES (
    'a1000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000004',
    '50000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000003',
    'admission_readiness',
    TIMESTAMPTZ '2027-04-15 09:00:00+07',
    'planned', 'Lịch kiểm tra điều kiện tuyển sinh mẫu'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO admissions.announcements (
    id, title, body, target_type, published_at, expires_at, author_account_id
)
VALUES (
    'a2000000-0000-4000-8000-000000000001',
    'Thông báo tuyển sinh lớp 10 (mẫu)',
    'Thông tin minh họa. Không phải thông báo tuyển sinh chính thức.',
    'all', TIMESTAMPTZ '2026-11-25 08:00:00+07',
    TIMESTAMPTZ '2027-06-30 23:59:59+07',
    '20000000-0000-4000-8000-000000000002'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO admissions.notifications (
    id, recipient_account_id, recipient_role, title, body, notification_type,
    related_entity_type, related_entity_id
)
VALUES
    (
        'a3000000-0000-4000-8000-000000000001',
        '20000000-0000-4000-8000-000000000007', 'parent',
        'Đã nhận hồ sơ mẫu',
        'Hồ sơ HN-APP-2027-0001 đã được tiếp nhận.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000001'
    ),
    (
        'a3000000-0000-4000-8000-000000000002',
        '20000000-0000-4000-8000-000000000008', 'student',
        'Thông tin hồ sơ mẫu',
        'Phụ huynh đã nộp hồ sơ tuyển sinh mẫu.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000001'
    )
ON CONFLICT (id) DO NOTHING;

INSERT INTO admissions.system_settings (
    setting_key, setting_value, description, updated_by_account_id
)
VALUES
    (
        'current_academic_year',
        '"2026-2027"'::JSONB,
        'Năm học hiện hành của dữ liệu mẫu',
        '20000000-0000-4000-8000-000000000002'
    ),
    (
        'seed_dataset',
        'true'::JSONB,
        'Đánh dấu cơ sở dữ liệu có dữ liệu minh họa',
        '20000000-0000-4000-8000-000000000002'
    )
ON CONFLICT (setting_key)
DO UPDATE SET
    setting_value = EXCLUDED.setting_value,
    description = EXCLUDED.description,
    updated_by_account_id = EXCLUDED.updated_by_account_id,
    updated_at = NOW();

COMMIT;
