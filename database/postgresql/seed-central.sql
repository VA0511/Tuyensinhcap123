-- Fictional, repeatable development data for the central database.
-- Run after central.sql. Active test accounts are for local development only.
-- connection_secret_ref is a local label, not a credential.

BEGIN;

DELETE FROM core.accounts
WHERE id IN (
    '20000000-0000-4000-8000-000000000001',
    '20000000-0000-4000-8000-000000000002',
    '20000000-0000-4000-8000-000000000003',
    '20000000-0000-4000-8000-000000000004',
    '20000000-0000-4000-8000-000000000005',
    '20000000-0000-4000-8000-000000000006',
    '20000000-0000-4000-8000-000000000007',
    '20000000-0000-4000-8000-000000000008'
)
AND username IN (
    'seed_system_admin', 'seed_province_admin', 'seed_department_admin',
    'seed_district_admin', 'seed_school_admin', 'seed_teacher',
    'seed_parent', 'seed_student'
);

DELETE FROM core.province_metrics
WHERE province_code = 'HN'
  AND metric_code IN ('seed.student_count', 'seed.application_count');

INSERT INTO core.roles (role_code, role_name, scope, description)
VALUES
    ('system_admin', 'System administrator', 'global', 'Manages the central platform'),
    ('province_admin', 'Province administrator', 'province', 'Manages one province'),
    ('department_admin', 'Department administrator', 'province', 'Manages a province department'),
    ('district_admin', 'District administrator', 'province', 'Manages a district'),
    ('school_admin', 'School administrator', 'province', 'Manages a school'),
    ('teacher', 'Teacher', 'province', 'Manages assigned class and student workflows'),
    ('student', 'Student', 'global', 'Shared self-registered account for every province; chooses the province when applying')
ON CONFLICT (role_code) DO UPDATE SET
    role_name = EXCLUDED.role_name,
    scope = EXCLUDED.scope,
    description = EXCLUDED.description;

INSERT INTO core.permissions (permission_code, permission_name, description)
VALUES
    ('system.manage', 'Manage system', 'Manage global system configuration'),
    ('database.route.manage', 'Manage database routes', 'Manage province and academic-year routing'),
    ('account.manage', 'Manage accounts', 'Create and manage user accounts'),
    ('role.manage', 'Manage roles', 'Assign roles and permissions'),
    ('school.manage', 'Manage schools', 'Manage school directory records'),
    ('class.manage', 'Manage classes', 'Manage classes and class assignments'),
    ('exam.manage', 'Manage examinations', 'Create and manage entrance examinations'),
    ('quota.manage', 'Manage quotas', 'Set and review admission quotas'),
    ('application.review', 'Review applications', 'Review submitted admission applications'),
    ('application.submit', 'Submit applications', 'Submit an admission application'),
    ('application.read.own', 'View own applications', 'View applications linked to the user'),
    ('result.publish', 'Publish results', 'Publish admission outcomes'),
    ('result.read.own', 'View own results', 'View admission results linked to the user'),
    ('student.profile.manage', 'Manage student profiles', 'Manage student profiles within scope'),
    ('student.profile.read.own', 'View own student profile', 'View the linked student profile'),
    ('inspection.manage', 'Manage inspections', 'Schedule and record school inspections'),
    ('announcement.manage', 'Manage announcements', 'Create and publish announcements'),
    ('report.view', 'View reports', 'View reports within the user''s scope'),
    ('notification.read.own', 'View own notifications', 'View notifications linked to the user'),
    ('settings.manage', 'Manage settings', 'Manage province-level system settings')
ON CONFLICT (permission_code) DO UPDATE SET
    permission_name = EXCLUDED.permission_name,
    description = EXCLUDED.description;

