package httpadapter_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
)

const flour = `{
	"name": "Farina de blat",
	"allergens": ["cereals_containing_gluten"],
	"animal_sources": [],
	"nutrition": {"energy_kcal": 364, "fat": 1, "saturates": 0.2, "carbohydrate": 76, "sugars": 0.3, "protein": 10, "salt": 0},
	"density_g_per_ml": 0.53
}`

func TestACreatedIngredientCanBeReadBack(t *testing.T) {
	server := newTestServer(t)

	res := server.doJSON(http.MethodPost, "/v1/ingredients", flour)
	body := assertMatchesSpec(t, http.MethodPost, "/v1/ingredients", res)
	assertStatus(t, res, http.StatusCreated)
	var created api.Ingredient
	decode(t, body, &created)
	if created.Id == 0 {
		t.Fatalf("created ingredient has no id: %s", body)
	}

	path := ingredientPath(created.Id)
	res = server.do(http.MethodGet, path, testAPIKey)
	body = assertMatchesSpec(t, http.MethodGet, path, res)
	assertStatus(t, res, http.StatusOK)
	assertJSONEqual(t, body, `{
		"id": `+itoa(created.Id)+`,
		"name": "Farina de blat",
		"allergens": ["cereals_containing_gluten"],
		"animal_sources": [],
		"nutrition": {"energy_kcal": 364, "fat": 1, "saturates": 0.2, "carbohydrate": 76, "sugars": 0.3, "protein": 10, "salt": 0},
		"density_g_per_ml": 0.53
	}`)
}

func TestAnIngredientWithoutOptionalFactsIsPlantBasedAndAllergenFree(t *testing.T) {
	server := newTestServer(t)

	res := server.doJSON(http.MethodPost, "/v1/ingredients", `{"name": "Ceba", "allergens": [], "animal_sources": []}`)

	body := assertMatchesSpec(t, http.MethodPost, "/v1/ingredients", res)
	assertStatus(t, res, http.StatusCreated)
	var created api.Ingredient
	decode(t, body, &created)
	assertJSONEqual(t, body, `{"id": `+itoa(created.Id)+`, "name": "Ceba", "allergens": [], "animal_sources": []}`)
}

func TestCreatingAnIngredientReportsEveryInvalidField(t *testing.T) {
	res := newTestServer(t).doJSON(http.MethodPost, "/v1/ingredients", `{
		"name": "  ",
		"allergens": ["gluten"],
		"nutrition": {"energy_kcal": -1, "fat": 1, "saturates": 0, "carbohydrate": 0, "sugars": 0, "protein": 0, "salt": 0},
		"density_g_per_ml": 0,
		"piece_weight_g": -5
	}`)

	body := assertMatchesSpec(t, http.MethodPost, "/v1/ingredients", res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body,
		"name", "allergens[0]", "animal_sources", "nutrition.energy_kcal", "density_g_per_ml", "piece_weight_g")
}

func TestAnUndecodableBodyIsAnInvalidRequestOnTheBody(t *testing.T) {
	res := newTestServer(t).doJSON(http.MethodPost, "/v1/ingredients", `{"name": `)

	body := assertMatchesSpec(t, http.MethodPost, "/v1/ingredients", res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "body")
}

func TestReadingAMissingIngredientIsNotFound(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/v1/ingredients/999", testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, "/v1/ingredients/999", res)
	assertProblem(t, res, body, http.StatusNotFound, "not_found")
}

func TestAMalformedIdentifierIsAnInvalidRequestOnThePathParameter(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/v1/ingredients/abc", testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, "/v1/ingredients/1", res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "id")
}

func ingredientPath(id int64) string { return "/v1/ingredients/" + itoa(id) }

func TestRepeatedAllergensAndAnimalSourcesCollapseIntoSets(t *testing.T) {
	res := newTestServer(t).doJSON(http.MethodPost, "/v1/ingredients",
		`{"name": "Ou", "allergens": ["eggs", "eggs"], "animal_sources": ["egg", "egg"]}`)

	body := assertMatchesSpec(t, http.MethodPost, "/v1/ingredients", res)
	assertStatus(t, res, http.StatusCreated)
	var created api.Ingredient
	decode(t, body, &created)
	got, _ := json.Marshal(struct {
		A []api.Allergen     `json:"a"`
		S []api.AnimalSource `json:"s"`
	}{created.Allergens, created.AnimalSources})
	assertJSONEqual(t, got, `{"a": ["eggs"], "s": ["egg"]}`)
}

