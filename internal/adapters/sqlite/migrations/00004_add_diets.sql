-- +goose Up
-- name_key is domain.NameKey(name), which makes names unique ignoring case and
-- accents. The exclusions are JSON arrays of the domain's values, and goals a
-- JSON array of {nutrient, min, max} objects.
CREATE TABLE diets (
    id                      INTEGER PRIMARY KEY,
    name                    TEXT NOT NULL,
    name_key                TEXT NOT NULL UNIQUE,
    excluded_allergens      TEXT NOT NULL,
    excluded_animal_sources TEXT NOT NULL,
    goals                   TEXT NOT NULL
);

-- +goose Down
DROP TABLE diets;