INSERT INTO core.role_permissions (role_code, permission_code)
SELECT assignments.role_code, assignments.permission_code
FROM (VALUES
    ('system_admin', 'system.manage'),
    ('system_admin', 'database.route.manage'),
    ('system_admin', 'account.manage'),
    ('system_admin', 'role.manage'),
    ('system_admin', 'school.manage'),
    ('system_admin', 'class.manage'),
    ('system_admin', 'exam.manage'),
    ('system_admin', 'quota.manage'),
    ('system_admin', 'application.review'),
    ('system_admin', 'result.publish'),
    ('system_admin', 'inspection.manage'),
    ('system_admin', 'announcement.manage'),
    ('system_admin', 'report.view'),
    ('system_admin', 'settings.manage'),
    ('province_admin', 'account.manage'),
    ('province_admin', 'role.manage'),
    ('province_admin', 'school.manage'),
    ('province_admin', 'exam.manage'),
    ('province_admin', 'quota.manage'),
    ('province_admin', 'application.review'),
    ('province_admin', 'result.publish'),
    ('province_admin', 'inspection.manage'),
    ('province_admin', 'announcement.manage'),
    ('province_admin', 'report.view'),
    ('province_admin', 'settings.manage'),
    ('department_admin', 'account.manage'),
    ('department_admin', 'role.manage'),
    ('department_admin', 'quota.manage'),
    ('department_admin', 'application.review'),
    ('department_admin', 'result.publish'),
    ('department_admin', 'inspection.manage'),
    ('department_admin', 'announcement.manage'),
    ('department_admin', 'report.view'),
    ('district_admin', 'school.manage'),
    ('district_admin', 'application.review'),
    ('district_admin', 'inspection.manage'),
    ('district_admin', 'report.view'),
    ('district_admin', 'account.manage'),
    ('district_admin', 'role.manage'),
    ('school_admin', 'school.manage'),
    ('school_admin', 'class.manage'),
    ('school_admin', 'application.review'),
    ('school_admin', 'announcement.manage'),
    ('school_admin', 'report.view'),
    ('teacher', 'class.manage'),
    ('teacher', 'student.profile.manage'),
    ('teacher', 'application.review'),
    ('teacher', 'report.view'),
    ('student', 'application.submit'),
    ('student', 'application.read.own'),
    ('student', 'result.read.own'),
    ('student', 'student.profile.read.own'),
    ('student', 'notification.read.own')
) AS assignments(role_code, permission_code)
JOIN core.roles AS roles
    ON roles.role_code = assignments.role_code
JOIN core.permissions AS permissions
    ON permissions.permission_code = assignments.permission_code
ON CONFLICT (role_code, permission_code) DO NOTHING;

