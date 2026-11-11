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

-- name: ListRecipesUsingIngredient :many
-- Deleted recipes count too, so that restoring one never finds an ingredient missing.
SELECT DISTINCT r.id, r.name, r.name_key, CAST(r.deleted_at IS NOT NULL AS BOOLEAN) AS deleted
FROM recipes r JOIN recipe_lines l ON l.recipe_id = r.id
WHERE l.ingredient_id = ?
ORDER BY r.name_key, r.id;

-- name: DeleteIngredient :execrows
DELETE FROM ingredients WHERE id = ?;
