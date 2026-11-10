package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/jmmorell/mealmanager/internal/domain"
)

// RecipeStore is the port for storing recipes.
type RecipeStore interface {
	// CreateRecipe stores a new recipe and returns its id.
	CreateRecipe(ctx context.Context, in domain.Recipe) (int64, error)
	// GetRecipe returns ErrNotFound if there is no recipe with id, or it is deleted.
	GetRecipe(ctx context.Context, id int64) (domain.Recipe, error)
}

// RecipeDetail is a recipe with the ingredients its lines refer to and the
// values computed from them.
type RecipeDetail struct {
	Recipe        domain.Recipe
	Ingredients   map[int64]domain.Ingredient
	Allergens     []domain.Allergen
	AnimalSources []domain.AnimalSource
	Nutrition     domain.NutritionPerServing
}

func newRecipeDetail(recipe domain.Recipe, ingredients map[int64]domain.Ingredient) RecipeDetail {
	allergens, sources := domain.Contents(recipe, ingredients)
	return RecipeDetail{
		Recipe:        recipe,
		Ingredients:   ingredients,
		Allergens:     allergens,
		AnimalSources: sources,
		Nutrition:     domain.NutritionOf(recipe, ingredients),
	}
}

// CreateRecipe adds a recipe. It returns a *domain.ValidationError if the
// recipe is invalid, including a line that refers to a missing ingredient.
func (s *Service) CreateRecipe(ctx context.Context, in domain.Recipe) (RecipeDetail, error) {
	recipe, ingredients, err := s.validRecipe(ctx, in)
	if err != nil {
		return RecipeDetail{}, fmt.Errorf("create recipe: %w", err)
	}
	if recipe.ID, err = s.db.CreateRecipe(ctx, recipe); err != nil {
		return RecipeDetail{}, fmt.Errorf("create recipe: %w", err)
	}
	return newRecipeDetail(recipe, ingredients), nil
}

// GetRecipe returns the recipe with id, or ErrNotFound. If servings is not
// nil, the recipe is scaled to it, which may fail with a
// *domain.ValidationError; its nutrition per serving does not change.
func (s *Service) GetRecipe(ctx context.Context, id int64, servings *int) (RecipeDetail, error) {
	recipe, err := s.db.GetRecipe(ctx, id)
	if err != nil {
		return RecipeDetail{}, fmt.Errorf("get recipe %d: %w", id, err)
	}
	ingredients, missing, err := s.ingredientsOf(ctx, recipe.Lines)
	if err != nil {
		return RecipeDetail{}, fmt.Errorf("get recipe %d: %w", id, err)
	}
	if len(missing) > 0 {
		return RecipeDetail{}, fmt.Errorf("get recipe %d: lines refer to missing ingredients: %v", id, missing)
	}
	detail := newRecipeDetail(recipe, ingredients)
	if servings != nil {
		if detail.Recipe, err = recipe.Scaled(*servings); err != nil {
			return RecipeDetail{}, fmt.Errorf("get recipe %d: %w", id, err)
		}
	}
	return detail, nil
}

// validRecipe checks in, and that the ingredients of its lines exist, reporting
// every invalid field at once.
func (s *Service) validRecipe(ctx context.Context, in domain.Recipe) (domain.Recipe, map[int64]domain.Ingredient, error) {
	var fields []domain.FieldError
	recipe, err := domain.NewRecipe(in)
	var invalid *domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		fields = invalid.Fields
	case err != nil:
		return domain.Recipe{}, nil, err
	}
	ingredients, missing, err := s.ingredientsOf(ctx, in.Lines)
	if err != nil {
		return domain.Recipe{}, nil, err
	}
	fields = append(fields, missing...)
	if len(fields) > 0 {
		return domain.Recipe{}, nil, &domain.ValidationError{Fields: fields}
	}
	return recipe, ingredients, nil
}

// ingredientsOf returns the ingredients that lines refer to, and an error on
// each line whose ingredient does not exist.
func (s *Service) ingredientsOf(ctx context.Context, lines []domain.IngredientLine) (map[int64]domain.Ingredient, []domain.FieldError, error) {
	ingredients := map[int64]domain.Ingredient{}
	var missing []domain.FieldError
	for i, line := range lines {
		if _, known := ingredients[line.IngredientID]; known {
			continue
		}
		ingredient, err := s.db.GetIngredient(ctx, line.IngredientID)
		switch {
		case errors.Is(err, ErrNotFound):
			missing = append(missing, domain.FieldError{
				Field:   fmt.Sprintf("lines[%d].ingredient_id", i),
				Message: "does not exist",
			})
		case err != nil:
			return nil, nil, err
		default:
			ingredients[line.IngredientID] = ingredient
		}
	}
	return ingredients, missing, nil
}
