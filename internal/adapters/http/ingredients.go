package httpadapter

import (
	"context"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
	"github.com/jmmorell/mealmanager/internal/domain"
)

func (s *server) CreateIngredient(ctx context.Context, req api.CreateIngredientRequestObject) (api.CreateIngredientResponseObject, error) {
	in, err := ingredientFromInput(*req.Body)
	if err != nil {
		return nil, err
	}
	created, err := s.service.CreateIngredient(ctx, in)
	if err != nil {
		return nil, err
	}
	return api.CreateIngredient201JSONResponse(ingredientToAPI(created)), nil
}

func (s *server) GetIngredient(ctx context.Context, req api.GetIngredientRequestObject) (api.GetIngredientResponseObject, error) {
	ingredient, err := s.service.GetIngredient(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return api.GetIngredient200JSONResponse(ingredientToAPI(ingredient)), nil
}

func (s *server) ReplaceIngredient(ctx context.Context, req api.ReplaceIngredientRequestObject) (api.ReplaceIngredientResponseObject, error) {
	in, err := ingredientFromInput(*req.Body)
	if err != nil {
		return nil, err
	}
	replaced, err := s.service.ReplaceIngredient(ctx, req.Id, in)
	if err != nil {
		return nil, err
	}
	return api.ReplaceIngredient200JSONResponse(ingredientToAPI(replaced)), nil
}

func (s *server) DeleteIngredient(ctx context.Context, req api.DeleteIngredientRequestObject) (api.DeleteIngredientResponseObject, error) {
	if err := s.service.DeleteIngredient(ctx, req.Id); err != nil {
		return nil, err
	}
	return api.DeleteIngredient204Response{}, nil
}

func (s *server) ListIngredients(ctx context.Context, req api.ListIngredientsRequestObject) (api.ListIngredientsResponseObject, error) {
	page, err := s.service.ListIngredients(ctx, deref(req.Params.Name), req.Params.Limit, req.Params.Offset)
	if err != nil {
		return nil, err
	}
	items := make([]api.Ingredient, len(page.Items))
	for i, ingredient := range page.Items {
		items[i] = ingredientToAPI(ingredient)
	}
	return api.ListIngredients200JSONResponse{Items: items, Total: page.Total}, nil
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

// ingredientFromInput converts a request document. Nutrition values left out
// are a fault in the document's shape, like a malformed body, so they are
// reported here, before the domain checks the values.
func ingredientFromInput(in api.IngredientInput) (domain.Ingredient, error) {
	out := domain.Ingredient{
		Name:          in.Name,
		Allergens:     convert[domain.Allergen](in.Allergens),
		AnimalSources: convert[domain.AnimalSource](in.AnimalSources),
		Density:       in.DensityGPerMl,
		PieceWeight:   in.PieceWeightG,
	}
	if n := in.Nutrition; n != nil {
		var missing []domain.FieldError
		value := func(field string, v *float64) float64 {
			if v == nil {
				missing = append(missing, domain.FieldError{Field: "nutrition." + field, Message: "is required with the other nutrition facts"})
				return 0
			}
			return *v
		}
		out.Nutrition = &domain.NutritionFacts{
			EnergyKcal:   value("energy_kcal", n.EnergyKcal),
			Fat:          value("fat", n.Fat),
			Saturates:    value("saturates", n.Saturates),
			Carbohydrate: value("carbohydrate", n.Carbohydrate),
			Sugars:       value("sugars", n.Sugars),
			Protein:      value("protein", n.Protein),
			Salt:         value("salt", n.Salt),
		}
		if len(missing) > 0 {
			return domain.Ingredient{}, &domain.ValidationError{Fields: missing}
		}
	}
	return out, nil
}

func ingredientToAPI(in domain.Ingredient) api.Ingredient {
	out := api.Ingredient{
		Id:            in.ID,
		Name:          in.Name,
		Allergens:     convert[api.Allergen](in.Allergens),
		AnimalSources: convert[api.AnimalSource](in.AnimalSources),
		DensityGPerMl: in.Density,
		PieceWeightG:  in.PieceWeight,
	}
	if n := in.Nutrition; n != nil {
		out.Nutrition = &api.NutritionFacts{
			EnergyKcal: n.EnergyKcal, Fat: n.Fat, Saturates: n.Saturates,
			Carbohydrate: n.Carbohydrate, Sugars: n.Sugars, Protein: n.Protein, Salt: n.Salt,
		}
	}
	return out
}

// convert converts a list between the API's and the domain's string types. A
// nil list, which means a field was left out, stays nil.
func convert[To, From ~string](in []From) []To {
	if in == nil {
		return nil
	}
	out := make([]To, len(in))
	for i, v := range in {
		out[i] = To(v)
	}
	return out
}