-- Menu catalog: the gateway returns, for a session, the items of its active
-- roles whose permission the session holds (GET /api/v1/auth/menu).
INSERT INTO core.menu_items (role_code, item_key, label, path, icon, permission_code, sort_order)
SELECT items.role_code, items.item_key, items.label, items.path, items.icon, items.permission_code, items.sort_order
FROM (VALUES
    ('student', 'dashboard', 'Tổng quan', '/student/dashboard', 'HomeIcon', NULL, 10),
    ('student', 'admission', 'Đăng ký tuyển sinh', '/student/admission', 'DocumentPlusIcon', NULL, 20),
    ('student', 'profile', 'Hồ sơ học sinh', '/student/profile', 'UserCircleIcon', NULL, 30),
    ('student', 'account', 'Thông tin cá nhân', '/student/account', 'UserIcon', NULL, 40),
    ('student', 'result', 'Tra cứu kết quả', '/student/result', 'MagnifyingGlassIcon', NULL, 50),
    ('school_admin', 'dashboard', 'Tổng quan trường', '/school-admin/dashboard', 'HomeIcon', NULL, 10),
    ('school_admin', 'applications', 'Hồ sơ đăng ký', '/school-admin/applications', 'DocumentListIcon', NULL, 20),
    ('school_admin', 'quotas', 'Chỉ tiêu tuyển sinh', '/school-admin/quotas', 'ChartBarIcon', NULL, 30),
    ('school_admin', 'classes', 'Phân lớp', '/school-admin/classes', 'AcademicCapIcon', NULL, 40),
    ('school_admin', 'entrance-exams', 'Kỳ thi nhập học', '/school-admin/entrance-exams', 'ClipboardDocumentListIcon', NULL, 50),
    ('school_admin', 'announcements', 'Thông báo nhập học', '/school-admin/announcements', 'BellIcon', NULL, 60),
    ('school_admin', 'reports', 'Báo cáo trường', '/school-admin/reports', 'ChartBarIcon', NULL, 70),
    ('school_admin', 'settings', 'Cài đặt trường', '/school-admin/settings', 'CogIcon', NULL, 80),
    ('teacher', 'dashboard', 'Tổng quan', '/teacher/dashboard', 'HomeIcon', NULL, 10),
    ('teacher', 'applications', 'Xử lý & duyệt hồ sơ', '/teacher/applications', 'DocumentListIcon', 'application.review', 20),
    ('teacher', 'reports', 'Báo cáo & thống kê', '/teacher/reports', 'ChartBarIcon', 'report.view', 30),
    ('department_admin', 'dashboard', 'Tổng quan phòng', '/department-admin/dashboard', 'HomeIcon', NULL, 10),
    ('department_admin', 'schools', 'Trường trong quản lý', '/department-admin/schools', 'BuildingOfficeIcon', NULL, 20),
    ('department_admin', 'applications', 'Hồ sơ học sinh', '/department-admin/applications', 'DocumentListIcon', NULL, 30),
    ('department_admin', 'quotas', 'Chỉ tiêu phân bổ', '/department-admin/quotas', 'ChartBarIcon', NULL, 40),
    ('department_admin', 'exams', 'Kỳ thi tuyển sinh', '/department-admin/exams', 'ClipboardDocumentListIcon', NULL, 50),
    ('department_admin', 'inspections', 'Kiểm tra hồ sơ', '/department-admin/inspections', 'ShieldCheckIcon', NULL, 60),
    ('department_admin', 'reports', 'Báo cáo phòng', '/department-admin/reports', 'ChartBarIcon', NULL, 70),
    ('department_admin', 'settings', 'Cài đặt phòng', '/department-admin/settings', 'CogIcon', NULL, 80),
    ('department_admin', 'users', 'Quản lý người dùng', '/department-admin/users', 'UsersIcon', 'account.manage', 90),
    ('district_admin', 'dashboard', 'Tổng quan', '/district-admin/dashboard', 'HomeIcon', NULL, 10),
    ('district_admin', 'schools', 'Danh sách trường', '/district-admin/schools', 'BuildingOfficeIcon', NULL, 20),
    ('district_admin', 'exams', 'Kỳ thi & chỉ tiêu', '/district-admin/exams', 'ClipboardDocumentListIcon', NULL, 30),
    ('district_admin', 'applications', 'Hồ sơ học sinh', '/district-admin/applications', 'DocumentListIcon', NULL, 40),
    ('district_admin', 'accounts', 'Tài khoản quản lý', '/district-admin/accounts', 'UserCircleIcon', NULL, 50),
    ('district_admin', 'reports', 'Báo cáo & thống kê', '/district-admin/reports', 'ChartBarIcon', NULL, 60),
    ('district_admin', 'users', 'Quản lý người dùng', '/district-admin/users', 'UsersIcon', 'account.manage', 70),
    ('province_admin', 'dashboard', 'Tổng quan toàn tỉnh', '/province-admin/dashboard', 'HomeIcon', NULL, 10),
    ('province_admin', 'districts', 'Quản lý Huyện/Phòng', '/province-admin/districts', 'MapIcon', NULL, 20),
    ('province_admin', 'schools', 'Danh sách trường', '/province-admin/schools', 'BuildingOfficeIcon', NULL, 30),
    ('province_admin', 'exams', 'Kỳ thi & chỉ tiêu tỉnh', '/province-admin/exams', 'ClipboardDocumentListIcon', NULL, 40),
    ('province_admin', 'applications', 'Hồ sơ toàn tỉnh', '/province-admin/applications', 'DocumentListIcon', NULL, 50),
    ('province_admin', 'quotas', 'Phân bổ chỉ tiêu', '/province-admin/quotas', 'ChartBarIcon', NULL, 60),
    ('province_admin', 'accounts', 'Tài khoản quản trị', '/province-admin/accounts', 'UserCircleIcon', NULL, 70),
    ('province_admin', 'reports', 'Báo cáo & thống kê', '/province-admin/reports', 'ChartBarIcon', NULL, 80),
    ('province_admin', 'settings', 'Cài đặt hệ thống', '/province-admin/settings', 'CogIcon', NULL, 90),
    ('province_admin', 'users', 'Quản lý người dùng', '/province-admin/users', 'UsersIcon', 'account.manage', 100),
    ('province_admin', 'system', 'Quản trị hệ thống', '/admin/dashboard', 'CogIcon', 'system.manage', 110),
    ('system_admin', 'dashboard', 'Tổng quan hệ thống', '/admin/dashboard', 'HomeIcon', NULL, 10),
    ('system_admin', 'provinces', 'Quản lý tỉnh/thành', '/admin/provinces', 'MapIcon', 'system.manage', 20),
    ('system_admin', 'nodes', 'Quản lý Node (DB)', '/admin/nodes', 'BuildingOfficeIcon', 'system.manage', 30),
    ('system_admin', 'routes', 'Mapping tỉnh – năm – node', '/admin/routes', 'ClipboardDocumentListIcon', 'system.manage', 40),
    ('system_admin', 'academic-years', 'Năm học', '/admin/academic-years', 'CalendarIcon', 'system.manage', 50),
    ('system_admin', 'province-admins', 'Admin tỉnh', '/admin/province-admins', 'UsersIcon', 'account.manage', 60)
) AS items(role_code, item_key, label, path, icon, permission_code, sort_order)
JOIN core.roles roles ON roles.role_code = items.role_code
LEFT JOIN core.permissions permissions ON permissions.permission_code = items.permission_code
WHERE items.permission_code IS NULL OR permissions.permission_code IS NOT NULL
ON CONFLICT (role_code, item_key) DO UPDATE SET
    label = EXCLUDED.label,
    path = EXCLUDED.path,
    icon = EXCLUDED.icon,
    permission_code = EXCLUDED.permission_code,
    sort_order = EXCLUDED.sort_order,
    is_active = TRUE;

