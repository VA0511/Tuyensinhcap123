-- Fictional development data for Hanoi_testdb.
-- Run after province-template.sql and seed-central.sql.
-- This file contains no national ID numbers or login credentials.

BEGIN;

INSERT INTO admissions.departments (id, department_code, department_name)
VALUES (
    '10000000-0000-4000-8000-000000000001',
    'HN-EDU', 'Sở Giáo dục và Đào tạo Hà Nội (mẫu)'
)
ON CONFLICT (department_code) DO UPDATE SET
    department_name = EXCLUDED.department_name,
    is_active = TRUE,
    updated_at = NOW();

INSERT INTO admissions.districts (id, district_code, district_name)
VALUES (
    '10000000-0000-4000-8000-000000000002',
    'HN-BA-DINH', 'Quận Ba Đình (mẫu)'
)
ON CONFLICT (district_code) DO UPDATE SET
    district_name = EXCLUDED.district_name,
    is_active = TRUE,
    updated_at = NOW();

UPDATE admissions.academic_years
SET is_current = FALSE, updated_at = NOW()
WHERE year_code <> '2026-2027' AND is_current = TRUE;

INSERT INTO admissions.academic_years (
    id, year_code, display_name, starts_on, ends_on, is_current
)
VALUES (
    '11000000-0000-4000-8000-000000000001',
    '2026-2027', 'Năm học 2026-2027',
    DATE '2026-09-01', DATE '2027-08-31', TRUE
)
ON CONFLICT (year_code) DO UPDATE SET
    display_name = EXCLUDED.display_name,
    starts_on = EXCLUDED.starts_on,
    ends_on = EXCLUDED.ends_on,
    is_current = EXCLUDED.is_current,
    updated_at = NOW();

INSERT INTO admissions.schools (
    id, district_id, school_code, school_name, school_type, address, contact_email, phone
)
VALUES
    (
        '10000000-0000-4000-8000-000000000003',
        '10000000-0000-4000-8000-000000000002',
        'HN-SCH-001', 'Trường THCS Ba Đình (mẫu)', 'lower_secondary',
        'Địa chỉ dữ liệu mẫu, Ba Đình, Hà Nội',
        'thcs.badinh@example.invalid', '0000000001'
    ),
    (
        '10000000-0000-4000-8000-000000000004',
        '10000000-0000-4000-8000-000000000002',
        'HN-SCH-002', 'Trường THPT Ba Đình (mẫu)', 'upper_secondary',
        'Địa chỉ dữ liệu mẫu, Ba Đình, Hà Nội',
        'thpt.badinh@example.invalid', '0000000002'
    )
ON CONFLICT (school_code) DO UPDATE SET
    district_id = EXCLUDED.district_id,
    school_name = EXCLUDED.school_name,
    school_type = EXCLUDED.school_type,
    address = EXCLUDED.address,
    contact_email = EXCLUDED.contact_email,
    phone = EXCLUDED.phone,
    is_active = TRUE,
    updated_at = NOW();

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

UPDATE admissions.local_account_assignments
SET is_active = TRUE,
    department_id = '10000000-0000-4000-8000-000000000001',
    district_id = NULL,
    school_id = NULL
WHERE account_id = '30000000-0000-4000-8000-000000000008'
  AND role_code = 'department_admin';

UPDATE admissions.local_account_assignments
SET is_active = TRUE,
    department_id = NULL,
    district_id = '10000000-0000-4000-8000-000000000002',
    school_id = NULL
WHERE account_id = '30000000-0000-4000-8000-000000000007'
  AND role_code = 'district_admin';

UPDATE admissions.local_account_assignments
SET is_active = TRUE,
    department_id = NULL,
    district_id = NULL,
    school_id = '10000000-0000-4000-8000-000000000004'
WHERE account_id IN (
    '30000000-0000-4000-8000-000000000003',
    '30000000-0000-4000-8000-000000000004'
)
  AND role_code IN ('school_admin', 'teacher');

UPDATE admissions.local_account_assignments
SET is_active = TRUE,
    department_id = NULL,
    district_id = NULL,
    school_id = '10000000-0000-4000-8000-000000000003'
