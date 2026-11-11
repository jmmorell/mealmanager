-- name: CreateDiet :one
INSERT INTO diets (name, name_key, excluded_allergens, excluded_animal_sources, goals)
VALUES (?, ?, ?, ?, ?)
RETURNING id;

-- name: GetDiet :one
SELECT * FROM diets WHERE id = ?;

-- name: GetDietByNameKey :one
SELECT * FROM diets WHERE name_key = ?;

-- name: ListDiets :many
-- pattern is a LIKE pattern over name_key that escapes with a backslash.
SELECT * FROM diets
WHERE name_key LIKE sqlc.arg(pattern) ESCAPE '\'
ORDER BY name_key, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountDiets :one
SELECT count(*) FROM diets
WHERE name_key LIKE sqlc.arg(pattern) ESCAPE '\';

-- name: UpdateDiet :execrows
UPDATE diets SET name = ?, name_key = ?, excluded_allergens = ?, excluded_animal_sources = ?, goals = ?
WHERE id = ?;

-- name: DeleteDiet :execrows
DELETE FROM diets WHERE id = ?;
