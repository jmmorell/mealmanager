package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmmorell/mealmanager/internal/adapters/sqlite/sqlcgen"
	"github.com/jmmorell/mealmanager/internal/app"
	"github.com/jmmorell/mealmanager/internal/domain"
)

// CreateRecipe stores a new recipe, with its lines and steps, and returns its id.
func (db *DB) CreateRecipe(ctx context.Context, in domain.Recipe) (int64, error) {
	var id int64
	err := db.inTx(ctx, func(q *sqlcgen.Queries) error {
		var err error
		id, err = q.CreateRecipe(ctx, sqlcgen.CreateRecipeParams{
			Name:        in.Name,
			NameKey:     domain.NameKey(in.Name),
			Description: nullString(in.Description),
			Servings:    int64(in.Servings),
			PrepMinutes: nullInt(in.PrepMinutes),
			CookMinutes: nullInt(in.CookMinutes),
			Source:      nullString(in.Source),
		})
		if err != nil {
			return err
		}
		return writeLinesAndSteps(ctx, q, id, in)
	})
	if err != nil {
		return 0, fmt.Errorf("create recipe: %w", err)
	}
	return id, nil
}

// ReplaceRecipe stores in under in.ID, replacing its lines and steps, or
// returns app.ErrNotFound if there is no such recipe or it is deleted.
func (db *DB) ReplaceRecipe(ctx context.Context, in domain.Recipe) error {
	err := db.inTx(ctx, func(q *sqlcgen.Queries) error {
		rows, err := q.UpdateRecipe(ctx, sqlcgen.UpdateRecipeParams{
			ID:          in.ID,
			Name:        in.Name,
			NameKey:     domain.NameKey(in.Name),
			Description: nullString(in.Description),
			Servings:    int64(in.Servings),
			PrepMinutes: nullInt(in.PrepMinutes),
			CookMinutes: nullInt(in.CookMinutes),
			Source:      nullString(in.Source),
		})
		if err != nil {
			return err
		}
		if err := found(rows); err != nil {
			return err
		}
		if err := q.DeleteRecipeLines(ctx, in.ID); err != nil {
			return err
		}
		if err := q.DeleteRecipeSteps(ctx, in.ID); err != nil {
			return err
		}
		return writeLinesAndSteps(ctx, q, in.ID, in)
	})
	if err != nil {
		return fmt.Errorf("replace recipe %d: %w", in.ID, err)
	}
	return nil
}

// GetRecipe returns the recipe with id, or app.ErrNotFound if there is none or
// it is deleted.
func (db *DB) GetRecipe(ctx context.Context, id int64) (domain.Recipe, error) {
	row, err := db.queries.GetRecipe(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Recipe{}, app.ErrNotFound
	}
	if err != nil {
		return domain.Recipe{}, fmt.Errorf("get recipe %d: %w", id, err)
	}
	lines, err := db.queries.ListRecipeLines(ctx, id)
	if err != nil {
		return domain.Recipe{}, fmt.Errorf("get lines of recipe %d: %w", id, err)
	}
	steps, err := db.queries.ListRecipeSteps(ctx, id)
	if err != nil {
		return domain.Recipe{}, fmt.Errorf("get steps of recipe %d: %w", id, err)
	}

	recipe := domain.Recipe{
		ID:          row.ID,
		Name:        row.Name,
		Description: row.Description.String,
		Servings:    int(row.Servings),
		PrepMinutes: intPointer(row.PrepMinutes),
		CookMinutes: intPointer(row.CookMinutes),
		Source:      row.Source.String,
		Lines:       make([]domain.IngredientLine, len(lines)),
		Steps:       make([]string, len(steps)),
	}
	for i, line := range lines {
		recipe.Lines[i] = domain.IngredientLine{
			IngredientID: line.IngredientID,
			Quantity:     pointer(line.Quantity),
			Unit:         domain.Unit(line.Unit.String),
			Note:         line.Note.String,
		}
	}
	for i, step := range steps {
		recipe.Steps[i] = step.Text
	}
	return recipe, nil
}

