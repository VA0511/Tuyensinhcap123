-- Province database.
-- Support preschool (Mầm non) schools and classes, and record the education
-- level each entrance exam admits to.

ALTER TABLE admissions.schools DROP CONSTRAINT IF EXISTS schools_type_check;
ALTER TABLE admissions.schools
    ADD CONSTRAINT schools_type_check CHECK (school_type IN (
        'preschool', 'primary', 'secondary', 'lower_secondary', 'upper_secondary', 'combined', 'other'
    ));

ALTER TABLE admissions.classes DROP CONSTRAINT IF EXISTS classes_grade_check;
ALTER TABLE admissions.classes
    ADD CONSTRAINT classes_grade_check CHECK (grade_level BETWEEN -2 AND 12);

ALTER TABLE admissions.entrance_exams
    ADD COLUMN IF NOT EXISTS education_stage VARCHAR(30);
ALTER TABLE admissions.entrance_exams DROP CONSTRAINT IF EXISTS entrance_exams_stage_check;
ALTER TABLE admissions.entrance_exams
    ADD CONSTRAINT entrance_exams_stage_check CHECK (
        education_stage IS NULL
        OR education_stage IN ('preschool', 'primary', 'lower_secondary', 'upper_secondary')
    );
