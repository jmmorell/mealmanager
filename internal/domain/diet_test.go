package domain_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/jmmorell/mealmanager/internal/domain"
)

func invalidFields(t *testing.T, err error) []string {
	t.Helper()
	var invalid *domain.ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("error = %v, want a *domain.ValidationError", err)
	}
	fields := make([]string, len(invalid.Fields))
	for i, f := range invalid.Fields {
		fields[i] = f.Field
	}
	slices.Sort(fields)
	return fields
}

func TestADietIsStoredWithItsExclusionsAsOrderedSets(t *testing.T) {
	diet, err := domain.NewDiet(domain.Diet{
		Name:                  " Vegana sense gluten ",
		ExcludedAllergens:     []domain.Allergen{domain.Milk, domain.CerealsContainingGluten, domain.Milk},
		ExcludedAnimalSources: []domain.AnimalSource{domain.AnimalHoney, domain.AnimalMeat},
		Goals:                 []domain.Goal{{Nutrient: domain.Salt, Max: ptr(5.0)}},
	})
	if err != nil {
		t.Fatal(err)
	}

	want := domain.Diet{
		Name:                  "Vegana sense gluten",
		ExcludedAllergens:     []domain.Allergen{domain.CerealsContainingGluten, domain.Milk},
		ExcludedAnimalSources: []domain.AnimalSource{domain.AnimalMeat, domain.AnimalHoney},
		Goals:                 []domain.Goal{{Nutrient: domain.Salt, Max: ptr(5.0)}},
	}
	if !reflect.DeepEqual(diet, want) {
		t.Errorf("diet = %+v\nwant   %+v", diet, want)
	}
}

