package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
	"github.com/jmmorell/mealmanager/internal/app"
	"github.com/jmmorell/mealmanager/internal/domain"
)

func newProblem(status int, code, detail string) api.Problem {
	return api.Problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Code:   code,
		Detail: &detail,
	}
}

// writeProblem sends an error from outside the generated handlers, where the
// strict response types are unavailable.
func writeProblem(w http.ResponseWriter, status int, code, detail string) {
	sendProblem(w, status, newProblem(status, code, detail))
}

// sendProblem sends a problem document, which may extend api.Problem.
func sendProblem(w http.ResponseWriter, status int, problem any) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	// The status is already sent, so an encoding failure cannot be reported.
	_ = json.NewEncoder(w).Encode(problem)
}

// writeError answers an error a handler returned. Handlers return use-case
// errors as they are, and this is the one place that turns them into problems.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var invalid *domain.ValidationError
	var nameTaken *app.IngredientNameTakenError
	var inUse *app.InUseError
	var dietNameTaken *app.DietNameTakenError
	switch {
	case errors.As(err, &invalid):
		sendProblem(w, http.StatusBadRequest, invalidProblem("The request is invalid. Read errors to correct it.", invalid.Fields))
	case errors.As(err, &nameTaken):
		sendProblem(w, http.StatusConflict, struct {
			api.Problem
			Ingredient api.Ingredient `json:"ingredient"`
		}{
			newProblem(http.StatusConflict, "ingredient_name_taken", "Another ingredient has this name. Reuse it."),
			ingredientToAPI(nameTaken.Existing),
		})
	case errors.As(err, &dietNameTaken):
		sendProblem(w, http.StatusConflict, struct {
			api.Problem
			Diet api.Diet `json:"diet"`
		}{
			newProblem(http.StatusConflict, "diet_name_taken", "Another diet has this name."),
			dietToAPI(dietNameTaken.Existing),
		})
	case errors.As(err, &inUse):
		recipes := make([]api.RecipeUse, len(inUse.Recipes))
		for i, r := range inUse.Recipes {
			recipes[i] = api.RecipeUse{Id: r.ID, Name: r.Name, Deleted: r.Deleted}
		}
		sendProblem(w, http.StatusConflict, struct {
			api.Problem
			Recipes []api.RecipeUse `json:"recipes"`
		}{
			newProblem(http.StatusConflict, "ingredient_in_use", "Recipes use this ingredient. Change them first."),
			recipes,
		})
	case errors.Is(err, app.ErrNotFound):
		writeProblem(w, http.StatusNotFound, "not_found", "The resource does not exist.")
	default:
		loggerFrom(r.Context()).ErrorContext(r.Context(), "handler failed", "error", err)
		writeInternalError(w)
	}
}

func invalidProblem(detail string, fields []domain.FieldError) api.Problem {
	problem := newProblem(http.StatusBadRequest, "invalid_request", detail)
	errs := make([]api.FieldError, len(fields))
	for i, f := range fields {
		errs[i] = api.FieldError{Field: f.Field, Message: f.Message}
	}
	problem.Errors = &errs
	return problem
}

func writeInternalError(w http.ResponseWriter) {
	writeProblem(w, http.StatusInternalServerError, "internal_error", "The service failed unexpectedly.")
}

// writeInvalidRequest answers a request the generated code could not decode:
// a malformed parameter is reported on that parameter, anything else on the body.
func writeInvalidRequest(w http.ResponseWriter, _ *http.Request, err error) {
	field := "body"
	var badFormat *api.InvalidParamFormatError
	var missing *api.RequiredParamError
	switch {
	case errors.As(err, &badFormat):
		field = badFormat.ParamName
	case errors.As(err, &missing):
		field = missing.ParamName
	}
	sendProblem(w, http.StatusBadRequest, invalidProblem("The request cannot be decoded.", []domain.FieldError{{Field: field, Message: err.Error()}}))
}
