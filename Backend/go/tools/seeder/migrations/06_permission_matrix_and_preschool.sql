-- Central database.
-- 1. Align core.role_permissions with the functional permission matrix:
--    - "Quản lý User" / "Phân quyền": system, province and department/district
--      (Sở/Phòng) administrators; not school administrators.
--    - "Cấu hình kỳ thi": system and province administrators; department
--      administrators only view exams.
-- 2. Add preschool (Mầm non) grade levels: -2 = Lớp Mầm, -1 = Lớp Chồi, 0 = Lớp Lá.

INSERT INTO core.role_permissions (role_code, permission_code)
SELECT grants.role_code, grants.permission_code
FROM (VALUES
    ('department_admin', 'account.manage'),
    ('department_admin', 'role.manage'),
    ('district_admin', 'account.manage'),
    ('district_admin', 'role.manage')
) AS grants(role_code, permission_code)
JOIN core.roles roles ON roles.role_code = grants.role_code
JOIN core.permissions permissions ON permissions.permission_code = grants.permission_code
ON CONFLICT (role_code, permission_code) DO NOTHING;

DELETE FROM core.role_permissions
WHERE (role_code, permission_code) IN (
    ('school_admin', 'account.manage'),
    ('department_admin', 'exam.manage')
);

ALTER TABLE core.grade_levels DROP CONSTRAINT IF EXISTS grade_levels_value_check;
ALTER TABLE core.grade_levels
    ADD CONSTRAINT grade_levels_value_check CHECK (grade_level BETWEEN -2 AND 12);

INSERT INTO core.grade_levels (grade_level, grade_name, education_stage)
VALUES
    (-2, 'Lớp Mầm (3 tuổi)', 'preschool'),
    (-1, 'Lớp Chồi (4 tuổi)', 'preschool'),
    (0, 'Lớp Lá (5 tuổi)', 'preschool')
ON CONFLICT (grade_level) DO UPDATE SET
    grade_name = EXCLUDED.grade_name,
    education_stage = EXCLUDED.education_stage;
