package httpadapter

import (
	"context"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
	"github.com/jmmorell/mealmanager/internal/domain"
)

func (s *server) CreateIngredient(ctx context.Context, req api.CreateIngredientRequestObject) (api.CreateIngredientResponseObject, error) {
	created, err := s.service.CreateIngredient(ctx, ingredientFromInput(*req.Body))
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
	replaced, err := s.service.ReplaceIngredient(ctx, req.Id, ingredientFromInput(*req.Body))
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

func ingredientFromInput(in api.IngredientInput) domain.Ingredient {
	out := domain.Ingredient{
		Name:        in.Name,
		Density:     in.DensityGPerMl,
		PieceWeight: in.PieceWeightG,
	}
	if in.Allergens != nil {
		out.Allergens = make([]domain.Allergen, len(in.Allergens))
		for i, a := range in.Allergens {
			out.Allergens[i] = domain.Allergen(a)
		}
	}
	if in.AnimalSources != nil {
		out.AnimalSources = make([]domain.AnimalSource, len(in.AnimalSources))
		for i, a := range in.AnimalSources {
			out.AnimalSources[i] = domain.AnimalSource(a)
		}
	}
	if n := in.Nutrition; n != nil {
		out.Nutrition = &domain.NutritionFacts{
			EnergyKcal: n.EnergyKcal, Fat: n.Fat, Saturates: n.Saturates,
			Carbohydrate: n.Carbohydrate, Sugars: n.Sugars, Protein: n.Protein, Salt: n.Salt,
		}
	}
	return out
}

func ingredientToAPI(in domain.Ingredient) api.Ingredient {
	out := api.Ingredient{
		Id:            in.ID,
		Name:          in.Name,
		Allergens:     make([]api.Allergen, len(in.Allergens)),
		AnimalSources: make([]api.AnimalSource, len(in.AnimalSources)),
		DensityGPerMl: in.Density,
		PieceWeightG:  in.PieceWeight,
	}
	for i, a := range in.Allergens {
		out.Allergens[i] = api.Allergen(a)
	}
	for i, a := range in.AnimalSources {
		out.AnimalSources[i] = api.AnimalSource(a)
	}
	if n := in.Nutrition; n != nil {
		out.Nutrition = &api.NutritionFacts{
			EnergyKcal: n.EnergyKcal, Fat: n.Fat, Saturates: n.Saturates,
			Carbohydrate: n.Carbohydrate, Sugars: n.Sugars, Protein: n.Protein, Salt: n.Salt,
		}
	}
	return out
}
