package domain_test

import (
	"reflect"
	"testing"

	"github.com/jmmorell/mealmanager/internal/domain"
)

func TestQuantitiesConvertToGrams(t *testing.T) {
	oil := domain.Ingredient{Density: ptr(0.92)}
	flour := domain.Ingredient{Density: ptr(0.53)}
	egg := domain.Ingredient{PieceWeight: ptr(50.0)}
	water := domain.Ingredient{}
	for name, tc := range map[string]struct {
		quantity   float64
		unit       domain.Unit
		ingredient domain.Ingredient
		want       float64
	}{
		"grams":                           {250, domain.Gram, water, 250},
		"kilograms":                       {0.6, domain.Kilogram, water, 600},
		"millilitres through density":     {100, domain.Millilitre, oil, 92},
		"litres at 1 g/ml by default":     {1, domain.Litre, water, 1000},
		"tablespoons are 15 ml":           {2, domain.Tablespoon, oil, 27.6},
		"teaspoons are 5 ml":              {3, domain.Teaspoon, water, 15},
		"cups are 250 ml":                 {1, domain.Cup, flour, 132.5},
		"pieces through the piece weight": {2, domain.Piece, egg, 100},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := domain.Grams(tc.quantity, tc.unit, tc.ingredient)
			if !ok || !near(got, tc.want) {
				t.Errorf("Grams = %v, %v; want %v, true", got, ok, tc.want)
			}
		})
	}
}

func TestPiecesOfAnIngredientWithoutAPieceWeightDoNotConvert(t *testing.T) {
	if got, ok := domain.Grams(2, domain.Piece, domain.Ingredient{}); ok {
		t.Errorf("Grams = %v, true; want no conversion", got)
	}
}

func TestNutritionPerServingCountsTheLinesItCanAndNamesTheRest(t *testing.T) {
	facts := func(kcal, fat, saturates, carbohydrate, sugars, protein, salt float64) *domain.NutritionFacts {
		return &domain.NutritionFacts{
			EnergyKcal: kcal, Fat: fat, Saturates: saturates, Carbohydrate: carbohydrate,
			Sugars: sugars, Protein: protein, Salt: salt,
		}
	}
	catalogue := map[int64]domain.Ingredient{
		1: {Nutrition: facts(100, 10, 1, 20, 5, 3, 0.5)},
		2: {Nutrition: facts(200, 0, 0, 0, 0, 20, 1), PieceWeight: ptr(50.0)},
		3: {Nutrition: facts(900, 100, 50, 0, 0, 0, 0)},
		4: {},
		5: {Nutrition: facts(50, 0, 0, 10, 10, 0, 0)},
	}
	recipe := domain.Recipe{Servings: 2, Lines: []domain.IngredientLine{
		line(1, 200, domain.Gram),
		line(2, 1, domain.Piece),
		toTaste(3),
		line(4, 100, domain.Gram),
		line(5, 2, domain.Piece),
	}}

	got := domain.NutritionOf(recipe, catalogue)

	want := domain.NutritionPerServing{
		NutritionFacts: domain.NutritionFacts{
			EnergyKcal: 150, Fat: 10, Saturates: 1, Carbohydrate: 20, Sugars: 5, Protein: 8, Salt: 0.75,
		},
		EnergyKJ: 627.6,
		IncompleteLines: []domain.IncompleteLine{
			{Line: 2, Reason: domain.NoQuantity},
			{Line: 3, Reason: domain.NoNutrition},
			{Line: 4, Reason: domain.NoPieceWeight},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("nutrition = %+v\nwant        %+v", got, want)
	}
	if got.Complete() {
		t.Error("nutrition is complete, want incomplete")
	}
}

func TestNutritionIsCompleteWhenEveryLineCountsAndIsRoundedToHundredths(t *testing.T) {
	catalogue := map[int64]domain.Ingredient{1: {Nutrition: &domain.NutritionFacts{EnergyKcal: 100, Protein: 1}}}
	recipe := domain.Recipe{Servings: 3, Lines: []domain.IngredientLine{line(1, 100, domain.Gram)}}

	got := domain.NutritionOf(recipe, catalogue)

	if !got.Complete() || got.IncompleteLines == nil || len(got.IncompleteLines) != 0 {
		t.Errorf("incomplete lines = %v, want none", got.IncompleteLines)
	}
	if got.EnergyKcal != 33.33 || got.EnergyKJ != 139.47 || got.Protein != 0.33 {
		t.Errorf("per serving = %v kcal, %v kJ, %v g protein; want 33.33, 139.47, 0.33", got.EnergyKcal, got.EnergyKJ, got.Protein)
	}
}

func ptr[T any](v T) *T { return &v }

func near(a, b float64) bool {
	const tolerance = 1e-9
	return a-b < tolerance && b-a < tolerance
}
