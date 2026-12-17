package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// Unit is how an ingredient line measures its quantity.
type Unit string

// The units.
const (
	Gram       Unit = "g"
	Kilogram   Unit = "kg"
	Millilitre Unit = "ml"
	Litre      Unit = "l"
	Tablespoon Unit = "tablespoon"
	Teaspoon   Unit = "teaspoon"
	Cup        Unit = "cup"
	Piece      Unit = "piece"
)

var units = []Unit{Gram, Kilogram, Millilitre, Litre, Tablespoon, Teaspoon, Cup, Piece}

// The bounds of a recipe's servings.
const (
	MinServings = 1
	MaxServings = 100
)

// MaxQuantity is the upper bound of a line's quantity, in any unit. It is far
// above any real recipe, to catch mistakes and keep the nutrition finite.
const MaxQuantity = 100_000

// IngredientLine is how much of one ingredient a recipe needs.
type IngredientLine struct {
	IngredientID int64
	// Quantity is in Unit. Both are unset for an amount to taste.
	Quantity *float64
	Unit     Unit
	// Note is how to prepare the ingredient, or empty.
	Note string
}

// ToTaste reports whether the line has no quantity.
func (l IngredientLine) ToTaste() bool { return l.Quantity == nil }

// Recipe is the instructions and ingredients for preparing something to eat,
// for a number of servings. Empty strings and nil times are unset.
type Recipe struct {
	ID          int64
	Name        string
	Description string
	Servings    int
	PrepMinutes *int
	CookMinutes *int
	Source      string
	Lines       []IngredientLine
	Steps       []string
}

// NewRecipe checks a recipe and returns it with its texts trimmed. It does not
// check that the ingredients exist: that needs the catalogue.
func NewRecipe(in Recipe) (Recipe, error) {
	v := &validator{}
	in.Name = v.name("name", in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Source = strings.TrimSpace(in.Source)
	v.servings("servings", in.Servings)
	v.minutes("prep_minutes", in.PrepMinutes)
	v.minutes("cook_minutes", in.CookMinutes)

	if len(in.Lines) == 0 {
		v.add("lines", "must have at least one ingredient line")
	}
	lines := make([]IngredientLine, len(in.Lines))
	for i, line := range in.Lines {
		lines[i] = v.line(fmt.Sprintf("lines[%d]", i), line)
	}
	in.Lines = lines

	if len(in.Steps) == 0 {
		v.add("steps", "must have at least one step")
	}
	steps := make([]string, len(in.Steps))
	for i, step := range in.Steps {
		steps[i] = strings.TrimSpace(step)
		if steps[i] == "" {
			v.add(fmt.Sprintf("steps[%d]", i), "must not be empty")
		}
	}
	in.Steps = steps

	if err := v.err(); err != nil {
		return Recipe{}, err
	}
	return in, nil
}

// Scaled returns the recipe for another number of servings, multiplying each
// quantity, to six significant figures so that it is never rounded away, and
// leaving lines to taste as they are.
func (r Recipe) Scaled(servings int) (Recipe, error) {
	v := &validator{}
	v.servings("servings", servings)
	if err := v.err(); err != nil {
		return Recipe{}, err
	}
	factor := float64(servings) / float64(r.Servings)
	lines := make([]IngredientLine, len(r.Lines))
	for i, line := range r.Lines {
		if !line.ToTaste() {
			quantity := significant(*line.Quantity * factor)
			line.Quantity = &quantity
		}
		lines[i] = line
	}
	r.Lines = lines
	r.Servings = servings
	return r, nil
}

func (v *validator) servings(field string, servings int) {
	if servings < MinServings || servings > MaxServings {
		v.add(field, fmt.Sprintf("must be between %d and %d", MinServings, MaxServings))
	}
}

func (v *validator) minutes(field string, value *int) {
	if value != nil && *value < 0 {
		v.add(field, "must not be negative")
	}
}

func (v *validator) line(field string, line IngredientLine) IngredientLine {
	line.Note = strings.TrimSpace(line.Note)
	switch {
	case line.Quantity == nil && line.Unit != "":
		v.add(field+".unit", "needs a quantity; leave out both for an amount to taste")
	case line.Quantity != nil && line.Unit == "":
		v.add(field+".unit", "is required with a quantity")
	case line.Unit != "" && !contains(units, line.Unit):
		v.add(field+".unit", fmt.Sprintf("%s is not a known unit", line.Unit))
	}
	v.positive(field+".quantity", line.Quantity, MaxQuantity)
	return line
}

// AllergensAndAnimalSources returns the allergens and animal sources of a recipe: those of the
// ingredients of all its lines, including lines to taste, in the canonical
// order. catalogue holds the ingredients the lines refer to.
func AllergensAndAnimalSources(r Recipe, catalogue map[int64]Ingredient) ([]Allergen, []AnimalSource) {
	hasAllergen := map[Allergen]bool{}
	hasSource := map[AnimalSource]bool{}
	for _, line := range r.Lines {
		ingredient := catalogue[line.IngredientID]
		for _, a := range ingredient.Allergens {
			hasAllergen[a] = true
		}
		for _, s := range ingredient.AnimalSources {
			hasSource[s] = true
		}
	}
	return inOrder(allergens, hasAllergen), inOrder(animalSources, hasSource)
}

func inOrder[T comparable](order []T, present map[T]bool) []T {
	result := []T{}
	for _, value := range order {
		if present[value] {
			result = append(result, value)
		}
	}
	return result
}

// significant rounds v to six significant figures, which hides floating-point
// noise such as 0.8999999999999999 without ever rounding v to zero.
func significant(v float64) float64 {
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(v, 'g', 6, 64), 64)
	if err != nil {
		return v
	}
	return rounded
}
