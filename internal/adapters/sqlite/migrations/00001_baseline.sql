-- Baseline with no tables: goose needs at least one migration to run.

-- +goose Up
SELECT 1;

-- +goose Down
SELECT 1;
