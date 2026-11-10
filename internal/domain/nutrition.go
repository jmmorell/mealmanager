package domain

import "math"

// Fixed conversions between units.
const (
	gramsPerKilogram      = 1000
	millilitresPerLitre   = 1000
	millilitresPerTbsp    = 15
	millilitresPerTsp     = 5
	millilitresPerCup     = 250
	defaultDensity        = 1.0 // g/ml
	kilojoulesPerKcal     = 4.184
	gramsPerNutritionBase = 100
)

// Grams converts a quantity of an ingredient to grams. Volumes convert through
// the ingredient's density, 1 g/ml if unknown, and pieces through its weight
// per piece. It reports false for pieces of an ingredient without one.
func Grams(quantity float64, unit Unit, ingredient Ingredient) (float64, bool) {
	density := defaultDensity
	if ingredient.Density != nil {
		density = *ingredient.Density
	}
	switch unit {
	case Gram:
		return quantity, true
	case Kilogram:
		return quantity * gramsPerKilogram, true
	case Millilitre:
		return quantity * density, true
	case Litre:
		return quantity * millilitresPerLitre * density, true
	case Tablespoon:
		return quantity * millilitresPerTbsp * density, true
	case Teaspoon:
		return quantity * millilitresPerTsp * density, true
	case Cup:
		return quantity * millilitresPerCup * density, true
	case Piece:
		if ingredient.PieceWeight == nil {
			return 0, false
		}
		return quantity * *ingredient.PieceWeight, true
	}
	return 0, false
}

// IncompleteReason is why a line does not count towards a recipe's nutrition.
type IncompleteReason string

// The reasons a line does not count.
const (
	NoQuantity    IncompleteReason = "no_quantity"
	NoNutrition   IncompleteReason = "no_nutrition"
	NoPieceWeight IncompleteReason = "no_piece_weight"
)

// IncompleteLine is a line, by its index in the recipe, that does not count
// towards the recipe's nutrition.
type IncompleteLine struct {
	Line   int
	Reason IncompleteReason
}

// NutritionPerServing is the nutrition of one serving of a recipe, rounded to
// hundredths, over the lines that count.
type NutritionPerServing struct {
	NutritionFacts
	EnergyKJ        float64
	IncompleteLines []IncompleteLine
}

// Complete reports whether every line counts.
func (n NutritionPerServing) Complete() bool { return len(n.IncompleteLines) == 0 }

// NutritionOf returns the nutrition per serving of a recipe. catalogue holds
// the ingredients the lines refer to.
func NutritionOf(r Recipe, catalogue map[int64]Ingredient) NutritionPerServing {
	var total NutritionFacts
	incomplete := []IncompleteLine{}
	for i, line := range r.Lines {
		ingredient := catalogue[line.IngredientID]
		if line.ToTaste() {
			incomplete = append(incomplete, IncompleteLine{Line: i, Reason: NoQuantity})
			continue
		}
		if ingredient.Nutrition == nil {
			incomplete = append(incomplete, IncompleteLine{Line: i, Reason: NoNutrition})
			continue
		}
		grams, ok := Grams(*line.Quantity, line.Unit, ingredient)
		if !ok {
			incomplete = append(incomplete, IncompleteLine{Line: i, Reason: NoPieceWeight})
			continue
		}
		total = total.plus(ingredient.Nutrition.times(grams / gramsPerNutritionBase))
	}

	perServing := total.times(1 / float64(r.Servings))
	return NutritionPerServing{
		NutritionFacts:  perServing.rounded(),
		EnergyKJ:        round(perServing.EnergyKcal * kilojoulesPerKcal),
		IncompleteLines: incomplete,
	}
}

func (n NutritionFacts) plus(o NutritionFacts) NutritionFacts {
	return NutritionFacts{
		EnergyKcal:   n.EnergyKcal + o.EnergyKcal,
		Fat:          n.Fat + o.Fat,
		Saturates:    n.Saturates + o.Saturates,
		Carbohydrate: n.Carbohydrate + o.Carbohydrate,
		Sugars:       n.Sugars + o.Sugars,
		Protein:      n.Protein + o.Protein,
		Salt:         n.Salt + o.Salt,
	}
}

func (n NutritionFacts) times(factor float64) NutritionFacts {
	return n.mapped(func(v float64) float64 { return v * factor })
}

func (n NutritionFacts) rounded() NutritionFacts { return n.mapped(round) }

func (n NutritionFacts) mapped(f func(float64) float64) NutritionFacts {
	return NutritionFacts{
		EnergyKcal:   f(n.EnergyKcal),
		Fat:          f(n.Fat),
		Saturates:    f(n.Saturates),
		Carbohydrate: f(n.Carbohydrate),
		Sugars:       f(n.Sugars),
		Protein:      f(n.Protein),
		Salt:         f(n.Salt),
	}
}

// round rounds to hundredths.
func round(v float64) float64 { return math.Round(v*100) / 100 }