func TestAnIngredientNameIsTakenRegardlessOfCaseAndAccents(t *testing.T) {
	server := newTestServer(t)
	id := server.createIngredient(t, `{"name": "Pèsols", "allergens": [], "animal_sources": []}`)

	res := server.doJSON(http.MethodPost, "/v1/ingredients", `{"name": " PESOLS ", "allergens": [], "animal_sources": []}`)

	body := assertMatchesSpec(t, http.MethodPost, "/v1/ingredients", res)
	assertProblem(t, res, body, http.StatusConflict, "ingredient_name_taken")
	var problem struct {
		Ingredient api.Ingredient `json:"ingredient"`
	}
	decode(t, body, &problem)
	if problem.Ingredient.Id != id || problem.Ingredient.Name != "Pèsols" {
		t.Errorf("problem names ingredient %+v, want the existing Pèsols (id %d)", problem.Ingredient, id)
	}
}

// createIngredient stores an ingredient and returns its id.
func (s *testServer) createIngredient(t *testing.T, document string) int64 {
	t.Helper()
	res := s.doJSON(http.MethodPost, "/v1/ingredients", document)
	body := readBody(t, res)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create ingredient: status %d: %s", res.StatusCode, body)
	}
	var created api.Ingredient
	decode(t, body, &created)
	return created.Id
}

func (s *testServer) createIngredientsNamed(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		s.createIngredient(t, `{"name": "`+name+`", "allergens": [], "animal_sources": []}`)
	}
}

// listedNames returns the names in a list response and its total.
func listedNames(t *testing.T, body []byte) ([]string, int) {
	t.Helper()
	var list struct {
		Items []struct {
			Name string `json:"name"`
		} `json:"items"`
		Total int `json:"total"`
	}
	decode(t, body, &list)
	names := []string{}
	for _, item := range list.Items {
		names = append(names, item.Name)
	}
	return names, list.Total
}

func TestIngredientsAreListedByNameWithTheirTotal(t *testing.T) {
	server := newTestServer(t)
	server.createIngredientsNamed(t, "Ou", "all", "Ceba", "Àpit")

	res := server.do(http.MethodGet, "/v1/ingredients", testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, "/v1/ingredients", res)
	assertStatus(t, res, http.StatusOK)
	names, total := listedNames(t, body)
	if want := []string{"all", "Àpit", "Ceba", "Ou"}; !slices.Equal(names, want) || total != 4 {
		t.Errorf("listed %v (total %d), want %v (total 4)", names, total, want)
	}
}

func TestIngredientsAreSearchedByAFragmentOfTheNameIgnoringCaseAndAccents(t *testing.T) {
	server := newTestServer(t)
	server.createIngredientsNamed(t, "Ceba", "Ceba tendra", "All", "Cébé")

	path := "/v1/ingredients?name=" + url.QueryEscape("CEB")
	res := server.do(http.MethodGet, path, testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, path, res)
	names, total := listedNames(t, body)
	if want := []string{"Ceba", "Ceba tendra", "Cébé"}; !slices.Equal(names, want) || total != 3 {
		t.Errorf("listed %v (total %d), want %v (total 3)", names, total, want)
	}
}

func TestSearchWildcardsMatchOnlyThemselves(t *testing.T) {
	server := newTestServer(t)
	server.createIngredientsNamed(t, "Ceba", "Sucre 100%")

	for fragment, want := range map[string][]string{"%": {"Sucre 100%"}, "_": {}} {
		path := "/v1/ingredients?name=" + url.QueryEscape(fragment)
		body := assertMatchesSpec(t, http.MethodGet, path, server.do(http.MethodGet, path, testAPIKey))
		if names, _ := listedNames(t, body); !slices.Equal(names, want) {
			t.Errorf("name=%s listed %v, want %v", fragment, names, want)
		}
	}
}

