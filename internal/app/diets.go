package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/jmmorell/mealmanager/internal/domain"
)

// DietStore is the port for storing diets.
type DietStore interface {
	CreateDiet(ctx context.Context, in domain.Diet) (domain.Diet, error)
	// ReplaceDiet stores in under in.ID, or returns ErrNotFound.
	ReplaceDiet(ctx context.Context, in domain.Diet) error
	// DeleteDiet returns ErrNotFound if there is no diet with id.
	DeleteDiet(ctx context.Context, id int64) error
	// GetDiet returns ErrNotFound if there is no diet with id.
	GetDiet(ctx context.Context, id int64) (domain.Diet, error)
	// GetDietByNameKey returns ErrNotFound if no diet has a name with this
	// domain.NameKey.
	GetDietByNameKey(ctx context.Context, key string) (domain.Diet, error)
	// ListDiets returns a page of the diets whose name key contains fragment,
	// sorted by name key, and how many match in all.
	ListDiets(ctx context.Context, fragment string, page domain.Page) ([]domain.Diet, int, error)
}

// DietPage is a page of a list of diets.
type DietPage struct {
	Items []domain.Diet
	// Total counts the matches across all pages.
	Total int
}

// ListDiets returns a page of the diets whose name contains name, ignoring
// case and accents. A nil limit or offset takes its default.
func (s *Service) ListDiets(ctx context.Context, name string, limit, offset *int) (DietPage, error) {
	page, err := domain.NewPage(limit, offset)
	if err != nil {
		return DietPage{}, fmt.Errorf("list diets: %w", err)
	}
	items, total, err := s.db.ListDiets(ctx, domain.NameKey(name), page)
	if err != nil {
		return DietPage{}, fmt.Errorf("list diets: %w", err)
	}
	return DietPage{Items: items, Total: total}, nil
}

// DietNameTakenError means another diet already has the name, ignoring case
// and accents.
type DietNameTakenError struct {
	Existing domain.Diet
}

func (e *DietNameTakenError) Error() string {
	return fmt.Sprintf("diet name taken by diet %d", e.Existing.ID)
}

// CreateDiet adds a diet. It returns a *domain.ValidationError if the diet is
// invalid, and a *DietNameTakenError if its name is in use.
func (s *Service) CreateDiet(ctx context.Context, in domain.Diet) (domain.Diet, error) {
	diet, err := domain.NewDiet(in)
	if err != nil {
		return domain.Diet{}, fmt.Errorf("create diet: %w", err)
	}
	if err := s.checkDietNameFree(ctx, diet.Name, 0); err != nil {
		return domain.Diet{}, fmt.Errorf("create diet: %w", err)
	}
	created, err := s.db.CreateDiet(ctx, diet)
	if err != nil {
		return domain.Diet{}, fmt.Errorf("create diet: %w", err)
	}
	return created, nil
}

// ReplaceDiet replaces the diet with id as a whole. It fails like CreateDiet,
// or with ErrNotFound, which it checks first.
func (s *Service) ReplaceDiet(ctx context.Context, id int64, in domain.Diet) (domain.Diet, error) {
	if _, err := s.db.GetDiet(ctx, id); err != nil {
		return domain.Diet{}, fmt.Errorf("replace diet %d: %w", id, err)
	}
	diet, err := domain.NewDiet(in)
	if err != nil {
		return domain.Diet{}, fmt.Errorf("replace diet %d: %w", id, err)
	}
	if err := s.checkDietNameFree(ctx, diet.Name, id); err != nil {
		return domain.Diet{}, fmt.Errorf("replace diet %d: %w", id, err)
	}
	diet.ID = id
	if err := s.db.ReplaceDiet(ctx, diet); err != nil {
		return domain.Diet{}, fmt.Errorf("replace diet %d: %w", id, err)
	}
	return diet, nil
}

// DeleteDiet deletes the diet with id for good, or returns ErrNotFound.
func (s *Service) DeleteDiet(ctx context.Context, id int64) error {
	if err := s.db.DeleteDiet(ctx, id); err != nil {
		return fmt.Errorf("delete diet %d: %w", id, err)
	}
	return nil
}

// GetDiet returns the diet with id, or ErrNotFound.
func (s *Service) GetDiet(ctx context.Context, id int64) (domain.Diet, error) {
	diet, err := s.db.GetDiet(ctx, id)
	if err != nil {
		return domain.Diet{}, fmt.Errorf("get diet %d: %w", id, err)
	}
	return diet, nil
}

// checkDietNameFree returns a *DietNameTakenError if a diet other than self
// has name, ignoring case and accents.
func (s *Service) checkDietNameFree(ctx context.Context, name string, self int64) error {
	existing, err := s.db.GetDietByNameKey(ctx, domain.NameKey(name))
	switch {
	case errors.Is(err, ErrNotFound):
		return nil
	case err != nil:
		return err
	case existing.ID != self:
		return &DietNameTakenError{Existing: existing}
	}
	return nil
}

// dietForParameter returns the diet that the diet parameter of a request
// names. It validates the parameter: a missing diet is a
// *domain.ValidationError on it, not ErrNotFound.
func (s *Service) dietForParameter(ctx context.Context, id int64) (domain.Diet, error) {
	diet, err := s.db.GetDiet(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return domain.Diet{}, &domain.ValidationError{Fields: []domain.FieldError{{Field: "diet", Message: "does not exist"}}}
	}
	return diet, err
}