INSERT INTO core.provinces (province_code, province_name, is_active)
VALUES ('HN', 'Hà Nội', TRUE)
ON CONFLICT (province_code) DO UPDATE SET
    province_name = EXCLUDED.province_name,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

INSERT INTO core.province_databases (
    province_code, database_name, connection_secret_ref, status, schema_version
)
VALUES ('HN', 'Hanoi_testdb', 'local-profile:Hanoi_testdb', 'active', 3)
ON CONFLICT (province_code) DO UPDATE SET
    database_name = EXCLUDED.database_name,
    connection_secret_ref = EXCLUDED.connection_secret_ref,
    status = EXCLUDED.status,
    schema_version = EXCLUDED.schema_version,
    updated_at = NOW();

INSERT INTO core.provinces (province_code, province_name, is_active)
VALUES ('HCM', 'Thành phố Hồ Chí Minh', TRUE)
ON CONFLICT (province_code) DO UPDATE SET
    province_name = EXCLUDED.province_name,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

INSERT INTO core.province_databases (
    province_code, database_name, connection_secret_ref, status, schema_version
)
VALUES ('HCM', 'HCM_testdb', 'local-profile:HCM_testdb', 'active', 3)
ON CONFLICT (province_code) DO UPDATE SET
    database_name = EXCLUDED.database_name,
    connection_secret_ref = EXCLUDED.connection_secret_ref,
    status = EXCLUDED.status,
    schema_version = EXCLUDED.schema_version,
    updated_at = NOW();

UPDATE core.academic_years
SET is_current = FALSE, updated_at = NOW()
WHERE year_code <> '2026-2027' AND is_current = TRUE;

INSERT INTO core.academic_years (
    year_code, display_name, starts_on, ends_on, is_current
)
VALUES ('2026-2027', 'Năm học 2026-2027', DATE '2026-09-01', DATE '2027-08-31', TRUE)
ON CONFLICT (year_code) DO UPDATE SET
    display_name = EXCLUDED.display_name,
    starts_on = EXCLUDED.starts_on,
    ends_on = EXCLUDED.ends_on,
    is_current = EXCLUDED.is_current,
    updated_at = NOW();

-- Each node reads its connection string from the named backend environment variable.
INSERT INTO core.database_nodes (node_code, node_name, connection_env, status, description)
VALUES
    ('NODE_HN_2026_2027', 'Node Hà Nội', 'PROVINCE_DATABASE_URL_HN', 'active',
     'Cơ sở dữ liệu tuyển sinh Hà Nội'),
    ('NODE_HCM_2026_2027', 'Node TP. Hồ Chí Minh', 'PROVINCE_DATABASE_URL_HCM', 'active',
     'Cơ sở dữ liệu tuyển sinh TP. Hồ Chí Minh')