WHERE account_id IN (
    '30000000-0000-4000-8000-000000000005',
    '30000000-0000-4000-8000-000000000006'
)
  AND role_code IN ('parent', 'student');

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
ON CONFLICT (id) DO UPDATE SET
    account_id = EXCLUDED.account_id,
    student_code = EXCLUDED.student_code,
    first_name = EXCLUDED.first_name,
    last_name = EXCLUDED.last_name,
    date_of_birth = EXCLUDED.date_of_birth,
    gender = EXCLUDED.gender,
    current_school_id = EXCLUDED.current_school_id,
    address = EXCLUDED.address,
    status = 'active',
    updated_at = NOW();

INSERT INTO admissions.guardians (id, account_id, full_name, phone, email)
VALUES (
    '40000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000007',
    'Mai Lê (phụ huynh mẫu)', '0900000000', 'parent@example.invalid'
)
ON CONFLICT (id) DO UPDATE SET
    account_id = EXCLUDED.account_id,
    full_name = EXCLUDED.full_name,
    phone = EXCLUDED.phone,
    email = EXCLUDED.email,
    relationship = EXCLUDED.relationship,
    updated_at = NOW();

-- Test guardian linked to test_parent account
INSERT INTO admissions.guardians (
    id, account_id, full_name, phone, email, id_number, occupation, address, relationship
)
VALUES (
    '50000000-0000-4000-8000-000000000001',
    '30000000-0000-4000-8000-000000000005',
    'Test Parent Guardian', '0000000001', 'test-parent@example.invalid',
    NULL, 'Engineer', 'Địa chỉ test, Ba Đình, Hà Nội', 'father'
)
ON CONFLICT (id) DO UPDATE SET
    account_id = EXCLUDED.account_id,
    full_name = EXCLUDED.full_name,
    phone = EXCLUDED.phone,
    email = EXCLUDED.email,
    id_number = NULL,
    occupation = EXCLUDED.occupation,
    address = EXCLUDED.address,
    relationship = EXCLUDED.relationship,
    updated_at = NOW();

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
    ),
    (
        '30000000-0000-4000-8000-000000000002',
        '50000000-0000-4000-8000-000000000001', FALSE
    )
ON CONFLICT (student_id, guardian_id) DO UPDATE SET
    is_primary = EXCLUDED.is_primary;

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
    '30000000-0000-4000-8000-000000000002'
)
ON CONFLICT (exam_code) DO UPDATE SET
    academic_year_id = EXCLUDED.academic_year_id,
    exam_name = EXCLUDED.exam_name,
    application_opens_at = EXCLUDED.application_opens_at,
    application_closes_at = EXCLUDED.application_closes_at,
    exam_date = EXCLUDED.exam_date,
    status = EXCLUDED.status,
    created_by_account_id = EXCLUDED.created_by_account_id,
    updated_at = NOW();

INSERT INTO admissions.department_quotas (
    exam_id, department_id, program_code, program_name, allocated_seats, used_seats
)
VALUES (
    '50000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000001',
    'GRADE-10', 'Tuyển sinh lớp 10', 120, 1
)
ON CONFLICT (exam_id, department_id, program_code) DO UPDATE SET
    program_name = EXCLUDED.program_name,
    allocated_seats = EXCLUDED.allocated_seats,
    used_seats = EXCLUDED.used_seats,
    updated_at = NOW();

INSERT INTO admissions.school_quotas (
    exam_id, school_id, program_code, program_name, allocated_seats, used_seats
)
VALUES (
    '50000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000004',
    'GRADE-10', 'Tuyển sinh lớp 10', 50, 1
)
ON CONFLICT (exam_id, school_id, program_code) DO UPDATE SET
    program_name = EXCLUDED.program_name,
    allocated_seats = EXCLUDED.allocated_seats,
    used_seats = EXCLUDED.used_seats,
    updated_at = NOW();

