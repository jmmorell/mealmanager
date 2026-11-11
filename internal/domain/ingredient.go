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
	if n := in.Nutrition; n != nil {
		v.notNegative("nutrition.energy_kcal", n.EnergyKcal)
		v.notNegative("nutrition.fat", n.Fat)
		v.notNegative("nutrition.saturates", n.Saturates)
		v.notNegative("nutrition.carbohydrate", n.Carbohydrate)
		v.notNegative("nutrition.sugars", n.Sugars)
		v.notNegative("nutrition.protein", n.Protein)
		v.notNegative("nutrition.salt", n.Salt)
	}
	v.positive("density_g_per_ml", in.Density)
	v.positive("piece_weight_g", in.PieceWeight)
	if err := v.err(); err != nil {
		return Ingredient{}, err
	}
	return in, nil
}
