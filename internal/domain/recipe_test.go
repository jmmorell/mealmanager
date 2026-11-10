package domain_test

import (
	"slices"
	"testing"

	"github.com/jmmorell/mealmanager/internal/domain"
)

func line(ingredient int64, quantity float64, unit domain.Unit) domain.IngredientLine {
	return domain.IngredientLine{IngredientID: ingredient, Quantity: &quantity, Unit: unit}
}

func toTaste(ingredient int64) domain.IngredientLine {
	return domain.IngredientLine{IngredientID: ingredient}
}

func TestARecipeHasTheAllergensAndAnimalSourcesOfAllItsLines(t *testing.T) {
	catalogue := map[int64]domain.Ingredient{
		1: {Allergens: []domain.Allergen{domain.Milk}, AnimalSources: []domain.AnimalSource{domain.AnimalDairy}},
		2: {Allergens: []domain.Allergen{domain.CerealsContainingGluten, domain.Eggs}, AnimalSources: []domain.AnimalSource{domain.AnimalEgg}},
		3: {Allergens: []domain.Allergen{domain.Milk, domain.Nuts}, AnimalSources: []domain.AnimalSource{domain.AnimalHoney, domain.AnimalDairy}},
	}
	recipe := domain.Recipe{Servings: 1, Lines: []domain.IngredientLine{
		line(1, 100, domain.Gram), line(2, 1, domain.Piece), toTaste(3),
	}}

	allergens, sources := domain.Contents(recipe, catalogue)

	if want := []domain.Allergen{domain.CerealsContainingGluten, domain.Eggs, domain.Milk, domain.Nuts}; !slices.Equal(allergens, want) {
		t.Errorf("allergens = %v, want %v", allergens, want)
	}
	if want := []domain.AnimalSource{domain.AnimalDairy, domain.AnimalEgg, domain.AnimalHoney}; !slices.Equal(sources, want) {
		t.Errorf("animal sources = %v, want %v", sources, want)
	}
}

func TestAPlantBasedAllergenFreeRecipeHasEmptyContents(t *testing.T) {
	catalogue := map[int64]domain.Ingredient{1: {Allergens: []domain.Allergen{}, AnimalSources: []domain.AnimalSource{}}}

	allergens, sources := domain.Contents(domain.Recipe{Lines: []domain.IngredientLine{toTaste(1)}}, catalogue)

	if allergens == nil || len(allergens) != 0 || sources == nil || len(sources) != 0 {
		t.Errorf("contents = %v, %v, want two empty sets", allergens, sources)
	}
}