ON CONFLICT (node_code) DO UPDATE SET
    node_name = EXCLUDED.node_name,
    connection_env = EXCLUDED.connection_env,
    status = EXCLUDED.status,
    description = EXCLUDED.description,
    updated_at = NOW();

INSERT INTO core.province_year_routes (
    province_code, year_code, node_code, database_name, is_active
)
VALUES ('HN', '2026-2027', 'NODE_HN_2026_2027', 'Hanoi_testdb', TRUE)
ON CONFLICT (province_code, year_code) DO UPDATE SET
    node_code = EXCLUDED.node_code,
    database_name = EXCLUDED.database_name,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

INSERT INTO core.province_year_routes (
    province_code, year_code, node_code, database_name, is_active
)
VALUES ('HCM', '2026-2027', 'NODE_HCM_2026_2027', 'HCM_testdb', TRUE)
ON CONFLICT (province_code, year_code) DO UPDATE SET
    node_code = EXCLUDED.node_code,
    database_name = EXCLUDED.database_name,
    is_active = EXCLUDED.is_active,
    updated_at = NOW();

INSERT INTO core.grade_levels (grade_level, grade_name, education_stage)
VALUES
    (1, 'Lớp 1', 'primary'), (2, 'Lớp 2', 'primary'),
    (3, 'Lớp 3', 'primary'), (4, 'Lớp 4', 'primary'),
    (5, 'Lớp 5', 'primary'), (6, 'Lớp 6', 'lower_secondary'),
    (7, 'Lớp 7', 'lower_secondary'), (8, 'Lớp 8', 'lower_secondary'),
    (9, 'Lớp 9', 'lower_secondary'), (10, 'Lớp 10', 'upper_secondary'),
    (11, 'Lớp 11', 'upper_secondary'), (12, 'Lớp 12', 'upper_secondary'),
    (-2, 'Lớp Mầm (3 tuổi)', 'preschool'), (-1, 'Lớp Chồi (4 tuổi)', 'preschool'),
    (0, 'Lớp Lá (5 tuổi)', 'preschool')
ON CONFLICT (grade_level) DO UPDATE SET
    grade_name = EXCLUDED.grade_name,
    education_stage = EXCLUDED.education_stage;

INSERT INTO core.organizations (
    id, province_code, organization_code, organization_type, organization_name, parent_id
)
VALUES (
    '10000000-0000-4000-8000-000000000001',
    'HN', 'HN-EDU', 'province_department', 'Sở Giáo dục và Đào tạo Hà Nội', NULL
)
ON CONFLICT (province_code, organization_code) DO UPDATE SET
    organization_type = EXCLUDED.organization_type,
    organization_name = EXCLUDED.organization_name,
    parent_id = EXCLUDED.parent_id,
    is_active = TRUE,
    updated_at = NOW();

INSERT INTO core.organizations (
    id, province_code, organization_code, organization_type, organization_name, parent_id
)
VALUES (
    '10000000-0000-4000-8000-000000000002',
    'HN', 'HN-BA-DINH', 'district', 'Quận Ba Đình',
    '10000000-0000-4000-8000-000000000001'
)
ON CONFLICT (province_code, organization_code) DO UPDATE SET
    organization_type = EXCLUDED.organization_type,
    organization_name = EXCLUDED.organization_name,
    parent_id = EXCLUDED.parent_id,
    is_active = TRUE,
    updated_at = NOW();

INSERT INTO core.organizations (
    id, province_code, organization_code, organization_type, organization_name, parent_id
)
VALUES
    (
        '10000000-0000-4000-8000-000000000003',
        'HN', 'HN-SCH-001', 'school', 'Trường THCS Ba Đình',
        '10000000-0000-4000-8000-000000000002'
    ),
    (
        '10000000-0000-4000-8000-000000000004',
        'HN', 'HN-SCH-002', 'school', 'Trường THPT Phan Đình Phùng',
        '10000000-0000-4000-8000-000000000002'
    )
ON CONFLICT (province_code, organization_code) DO UPDATE SET
    organization_type = EXCLUDED.organization_type,
    organization_name = EXCLUDED.organization_name,
    parent_id = EXCLUDED.parent_id,
    is_active = TRUE,
    updated_at = NOW();

