package domain_test

import (
	"slices"
	"testing"

	"github.com/jmmorell/mealmanager/internal/domain"
)

// food is a valid ingredient with these nutrition facts.
func food(facts domain.NutritionFacts) domain.Ingredient {
	return domain.Ingredient{
		Name:          "Aliment",
		Allergens:     []domain.Allergen{},
		AnimalSources: []domain.AnimalSource{},
		Nutrition:     &facts,
	}
}

func TestImpossibleNutritionFactsAreInvalid(t *testing.T) {
	for name, tc := range map[string]struct {
		facts domain.NutritionFacts
		want  []string
	}{
		"more energy than pure fat": {
			domain.NutritionFacts{EnergyKcal: 911},
			[]string{"nutrition.energy_kcal"},
		},
		"more than 100 g of a nutrient": {
			domain.NutritionFacts{Fat: 101, Saturates: 101, Carbohydrate: 101, Sugars: 101, Protein: 101, Salt: 101},
			[]string{
				"nutrition.carbohydrate", "nutrition.fat", "nutrition.protein",
				"nutrition.salt", "nutrition.saturates", "nutrition.sugars",
			},
		},
		"more saturates than fat": {
			domain.NutritionFacts{Fat: 10, Saturates: 10.1},
			[]string{"nutrition.saturates"},
		},
		"more sugars than carbohydrate": {
			domain.NutritionFacts{Carbohydrate: 10, Sugars: 10.1},
			[]string{"nutrition.sugars"},
		},
		"more than 100 g in all, beyond what rounding explains": {
			domain.NutritionFacts{Fat: 40, Carbohydrate: 40, Protein: 20, Salt: 2.1},
			[]string{"nutrition"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := domain.NewIngredient(food(tc.facts))

			if got := invalidFields(t, err); !slices.Equal(got, tc.want) {
				t.Errorf("invalid fields = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestExtremeButRealNutritionFactsAreValid(t *testing.T) {
	for name, facts := range map[string]domain.NutritionFacts{
		"lard":                           {EnergyKcal: 902, Fat: 100, Saturates: 39.2},
		"sugar":                          {EnergyKcal: 400, Carbohydrate: 100, Sugars: 100},
		"salt":                           {Salt: 100},
		"a label rounded to whole grams": {EnergyKcal: 560, Fat: 34, Saturates: 34, Carbohydrate: 34, Sugars: 34, Protein: 33, Salt: 0.5},
	} {
		if _, err := domain.NewIngredient(food(facts)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestAnIngredientsDensityAndPieceWeightHaveAMaximum(t *testing.T) {
	ingredient := food(domain.NutritionFacts{})
	ingredient.Density = ptr(10.1)
	ingredient.PieceWeight = ptr(100_001.0)

	_, err := domain.NewIngredient(ingredient)

	if got, want := invalidFields(t, err), []string{"density_g_per_ml", "piece_weight_g"}; !slices.Equal(got, want) {
		t.Errorf("invalid fields = %v, want %v", got, want)
	}
}
