-- name: CreateIngredient :one
INSERT INTO ingredients (
    name, name_key, allergens, animal_sources,
    energy_kcal, fat, saturates, carbohydrate, sugars, protein, salt,
    density_g_per_ml, piece_weight_g
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: GetIngredient :one
SELECT * FROM ingredients WHERE id = ?;

-- name: GetIngredientByNameKey :one
SELECT * FROM ingredients WHERE name_key = ?;

-- name: ListIngredients :many
-- pattern is a LIKE pattern over name_key that escapes with a backslash.
SELECT * FROM ingredients
WHERE name_key LIKE sqlc.arg(pattern) ESCAPE '\'
ORDER BY name_key, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountIngredients :one
SELECT count(*) FROM ingredients
WHERE name_key LIKE sqlc.arg(pattern) ESCAPE '\';

-- name: UpdateIngredient :execrows
UPDATE ingredients SET
    name = ?, name_key = ?, allergens = ?, animal_sources = ?,
    energy_kcal = ?, fat = ?, saturates = ?, carbohydrate = ?, sugars = ?, protein = ?, salt = ?,
    density_g_per_ml = ?, piece_weight_g = ?
WHERE id = ?;
