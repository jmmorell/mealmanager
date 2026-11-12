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

// storedGoal is how a goal is kept in the goals JSON column.
type storedGoal struct {
	Nutrient domain.Nutrient `json:"nutrient"`
	Min      *float64        `json:"min,omitempty"`
	Max      *float64        `json:"max,omitempty"`
}

// dietColumns are a diet's values as stored.
type dietColumns struct {
	name, nameKey, excludedAllergens, excludedAnimalSources, goals string
}

// CreateDiet stores a new diet and returns it with its id.
func (db *DB) CreateDiet(ctx context.Context, in domain.Diet) (domain.Diet, error) {
	c, err := dietColumnsOf(in)
	if err != nil {
		return domain.Diet{}, err
	}
	id, err := db.queries.CreateDiet(ctx, sqlcgen.CreateDietParams{
		Name: c.name, NameKey: c.nameKey, ExcludedAllergens: c.excludedAllergens,
		ExcludedAnimalSources: c.excludedAnimalSources, Goals: c.goals,
	})
	if err != nil {
		return domain.Diet{}, fmt.Errorf("create diet: %w", err)
	}
	in.ID = id
	return in, nil
}

// ReplaceDiet stores in under in.ID, or returns app.ErrNotFound.
func (db *DB) ReplaceDiet(ctx context.Context, in domain.Diet) error {
	c, err := dietColumnsOf(in)
	if err != nil {
		return err
	}
	rows, err := db.queries.UpdateDiet(ctx, sqlcgen.UpdateDietParams{
		ID: in.ID, Name: c.name, NameKey: c.nameKey, ExcludedAllergens: c.excludedAllergens,
		ExcludedAnimalSources: c.excludedAnimalSources, Goals: c.goals,
	})
	if err != nil {
		return fmt.Errorf("replace diet %d: %w", in.ID, err)
	}
	return found(rows)
}

// DeleteDiet deletes the diet, or returns app.ErrNotFound.
func (db *DB) DeleteDiet(ctx context.Context, id int64) error {
	rows, err := db.queries.DeleteDiet(ctx, id)
	if err != nil {
		return fmt.Errorf("delete diet %d: %w", id, err)
	}
	return found(rows)
}

// GetDiet returns the diet with id, or app.ErrNotFound.
func (db *DB) GetDiet(ctx context.Context, id int64) (domain.Diet, error) {
	row, err := db.queries.GetDiet(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Diet{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Diet{}, fmt.Errorf("get diet %d: %w", id, err)
	}
	return dietFrom(row)
}

// GetDietByNameKey returns the diet whose name has this domain.NameKey, or
// app.ErrNotFound.
func (db *DB) GetDietByNameKey(ctx context.Context, key string) (domain.Diet, error) {
	row, err := db.queries.GetDietByNameKey(ctx, key)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Diet{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Diet{}, fmt.Errorf("get diet by name: %w", err)
	}
	return dietFrom(row)
}

// ListDiets returns a page of the diets whose name key contains fragment, and
// how many match in all.
func (db *DB) ListDiets(ctx context.Context, fragment string, page domain.Page) ([]domain.Diet, int, error) {
	pattern := containing(fragment)
	rows, err := db.queries.ListDiets(ctx, sqlcgen.ListDietsParams{
		Pattern: pattern, RowLimit: int64(page.Limit), RowOffset: int64(page.Offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list diets: %w", err)
	}
	total, err := db.queries.CountDiets(ctx, pattern)
	if err != nil {
		return nil, 0, fmt.Errorf("count diets: %w", err)
	}
	items := make([]domain.Diet, len(rows))
	for i, row := range rows {
		if items[i], err = dietFrom(row); err != nil {
			return nil, 0, err
		}
	}
	return items, int(total), nil
}

func dietColumnsOf(in domain.Diet) (dietColumns, error) {
	goals := make([]storedGoal, len(in.Goals))
	for i, g := range in.Goals {
		goals[i] = storedGoal(g)
	}
	encoded := make([]string, 3)
	for i, value := range []any{in.ExcludedAllergens, in.ExcludedAnimalSources, goals} {
		b, err := json.Marshal(value)
		if err != nil {
			return dietColumns{}, fmt.Errorf("encode diet: %w", err)
		}
		encoded[i] = string(b)
	}
	return dietColumns{
		name: in.Name, nameKey: domain.NameKey(in.Name),
		excludedAllergens: encoded[0], excludedAnimalSources: encoded[1], goals: encoded[2],
	}, nil
}

func dietFrom(row sqlcgen.Diet) (domain.Diet, error) {
	out := domain.Diet{ID: row.ID, Name: row.Name}
	var goals []storedGoal
	for _, c := range []struct {
		column string
		into   any
	}{
		{row.ExcludedAllergens, &out.ExcludedAllergens},
		{row.ExcludedAnimalSources, &out.ExcludedAnimalSources},
		{row.Goals, &goals},
	} {
		if err := json.Unmarshal([]byte(c.column), c.into); err != nil {
			return domain.Diet{}, fmt.Errorf("decode diet %d: %w", row.ID, err)
		}
	}
	out.Goals = make([]domain.Goal, len(goals))
	for i, g := range goals {
		out.Goals[i] = domain.Goal(g)
	}
	return out, nil
}
