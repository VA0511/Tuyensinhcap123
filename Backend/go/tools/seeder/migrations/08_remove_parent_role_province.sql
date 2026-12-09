-- Province database.
-- Remove the parent role. Parents and guardians no longer have accounts:
-- they are contact details of the student (admissions.guardians), entered
-- when the student registers a shared student account.

DELETE FROM admissions.local_account_assignments WHERE role_code = 'parent';
DROP INDEX IF EXISTS admissions.local_assignments_parent_uidx;

ALTER TABLE admissions.local_account_assignments
    DROP CONSTRAINT IF EXISTS local_account_role_scope_check;
ALTER TABLE admissions.local_account_assignments
    ADD CONSTRAINT local_account_role_scope_check CHECK (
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
        (role_code = 'student'
            AND department_id IS NULL AND district_id IS NULL AND school_id IS NOT NULL)
    );

DELETE FROM admissions.notifications WHERE recipient_role = 'parent';
ALTER TABLE admissions.notifications
    DROP CONSTRAINT IF EXISTS notifications_recipient_role_check;
ALTER TABLE admissions.notifications
    ADD CONSTRAINT notifications_recipient_role_check CHECK (recipient_role IN (
        'student', 'teacher', 'school_admin', 'district_admin', 'department_admin', 'province_admin'
    ));

-- A guardian is no longer linked to a sign-in account.
ALTER TABLE admissions.guardians DROP COLUMN IF EXISTS account_id;
