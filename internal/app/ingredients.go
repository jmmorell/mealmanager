package app

import (
	"context"
	"fmt"

	"github.com/jmmorell/mealmanager/internal/domain"
)

// IngredientStore is the port for storing the ingredient catalogue.
type IngredientStore interface {
	CreateIngredient(ctx context.Context, in domain.Ingredient) (domain.Ingredient, error)
	// GetIngredient returns ErrNotFound if there is no ingredient with id.
	GetIngredient(ctx context.Context, id int64) (domain.Ingredient, error)
}

// CreateIngredient adds an ingredient to the catalogue. It returns a
// *domain.ValidationError if the description is invalid.
func (s *Service) CreateIngredient(ctx context.Context, in domain.Ingredient) (domain.Ingredient, error) {
	ingredient, err := domain.NewIngredient(in)
	if err != nil {
		return domain.Ingredient{}, fmt.Errorf("create ingredient: %w", err)
	}
	created, err := s.db.CreateIngredient(ctx, ingredient)
	if err != nil {
		return domain.Ingredient{}, fmt.Errorf("create ingredient: %w", err)
	}
	return created, nil
}

// GetIngredient returns the ingredient with id, or ErrNotFound.
func (s *Service) GetIngredient(ctx context.Context, id int64) (domain.Ingredient, error) {
	ingredient, err := s.db.GetIngredient(ctx, id)
	if err != nil {
		return domain.Ingredient{}, fmt.Errorf("get ingredient %d: %w", id, err)
	}
	return ingredient, nil
}
