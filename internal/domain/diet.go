package domain

import "fmt"

// Nutrient is one value of the nutrition facts that a goal can aim for.
type Nutrient string

// The nutrients, in the order of the EU nutrition label. Energy is in kcal,
// the rest in grams.
const (
	Energy       Nutrient = "energy_kcal"
	Fat          Nutrient = "fat"
	Saturates    Nutrient = "saturates"
	Carbohydrate Nutrient = "carbohydrate"
	Sugars       Nutrient = "sugars"
	Protein      Nutrient = "protein"
	Salt         Nutrient = "salt"
)

var nutrients = []Nutrient{Energy, Fat, Saturates, Carbohydrate, Sugars, Protein, Salt}

// Goal is a daily range that a meal plan aims for on one nutrient. Min, Max
// or both are set.
type Goal struct {
	Nutrient Nutrient
	Min      *float64
	Max      *float64
}

// Diet is a named set of constraints and goals. Its constraints exclude
// allergens and animal sources.
type Diet struct {
	ID                    int64
	Name                  string
	ExcludedAllergens     []Allergen
	ExcludedAnimalSources []AnimalSource
	Goals                 []Goal
}

// NewDiet checks a diet and returns it with its name trimmed and its
// exclusions as ordered sets. A nil exclusion list means the client left it
// out. A diet must constrain or aim for something.
func NewDiet(in Diet) (Diet, error) {
	v := &validator{}
	in.Name = v.name("name", in.Name)
	in.ExcludedAllergens = set(v, "excluded_allergens", in.ExcludedAllergens, allergens)
	in.ExcludedAnimalSources = set(v, "excluded_animal_sources", in.ExcludedAnimalSources, animalSources)

	seen := map[Nutrient]bool{}
	for i, goal := range in.Goals {
		field := fmt.Sprintf("goals[%d]", i)
		switch {
		case !contains(nutrients, goal.Nutrient):
			v.add(field+".nutrient", fmt.Sprintf("%s is not a known nutrient", goal.Nutrient))
		case seen[goal.Nutrient]:
			v.add(field+".nutrient", fmt.Sprintf("%s already has a goal", goal.Nutrient))
		}
		seen[goal.Nutrient] = true
		if goal.Min == nil && goal.Max == nil {
			v.add(field, "needs a min, a max or both")
		}
		v.notNegativeBound(field+".min", goal.Min)
		v.notNegativeBound(field+".max", goal.Max)
		if goal.Min != nil && goal.Max != nil && *goal.Min > *goal.Max {
			v.add(field+".max", "must not be less than min")
		}
	}

	if len(in.ExcludedAllergens) == 0 && len(in.ExcludedAnimalSources) == 0 && len(in.Goals) == 0 {
		v.add("goals", "a diet needs at least one constraint or goal")
	}
	if err := v.err(); err != nil {
		return Diet{}, err
	}
	if in.Goals == nil {
		in.Goals = []Goal{}
	}
	return in, nil
}

func (v *validator) notNegativeBound(field string, value *float64) {
	if value != nil {
		v.notNegative(field, *value)
	}
}

// Violation is one exclusion of a diet that a recipe breaks: either
// ExcludedAllergen or ExcludedAnimalSource is set. Lines are the indices of
// the lines whose ingredients contain it.
type Violation struct {
	ExcludedAllergen     Allergen
	ExcludedAnimalSource AnimalSource
	Lines                []int
}

// Fit says whether a recipe fits a diet, and why not.
type Fit struct {
	// Violations are in the order of the EU allergen list, then of the
	// animal sources. It is empty, not nil, when the recipe fits.
	Violations []Violation
}

// Fits reports whether the recipe satisfies every constraint of the diet.
func (f Fit) Fits() bool { return len(f.Violations) == 0 }

// FitOf checks a recipe against the constraints of a diet. Lines to taste
// count. catalogue holds the ingredients the lines refer to.
func FitOf(r Recipe, catalogue map[int64]Ingredient, d Diet) Fit {
	violations := []Violation{}
	for _, allergen := range allergens {
		if !contains(d.ExcludedAllergens, allergen) {
			continue
		}
		lines := linesContaining(r, catalogue, func(i Ingredient) bool { return contains(i.Allergens, allergen) })
		if len(lines) > 0 {
			violations = append(violations, Violation{ExcludedAllergen: allergen, Lines: lines})
		}
	}
	for _, source := range animalSources {
		if !contains(d.ExcludedAnimalSources, source) {
			continue
		}
		lines := linesContaining(r, catalogue, func(i Ingredient) bool { return contains(i.AnimalSources, source) })
		if len(lines) > 0 {
			violations = append(violations, Violation{ExcludedAnimalSource: source, Lines: lines})
		}
	}
	return Fit{Violations: violations}
}

func linesContaining(r Recipe, catalogue map[int64]Ingredient, has func(Ingredient) bool) []int {
	var lines []int
	for i, line := range r.Lines {
		if has(catalogue[line.IngredientID]) {
			lines = append(lines, i)
		}
	}
	return lines
}
