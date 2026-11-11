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
