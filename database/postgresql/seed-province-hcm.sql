-- Fictional development data for HCM_testdb.
-- Run after province-template.sql and seed-central.sql.
-- All people are fictional; no government identifiers or credentials are included.

BEGIN;

DELETE FROM admissions.local_account_assignments
WHERE account_id IN (
    '20000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000002',
    '20000000-0000-4000-8000-000000000003',
    '20000000-0000-4000-8000-000000000004',
    '20000000-0000-4000-8000-000000000005',
    '20000000-0000-4000-8000-000000000006',
    '20000000-0000-4000-8000-000000000007',
    '20000000-0000-4000-8000-000000000008',
    '30000000-0000-4000-8000-000000000001',
    '30000000-0000-4000-8000-000000000002',
    '30000000-0000-4000-8000-000000000003',
    '30000000-0000-4000-8000-000000000004',
    '30000000-0000-4000-8000-000000000005',
    '30000000-0000-4000-8000-000000000006',
    '30000000-0000-4000-8000-000000000007',
    '30000000-0000-4000-8000-000000000008',
    '30000000-0000-4000-8000-000000000009',
    '30000000-0000-4000-8000-000000000010',
    '30000000-0000-4000-8000-000000000011',
    '30000000-0000-4000-8000-000000000012',
    '30000000-0000-4000-8000-000000000013',
    '30000000-0000-4000-8000-000000000014'
);

DELETE FROM admissions.report_runs
WHERE id IN (
    'a4000000-0000-4000-8000-000000000001',
    'a4000000-0000-4000-8000-000000000002',
    'a4000000-0000-4000-8000-000000000003',
    'a4000000-0000-4000-8000-000000000004',
    'a4000000-0000-4000-8000-000000000005',
    'a4000000-0000-4000-8000-000000000006'
);

DELETE FROM admissions.notifications
WHERE id IN (
    'a3000000-0000-4000-8000-000000000007',
    'a3000000-0000-4000-8000-000000000009'
);

DELETE FROM admissions.system_settings
WHERE setting_key = 'seed_dataset';

INSERT INTO admissions.departments (id, department_code, department_name)
VALUES (
    '10000000-0000-4000-8000-000000000001',
    'HCM-EDU', 'Sở Giáo dục và Đào tạo TP. Hồ Chí Minh'
)
ON CONFLICT (department_code) DO UPDATE SET
    department_name = EXCLUDED.department_name,
    is_active = TRUE,
    updated_at = NOW();

INSERT INTO admissions.districts (id, district_code, district_name)
VALUES (
    '10000000-0000-4000-8000-000000000002',
    'HCM-Q1', 'Quận 1'
)
ON CONFLICT (district_code) DO UPDATE SET
    district_name = EXCLUDED.district_name,
    is_active = TRUE,
    updated_at = NOW();