INSERT INTO admissions.applications (
    id, application_no, exam_id, student_id, submitted_by_account_id,
    current_school_name, status, submitted_at, reviewed_by_account_id, reviewed_at, review_note
)
VALUES
    (
        '60000000-0000-4000-8000-000000000001',
        'HN-APP-2027-0001',
        '50000000-0000-4000-8000-000000000001',
        '40000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000005',
        'Trường THCS Ba Đình (mẫu)',
        'approved', TIMESTAMPTZ '2026-11-20 09:00:00+07',
        '30000000-0000-4000-8000-000000000003',
        TIMESTAMPTZ '2026-11-22 11:00:00+07',
        'Hồ sơ mẫu đã được duyệt'
    ),
    (
        '60000000-0000-4000-8000-000000000002',
        'HN-APP-2027-0002',
        '50000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000002',
        '30000000-0000-4000-8000-000000000005',
        'Trường THCS Ba Đình (mẫu)',
        'under_review', TIMESTAMPTZ '2026-11-21 10:00:00+07',
        '30000000-0000-4000-8000-000000000003',
        TIMESTAMPTZ '2026-11-23 11:00:00+07',
        'Hồ sơ mẫu đang được kiểm tra'
    )
ON CONFLICT (id) DO UPDATE SET
    application_no = EXCLUDED.application_no,
    exam_id = EXCLUDED.exam_id,
    student_id = EXCLUDED.student_id,
    submitted_by_account_id = EXCLUDED.submitted_by_account_id,
    current_school_name = EXCLUDED.current_school_name,
    status = EXCLUDED.status,
    submitted_at = EXCLUDED.submitted_at,
    reviewed_by_account_id = EXCLUDED.reviewed_by_account_id,
    reviewed_at = EXCLUDED.reviewed_at,
    review_note = EXCLUDED.review_note,
    updated_at = NOW();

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
ON CONFLICT (application_id, choice_number) DO UPDATE SET
    school_id = EXCLUDED.school_id,
    program_code = EXCLUDED.program_code;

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
        '30000000-0000-4000-8000-000000000005'::UUID,
        'Phụ huynh gửi hồ sơ mẫu', TIMESTAMPTZ '2026-11-20 09:00:00+07'
    ),
    (
        '60000000-0000-4000-8000-000000000002'::UUID,
        NULL::VARCHAR(24), 'submitted'::VARCHAR(24),
        '30000000-0000-4000-8000-000000000005'::UUID,
        'Phụ huynh gửi hồ sơ mẫu', TIMESTAMPTZ '2026-11-21 10:00:00+07'
    ),
    (
        '60000000-0000-4000-8000-000000000002'::UUID,
        'submitted'::VARCHAR(24), 'under_review'::VARCHAR(24),
        '30000000-0000-4000-8000-000000000003'::UUID,
        'Bắt đầu kiểm tra hồ sơ mẫu', TIMESTAMPTZ '2026-11-23 11:00:00+07'
    ),
    (
        '60000000-0000-4000-8000-000000000001'::UUID,
        'submitted'::VARCHAR(24), 'under_review'::VARCHAR(24),
        '30000000-0000-4000-8000-000000000003'::UUID,
        'Bắt đầu kiểm tra hồ sơ mẫu', TIMESTAMPTZ '2026-11-21 09:00:00+07'
    ),
    (
        '60000000-0000-4000-8000-000000000001'::UUID,
        'under_review'::VARCHAR(24), 'approved'::VARCHAR(24),
        '30000000-0000-4000-8000-000000000003'::UUID,
        'Hồ sơ mẫu đã được duyệt', TIMESTAMPTZ '2026-11-22 11:00:00+07'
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

INSERT INTO admissions.admission_results (
    application_id, result_code, score, priority_score, total_score,
    admission_method, priority_category, admitted_school_id,
    admitted_program_code, published_at
)
VALUES
    (
        '60000000-0000-4000-8000-000000000001', 'admitted', 8.50, 0.50, 9.00,
        'thi_tuyen_sinh', 'doi_tuong_khuyen_khich',
        '10000000-0000-4000-8000-000000000004', 'GRADE-10',
        TIMESTAMPTZ '2026-11-25 08:00:00+07'
    ),
    ('60000000-0000-4000-8000-000000000002', 'pending', NULL, NULL, NULL,
     NULL, NULL, NULL, NULL, NULL)
ON CONFLICT (application_id) DO UPDATE SET
    result_code = EXCLUDED.result_code,
    score = EXCLUDED.score,
    priority_score = EXCLUDED.priority_score,
    total_score = EXCLUDED.total_score,
    admission_method = EXCLUDED.admission_method,
    priority_category = EXCLUDED.priority_category,
    admitted_school_id = EXCLUDED.admitted_school_id,
    admitted_program_code = EXCLUDED.admitted_program_code,
    published_at = EXCLUDED.published_at,
    updated_at = NOW();

INSERT INTO admissions.classes (
    id, school_id, academic_year_id, class_code, class_name, grade_level
)
VALUES (
    '90000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000003',
    '11000000-0000-4000-8000-000000000001',
    '9A', 'Lớp 9A (mẫu)', 9
)
ON CONFLICT (school_id, academic_year_id, class_code) DO UPDATE SET
    class_name = EXCLUDED.class_name,
    grade_level = EXCLUDED.grade_level,
    updated_at = NOW();

INSERT INTO admissions.classes (
    id, school_id, academic_year_id, class_code, class_name, grade_level
)
VALUES (
    '90000000-0000-4000-8000-000000000002',
    '10000000-0000-4000-8000-000000000004',
    '11000000-0000-4000-8000-000000000001',
    '10A', 'Lớp 10A (mẫu)', 10
)
ON CONFLICT (school_id, academic_year_id, class_code) DO UPDATE SET
    class_name = EXCLUDED.class_name,
    grade_level = EXCLUDED.grade_level,
    updated_at = NOW();

UPDATE admissions.students
SET current_class_id = '90000000-0000-4000-8000-000000000001',
    updated_at = NOW()
WHERE id = '40000000-0000-4000-8000-000000000001';

INSERT INTO admissions.class_students (class_id, student_id)
VALUES
    (
        '90000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000001'
    ),
    (
        '90000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000002'
    ),
    (
        '90000000-0000-4000-8000-000000000001',
        '40000000-0000-4000-8000-000000000001'
    )
ON CONFLICT (class_id, student_id) DO NOTHING;

UPDATE admissions.application_status_history
SET changed_by_account_id = '30000000-0000-4000-8000-000000000005',
    note = 'Phụ huynh gửi hồ sơ mẫu'
WHERE application_id = '60000000-0000-4000-8000-000000000001'
  AND to_status = 'submitted'
  AND changed_at = TIMESTAMPTZ '2026-11-20 09:00:00+07';

UPDATE admissions.application_status_history
SET changed_by_account_id = '30000000-0000-4000-8000-000000000005',
    note = 'Phụ huynh gửi hồ sơ mẫu'
WHERE application_id = '60000000-0000-4000-8000-000000000002'
  AND to_status = 'submitted'
  AND changed_at = TIMESTAMPTZ '2026-11-21 10:00:00+07';

UPDATE admissions.application_status_history
SET changed_by_account_id = '30000000-0000-4000-8000-000000000003',
    note = 'Bắt đầu kiểm tra hồ sơ mẫu',
    changed_at = TIMESTAMPTZ '2026-11-23 11:00:00+07'
WHERE application_id = '60000000-0000-4000-8000-000000000002'
  AND to_status = 'under_review'
  AND changed_at = TIMESTAMPTZ '2026-11-22 11:00:00+07';

INSERT INTO admissions.inspections (
    id, school_id, exam_id, inspector_account_id, inspection_type,
    scheduled_at, status, findings
)
VALUES (
    'a1000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000004',
    '50000000-0000-4000-8000-000000000001',
    '30000000-0000-4000-8000-000000000008',
    'admission_readiness',
    TIMESTAMPTZ '2027-04-15 09:00:00+07',
    'planned', 'Lịch kiểm tra điều kiện tuyển sinh mẫu'
)
ON CONFLICT (id) DO UPDATE SET
    school_id = EXCLUDED.school_id,
    exam_id = EXCLUDED.exam_id,
    inspector_account_id = EXCLUDED.inspector_account_id,
    inspection_type = EXCLUDED.inspection_type,
    scheduled_at = EXCLUDED.scheduled_at,
    status = EXCLUDED.status,
    findings = EXCLUDED.findings,
    updated_at = NOW();

INSERT INTO admissions.announcements (
    id, title, body, target_type, published_at, expires_at, author_account_id
)
VALUES (
    'a2000000-0000-4000-8000-000000000001',
    'Thông báo tuyển sinh lớp 10 (mẫu)',
    'Thông tin minh họa. Không phải thông báo tuyển sinh chính thức.',
    'all', TIMESTAMPTZ '2026-11-25 08:00:00+07',
    TIMESTAMPTZ '2027-06-30 23:59:59+07',
    '30000000-0000-4000-8000-000000000002'
)
ON CONFLICT (id) DO UPDATE SET
    title = EXCLUDED.title,
    body = EXCLUDED.body,
    target_type = EXCLUDED.target_type,
    target_id = EXCLUDED.target_id,
    published_at = EXCLUDED.published_at,
    expires_at = EXCLUDED.expires_at,
    author_account_id = EXCLUDED.author_account_id,
    updated_at = NOW();

INSERT INTO admissions.announcements (
    id, title, body, target_type, target_id, published_at, expires_at, author_account_id
)
VALUES (
    'a2000000-0000-4000-8000-000000000002',
    'Hướng dẫn hồ sơ nhập học (mẫu)',
    'Thông tin minh họa dành cho tài khoản thử nghiệm của trường.',
    'school', '10000000-0000-4000-8000-000000000004',
    TIMESTAMPTZ '2026-11-26 08:00:00+07',
    TIMESTAMPTZ '2027-06-30 23:59:59+07',
    '30000000-0000-4000-8000-000000000003'
)
ON CONFLICT (id) DO UPDATE SET
    title = EXCLUDED.title,
    body = EXCLUDED.body,
    target_type = EXCLUDED.target_type,
    target_id = EXCLUDED.target_id,
    published_at = EXCLUDED.published_at,
    expires_at = EXCLUDED.expires_at,
    author_account_id = EXCLUDED.author_account_id,
    updated_at = NOW();

INSERT INTO admissions.report_runs (
    id, report_type, requested_by_account_id, parameters, status, completed_at
)
VALUES
    (
        'a4000000-0000-4000-8000-000000000001',
        'admissions_summary', '30000000-0000-4000-8000-000000000002',
        '{"report_name":"Tổng hợp tuyển sinh toàn tỉnh","period":"2026-2027","province_code":"HN"}'::JSONB,
        'completed', NOW()
    ),
    (
        'a4000000-0000-4000-8000-000000000002',
        'district_admissions', '30000000-0000-4000-8000-000000000007',
        '{"report_name":"Tổng hợp tuyển sinh Ba Đình","period":"2026-2027","district_id":"10000000-0000-4000-8000-000000000002"}'::JSONB,
        'completed', NOW()
    ),
    (
        'a4000000-0000-4000-8000-000000000003',
        'department_admissions', '30000000-0000-4000-8000-000000000008',
        '{"report_name":"Tình hình chỉ tiêu lớp 10","period":"2026-2027","department_id":"10000000-0000-4000-8000-000000000001"}'::JSONB,
        'completed', NOW()
    ),
    (
        'a4000000-0000-4000-8000-000000000004',
        'school_admissions', '30000000-0000-4000-8000-000000000003',
        '{"report_name":"Hồ sơ tuyển sinh trường","period":"2026-2027","school_id":"10000000-0000-4000-8000-000000000004","requested_by":"test_school_admin"}'::JSONB,
        'completed', NOW()
    )
ON CONFLICT (id) DO UPDATE SET
    report_type = EXCLUDED.report_type,
    requested_by_account_id = EXCLUDED.requested_by_account_id,
    parameters = EXCLUDED.parameters,
    status = EXCLUDED.status,
    completed_at = EXCLUDED.completed_at;

INSERT INTO admissions.notifications (
    id, recipient_account_id, recipient_role, title, body, notification_type,
    related_entity_type, related_entity_id
)
VALUES
    (
        'a3000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000005', 'parent',
        'Đã nhận hồ sơ mẫu',
        'Hồ sơ HN-APP-2027-0001 đã được tiếp nhận.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000001'
    ),
    (
        'a3000000-0000-4000-8000-000000000002',
        '30000000-0000-4000-8000-000000000006', 'student',
        'Thông tin hồ sơ mẫu',
        'Phụ huynh đã nộp hồ sơ tuyển sinh mẫu.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000001'
    ),
    (
        'a3000000-0000-4000-8000-000000000003',
        '30000000-0000-4000-8000-000000000005', 'parent',
        'Hồ sơ đã được duyệt',
        'Hồ sơ HN-APP-2027-0001 của học sinh đã có kết quả tuyển sinh.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000001'
    ),
    (
        'a3000000-0000-4000-8000-000000000004',
        '30000000-0000-4000-8000-000000000006', 'student',
        'Kết quả tuyển sinh đã công bố',
        'Kết quả hồ sơ HN-APP-2027-0001 đã được công bố.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000001'
    ),
    (
        'a3000000-0000-4000-8000-000000000005',
        '30000000-0000-4000-8000-000000000003', 'school_admin',
        'Có hồ sơ cần theo dõi',
        'Hồ sơ HN-APP-2027-0002 đang chờ rà soát.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000002'
    ),
    (
        'a3000000-0000-4000-8000-000000000006',
        '30000000-0000-4000-8000-000000000004', 'teacher',
        'Cập nhật tuyển sinh',
        'Có hồ sơ tuyển sinh mẫu mới được cập nhật tại trường.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000002'
    ),
    (
        'a3000000-0000-4000-8000-000000000007',
        '30000000-0000-4000-8000-000000000007', 'district_admin',
        'Báo cáo tuyển sinh đã sẵn sàng',
        'Báo cáo dữ liệu mẫu của Quận Ba Đình đã được tạo.',
        'report_ready', 'report',
        'a4000000-0000-4000-8000-000000000002'
    ),
    (
        'a3000000-0000-4000-8000-000000000008',
        '30000000-0000-4000-8000-000000000008', 'department_admin',
        'Lịch kiểm tra điều kiện tuyển sinh',
        'Lịch kiểm tra mẫu đã được cập nhật.',
        'inspection_update', 'inspection',
        'a1000000-0000-4000-8000-000000000001'
    ),
    (
        'a3000000-0000-4000-8000-000000000009',
        '30000000-0000-4000-8000-000000000002', 'province_admin',
        'Dữ liệu tuyển sinh đã cập nhật',
        'Các báo cáo và hồ sơ mẫu đã sẵn sàng để xem.',
        'report_ready', 'report',
        'a4000000-0000-4000-8000-000000000001'
    )
ON CONFLICT (id) DO UPDATE SET
    recipient_account_id = EXCLUDED.recipient_account_id,
    recipient_role = EXCLUDED.recipient_role,
    title = EXCLUDED.title,
    body = EXCLUDED.body,
    notification_type = EXCLUDED.notification_type,
    related_entity_type = EXCLUDED.related_entity_type,
    related_entity_id = EXCLUDED.related_entity_id,
    read_at = NULL;

INSERT INTO admissions.system_settings (
    setting_key, setting_value, description, updated_by_account_id
)
VALUES
    (
        'current_academic_year',
        '"2026-2027"'::JSONB,
        'Năm học hiện hành của dữ liệu mẫu',
        '30000000-0000-4000-8000-000000000002'
    ),
    (
        'seed_dataset',
        'true'::JSONB,
        'Đánh dấu cơ sở dữ liệu có dữ liệu minh họa',
        '30000000-0000-4000-8000-000000000002'
    )
ON CONFLICT (setting_key)
DO UPDATE SET
    setting_value = EXCLUDED.setting_value,
    description = EXCLUDED.description,
    updated_by_account_id = EXCLUDED.updated_by_account_id,
    updated_at = NOW();

COMMIT;
