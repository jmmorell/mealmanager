package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jmmorell/mealmanager/internal/adapters/sqlite/sqlcgen"
	"github.com/jmmorell/mealmanager/internal/app"
	"github.com/jmmorell/mealmanager/internal/domain"
)

// CreateIngredient stores a new ingredient and returns it with its id.
func (db *DB) CreateIngredient(ctx context.Context, in domain.Ingredient) (domain.Ingredient, error) {
	params, err := ingredientParams(in)
	if err != nil {
		return domain.Ingredient{}, err
	}
	id, err := db.queries.CreateIngredient(ctx, params)
	if err != nil {
		return domain.Ingredient{}, fmt.Errorf("create ingredient: %w", err)
	}
	in.ID = id
	return in, nil
}

// GetIngredient returns the ingredient with id, or app.ErrNotFound.
func (db *DB) GetIngredient(ctx context.Context, id int64) (domain.Ingredient, error) {
	row, err := db.queries.GetIngredient(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Ingredient{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Ingredient{}, fmt.Errorf("get ingredient %d: %w", id, err)
	}
	return ingredientFrom(row)
}

// GetIngredientByNameKey returns the ingredient whose name has this
// domain.NameKey, or app.ErrNotFound.
func (db *DB) GetIngredientByNameKey(ctx context.Context, key string) (domain.Ingredient, error) {
	row, err := db.queries.GetIngredientByNameKey(ctx, key)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Ingredient{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Ingredient{}, fmt.Errorf("get ingredient by name: %w", err)
	}
	return ingredientFrom(row)
}

func ingredientParams(in domain.Ingredient) (sqlcgen.CreateIngredientParams, error) {
	allergens, err := json.Marshal(in.Allergens)
	if err != nil {
		return sqlcgen.CreateIngredientParams{}, fmt.Errorf("encode allergens: %w", err)
	}
	sources, err := json.Marshal(in.AnimalSources)
	if err != nil {
		return sqlcgen.CreateIngredientParams{}, fmt.Errorf("encode animal sources: %w", err)
	}
	params := sqlcgen.CreateIngredientParams{
		Name:          in.Name,
		NameKey:       domain.NameKey(in.Name),
		Allergens:     string(allergens),
		AnimalSources: string(sources),
		DensityGPerMl: nullable(in.Density),
		PieceWeightG:  nullable(in.PieceWeight),
	}
	if n := in.Nutrition; n != nil {
		params.EnergyKcal = valid(n.EnergyKcal)
		params.Fat = valid(n.Fat)
		params.Saturates = valid(n.Saturates)
		params.Carbohydrate = valid(n.Carbohydrate)
		params.Sugars = valid(n.Sugars)
		params.Protein = valid(n.Protein)
		params.Salt = valid(n.Salt)
	}
	return params, nil
}

func ingredientFrom(row sqlcgen.Ingredient) (domain.Ingredient, error) {
	out := domain.Ingredient{
		ID:          row.ID,
		Name:        row.Name,
		Density:     pointer(row.DensityGPerMl),
		PieceWeight: pointer(row.PieceWeightG),
	}
	if err := json.Unmarshal([]byte(row.Allergens), &out.Allergens); err != nil {
		return domain.Ingredient{}, fmt.Errorf("decode allergens of ingredient %d: %w", row.ID, err)
	}
	if err := json.Unmarshal([]byte(row.AnimalSources), &out.AnimalSources); err != nil {
		return domain.Ingredient{}, fmt.Errorf("decode animal sources of ingredient %d: %w", row.ID, err)
	}
	if row.EnergyKcal.Valid {
		out.Nutrition = &domain.NutritionFacts{
			EnergyKcal:   row.EnergyKcal.Float64,
			Fat:          row.Fat.Float64,
			Saturates:    row.Saturates.Float64,
			Carbohydrate: row.Carbohydrate.Float64,
			Sugars:       row.Sugars.Float64,
			Protein:      row.Protein.Float64,
			Salt:         row.Salt.Float64,
		}
	}
	return out, nil
}

func valid(f float64) sql.NullFloat64 { return sql.NullFloat64{Float64: f, Valid: true} }

func nullable(f *float64) sql.NullFloat64 {
	if f == nil {
		return sql.NullFloat64{}
	}
	return valid(*f)
}

func pointer(f sql.NullFloat64) *float64 {
	if !f.Valid {
		return nil
	}
	return &f.Float64
}