// ListRecipes returns a page of the recipes that filter selects, and how
// many it selects in all.
func (db *DB) ListRecipes(ctx context.Context, filter app.RecipeFilter, page domain.Page) ([]app.RecipeSummary, int, error) {
	pattern := containing(filter.NameKey)
	if filter.Diet != nil {
		return db.listRecipesFitting(ctx, pattern, filter, page)
	}
	rows, err := db.queries.ListRecipes(ctx, sqlcgen.ListRecipesParams{
		Deleted: filter.Deleted, Pattern: pattern, RowLimit: int64(page.Limit), RowOffset: int64(page.Offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list recipes: %w", err)
	}
	total, err := db.queries.CountRecipes(ctx, sqlcgen.CountRecipesParams{Deleted: filter.Deleted, Pattern: pattern})
	if err != nil {
		return nil, 0, fmt.Errorf("count recipes: %w", err)
	}
	items := make([]app.RecipeSummary, len(rows))
	for i, row := range rows {
		items[i] = app.RecipeSummary{ID: row.ID, Name: row.Name, Servings: int(row.Servings)}
	}
	return items, int(total), nil
}

func (db *DB) listRecipesFitting(ctx context.Context, pattern string, filter app.RecipeFilter, page domain.Page) ([]app.RecipeSummary, int, error) {
	c, err := dietColumnsOf(*filter.Diet)
	if err != nil {
		return nil, 0, err
	}
	rows, err := db.queries.ListRecipesFittingDiet(ctx, sqlcgen.ListRecipesFittingDietParams{
		Deleted: filter.Deleted, ExcludedAllergens: c.excludedAllergens, ExcludedAnimalSources: c.excludedAnimalSources,
		Pattern: pattern, RowLimit: int64(page.Limit), RowOffset: int64(page.Offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list recipes fitting diet %d: %w", filter.Diet.ID, err)
	}
	total, err := db.queries.CountRecipesFittingDiet(ctx, sqlcgen.CountRecipesFittingDietParams{
		Deleted: filter.Deleted, ExcludedAllergens: c.excludedAllergens, ExcludedAnimalSources: c.excludedAnimalSources, Pattern: pattern,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count recipes fitting diet %d: %w", filter.Diet.ID, err)
	}
	items := make([]app.RecipeSummary, len(rows))
	for i, row := range rows {
		items[i] = app.RecipeSummary{ID: row.ID, Name: row.Name, Servings: int(row.Servings)}
	}
	return items, int(total), nil
}

// DeleteRecipe marks the recipe deleted, or returns app.ErrNotFound if there
// is no such recipe or it is already deleted.
func (db *DB) DeleteRecipe(ctx context.Context, id int64) error {
	rows, err := db.queries.DeleteRecipe(ctx, id)
	if err != nil {
		return fmt.Errorf("delete recipe %d: %w", id, err)
	}
	return found(rows)
}

// RestoreRecipe unmarks the recipe as deleted, or returns app.ErrNotFound if
// there is no such recipe.
func (db *DB) RestoreRecipe(ctx context.Context, id int64) error {
	rows, err := db.queries.RestoreRecipe(ctx, id)
	if err != nil {
		return fmt.Errorf("restore recipe %d: %w", id, err)
	}
	return found(rows)
}

func writeLinesAndSteps(ctx context.Context, q *sqlcgen.Queries, id int64, in domain.Recipe) error {
	for i, line := range in.Lines {
		err := q.CreateRecipeLine(ctx, sqlcgen.CreateRecipeLineParams{
			RecipeID:     id,
			Position:     int64(i),
			IngredientID: line.IngredientID,
			Quantity:     nullable(line.Quantity),
			Unit:         nullString(string(line.Unit)),
			Note:         nullString(line.Note),
		})
		if err != nil {
			return err
		}
	}
	for i, step := range in.Steps {
		err := q.CreateRecipeStep(ctx, sqlcgen.CreateRecipeStepParams{RecipeID: id, Position: int64(i), Text: step})
		if err != nil {
			return err
		}
	}
	return nil
}

// inTx runs fn in a transaction, which it commits if fn succeeds.
func (db *DB) inTx(ctx context.Context, fn func(q *sqlcgen.Queries) error) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(db.queries.WithTx(tx)); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

func nullString(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }

func nullInt(n *int) sql.NullInt64 {
	if n == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*n), Valid: true}
}

func intPointer(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}