func TestIngredientsArePagedWhileTheTotalCountsEveryMatch(t *testing.T) {
	server := newTestServer(t)
	server.createIngredientsNamed(t, "A", "B", "C", "D", "E")

	path := "/v1/ingredients?limit=2&offset=1"
	res := server.do(http.MethodGet, path, testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, path, res)
	names, total := listedNames(t, body)
	if want := []string{"B", "C"}; !slices.Equal(names, want) || total != 5 {
		t.Errorf("listed %v (total %d), want %v (total 5)", names, total, want)
	}
}

func TestListingRejectsAPageOutOfBounds(t *testing.T) {
	for query, field := range map[string]string{
		"limit=0": "limit", "limit=201": "limit", "offset=-1": "offset", "limit=x": "limit",
	} {
		t.Run(query, func(t *testing.T) {
			path := "/v1/ingredients?" + query
			res := newTestServer(t).do(http.MethodGet, path, testAPIKey)

			body := assertMatchesSpec(t, http.MethodGet, "/v1/ingredients", res)
			assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
			assertInvalidFields(t, body, field)
		})
	}
}

func TestReplacingAnIngredientStoresTheNewDescription(t *testing.T) {
	server := newTestServer(t)
	id := server.createIngredient(t, flour)
	path := ingredientPath(id)
	replacement := `{"name": "farina de blat", "allergens": ["cereals_containing_gluten"], "animal_sources": [], "piece_weight_g": 500}`

	res := server.doJSON(http.MethodPut, path, replacement)

	body := assertMatchesSpec(t, http.MethodPut, path, res)
	assertStatus(t, res, http.StatusOK)
	want := `{"id": ` + itoa(id) + `, "name": "farina de blat", "allergens": ["cereals_containing_gluten"], "animal_sources": [], "piece_weight_g": 500}`
	assertJSONEqual(t, body, want)
	assertJSONEqual(t, readBody(t, server.do(http.MethodGet, path, testAPIKey)), want)
}

func TestRenamingAnIngredientToATakenNameIsAConflict(t *testing.T) {
	server := newTestServer(t)
	server.createIngredientsNamed(t, "Ceba")
	id := server.createIngredient(t, `{"name": "All", "allergens": [], "animal_sources": []}`)
	path := ingredientPath(id)

	res := server.doJSON(http.MethodPut, path, `{"name": "CEBA", "allergens": [], "animal_sources": []}`)

	body := assertMatchesSpec(t, http.MethodPut, path, res)
	assertProblem(t, res, body, http.StatusConflict, "ingredient_name_taken")
}

func TestReplacingAnIngredientChecksItLikeCreatingOne(t *testing.T) {
	server := newTestServer(t)
	id := server.createIngredient(t, flour)
	path := ingredientPath(id)

	res := server.doJSON(http.MethodPut, path, `{"name": "", "allergens": [], "animal_sources": []}`)

	body := assertMatchesSpec(t, http.MethodPut, path, res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "name")
}

func TestReplacingAMissingIngredientIsNotFound(t *testing.T) {
	res := newTestServer(t).doJSON(http.MethodPut, "/v1/ingredients/999", `{"name": "Ceba", "allergens": [], "animal_sources": []}`)

	body := assertMatchesSpec(t, http.MethodPut, "/v1/ingredients/999", res)
	assertProblem(t, res, body, http.StatusNotFound, "not_found")
}

func TestNutritionFactsNeedAllSevenValues(t *testing.T) {
	res := newTestServer(t).doJSON(http.MethodPost, "/v1/ingredients",
		`{"name": "Ceba", "allergens": [], "animal_sources": [], "nutrition": {"energy_kcal": 40}}`)

	body := assertMatchesSpec(t, http.MethodPost, "/v1/ingredients", res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "nutrition.fat", "nutrition.saturates", "nutrition.carbohydrate",
		"nutrition.sugars", "nutrition.protein", "nutrition.salt")
}

func TestReplacingAMissingIngredientIsNotFoundEvenWithATakenName(t *testing.T) {
	server := newTestServer(t)
	server.createIngredientsNamed(t, "Ceba")

	res := server.doJSON(http.MethodPut, "/v1/ingredients/999", `{"name": "Ceba", "allergens": [], "animal_sources": []}`)

	body := assertMatchesSpec(t, http.MethodPut, "/v1/ingredients/999", res)
	assertProblem(t, res, body, http.StatusNotFound, "not_found")
}
