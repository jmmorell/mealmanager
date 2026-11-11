package app

import (
	"context"
	"fmt"

	"github.com/jmmorell/mealmanager/internal/domain"
)

// DietStore is the port for storing diets.
type DietStore interface {
	CreateDiet(ctx context.Context, in domain.Diet) (domain.Diet, error)
	// GetDiet returns ErrNotFound if there is no diet with id.
	GetDiet(ctx context.Context, id int64) (domain.Diet, error)
}

// CreateDiet adds a diet. It returns a *domain.ValidationError if the diet is
// invalid.
func (s *Service) CreateDiet(ctx context.Context, in domain.Diet) (domain.Diet, error) {
	diet, err := domain.NewDiet(in)
	if err != nil {
		return domain.Diet{}, fmt.Errorf("create diet: %w", err)
	}
	created, err := s.db.CreateDiet(ctx, diet)
	if err != nil {
		return domain.Diet{}, fmt.Errorf("create diet: %w", err)
	}
	return created, nil
}

// GetDiet returns the diet with id, or ErrNotFound.
func (s *Service) GetDiet(ctx context.Context, id int64) (domain.Diet, error) {
	diet, err := s.db.GetDiet(ctx, id)
	if err != nil {
		return domain.Diet{}, fmt.Errorf("get diet %d: %w", id, err)
	}
	return diet, nil
}
