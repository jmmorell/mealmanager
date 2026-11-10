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
