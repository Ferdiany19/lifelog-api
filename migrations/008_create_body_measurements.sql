CREATE TABLE body_measurements (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    measurement_date DATE NOT NULL,
    weight NUMERIC(6,2),
    body_fat NUMERIC(5,2),
    waist NUMERIC(6,2),
    chest NUMERIC(6,2),
    arm NUMERIC(6,2),
    hip NUMERIC(6,2),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT body_measurements_has_value CHECK (weight IS NOT NULL OR body_fat IS NOT NULL OR waist IS NOT NULL OR chest IS NOT NULL OR arm IS NOT NULL OR hip IS NOT NULL),
    CONSTRAINT body_measurements_weight_range CHECK (weight IS NULL OR (weight > 0 AND weight <= 500)),
    CONSTRAINT body_measurements_body_fat_range CHECK (body_fat IS NULL OR (body_fat > 0 AND body_fat <= 100)),
    CONSTRAINT body_measurements_waist_range CHECK (waist IS NULL OR (waist > 0 AND waist <= 300)),
    CONSTRAINT body_measurements_chest_range CHECK (chest IS NULL OR (chest > 0 AND chest <= 300)),
    CONSTRAINT body_measurements_arm_range CHECK (arm IS NULL OR (arm > 0 AND arm <= 150)),
    CONSTRAINT body_measurements_hip_range CHECK (hip IS NULL OR (hip > 0 AND hip <= 300))
);

CREATE INDEX idx_body_measurements_user_date ON body_measurements (user_id, measurement_date DESC, id DESC);
