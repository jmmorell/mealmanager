package domain

// Allergen is one of the 14 substances that EU law requires food to declare.
type Allergen string

// The allergens, in the order of the EU list.
const (
	CerealsContainingGluten Allergen = "cereals_containing_gluten"
	Crustaceans             Allergen = "crustaceans"
	Eggs                    Allergen = "eggs"
	Fish                    Allergen = "fish"
	Peanuts                 Allergen = "peanuts"
	Soybeans                Allergen = "soybeans"
	Milk                    Allergen = "milk"
	Nuts                    Allergen = "nuts"
	Celery                  Allergen = "celery"
	Mustard                 Allergen = "mustard"
	Sesame                  Allergen = "sesame"
	Sulphites               Allergen = "sulphites"
	Lupin                   Allergen = "lupin"
	Molluscs                Allergen = "molluscs"
)

var allergens = []Allergen{
	CerealsContainingGluten, Crustaceans, Eggs, Fish, Peanuts, Soybeans, Milk,
	Nuts, Celery, Mustard, Sesame, Sulphites, Lupin, Molluscs,
}

// AnimalSource is a kind of animal product an ingredient contains.
type AnimalSource string

// The animal sources. An ingredient with none is plant-based.
const (
	AnimalMeat      AnimalSource = "meat"
	AnimalFish      AnimalSource = "fish"
	AnimalShellfish AnimalSource = "shellfish"
	AnimalDairy     AnimalSource = "dairy"
	AnimalEgg       AnimalSource = "egg"
	AnimalHoney     AnimalSource = "honey"
)

var animalSources = []AnimalSource{AnimalMeat, AnimalFish, AnimalShellfish, AnimalDairy, AnimalEgg, AnimalHoney}

// NutritionFacts are the EU nutrition label values per 100 g: energy in kcal,
// the rest in grams.
type NutritionFacts struct {
	EnergyKcal   float64
	Fat          float64
	Saturates    float64
	Carbohydrate float64
	Sugars       float64
	Protein      float64
	Salt         float64
}

// The upper bounds of an ingredient's values. They are far above any real food,
// to catch mistakes and keep every computed value finite.
const (
	// MaxEnergyKcal is per 100 g; pure fat has about 900.
	MaxEnergyKcal = 910
	// MaxNutrientGrams is per 100 g.
	MaxNutrientGrams = 100
	// MaxDensity is in g/ml.
	MaxDensity = 10
	// MaxPieceWeight is in grams.
	MaxPieceWeight = 100_000
)

// maxNutritionGrams is how much fat, carbohydrate, protein and salt may add up
// to in 100 g. Labels round each to as little as a whole gram, so the rounded
// values of a food with no water can exceed 100 g together.
const maxNutritionGrams = 102

// Ingredient is a food in the shared catalogue.
type Ingredient struct {
	ID            int64
	Name          string
	Allergens     []Allergen
	AnimalSources []AnimalSource
	// Nutrition, Density and PieceWeight are nil when unknown.
	Nutrition *NutritionFacts
	// Density is in g/ml.
	Density *float64
	// PieceWeight is the weight of one piece, in grams.
	PieceWeight *float64
}

// NewIngredient checks a description of an ingredient and returns it with its
// name trimmed and its allergens and animal sources as ordered sets. A nil
// Allergens or AnimalSources means the client left it out.
func NewIngredient(in Ingredient) (Ingredient, error) {
	v := &validator{}
	in.Name = v.name("name", in.Name)
	in.Allergens = set(v, "allergens", in.Allergens, allergens)
	in.AnimalSources = set(v, "animal_sources", in.AnimalSources, animalSources)
	if in.Nutrition != nil {
		v.nutrition("nutrition", *in.Nutrition)
	}
	v.positive("density_g_per_ml", in.Density, MaxDensity)
	v.positive("piece_weight_g", in.PieceWeight, MaxPieceWeight)
	if err := v.err(); err != nil {
		return Ingredient{}, err
	}
	return in, nil
}

// nutrition checks that a food with these nutrition facts can exist.
func (v *validator) nutrition(field string, n NutritionFacts) {
	before := len(v.fields)
	v.between(field+".energy_kcal", n.EnergyKcal, 0, MaxEnergyKcal)
	v.between(field+".fat", n.Fat, 0, MaxNutrientGrams)
	v.between(field+".saturates", n.Saturates, 0, MaxNutrientGrams)
	v.between(field+".carbohydrate", n.Carbohydrate, 0, MaxNutrientGrams)
	v.between(field+".sugars", n.Sugars, 0, MaxNutrientGrams)
	v.between(field+".protein", n.Protein, 0, MaxNutrientGrams)
	v.between(field+".salt", n.Salt, 0, MaxNutrientGrams)
	if len(v.fields) > before {
		// Comparing values that are wrong by themselves would only add noise.
		return
	}
	if n.Saturates > n.Fat {
		v.add(field+".saturates", "must not be more than fat, which includes them")
	}
	if n.Sugars > n.Carbohydrate {
		v.add(field+".sugars", "must not be more than carbohydrate, which includes them")
	}
	if n.Fat+n.Carbohydrate+n.Protein+n.Salt > maxNutritionGrams {
		v.add(field, "fat, carbohydrate, protein and salt must not add up to more than 100 g, give or take rounding")
	}
}
