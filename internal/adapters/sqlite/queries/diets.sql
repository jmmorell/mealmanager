-- name: CreateDiet :one
INSERT INTO diets (name, name_key, excluded_allergens, excluded_animal_sources, goals)
VALUES (?, ?, ?, ?, ?)
RETURNING id;

-- name: GetDiet :one
SELECT * FROM diets WHERE id = ?;
