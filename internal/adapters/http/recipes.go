package httpadapter

import (
	"context"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
	"github.com/jmmorell/mealmanager/internal/app"
	"github.com/jmmorell/mealmanager/internal/domain"
)

func (s *server) CreateRecipe(ctx context.Context, req api.CreateRecipeRequestObject) (api.CreateRecipeResponseObject, error) {
	created, err := s.service.CreateRecipe(ctx, recipeFromInput(*req.Body))
	if err != nil {
		return nil, err
	}
	return api.CreateRecipe201JSONResponse(recipeToAPI(created)), nil
}

func (s *server) GetRecipe(ctx context.Context, req api.GetRecipeRequestObject) (api.GetRecipeResponseObject, error) {
	recipe, err := s.service.GetRecipe(ctx, req.Id, app.RecipeView{Servings: req.Params.Servings, Diet: req.Params.Diet})
	if err != nil {
		return nil, err
	}
	return api.GetRecipe200JSONResponse(recipeToAPI(recipe)), nil
}

func (s *server) ReplaceRecipe(ctx context.Context, req api.ReplaceRecipeRequestObject) (api.ReplaceRecipeResponseObject, error) {
	replaced, err := s.service.ReplaceRecipe(ctx, req.Id, recipeFromInput(*req.Body))
	if err != nil {
		return nil, err
	}
	return api.ReplaceRecipe200JSONResponse(recipeToAPI(replaced)), nil
}

func (s *server) DeleteRecipe(ctx context.Context, req api.DeleteRecipeRequestObject) (api.DeleteRecipeResponseObject, error) {
	if err := s.service.DeleteRecipe(ctx, req.Id); err != nil {
		return nil, err
	}
	return api.DeleteRecipe204Response{}, nil
}

func (s *server) RestoreRecipe(ctx context.Context, req api.RestoreRecipeRequestObject) (api.RestoreRecipeResponseObject, error) {
	if err := s.service.RestoreRecipe(ctx, req.Id); err != nil {
		return nil, err
	}
	return api.RestoreRecipe204Response{}, nil
}

func (s *server) ListRecipes(ctx context.Context, req api.ListRecipesRequestObject) (api.ListRecipesResponseObject, error) {
	page, err := s.service.ListRecipes(ctx, app.RecipeQuery{
		Name:    deref(req.Params.Name),
		Deleted: deref(req.Params.Deleted),
		Diet:    req.Params.Diet,
		Limit:   req.Params.Limit,
		Offset:  req.Params.Offset,
	})
	if err != nil {
		return nil, err
	}
	items := make([]api.RecipeSummary, len(page.Items))
	for i, r := range page.Items {
		items[i] = api.RecipeSummary{Id: r.ID, Name: r.Name, Servings: r.Servings}
	}
	return api.ListRecipes200JSONResponse{Items: items, Total: page.Total}, nil
}

func recipeFromInput(in api.RecipeInput) domain.Recipe {
	out := domain.Recipe{
		Name:        in.Name,
		Description: deref(in.Description),
		Servings:    in.Servings,
		PrepMinutes: in.PrepMinutes,
		CookMinutes: in.CookMinutes,
		Source:      deref(in.Source),
		Lines:       make([]domain.IngredientLine, len(in.Lines)),
		Steps:       in.Steps,
	}
	for i, line := range in.Lines {
		out.Lines[i] = domain.IngredientLine{
			IngredientID: line.IngredientId,
			Quantity:     line.Quantity,
			Unit:         domain.Unit(deref(line.Unit)),
			Note:         deref(line.Note),
		}
	}
	return out
}

func recipeToAPI(detail app.RecipeDetail) api.Recipe {
	r := detail.Recipe
	out := api.Recipe{
		Id:          r.ID,
		Name:        r.Name,
		Description: optional(r.Description),
		Servings:    r.Servings,
		PrepMinutes: r.PrepMinutes,
		CookMinutes: r.CookMinutes,
		Source:      optional(r.Source),
		Lines:       make([]api.IngredientLine, len(r.Lines)),
		Steps:       r.Steps,
	}
	out.Allergens = convert[api.Allergen](detail.Allergens)
	out.AnimalSources = convert[api.AnimalSource](detail.AnimalSources)
	out.NutritionPerServing = nutritionToAPI(detail.Nutrition)
	if detail.Fit != nil {
		out.DietFit = fitToAPI(*detail.Fit)
	}
	for i, line := range r.Lines {
		out.Lines[i] = api.IngredientLine{
			IngredientId:   line.IngredientID,
			IngredientName: detail.Ingredients[line.IngredientID].Name,
			Quantity:       line.Quantity,
			Note:           optional(line.Note),
		}
		if line.Unit != "" {
			unit := api.Unit(line.Unit)
			out.Lines[i].Unit = &unit
		}
	}
	return out
}

// optional returns nil for an empty string, which the API leaves out.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nutritionToAPI(n domain.NutritionPerServing) api.NutritionPerServing {
	out := api.NutritionPerServing{
		EnergyKcal:      n.EnergyKcal,
		EnergyKj:        n.EnergyKJ,
		Fat:             n.Fat,
		Saturates:       n.Saturates,
		Carbohydrate:    n.Carbohydrate,
		Sugars:          n.Sugars,
		Protein:         n.Protein,
		Salt:            n.Salt,
		Complete:        n.Complete(),
		IncompleteLines: make([]api.IncompleteLine, len(n.IncompleteLines)),
	}
	for i, line := range n.IncompleteLines {
		out.IncompleteLines[i] = api.IncompleteLine{Line: line.Line, Reason: api.IncompleteLineReason(line.Reason)}
	}
	return out
}

func fitToAPI(fit app.DietFit) *api.DietFit {
	out := &api.DietFit{DietId: fit.DietID, Fits: fit.Fits(), Violations: make([]api.Violation, len(fit.Violations))}
	for i, v := range fit.Violations {
		out.Violations[i] = api.Violation{Lines: v.Lines}
		if v.ExcludedAllergen != "" {
			allergen := api.Allergen(v.ExcludedAllergen)
			out.Violations[i].ExcludedAllergen = &allergen
		}
		if v.ExcludedAnimalSource != "" {
			source := api.AnimalSource(v.ExcludedAnimalSource)
			out.Violations[i].ExcludedAnimalSource = &source
		}
	}
	return out
}
