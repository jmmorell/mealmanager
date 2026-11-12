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
-- deleted selects the deleted recipes instead of the others.
SELECT id, name, servings FROM recipes
WHERE ((deleted_at IS NOT NULL) = CAST(sqlc.arg(deleted) AS BOOLEAN)) AND (name_key LIKE sqlc.arg(pattern) ESCAPE '\')
ORDER BY name_key, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountRecipes :one
SELECT count(*) FROM recipes
WHERE ((deleted_at IS NOT NULL) = CAST(sqlc.arg(deleted) AS BOOLEAN)) AND (name_key LIKE sqlc.arg(pattern) ESCAPE '\');

-- name: UpdateRecipe :execrows
UPDATE recipes SET
    name = ?, name_key = ?, description = ?, servings = ?, prep_minutes = ?, cook_minutes = ?, source = ?
WHERE id = ? AND deleted_at IS NULL;

-- name: DeleteRecipeLines :exec
DELETE FROM recipe_lines WHERE recipe_id = ?;

-- name: DeleteRecipeSteps :exec
DELETE FROM recipe_steps WHERE recipe_id = ?;

-- name: DeleteRecipe :execrows
UPDATE recipes SET deleted_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
WHERE id = ? AND deleted_at IS NULL;

-- name: RestoreRecipe :execrows
UPDATE recipes SET deleted_at = NULL WHERE id = ?;

-- name: ListRecipesFittingDiet :many
-- Like ListRecipes, keeping only the recipes with no line whose ingredient
-- contains a value of excluded_allergens or excluded_animal_sources, which are
-- JSON arrays.
SELECT r.id, r.name, r.servings FROM recipes r
WHERE ((r.deleted_at IS NOT NULL) = CAST(sqlc.arg(deleted) AS BOOLEAN))
  AND (NOT EXISTS (
    SELECT 1 FROM recipe_lines l JOIN ingredients i ON i.id = l.ingredient_id
    WHERE l.recipe_id = r.id
      AND (EXISTS (SELECT 1 FROM json_each(i.allergens) a JOIN json_each(CAST(sqlc.arg(excluded_allergens) AS TEXT)) x ON x.value = a.value)
        OR EXISTS (SELECT 1 FROM json_each(i.animal_sources) s JOIN json_each(CAST(sqlc.arg(excluded_animal_sources) AS TEXT)) y ON y.value = s.value))
  ))
  AND (r.name_key LIKE sqlc.arg(pattern) ESCAPE '\')
ORDER BY r.name_key, r.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountRecipesFittingDiet :one
SELECT count(*) FROM recipes r
WHERE ((r.deleted_at IS NOT NULL) = CAST(sqlc.arg(deleted) AS BOOLEAN))
  AND (NOT EXISTS (
    SELECT 1 FROM recipe_lines l JOIN ingredients i ON i.id = l.ingredient_id
    WHERE l.recipe_id = r.id
      AND (EXISTS (SELECT 1 FROM json_each(i.allergens) a JOIN json_each(CAST(sqlc.arg(excluded_allergens) AS TEXT)) x ON x.value = a.value)
        OR EXISTS (SELECT 1 FROM json_each(i.animal_sources) s JOIN json_each(CAST(sqlc.arg(excluded_animal_sources) AS TEXT)) y ON y.value = s.value))
  ))
  AND (r.name_key LIKE sqlc.arg(pattern) ESCAPE '\');
