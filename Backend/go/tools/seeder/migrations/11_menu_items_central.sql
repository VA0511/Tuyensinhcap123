-- Central database.
-- The gateway returns the menu of a session from its roles and permissions.
-- The catalog is also loaded by seed-central.sql (after the permissions).

BEGIN;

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

COMMIT;
