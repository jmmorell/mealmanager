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
