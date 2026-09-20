-- +goose Up
CREATE TABLE metrics (
    --id              SERIAL PRIMARY KEY,
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    record_date   DATE NOT NULL DEFAULT CURRENT_DATE,
    weight_kg       INTEGER,      -- e.g. 82.40
    muscle_mass_kg  INTEGER,      -- e.g. 38.10
    steps           INTEGER,           -- e.g. 10234
    sleep_score     SMALLINT,          -- 0-100
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT sleep_score_range CHECK (sleep_score BETWEEN 0 AND 100),
    CONSTRAINT one_entry_per_day UNIQUE (record_date)
);

-- +goose Down
DROP TABLE metrics;
