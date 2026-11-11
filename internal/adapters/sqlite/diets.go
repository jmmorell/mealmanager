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
	name, nameKey, allergens, animalSources, goals string
}

// CreateDiet stores a new diet and returns it with its id.
func (db *DB) CreateDiet(ctx context.Context, in domain.Diet) (domain.Diet, error) {
	c, err := dietColumnsOf(in)
	if err != nil {
		return domain.Diet{}, err
	}
	id, err := db.queries.CreateDiet(ctx, sqlcgen.CreateDietParams{
		Name: c.name, NameKey: c.nameKey, ExcludedAllergens: c.allergens,
		ExcludedAnimalSources: c.animalSources, Goals: c.goals,
	})
	if err != nil {
		return domain.Diet{}, fmt.Errorf("create diet: %w", err)
	}
	in.ID = id
	return in, nil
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
		allergens: encoded[0], animalSources: encoded[1], goals: encoded[2],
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
