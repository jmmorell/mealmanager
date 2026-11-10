-- name: CreateRecipe :one
INSERT INTO recipes (name, name_key, description, servings, prep_minutes, cook_minutes, source)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id;

-- name: CreateRecipeLine :exec
INSERT INTO recipe_lines (recipe_id, position, ingredient_id, quantity, unit, note)
VALUES (?, ?, ?, ?, ?, ?);

-- name: CreateRecipeStep :exec
INSERT INTO recipe_steps (recipe_id, position, text) VALUES (?, ?, ?);

-- name: GetRecipe :one
SELECT * FROM recipes WHERE id = ? AND deleted_at IS NULL;

-- name: ListRecipeLines :many
SELECT * FROM recipe_lines WHERE recipe_id = ? ORDER BY position;

-- name: ListRecipeSteps :many
SELECT * FROM recipe_steps WHERE recipe_id = ? ORDER BY position;

-- name: ListRecipes :many
-- pattern is a LIKE pattern over name_key that escapes with a backslash.
SELECT id, name, servings FROM recipes
WHERE name_key LIKE sqlc.arg(pattern) ESCAPE '\' AND deleted_at IS NULL
ORDER BY name_key, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountRecipes :one
SELECT count(*) FROM recipes
WHERE name_key LIKE sqlc.arg(pattern) ESCAPE '\' AND deleted_at IS NULL;

-- name: UpdateRecipe :execrows
UPDATE recipes SET
    name = ?, name_key = ?, description = ?, servings = ?, prep_minutes = ?, cook_minutes = ?, source = ?
WHERE id = ? AND deleted_at IS NULL;

-- name: DeleteRecipeLines :exec
DELETE FROM recipe_lines WHERE recipe_id = ?;

-- name: DeleteRecipeSteps :exec
DELETE FROM recipe_steps WHERE recipe_id = ?;