INSERT INTO admissions.districts (id, district_code, district_name)
VALUES (
    '10000000-0000-4000-8000-000000000005',
    'HCM-BINH-THANH', 'Quận Bình Thạnh'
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
        'HCM-SCH-001', 'Trường THCS Nguyễn Du', 'lower_secondary',
        'Quận 1, TP. Hồ Chí Minh', NULL, NULL
    ),
    (
        '10000000-0000-4000-8000-000000000004',
        '10000000-0000-4000-8000-000000000002',
        'HCM-SCH-002', 'Trường THPT Bùi Thị Xuân', 'upper_secondary',
        'Quận 1, TP. Hồ Chí Minh', NULL, NULL
    ),
    (
        '10000000-0000-4000-8000-000000000006',
        '10000000-0000-4000-8000-000000000005',
        'HCM-SCH-003', 'Trường THCS Lê Văn Tám', 'lower_secondary',
        'Quận Bình Thạnh, TP. Hồ Chí Minh', NULL, NULL
    ),
    (
        '10000000-0000-4000-8000-000000000007',
        '10000000-0000-4000-8000-000000000005',
        'HCM-SCH-004', 'Trường THPT Gia Định', 'upper_secondary',
        'Quận Bình Thạnh, TP. Hồ Chí Minh', NULL, NULL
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

INSERT INTO admissions.local_account_assignments (
    account_id, role_code, district_id, is_active
)
VALUES (
    '30000000-0000-4000-8000-000000000014',
    'district_admin', '10000000-0000-4000-8000-000000000002', TRUE
)
ON CONFLICT DO NOTHING;

-- Active development accounts are assigned to the matching provincial units.
UPDATE admissions.local_account_assignments
SET is_active = TRUE,
    department_id = NULL,
    district_id = NULL,
    school_id = NULL
WHERE role_code = 'province_admin'
  AND account_id = '30000000-0000-4000-8000-000000000009';

INSERT INTO admissions.local_account_assignments (
    account_id, role_code, is_active
)
SELECT account_id, 'province_admin', is_active
FROM (VALUES
    ('30000000-0000-4000-8000-000000000009'::UUID, TRUE)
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
        '30000000-0000-4000-8000-000000000010',
        'school_admin', '10000000-0000-4000-8000-000000000004', TRUE
    ),
    (
        '30000000-0000-4000-8000-000000000011',
        'teacher', '10000000-0000-4000-8000-000000000004', TRUE
    ),
    (
        '30000000-0000-4000-8000-000000000012',
        'parent', '10000000-0000-4000-8000-000000000003', TRUE
    ),
    (
        '30000000-0000-4000-8000-000000000013',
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
WHERE account_id = '30000000-0000-4000-8000-000000000014'
  AND role_code = 'district_admin';

UPDATE admissions.local_account_assignments
SET is_active = TRUE,
    department_id = NULL,
    district_id = NULL,
    school_id = '10000000-0000-4000-8000-000000000004'
WHERE account_id IN (
    '30000000-0000-4000-8000-000000000010',
    '30000000-0000-4000-8000-000000000011'
)
  AND role_code IN ('school_admin', 'teacher');

UPDATE admissions.local_account_assignments
SET is_active = TRUE,
    department_id = NULL,
    district_id = NULL,
    school_id = '10000000-0000-4000-8000-000000000003'
WHERE account_id IN (
    '30000000-0000-4000-8000-000000000012',
    '30000000-0000-4000-8000-000000000013'
)
  AND role_code IN ('parent', 'student');

UPDATE admissions.applications
SET student_id = '30000000-0000-4000-8000-000000000001'
WHERE id = '60000000-0000-4000-8000-000000000001'
  AND student_id = '40000000-0000-4000-8000-000000000001';

DELETE FROM admissions.students
WHERE id = '40000000-0000-4000-8000-000000000001'
  AND student_code = 'HCM-2026-TEST1';

DELETE FROM admissions.student_guardians
WHERE guardian_id IN (
    '40000000-0000-4000-8000-000000000001',
    '40000000-0000-4000-8000-000000000002',
    '50000000-0000-4000-8000-000000000001'
);

DELETE FROM admissions.guardians
WHERE id IN (
    '40000000-0000-4000-8000-000000000001',
    '40000000-0000-4000-8000-000000000002',
    '50000000-0000-4000-8000-000000000001'
);

INSERT INTO admissions.students (
    id, account_id, student_code, first_name, last_name, date_of_birth,
    gender, current_school_id, address
)
VALUES
    (
        '30000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000013',
        'HCM-2026-0001', 'Minh An', 'Nguyễn', DATE '2012-04-15',
        'female', '10000000-0000-4000-8000-000000000003',
        'Quận 1, TP. Hồ Chí Minh'
    ),
    (
        '30000000-0000-4000-8000-000000000002',
        NULL,
        'HCM-2026-0002', 'Minh Bình', 'Nguyễn', DATE '2012-09-22',
        'male', '10000000-0000-4000-8000-000000000003',
        'Quận 1, TP. Hồ Chí Minh'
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

INSERT INTO admissions.guardians (
    id, account_id, full_name, phone, email, occupation, address, relationship
)
VALUES (
    '40000000-0000-4000-8000-000000000002',
    '30000000-0000-4000-8000-000000000012',
    'Lê Thúy Nga', '09091234512', 'le.thuy.nga@example.com',
    'Kế toán', 'Quận 1, TP. Hồ Chí Minh', 'mother'
)
ON CONFLICT (id) DO UPDATE SET
    account_id = EXCLUDED.account_id,
    full_name = EXCLUDED.full_name,
    phone = EXCLUDED.phone,
    email = EXCLUDED.email,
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
        '40000000-0000-4000-8000-000000000002', TRUE
    ),
    (
        '30000000-0000-4000-8000-000000000002',
        '40000000-0000-4000-8000-000000000002', TRUE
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
    'HCM-THPT-2027', 'Kỳ thi tuyển sinh lớp 10 thành phố TP. Hồ Chí Minh năm học 2026-2027',
    TIMESTAMPTZ '2026-11-01 00:00:00+07',
    TIMESTAMPTZ '2027-03-31 23:59:59+07',
    DATE '2027-06-05', 'open',
    '30000000-0000-4000-8000-000000000009'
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
    'GRADE-10', 'Tuyển sinh lớp 10', 300, 1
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
    'GRADE-10', 'Tuyển sinh lớp 10', 120, 1
)
ON CONFLICT (exam_id, school_id, program_code) DO UPDATE SET
    program_name = EXCLUDED.program_name,
    allocated_seats = EXCLUDED.allocated_seats,
    used_seats = EXCLUDED.used_seats,
    updated_at = NOW();

INSERT INTO admissions.school_quotas (
    exam_id, school_id, program_code, program_name, allocated_seats, used_seats
)
VALUES (
    '50000000-0000-4000-8000-000000000001',
    '10000000-0000-4000-8000-000000000007',
    'GRADE-10', 'Tuyển sinh lớp 10', 100, 0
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
        'HCM-APP-2027-0001',
        '50000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000012',
        'Trường THCS Nguyễn Du',
        'approved', TIMESTAMPTZ '2026-11-20 09:00:00+07',
        '30000000-0000-4000-8000-000000000010',
        TIMESTAMPTZ '2026-11-22 11:00:00+07',
        'Hồ sơ đủ điều kiện xét tuyển.'
    ),
    (
        '60000000-0000-4000-8000-000000000002',
        'HCM-APP-2027-0002',
        '50000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000002',
        '30000000-0000-4000-8000-000000000012',
        'Trường THCS Nguyễn Du',
        'under_review', TIMESTAMPTZ '2026-11-21 10:00:00+07',
        '30000000-0000-4000-8000-000000000010',
        TIMESTAMPTZ '2026-11-23 11:00:00+07',
        'Đang đối chiếu thông tin học tập.'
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
        '70000000-0000-4000-8000-000000000003',
        '60000000-0000-4000-8000-000000000001',
        2, '10000000-0000-4000-8000-000000000007', 'GRADE-10'
    ),
    (
        '70000000-0000-4000-8000-000000000002',
        '60000000-0000-4000-8000-000000000002',
        1, '10000000-0000-4000-8000-000000000004', 'GRADE-10'
    ),
    (
        '70000000-0000-4000-8000-000000000004',
        '60000000-0000-4000-8000-000000000002',
        2, '10000000-0000-4000-8000-000000000007', 'GRADE-10'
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
        '30000000-0000-4000-8000-000000000012'::UUID,
        'Phụ huynh đã nộp hồ sơ trực tuyến.', TIMESTAMPTZ '2026-11-20 09:00:00+07'
    ),
    (
        '60000000-0000-4000-8000-000000000002'::UUID,
        NULL::VARCHAR(24), 'submitted'::VARCHAR(24),
        '30000000-0000-4000-8000-000000000012'::UUID,
        'Phụ huynh đã nộp hồ sơ trực tuyến.', TIMESTAMPTZ '2026-11-21 10:00:00+07'
    ),
    (
        '60000000-0000-4000-8000-000000000002'::UUID,
        'submitted'::VARCHAR(24), 'under_review'::VARCHAR(24),
        '30000000-0000-4000-8000-000000000010'::UUID,
        'Nhà trường đang đối chiếu hồ sơ.', TIMESTAMPTZ '2026-11-23 11:00:00+07'
    ),
    (
        '60000000-0000-4000-8000-000000000001'::UUID,
        'submitted'::VARCHAR(24), 'under_review'::VARCHAR(24),
        '30000000-0000-4000-8000-000000000010'::UUID,
        'Nhà trường bắt đầu rà soát hồ sơ.', TIMESTAMPTZ '2026-11-21 09:00:00+07'
    ),
    (
        '60000000-0000-4000-8000-000000000001'::UUID,
        'under_review'::VARCHAR(24), 'approved'::VARCHAR(24),
        '30000000-0000-4000-8000-000000000010'::UUID,
        'Hồ sơ đáp ứng điều kiện tuyển sinh.', TIMESTAMPTZ '2026-11-22 11:00:00+07'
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
        '60000000-0000-4000-8000-000000000001', 'admitted', 8.50, 0.00, 8.50,
        'thi_tuyen_sinh', 'khong_uu_tien',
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
    '9A', 'Lớp 9A', 9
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
    '10A', 'Lớp 10A', 10
)
ON CONFLICT (school_id, academic_year_id, class_code) DO UPDATE SET
    class_name = EXCLUDED.class_name,
    grade_level = EXCLUDED.grade_level,
    updated_at = NOW();

INSERT INTO admissions.classes (
    id, school_id, academic_year_id, class_code, class_name, grade_level
)
VALUES
    (
        '90000000-0000-4000-8000-000000000005',
        '10000000-0000-4000-8000-000000000004',
        '11000000-0000-4000-8000-000000000001',
        '10B', 'Lớp 10B', 10
    ),
    (
        '90000000-0000-4000-8000-000000000006',
        '10000000-0000-4000-8000-000000000004',
        '11000000-0000-4000-8000-000000000001',
        '11A', 'Lớp 11A', 11
    ),
    (
        '90000000-0000-4000-8000-000000000007',
        '10000000-0000-4000-8000-000000000004',
        '11000000-0000-4000-8000-000000000001',
        '12A', 'Lớp 12A', 12
    )
ON CONFLICT (school_id, academic_year_id, class_code) DO UPDATE SET
    class_name = EXCLUDED.class_name,
    grade_level = EXCLUDED.grade_level,
    updated_at = NOW();

INSERT INTO admissions.classes (
    id, school_id, academic_year_id, class_code, class_name, grade_level
)
VALUES
    (
        '90000000-0000-4000-8000-000000000003',
        '10000000-0000-4000-8000-000000000006',
        '11000000-0000-4000-8000-000000000001',
        '9A', 'Lớp 9A', 9
    ),
    (
        '90000000-0000-4000-8000-000000000004',
        '10000000-0000-4000-8000-000000000007',
        '11000000-0000-4000-8000-000000000001',
        '10A', 'Lớp 10A', 10
    )
ON CONFLICT (school_id, academic_year_id, class_code) DO UPDATE SET
    class_name = EXCLUDED.class_name,
    grade_level = EXCLUDED.grade_level,
    updated_at = NOW();

UPDATE admissions.students
SET current_class_id = '90000000-0000-4000-8000-000000000001',
    updated_at = NOW()
WHERE id IN (
    '30000000-0000-4000-8000-000000000001',
    '30000000-0000-4000-8000-000000000002'
);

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

UPDATE admissions.application_status_history
SET changed_by_account_id = '30000000-0000-4000-8000-000000000012',
    note = 'Phụ huynh đã nộp hồ sơ trực tuyến.'
WHERE application_id = '60000000-0000-4000-8000-000000000001'
  AND to_status = 'submitted'
  AND changed_at = TIMESTAMPTZ '2026-11-20 09:00:00+07';

UPDATE admissions.application_status_history
SET changed_by_account_id = '30000000-0000-4000-8000-000000000012',
    note = 'Phụ huynh đã nộp hồ sơ trực tuyến.'
WHERE application_id = '60000000-0000-4000-8000-000000000002'
  AND to_status = 'submitted'
  AND changed_at = TIMESTAMPTZ '2026-11-21 10:00:00+07';

UPDATE admissions.application_status_history
SET changed_by_account_id = '30000000-0000-4000-8000-000000000010',
    note = 'Nhà trường đang đối chiếu hồ sơ.',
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
    'planned', 'Kiểm tra cơ sở vật chất phục vụ kỳ thi tuyển sinh lớp 10.'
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
    'Kế hoạch tuyển sinh lớp 10 năm học 2026-2027',
    'Thời gian tiếp nhận hồ sơ dự kiến từ ngày 01/11/2026 đến 31/03/2027; kỳ thi dự kiến tổ chức ngày 05/06/2027. Thông tin giả lập cho môi trường phát triển, không thay thế thông báo chính thức.',
    'all', TIMESTAMPTZ '2026-11-25 08:00:00+07',
    TIMESTAMPTZ '2027-06-30 23:59:59+07',
    '30000000-0000-4000-8000-000000000009'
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
    'Hướng dẫn theo dõi hồ sơ dự tuyển',
    'Phụ huynh có thể theo dõi trạng thái hồ sơ sau khi nộp và bổ sung giấy tờ theo yêu cầu của nhà trường.',
    'school', '10000000-0000-4000-8000-000000000004',
    TIMESTAMPTZ '2026-11-26 08:00:00+07',
    TIMESTAMPTZ '2027-06-30 23:59:59+07',
    '30000000-0000-4000-8000-000000000010'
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
    id, report_type, requested_by_account_id, parameters, status, created_at, completed_at
)
VALUES
    (
        'a4000000-0000-4000-8000-000000000001',
        'school_admission_summary',
        '30000000-0000-4000-8000-000000000010',
        jsonb_build_object(
            'school_id', '10000000-0000-4000-8000-000000000004',
            'report_name', 'Tổng hợp hồ sơ tuyển sinh',
            'period', 'Năm học 2026-2027',
            'requested_by', 'Ban tuyển sinh trường'
        ),
        'completed',
        TIMESTAMPTZ '2026-11-27 09:00:00+07',
        TIMESTAMPTZ '2026-11-27 09:01:00+07'
    ),
    (
        'a4000000-0000-4000-8000-000000000002',
        'school_quota_summary',
        '30000000-0000-4000-8000-000000000010',
        jsonb_build_object(
            'school_id', '10000000-0000-4000-8000-000000000004',
            'report_name', 'Tổng hợp chỉ tiêu tuyển sinh',
            'period', 'Năm học 2026-2027',
            'requested_by', 'Ban tuyển sinh trường'
        ),
        'queued',
        TIMESTAMPTZ '2026-11-28 09:00:00+07',
        NULL
    )
ON CONFLICT (id) DO UPDATE SET
    report_type = EXCLUDED.report_type,
    requested_by_account_id = EXCLUDED.requested_by_account_id,
    parameters = EXCLUDED.parameters,
    status = EXCLUDED.status,
    created_at = EXCLUDED.created_at,
    completed_at = EXCLUDED.completed_at;

INSERT INTO admissions.report_runs (
    id, report_type, requested_by_account_id, parameters, status, created_at, completed_at
)
VALUES
    (
        'a4000000-0000-4000-8000-000000000003',
        'district_admission_summary',
        '30000000-0000-4000-8000-000000000014',
        jsonb_build_object(
            'district_id', '10000000-0000-4000-8000-000000000002',
            'report_name', 'Tổng hợp tuyển sinh quận 1',
            'period', 'Năm học 2026-2027',
            'requested_by', 'Phòng tuyển sinh quận 1'
        ),
        'completed',
        TIMESTAMPTZ '2026-11-29 09:00:00+07',
        TIMESTAMPTZ '2026-11-29 09:01:00+07'
    ),
    (
        'a4000000-0000-4000-8000-000000000004',
        'district_school_summary',
        '30000000-0000-4000-8000-000000000014',
        jsonb_build_object(
            'district_id', '10000000-0000-4000-8000-000000000002',
            'report_name', 'Tình hình trường học quận 1',
            'period', 'Năm học 2026-2027',
            'requested_by', 'Phòng tuyển sinh quận 1'
        ),
        'queued',
        TIMESTAMPTZ '2026-11-30 09:00:00+07',
        NULL
    )
ON CONFLICT (id) DO UPDATE SET
    report_type = EXCLUDED.report_type,
    requested_by_account_id = EXCLUDED.requested_by_account_id,
    parameters = EXCLUDED.parameters,
    status = EXCLUDED.status,
    created_at = EXCLUDED.created_at,
    completed_at = EXCLUDED.completed_at;

INSERT INTO admissions.report_runs (
    id, report_type, requested_by_account_id, parameters, status, created_at, completed_at
)
VALUES (
    'a4000000-0000-4000-8000-000000000005',
    'province_admission_summary',
    '30000000-0000-4000-8000-000000000009',
    jsonb_build_object(
        'province_code', 'HCM',
        'report_name', 'Tổng hợp tuyển sinh toàn thành phố',
        'period', 'Năm học 2026-2027',
        'requested_by', 'Sở Giáo dục và Đào tạo Thành phố Hồ Chí Minh'
    ),
    'completed',
    TIMESTAMPTZ '2026-12-01 09:00:00+07',
    TIMESTAMPTZ '2026-12-01 09:01:00+07'
)
ON CONFLICT (id) DO UPDATE SET
    report_type = EXCLUDED.report_type,
    requested_by_account_id = EXCLUDED.requested_by_account_id,
    parameters = EXCLUDED.parameters,
    status = EXCLUDED.status,
    created_at = EXCLUDED.created_at,
    completed_at = EXCLUDED.completed_at;

INSERT INTO admissions.report_runs (
    id, report_type, requested_by_account_id, parameters, status, created_at, completed_at
)
VALUES (
    'a4000000-0000-4000-8000-000000000006',
    'department_admission_summary',
    '30000000-0000-4000-8000-000000000008',
    jsonb_build_object(
        'department_id', '10000000-0000-4000-8000-000000000001',
        'report_name', 'Tổng hợp tuyển sinh Phòng GD&ĐT',
        'period', 'Năm học 2026-2027',
        'requested_by', 'Phòng Giáo dục và Đào tạo'
    ),
    'completed',
    TIMESTAMPTZ '2026-12-02 09:00:00+07',
    TIMESTAMPTZ '2026-12-02 09:01:00+07'
)
ON CONFLICT (id) DO UPDATE SET
    report_type = EXCLUDED.report_type,
    requested_by_account_id = EXCLUDED.requested_by_account_id,
    parameters = EXCLUDED.parameters,
    status = EXCLUDED.status,
    created_at = EXCLUDED.created_at,
    completed_at = EXCLUDED.completed_at;

INSERT INTO admissions.notifications (
    id, recipient_account_id, recipient_role, title, body, notification_type,
    related_entity_type, related_entity_id
)
VALUES
    (
        'a3000000-0000-4000-8000-000000000001',
        '30000000-0000-4000-8000-000000000012', 'parent',
        'Đã tiếp nhận hồ sơ',
        'Hồ sơ HCM-APP-2027-0001 đã được tiếp nhận.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000001'
    ),
    (
        'a3000000-0000-4000-8000-000000000002',
        '30000000-0000-4000-8000-000000000013', 'student',
        'Hồ sơ dự tuyển đã được nộp',
        'Phụ huynh đã nộp hồ sơ tuyển sinh của em.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000001'
    ),
    (
        'a3000000-0000-4000-8000-000000000003',
        '30000000-0000-4000-8000-000000000012', 'parent',
        'Hồ sơ đã được duyệt',
        'Hồ sơ HCM-APP-2027-0001 của học sinh đã có kết quả tuyển sinh.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000001'
    ),
    (
        'a3000000-0000-4000-8000-000000000004',
        '30000000-0000-4000-8000-000000000013', 'student',
        'Đã có kết quả tuyển sinh',
        'Kết quả hồ sơ HCM-APP-2027-0001 đã được công bố.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000001'
    ),
    (
        'a3000000-0000-4000-8000-000000000005',
        '30000000-0000-4000-8000-000000000010', 'school_admin',
        'Có hồ sơ cần theo dõi',
        'Hồ sơ HCM-APP-2027-0002 đang chờ rà soát.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000002'
    ),
    (
        'a3000000-0000-4000-8000-000000000006',
        '30000000-0000-4000-8000-000000000011', 'teacher',
        'Hồ sơ mới cần theo dõi',
        'Có hồ sơ dự tuyển mới đang được nhà trường rà soát.',
        'application_update', 'application',
        '60000000-0000-4000-8000-000000000002'
    ),
    (
        'a3000000-0000-4000-8000-000000000008',
        '30000000-0000-4000-8000-000000000008', 'department_admin',
        'Lịch kiểm tra điều kiện tuyển sinh',
        'Lịch kiểm tra cơ sở vật chất đã được cập nhật.',
        'inspection_update', 'inspection',
        'a1000000-0000-4000-8000-000000000001'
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
        'Năm học hiện hành',
        '30000000-0000-4000-8000-000000000009'
    )
ON CONFLICT (setting_key)
DO UPDATE SET
    setting_value = EXCLUDED.setting_value,
    description = EXCLUDED.description,
    updated_by_account_id = EXCLUDED.updated_by_account_id,
    updated_at = NOW();

COMMIT;
