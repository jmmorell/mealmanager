package httpadapter_test

import (
	"net/http"
	"testing"
)

func TestFieldsTheContractDoesNotHaveAreInvalid(t *testing.T) {
	for name, tc := range map[string]struct {
		path, document string
		want           []string
	}{
		"ingredient, nested too": {
			"/v1/ingredients",
			`{"name": "Ou", "allergens": [], "animal_sources": [], "piece_weigth_g": 50, "nutrition": {"fibre": 1}}`,
			[]string{"piece_weigth_g", "nutrition.fibre"},
		},
		"recipe, inside a line": {
			"/v1/recipes",
			`{"name": "Ou dur", "servings": 1, "steps": ["Bullir-lo."], "lines": [{"ingredient_id": 1}, {"ingredient_id": 1, "qty": 2}], "time": 10}`,
			[]string{"lines[1].qty", "time"},
		},
		"diet, inside a goal": {
			"/v1/diets",
			`{"name": "Poca sal", "excluded_allergens": [], "excluded_animal_sources": [], "goals": [{"nutrient": "salt", "maximum": 5}], "vegan": true}`,
			[]string{"goals[0].maximum", "vegan"},
		},
		"a known field in another letter case": {
			"/v1/ingredients",
			`{"Name": "Ou", "allergens": [], "animal_sources": []}`,
			[]string{"Name"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			res := newTestServer(t).doJSON(http.MethodPost, tc.path, tc.document)

			body := assertMatchesSpec(t, http.MethodPost, tc.path, res)
			assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
			assertInvalidFields(t, body, tc.want...)
		})
	}
}

func TestReplacingChecksForUnknownFieldsLikeCreating(t *testing.T) {
	server := newTestServer(t)
	path := ingredientPath(server.createIngredient(t, flour))

	res := server.doJSON(http.MethodPut, path, `{"name": "Farina", "allergens": [], "animal_sources": [], "density": 0.5}`)

	body := assertMatchesSpec(t, http.MethodPut, path, res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "density")
}

func TestQueryParametersTheOperationDoesNotHaveAreInvalid(t *testing.T) {
	for path, want := range map[string][]string{
		"/v1/ingredients?limt=1&limit=1&nom=ou": {"limt", "nom"},
		"/v1/recipes/1?diets=1":                 {"diets"},
		"/v1/diets?deleted=true":                {"deleted"},
	} {
		t.Run(path, func(t *testing.T) {
			res := newTestServer(t).do(http.MethodGet, path, testAPIKey)

			body := assertMatchesSpec(t, http.MethodGet, path, res)
			assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
			assertInvalidFields(t, body, want...)
		})
	}
}

func TestOperationsWithoutInputsIgnoreQueryParameters(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/healthz?probe=1", "")

	assertMatchesSpec(t, http.MethodGet, "/healthz", res)
	assertStatus(t, res, http.StatusOK)
}

func TestTheAPIKeyIsCheckedBeforeUnknownParameters(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/v1/ingredients?limt=1", "")

	body := assertMatchesSpec(t, http.MethodGet, "/v1/ingredients", res)
	assertProblem(t, res, body, http.StatusUnauthorized, "unauthorized")
}
