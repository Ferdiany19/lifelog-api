CREATE TABLE workouts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type VARCHAR(20) NOT NULL,
    workout_date TIMESTAMPTZ NOT NULL,
    duration_seconds INTEGER NOT NULL,
    distance_meter NUMERIC(10,2),
    calories INTEGER,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT workouts_type_check CHECK (type IN ('RUNNING', 'WALKING', 'GYM', 'CYCLING', 'OTHER')),
    CONSTRAINT workouts_duration_check CHECK (duration_seconds > 0 AND duration_seconds <= 604800),
    CONSTRAINT workouts_distance_check CHECK (distance_meter IS NULL OR (distance_meter >= 0 AND distance_meter <= 1000000)),
    CONSTRAINT workouts_calories_check CHECK (calories IS NULL OR (calories >= 0 AND calories <= 50000)),
    CONSTRAINT running_requires_distance CHECK (type <> 'RUNNING' OR distance_meter IS NOT NULL)
);

CREATE TABLE exercises (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    muscle_group VARCHAR(80) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT exercises_name_not_blank CHECK (BTRIM(name) <> ''),
    CONSTRAINT exercises_user_name_unique UNIQUE (user_id, name)
);

CREATE TABLE workout_sets (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workout_id BIGINT NOT NULL REFERENCES workouts(id) ON DELETE CASCADE,
    exercise_id BIGINT NOT NULL REFERENCES exercises(id),
    set_number INTEGER NOT NULL,
    weight NUMERIC(8,2),
    reps INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT workout_sets_set_number_check CHECK (set_number > 0 AND set_number <= 100),
    CONSTRAINT workout_sets_weight_check CHECK (weight IS NULL OR (weight >= 0 AND weight <= 2000)),
    CONSTRAINT workout_sets_reps_check CHECK (reps > 0 AND reps <= 1000),
    CONSTRAINT workout_sets_number_unique UNIQUE (workout_id, exercise_id, set_number)
);

CREATE INDEX idx_workouts_user_date ON workouts (user_id, workout_date DESC, id DESC);
CREATE INDEX idx_workouts_user_type_date ON workouts (user_id, type, workout_date DESC);
CREATE INDEX idx_workout_sets_workout ON workout_sets (workout_id, set_number, id);
CREATE INDEX idx_workout_sets_exercise ON workout_sets (exercise_id);
