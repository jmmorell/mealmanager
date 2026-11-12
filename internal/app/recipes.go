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
	// ReplaceRecipe stores in, with its lines and steps, under in.ID. It returns
	// ErrNotFound if there is no recipe with that id, or it is deleted.
	ReplaceRecipe(ctx context.Context, in domain.Recipe) error
	// GetRecipe returns ErrNotFound if there is no recipe with id, or it is deleted.
	GetRecipe(ctx context.Context, id int64) (domain.Recipe, error)
	// ListRecipes returns a page of the recipes that filter selects, sorted
	// by name key, and how many it selects in all.
	ListRecipes(ctx context.Context, filter RecipeFilter, page domain.Page) ([]RecipeSummary, int, error)
	// DeleteRecipe marks the recipe deleted, keeping it. It returns ErrNotFound
	// if there is no recipe with id, or it is already deleted.
	DeleteRecipe(ctx context.Context, id int64) error
	// RestoreRecipe unmarks the recipe as deleted, if it is. It returns
	// ErrNotFound if there is no recipe with id.
	RestoreRecipe(ctx context.Context, id int64) error
}

// RecipeSummary identifies a recipe in a list.
type RecipeSummary struct {
	ID       int64
	Name     string
	Servings int
}

// RecipePage is a page of a list of recipes.
type RecipePage struct {
	Items []RecipeSummary
	// Total counts the matches across all pages.
	Total int
}

// RecipeFilter selects recipes for a list.
type RecipeFilter struct {
	// NameKey is a fragment of the domain.NameKey of their names.
	NameKey string
	// Deleted selects the deleted recipes instead of the others.
	Deleted bool
	// Diet, if set, keeps only the recipes that fit it.
	Diet *domain.Diet
}

// RecipeQuery is a request for a page of recipes. Unset fields take their
// defaults.
type RecipeQuery struct {
	// Name is a fragment of the names to match, ignoring case and accents.
	Name    string
	Deleted bool
	// Diet keeps only the recipes that fit the diet with this id.
	Diet          *int64
	Limit, Offset *int
}

// ListRecipes returns a page of the recipes that query asks for. A page out of
// bounds or a missing diet fails with a *domain.ValidationError.
func (s *Service) ListRecipes(ctx context.Context, query RecipeQuery) (RecipePage, error) {
	page, err := domain.NewPage(query.Limit, query.Offset)
	if err != nil {
		return RecipePage{}, fmt.Errorf("list recipes: %w", err)
	}
	filter := RecipeFilter{NameKey: domain.NameKey(query.Name), Deleted: query.Deleted}
	if query.Diet != nil {
		diet, err := s.dietForParameter(ctx, *query.Diet)
		if err != nil {
			return RecipePage{}, fmt.Errorf("list recipes: %w", err)
		}
		filter.Diet = &diet
	}
	items, total, err := s.db.ListRecipes(ctx, filter, page)
	if err != nil {
		return RecipePage{}, fmt.Errorf("list recipes: %w", err)
	}
	return RecipePage{Items: items, Total: total}, nil
}

// RecipeDetail is a recipe with the ingredients its lines refer to and the
// values computed from them.
type RecipeDetail struct {
	Recipe        domain.Recipe
	Ingredients   map[int64]domain.Ingredient
	Allergens     []domain.Allergen
	AnimalSources []domain.AnimalSource
	Nutrition     domain.NutritionPerServing
	// Fit is set when the view asked for a diet.
	Fit *DietFit
}

// DietFit is whether a recipe fits a diet.
type DietFit struct {
	DietID int64
	domain.Fit
}

func newRecipeDetail(recipe domain.Recipe, ingredients map[int64]domain.Ingredient) RecipeDetail {
	allergens, sources := domain.AllergensAndAnimalSources(recipe, ingredients)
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

// ReplaceRecipe replaces the recipe with id as a whole. It fails like
// CreateRecipe, or with ErrNotFound.
func (s *Service) ReplaceRecipe(ctx context.Context, id int64, in domain.Recipe) (RecipeDetail, error) {
	recipe, ingredients, err := s.validRecipe(ctx, in)
	if err != nil {
		return RecipeDetail{}, fmt.Errorf("replace recipe %d: %w", id, err)
	}
	recipe.ID = id
	if err := s.db.ReplaceRecipe(ctx, recipe); err != nil {
		return RecipeDetail{}, fmt.Errorf("replace recipe %d: %w", id, err)
	}
	return newRecipeDetail(recipe, ingredients), nil
}

// RecipeView is how to present a recipe: unset fields leave it as stored.
type RecipeView struct {
	// Servings scales the recipe; its nutrition per serving does not change.
	Servings *int
	// Diet adds whether the recipe fits the diet with this id.
	Diet *int64
}

// GetRecipe returns the recipe with id as view asks, or ErrNotFound. A view
// with servings out of bounds or a missing diet fails with a
// *domain.ValidationError.
func (s *Service) GetRecipe(ctx context.Context, id int64, view RecipeView) (RecipeDetail, error) {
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
	if view.Diet != nil {
		diet, err := s.dietForParameter(ctx, *view.Diet)
		if err != nil {
			return RecipeDetail{}, fmt.Errorf("get recipe %d: %w", id, err)
		}
		fit := domain.FitOf(recipe, ingredients, diet)
		detail.Fit = &DietFit{DietID: diet.ID, Fit: fit}
	}
	if view.Servings != nil {
		if detail.Recipe, err = recipe.Scaled(*view.Servings); err != nil {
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

// DeleteRecipe deletes the recipe with id, keeping it so that it can be
// restored. It returns ErrNotFound if there is none, or it is already deleted.
func (s *Service) DeleteRecipe(ctx context.Context, id int64) error {
	if err := s.db.DeleteRecipe(ctx, id); err != nil {
		return fmt.Errorf("delete recipe %d: %w", id, err)
	}
	return nil
}

// RestoreRecipe restores the recipe with id if it is deleted. It returns
// ErrNotFound if there is none.
func (s *Service) RestoreRecipe(ctx context.Context, id int64) error {
	if err := s.db.RestoreRecipe(ctx, id); err != nil {
		return fmt.Errorf("restore recipe %d: %w", id, err)
	}
	return nil
}
