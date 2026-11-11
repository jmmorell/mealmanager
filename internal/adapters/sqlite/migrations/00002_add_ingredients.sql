-- +goose Up
-- allergens and animal_sources are JSON arrays of the domain's values.
-- name_key is domain.NameKey(name), which makes names unique ignoring case and
-- accents. The seven nutrition columns are all NULL or all set.
CREATE TABLE ingredients (
    id               INTEGER PRIMARY KEY,
    name             TEXT    NOT NULL,
    name_key         TEXT    NOT NULL UNIQUE,
    allergens        TEXT    NOT NULL,
    animal_sources   TEXT    NOT NULL,
    energy_kcal      REAL,
    fat              REAL,
    saturates        REAL,
    carbohydrate     REAL,
    sugars           REAL,
    protein          REAL,
    salt             REAL,
    density_g_per_ml REAL,
    piece_weight_g   REAL
);

-- +goose Down
DROP TABLE ingredients;
