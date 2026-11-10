package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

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

// ReplaceIngredient stores in under in.ID, or returns app.ErrNotFound.
func (db *DB) ReplaceIngredient(ctx context.Context, in domain.Ingredient) error {
	p, err := ingredientParams(in)
	if err != nil {
		return err
	}
	rows, err := db.queries.UpdateIngredient(ctx, sqlcgen.UpdateIngredientParams{
		ID: in.ID, Name: p.Name, NameKey: p.NameKey, Allergens: p.Allergens, AnimalSources: p.AnimalSources,
		EnergyKcal: p.EnergyKcal, Fat: p.Fat, Saturates: p.Saturates, Carbohydrate: p.Carbohydrate,
		Sugars: p.Sugars, Protein: p.Protein, Salt: p.Salt,
		DensityGPerMl: p.DensityGPerMl, PieceWeightG: p.PieceWeightG,
	})
	if err != nil {
		return fmt.Errorf("replace ingredient %d: %w", in.ID, err)
	}
	if rows == 0 {
		return app.ErrNotFound
	}
	return nil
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

// ListIngredients returns a page of the ingredients whose name key contains
// fragment, and how many match in all.
func (db *DB) ListIngredients(ctx context.Context, fragment string, page domain.Page) ([]domain.Ingredient, int, error) {
	pattern := containing(fragment)
	rows, err := db.queries.ListIngredients(ctx, sqlcgen.ListIngredientsParams{
		Pattern: pattern, RowLimit: int64(page.Limit), RowOffset: int64(page.Offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list ingredients: %w", err)
	}
	total, err := db.queries.CountIngredients(ctx, pattern)
	if err != nil {
		return nil, 0, fmt.Errorf("count ingredients: %w", err)
	}
	items := make([]domain.Ingredient, len(rows))
	for i, row := range rows {
		if items[i], err = ingredientFrom(row); err != nil {
			return nil, 0, err
		}
	}
	return items, int(total), nil
}

// RecipesUsingIngredient returns the recipes, deleted ones included, with a
// line that refers to the ingredient.
func (db *DB) RecipesUsingIngredient(ctx context.Context, id int64) ([]app.RecipeUse, error) {
	rows, err := db.queries.ListRecipesUsingIngredient(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list recipes using ingredient %d: %w", id, err)
	}
	uses := make([]app.RecipeUse, len(rows))
	for i, row := range rows {
		uses[i] = app.RecipeUse{ID: row.ID, Name: row.Name, Deleted: row.Deleted}
	}
	return uses, nil
}

// DeleteIngredient deletes the ingredient, or returns app.ErrNotFound.
func (db *DB) DeleteIngredient(ctx context.Context, id int64) error {
	rows, err := db.queries.DeleteIngredient(ctx, id)
	if err != nil {
		return fmt.Errorf("delete ingredient %d: %w", id, err)
	}
	if rows == 0 {
		return app.ErrNotFound
	}
	return nil
}

// containing returns a LIKE pattern, escaped with a backslash, that matches
// any text containing fragment.
func containing(fragment string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(fragment)
	return "%" + escaped + "%"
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
