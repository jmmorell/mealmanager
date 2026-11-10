-- +goose Up
-- name_key is domain.NameKey(name), for searching. deleted_at is set when the
-- recipe is deleted, which keeps it so that it can be restored.
CREATE TABLE recipes (
    id           INTEGER PRIMARY KEY,
    name         TEXT    NOT NULL,
    name_key     TEXT    NOT NULL,
    description  TEXT,
    servings     INTEGER NOT NULL,
    prep_minutes INTEGER,
    cook_minutes INTEGER,
    source       TEXT,
    deleted_at   TEXT
);

CREATE INDEX recipes_name_key ON recipes (name_key);

-- quantity and unit are both NULL for an amount to taste. An ingredient cannot
-- be deleted while a line, even of a deleted recipe, refers to it.
CREATE TABLE recipe_lines (
    recipe_id     INTEGER NOT NULL REFERENCES recipes (id) ON DELETE CASCADE,
    position      INTEGER NOT NULL,
    ingredient_id INTEGER NOT NULL REFERENCES ingredients (id) ON DELETE RESTRICT,
    quantity      REAL,
    unit          TEXT,
    note          TEXT,
    PRIMARY KEY (recipe_id, position)
);

CREATE INDEX recipe_lines_ingredient_id ON recipe_lines (ingredient_id);

CREATE TABLE recipe_steps (
    recipe_id INTEGER NOT NULL REFERENCES recipes (id) ON DELETE CASCADE,
    position  INTEGER NOT NULL,
    text      TEXT    NOT NULL,
    PRIMARY KEY (recipe_id, position)
);

-- +goose Down
DROP TABLE recipe_steps;
DROP TABLE recipe_lines;
DROP TABLE recipes;
