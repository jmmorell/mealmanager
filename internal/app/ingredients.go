package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/jmmorell/mealmanager/internal/domain"
)

// IngredientStore is the port for storing the ingredient catalogue.
type IngredientStore interface {
	CreateIngredient(ctx context.Context, in domain.Ingredient) (domain.Ingredient, error)
	// ReplaceIngredient stores in under in.ID, or returns ErrNotFound.
	ReplaceIngredient(ctx context.Context, in domain.Ingredient) error
	// GetIngredient returns ErrNotFound if there is no ingredient with id.
	GetIngredient(ctx context.Context, id int64) (domain.Ingredient, error)
	// GetIngredientByNameKey returns ErrNotFound if no ingredient has a name
	// with this domain.NameKey.
	GetIngredientByNameKey(ctx context.Context, key string) (domain.Ingredient, error)
	// ListIngredients returns a page of the ingredients whose name key contains
	// fragment, sorted by name key, and how many match in all.
	ListIngredients(ctx context.Context, fragment string, page domain.Page) ([]domain.Ingredient, int, error)
}

// IngredientPage is a page of a list of ingredients.
type IngredientPage struct {
	Items []domain.Ingredient
	// Total counts the matches across all pages.
	Total int
}

// NameTakenError means another ingredient already has the name, ignoring case
// and accents.
type NameTakenError struct {
	Existing domain.Ingredient
}

func (e *NameTakenError) Error() string {
	return fmt.Sprintf("ingredient name taken by ingredient %d", e.Existing.ID)
}

// CreateIngredient adds an ingredient to the catalogue. It returns a
// *domain.ValidationError if the description is invalid, and a
// *NameTakenError if its name is already in use.
func (s *Service) CreateIngredient(ctx context.Context, in domain.Ingredient) (domain.Ingredient, error) {
	ingredient, err := domain.NewIngredient(in)
	if err != nil {
		return domain.Ingredient{}, fmt.Errorf("create ingredient: %w", err)
	}
	if err := s.checkNameFree(ctx, ingredient.Name, 0); err != nil {
		return domain.Ingredient{}, fmt.Errorf("create ingredient: %w", err)
	}
	created, err := s.db.CreateIngredient(ctx, ingredient)
	if err != nil {
		return domain.Ingredient{}, fmt.Errorf("create ingredient: %w", err)
	}
	return created, nil
}

// ReplaceIngredient replaces the description of the ingredient with id. It
// fails like CreateIngredient, or with ErrNotFound.
func (s *Service) ReplaceIngredient(ctx context.Context, id int64, in domain.Ingredient) (domain.Ingredient, error) {
	ingredient, err := domain.NewIngredient(in)
	if err != nil {
		return domain.Ingredient{}, fmt.Errorf("replace ingredient %d: %w", id, err)
	}
	if err := s.checkNameFree(ctx, ingredient.Name, id); err != nil {
		return domain.Ingredient{}, fmt.Errorf("replace ingredient %d: %w", id, err)
	}
	ingredient.ID = id
	if err := s.db.ReplaceIngredient(ctx, ingredient); err != nil {
		return domain.Ingredient{}, fmt.Errorf("replace ingredient %d: %w", id, err)
	}
	return ingredient, nil
}

// GetIngredient returns the ingredient with id, or ErrNotFound.
func (s *Service) GetIngredient(ctx context.Context, id int64) (domain.Ingredient, error) {
	ingredient, err := s.db.GetIngredient(ctx, id)
	if err != nil {
		return domain.Ingredient{}, fmt.Errorf("get ingredient %d: %w", id, err)
	}
	return ingredient, nil
}

// checkNameFree returns a *NameTakenError if an ingredient other than self
// has name, ignoring case and accents.
func (s *Service) checkNameFree(ctx context.Context, name string, self int64) error {
	existing, err := s.db.GetIngredientByNameKey(ctx, domain.NameKey(name))
	switch {
	case errors.Is(err, ErrNotFound):
		return nil
	case err != nil:
		return err
	case existing.ID != self:
		return &NameTakenError{Existing: existing}
	}
	return nil
}

// ListIngredients returns a page of the ingredients whose name contains name,
// ignoring case and accents. A nil limit or offset takes its default.
func (s *Service) ListIngredients(ctx context.Context, name string, limit, offset *int) (IngredientPage, error) {
	page, err := domain.NewPage(limit, offset)
	if err != nil {
		return IngredientPage{}, fmt.Errorf("list ingredients: %w", err)
	}
	items, total, err := s.db.ListIngredients(ctx, domain.NameKey(name), page)
	if err != nil {
		return IngredientPage{}, fmt.Errorf("list ingredients: %w", err)
	}
	return IngredientPage{Items: items, Total: total}, nil
}