func TestADietWithOnlyGoalsOrOnlyConstraintsIsValid(t *testing.T) {
	for name, diet := range map[string]domain.Diet{
		"goals": {
			Name: "Hipocalòrica", ExcludedAllergens: []domain.Allergen{}, ExcludedAnimalSources: []domain.AnimalSource{},
			Goals: []domain.Goal{{Nutrient: domain.Energy, Min: ptr(1200.0), Max: ptr(1500.0)}},
		},
		"constraints": {
			Name: "Sense gluten", ExcludedAllergens: []domain.Allergen{domain.CerealsContainingGluten},
			ExcludedAnimalSources: []domain.AnimalSource{},
		},
	} {
		if _, err := domain.NewDiet(diet); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestADietThatRestrictsNothingIsInvalid(t *testing.T) {
	_, err := domain.NewDiet(domain.Diet{Name: "Res", ExcludedAllergens: []domain.Allergen{}, ExcludedAnimalSources: []domain.AnimalSource{}})

	if got, want := invalidFields(t, err), []string{"goals"}; !slices.Equal(got, want) {
		t.Errorf("invalid fields = %v, want %v", got, want)
	}
}

func TestADietReportsEveryInvalidGoal(t *testing.T) {
	_, err := domain.NewDiet(domain.Diet{
		Name:                  "",
		ExcludedAllergens:     []domain.Allergen{"gluten"},
		ExcludedAnimalSources: nil,
		Goals: []domain.Goal{
			{Nutrient: domain.Protein},
			{Nutrient: domain.Fat, Min: ptr(80.0), Max: ptr(60.0)},
			{Nutrient: domain.Sugars, Min: ptr(-1.0)},
			{Nutrient: domain.Fat, Max: ptr(70.0)},
			{Nutrient: "fibre", Max: ptr(30.0)},
		},
	})

	got := invalidFields(t, err)
	want := []string{
		"excluded_allergens[0]", "excluded_animal_sources",
		"goals[0]", "goals[1].max", "goals[2].min", "goals[3].nutrient", "goals[4].nutrient",
		"name",
	}
	if !slices.Equal(got, want) {
		t.Errorf("invalid fields = %v\nwant %v", got, want)
	}
}

func TestAnUnfitRecipeNamesEachExclusionItBreaksAndTheLinesThatBreakIt(t *testing.T) {
	catalogue := map[int64]domain.Ingredient{
		1: {Allergens: []domain.Allergen{domain.Eggs}, AnimalSources: []domain.AnimalSource{domain.AnimalEgg}},
		2: {Allergens: []domain.Allergen{}, AnimalSources: []domain.AnimalSource{}},
		3: {Allergens: []domain.Allergen{domain.Milk}, AnimalSources: []domain.AnimalSource{domain.AnimalDairy}},
	}
	recipe := domain.Recipe{Lines: []domain.IngredientLine{
		line(1, 2, domain.Piece), line(2, 300, domain.Gram), toTaste(3), line(1, 1, domain.Piece),
	}}
	diet := domain.Diet{
		ExcludedAllergens:     []domain.Allergen{domain.CerealsContainingGluten, domain.Eggs, domain.Milk},
		ExcludedAnimalSources: []domain.AnimalSource{domain.AnimalDairy, domain.AnimalEgg},
	}

	fit := domain.FitOf(recipe, catalogue, diet)

	want := []domain.Violation{
		{ExcludedAllergen: domain.Eggs, Lines: []int{0, 3}},
		{ExcludedAllergen: domain.Milk, Lines: []int{2}},
		{ExcludedAnimalSource: domain.AnimalDairy, Lines: []int{2}},
		{ExcludedAnimalSource: domain.AnimalEgg, Lines: []int{0, 3}},
	}
	if !reflect.DeepEqual(fit.Violations, want) {
		t.Errorf("violations = %+v\nwant         %+v", fit.Violations, want)
	}
	if fit.Fits() {
		t.Error("recipe fits, want it not to")
	}
}

func TestARecipeWithNothingExcludedFits(t *testing.T) {
	catalogue := map[int64]domain.Ingredient{1: {Allergens: []domain.Allergen{domain.Nuts}, AnimalSources: []domain.AnimalSource{}}}
	diet := domain.Diet{ExcludedAllergens: []domain.Allergen{domain.Milk}, ExcludedAnimalSources: []domain.AnimalSource{domain.AnimalMeat}}

	fit := domain.FitOf(domain.Recipe{Lines: []domain.IngredientLine{toTaste(1)}}, catalogue, diet)

	if !fit.Fits() || fit.Violations == nil || len(fit.Violations) != 0 {
		t.Errorf("fit = %+v, want it to fit with no violations", fit)
	}
}

func TestAnEmptyDietIsReportedAlongsideOtherInvalidFields(t *testing.T) {
	_, err := domain.NewDiet(domain.Diet{Name: "", ExcludedAllergens: []domain.Allergen{}, ExcludedAnimalSources: []domain.AnimalSource{}})

	if got, want := invalidFields(t, err), []string{"goals", "name"}; !slices.Equal(got, want) {
		t.Errorf("invalid fields = %v, want %v", got, want)
	}
}

func TestViolationsFollowTheCanonicalOrderWhateverTheDietsOrder(t *testing.T) {
	catalogue := map[int64]domain.Ingredient{
		1: {Allergens: []domain.Allergen{domain.Milk, domain.Eggs}, AnimalSources: []domain.AnimalSource{domain.AnimalEgg, domain.AnimalDairy}},
	}
	diet := domain.Diet{
		ExcludedAllergens:     []domain.Allergen{domain.Milk, domain.Eggs},
		ExcludedAnimalSources: []domain.AnimalSource{domain.AnimalEgg, domain.AnimalDairy},
	}

	fit := domain.FitOf(domain.Recipe{Lines: []domain.IngredientLine{toTaste(1)}}, catalogue, diet)

	want := []domain.Violation{
		{ExcludedAllergen: domain.Eggs, Lines: []int{0}},
		{ExcludedAllergen: domain.Milk, Lines: []int{0}},
		{ExcludedAnimalSource: domain.AnimalDairy, Lines: []int{0}},
		{ExcludedAnimalSource: domain.AnimalEgg, Lines: []int{0}},
	}
	if !reflect.DeepEqual(fit.Violations, want) {
		t.Errorf("violations = %+v\nwant         %+v", fit.Violations, want)
	}
}