INSERT INTO core.organizations (
    id, province_code, organization_code, organization_type, organization_name, parent_id
)
VALUES (
    '10000000-0000-4000-8000-000000000005',
    'HN', 'HN-CAU-GIAY', 'district', 'Quận Cầu Giấy',
    '10000000-0000-4000-8000-000000000001'
)
ON CONFLICT (province_code, organization_code) DO UPDATE SET
    organization_type = EXCLUDED.organization_type,
    organization_name = EXCLUDED.organization_name,
    parent_id = EXCLUDED.parent_id,
    is_active = TRUE,
    updated_at = NOW();

INSERT INTO core.organizations (
    id, province_code, organization_code, organization_type, organization_name, parent_id
)
VALUES
    (
        '10000000-0000-4000-8000-000000000006',
        'HN', 'HN-SCH-003', 'school', 'Trường THCS Nghĩa Tân',
        '10000000-0000-4000-8000-000000000005'
    ),
    (
        '10000000-0000-4000-8000-000000000007',
        'HN', 'HN-SCH-004', 'school', 'Trường THPT Cầu Giấy',
        '10000000-0000-4000-8000-000000000005'
    )
ON CONFLICT (province_code, organization_code) DO UPDATE SET
    organization_type = EXCLUDED.organization_type,
    organization_name = EXCLUDED.organization_name,
    parent_id = EXCLUDED.parent_id,
    is_active = TRUE,
    updated_at = NOW();

-- Fictional development accounts with name-based usernames.
-- Province-scoped accounts are distinct between HN and HCM, except the shared department admin.
-- Password for all accounts below: "password123"
-- Bcrypt hash (cost=10) for "password123":
-- $2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6
-- To generate new hash: go run tools/seeder/gen_hash.go
-- There is no parent role: parents and guardians are stored with the student
-- record. Remove the former demo parent accounts from existing databases.
DELETE FROM core.account_roles WHERE role_code = 'parent';
DELETE FROM core.roles WHERE role_code = 'parent';
DELETE FROM core.accounts
WHERE id IN (
    '30000000-0000-4000-8000-000000000005',
    '30000000-0000-4000-8000-000000000012'
);

INSERT INTO core.accounts (
    id, username, email, password_hash, display_name, status
)
VALUES
    ('30000000-0000-4000-8000-000000000001', 'NguyenHoangNam',
     'nguyen.hoang.nam@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Nguyễn Hoàng Nam', 'active'),
    ('30000000-0000-4000-8000-000000000002', 'NguyenVanMinh',
     'nguyen.van.minh@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Nguyễn Văn Minh', 'active'),
    ('30000000-0000-4000-8000-000000000003', 'TranThuHa',
     'tran.thu.ha@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Trần Thu Hà', 'active'),
    ('30000000-0000-4000-8000-000000000004', 'LeVanHung',
     'le.van.hung@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Lê Văn Hùng', 'active'),
    ('30000000-0000-4000-8000-000000000006', 'NguyenMinhAn',
     'nguyen.minh.an@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Nguyễn Minh An', 'active'),
    ('30000000-0000-4000-8000-000000000007', 'PhamThiHuong',
     'pham.thi.huong@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Phạm Thị Hương', 'active'),
    ('30000000-0000-4000-8000-000000000008', 'HoangQuocViet',
     'hoang.quoc.viet@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Hoàng Quốc Việt', 'active'),
    ('30000000-0000-4000-8000-000000000009', 'VoThanhDat',
     'vo.thanh.dat@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Võ Thành Đạt', 'active'),
    ('30000000-0000-4000-8000-000000000010', 'NguyenThuyDuong',
     'nguyen.thuy.duong@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Nguyễn Thùy Dương', 'active'),
    ('30000000-0000-4000-8000-000000000011', 'TranQuocBao',
     'tran.quoc.bao@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Trần Quốc Bảo', 'active'),
    ('30000000-0000-4000-8000-000000000013', 'PhamGiaKhang',
     'pham.gia.khang@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Phạm Gia Khang', 'active'),
    ('30000000-0000-4000-8000-000000000014', 'BuiMinhTam',
     'bui.minh.tam@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Bùi Minh Tâm', 'active'),
    -- Every school that receives applications needs a school admin to review them.
    ('30000000-0000-4000-8000-000000000015', 'LeMinhKhoa',
     'le.minh.khoa@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Lê Minh Khoa', 'active'),
    ('30000000-0000-4000-8000-000000000016', 'DangThuTrang',
     'dang.thu.trang@example.com', '$2a$10$kllsjieQmnm5J52E7vQfdeBS83QEwIuHktJ0OduxlJeS1/WjCS9d6', 'Đặng Thu Trang', 'active')
