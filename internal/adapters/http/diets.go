package httpadapter

import (
	"context"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
	"github.com/jmmorell/mealmanager/internal/domain"
)

func (s *server) CreateDiet(ctx context.Context, req api.CreateDietRequestObject) (api.CreateDietResponseObject, error) {
	created, err := s.service.CreateDiet(ctx, dietFromInput(*req.Body))
	if err != nil {
		return nil, err
	}
	return api.CreateDiet201JSONResponse(dietToAPI(created)), nil
}

func (s *server) GetDiet(ctx context.Context, req api.GetDietRequestObject) (api.GetDietResponseObject, error) {
	diet, err := s.service.GetDiet(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return api.GetDiet200JSONResponse(dietToAPI(diet)), nil
}

func (s *server) ReplaceDiet(ctx context.Context, req api.ReplaceDietRequestObject) (api.ReplaceDietResponseObject, error) {
	replaced, err := s.service.ReplaceDiet(ctx, req.Id, dietFromInput(*req.Body))
	if err != nil {
		return nil, err
	}
	return api.ReplaceDiet200JSONResponse(dietToAPI(replaced)), nil
}

func (s *server) DeleteDiet(ctx context.Context, req api.DeleteDietRequestObject) (api.DeleteDietResponseObject, error) {
	if err := s.service.DeleteDiet(ctx, req.Id); err != nil {
		return nil, err
	}
	return api.DeleteDiet204Response{}, nil
}

func (s *server) ListDiets(ctx context.Context, req api.ListDietsRequestObject) (api.ListDietsResponseObject, error) {
	page, err := s.service.ListDiets(ctx, deref(req.Params.Name), req.Params.Limit, req.Params.Offset)
	if err != nil {
		return nil, err
	}
	items := make([]api.Diet, len(page.Items))
	for i, diet := range page.Items {
		items[i] = dietToAPI(diet)
	}
	return api.ListDiets200JSONResponse{Items: items, Total: page.Total}, nil
}

func dietFromInput(in api.DietInput) domain.Diet {
	out := domain.Diet{
		Name:                  in.Name,
		ExcludedAllergens:     convert[domain.Allergen](in.ExcludedAllergens),
		ExcludedAnimalSources: convert[domain.AnimalSource](in.ExcludedAnimalSources),
	}
	if in.Goals != nil {
		out.Goals = make([]domain.Goal, len(*in.Goals))
		for i, g := range *in.Goals {
			out.Goals[i] = domain.Goal{Nutrient: domain.Nutrient(g.Nutrient), Min: g.Min, Max: g.Max}
		}
	}
	return out
}

func dietToAPI(in domain.Diet) api.Diet {
	out := api.Diet{
		Id:                    in.ID,
		Name:                  in.Name,
		ExcludedAllergens:     convert[api.Allergen](in.ExcludedAllergens),
		ExcludedAnimalSources: convert[api.AnimalSource](in.ExcludedAnimalSources),
		Goals:                 make([]api.Goal, len(in.Goals)),
	}
	for i, g := range in.Goals {
		out.Goals[i] = api.Goal{Nutrient: api.Nutrient(g.Nutrient), Min: g.Min, Max: g.Max}
	}
	return out
}
