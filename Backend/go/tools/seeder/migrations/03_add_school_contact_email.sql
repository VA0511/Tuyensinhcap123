ALTER TABLE admissions.schools
    ADD COLUMN IF NOT EXISTS contact_email VARCHAR(255);
