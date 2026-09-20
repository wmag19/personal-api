-- name: CreateEntry :one
INSERT INTO metrics (record_date, weight_kg, muscle_mass_kg, steps, sleep_score)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (record_date)
DO UPDATE SET
    weight_kg      = COALESCE(EXCLUDED.weight_kg, metrics.weight_kg),
    muscle_mass_kg = COALESCE(EXCLUDED.muscle_mass_kg, metrics.muscle_mass_kg),
    steps          = COALESCE(EXCLUDED.steps, metrics.steps),
    sleep_score    = COALESCE(EXCLUDED.sleep_score, metrics.sleep_score)
RETURNING *;
