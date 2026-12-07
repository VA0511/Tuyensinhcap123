ALTER TABLE core.sessions
    ADD COLUMN IF NOT EXISTS province_code VARCHAR(20)
    REFERENCES core.provinces (province_code);