ON CONFLICT (id) DO UPDATE SET
    username = EXCLUDED.username,
    email = EXCLUDED.email,
    password_hash = EXCLUDED.password_hash,
    display_name = EXCLUDED.display_name,
    status = EXCLUDED.status,
    updated_at = NOW();

DELETE FROM core.account_roles
WHERE account_id IN (
    '30000000-0000-4000-8000-000000000001',
    '30000000-0000-4000-8000-000000000002',
    '30000000-0000-4000-8000-000000000003',
    '30000000-0000-4000-8000-000000000004',
    '30000000-0000-4000-8000-000000000006',
    '30000000-0000-4000-8000-000000000007',
    '30000000-0000-4000-8000-000000000008',
    '30000000-0000-4000-8000-000000000009',
    '30000000-0000-4000-8000-000000000010',
    '30000000-0000-4000-8000-000000000011',
    '30000000-0000-4000-8000-000000000013',
    '30000000-0000-4000-8000-000000000014',
    '30000000-0000-4000-8000-000000000015',
    '30000000-0000-4000-8000-000000000016'
);

INSERT INTO core.account_roles (account_id, role_code, scope, province_code)
VALUES
    ('30000000-0000-4000-8000-000000000001', 'system_admin', 'global', NULL),
    ('30000000-0000-4000-8000-000000000002', 'province_admin', 'province', 'HN'),
    ('30000000-0000-4000-8000-000000000003', 'school_admin', 'province', 'HN'),
    ('30000000-0000-4000-8000-000000000015', 'school_admin', 'province', 'HN'),
    ('30000000-0000-4000-8000-000000000004', 'teacher', 'province', 'HN'),
    ('30000000-0000-4000-8000-000000000007', 'district_admin', 'province', 'HN'),
    ('30000000-0000-4000-8000-000000000008', 'department_admin', 'province', 'HN')
ON CONFLICT DO NOTHING;

INSERT INTO core.account_roles (account_id, role_code, scope, province_code)
VALUES
    ('30000000-0000-4000-8000-000000000009', 'province_admin', 'province', 'HCM'),
    ('30000000-0000-4000-8000-000000000010', 'school_admin', 'province', 'HCM'),
    ('30000000-0000-4000-8000-000000000016', 'school_admin', 'province', 'HCM'),
    ('30000000-0000-4000-8000-000000000011', 'teacher', 'province', 'HCM'),
    ('30000000-0000-4000-8000-000000000014', 'district_admin', 'province', 'HCM'),
    ('30000000-0000-4000-8000-000000000008', 'department_admin', 'province', 'HCM')
ON CONFLICT DO NOTHING;

-- Student accounts are shared by every province: the student role is global
-- and core.student_provinces lists the nodes holding the student's record.
INSERT INTO core.account_roles (account_id, role_code, scope, province_code)
VALUES
    ('30000000-0000-4000-8000-000000000006', 'student', 'global', NULL),
    ('30000000-0000-4000-8000-000000000013', 'student', 'global', NULL)
ON CONFLICT DO NOTHING;

INSERT INTO core.student_provinces (account_id, province_code, student_code)
VALUES
    ('30000000-0000-4000-8000-000000000006', 'HN', 'HN-2026-0001'),
    ('30000000-0000-4000-8000-000000000013', 'HCM', 'HCM-2026-0001')
ON CONFLICT (account_id, province_code) DO NOTHING;

INSERT INTO core.province_metrics (
    province_code, metric_date, metric_code, dimension_key, metric_value
)
VALUES
    ('HN', DATE '2026-12-01', 'admissions.student_count', '', 2),
    ('HN', DATE '2026-12-01', 'admissions.application_count', '', 2),
    ('HCM', DATE '2026-12-01', 'admissions.student_count', '', 2),
    ('HCM', DATE '2026-12-01', 'admissions.application_count', '', 2)
ON CONFLICT (province_code, metric_date, metric_code, dimension_key)
DO UPDATE SET metric_value = EXCLUDED.metric_value, updated_at = NOW();

COMMIT;
