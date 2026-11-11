package domain_test

import (
	"errors"
	"reflect"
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

	allergens, sources := domain.AllergensAndAnimalSources(recipe, catalogue)

	if want := []domain.Allergen{domain.CerealsContainingGluten, domain.Eggs, domain.Milk, domain.Nuts}; !slices.Equal(allergens, want) {
		t.Errorf("allergens = %v, want %v", allergens, want)
	}
	if want := []domain.AnimalSource{domain.AnimalDairy, domain.AnimalEgg, domain.AnimalHoney}; !slices.Equal(sources, want) {
		t.Errorf("animal sources = %v, want %v", sources, want)
	}
}

func TestAPlantBasedAllergenFreeRecipeHasEmptyContents(t *testing.T) {
	catalogue := map[int64]domain.Ingredient{1: {Allergens: []domain.Allergen{}, AnimalSources: []domain.AnimalSource{}}}

	allergens, sources := domain.AllergensAndAnimalSources(domain.Recipe{Lines: []domain.IngredientLine{toTaste(1)}}, catalogue)

	if allergens == nil || len(allergens) != 0 || sources == nil || len(sources) != 0 {
		t.Errorf("contents = %v, %v, want two empty sets", allergens, sources)
	}
}

func TestScalingARecipeMultipliesTheQuantitiesButNotThoseToTaste(t *testing.T) {
	recipe := domain.Recipe{Servings: 4, Steps: []string{"Fer-ho."}, Lines: []domain.IngredientLine{
		line(1, 6, domain.Piece), line(2, 0.6, domain.Kilogram), toTaste(3),
	}}

	scaled, err := recipe.Scaled(6)
	if err != nil {
		t.Fatal(err)
	}

	want := domain.Recipe{Servings: 6, Steps: []string{"Fer-ho."}, Lines: []domain.IngredientLine{
		line(1, 9, domain.Piece), line(2, 0.9, domain.Kilogram), toTaste(3),
	}}
	if !reflect.DeepEqual(scaled, want) {
		t.Errorf("scaled = %+v\nwant     %+v", scaled, want)
	}
	if *recipe.Lines[0].Quantity != 6 || recipe.Servings != 4 {
		t.Errorf("scaling changed the original recipe: %+v", recipe)
	}
}

func TestScalingNeverRoundsAQuantityAwayToNothing(t *testing.T) {
	recipe := domain.Recipe{Servings: 4, Lines: []domain.IngredientLine{line(1, 0.01, domain.Gram)}}

	scaled, err := recipe.Scaled(1)
	if err != nil {
		t.Fatal(err)
	}

	if got := *scaled.Lines[0].Quantity; got != 0.0025 {
		t.Errorf("quantity = %v, want 0.0025", got)
	}
}

func TestARecipeScalesOnlyToAValidNumberOfServings(t *testing.T) {
	for _, servings := range []int{0, 101} {
		_, err := domain.Recipe{Servings: 4}.Scaled(servings)
		var invalid *domain.ValidationError
		if !errors.As(err, &invalid) || invalid.Fields[0].Field != "servings" {
			t.Errorf("Scaled(%d) error = %v, want an invalid servings", servings, err)
		}
	}
}
