-- name: CreateDiet :one
INSERT INTO diets (name, name_key, excluded_allergens, excluded_animal_sources, goals)
VALUES (?, ?, ?, ?, ?)
RETURNING id;

-- name: GetDiet :one
SELECT * FROM diets WHERE id = ?;

-- name: GetDietByNameKey :one
SELECT * FROM diets WHERE name_key = ?;
