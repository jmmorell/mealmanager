package httpadapter_test

import (
	"encoding/json"
	"net/http"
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
