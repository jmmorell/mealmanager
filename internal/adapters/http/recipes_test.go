package httpadapter_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
)

// kitchen is a server with a few ingredients for recipes to use.
type kitchen struct {
	*testServer
	egg, potato, oil, salt int64
}

func newKitchen(t *testing.T) kitchen {
	t.Helper()
	s := newTestServer(t)
	return kitchen{
		testServer: s,
		egg: s.createIngredient(t, `{"name": "Ou", "allergens": ["eggs"], "animal_sources": ["egg"],
			"nutrition": {"energy_kcal": 143, "fat": 9.5, "saturates": 3.1, "carbohydrate": 0.7, "sugars": 0.4, "protein": 12.6, "salt": 0.36},
			"piece_weight_g": 50}`),
		potato: s.createIngredient(t, `{"name": "Patata", "allergens": [], "animal_sources": [],
			"nutrition": {"energy_kcal": 77, "fat": 0.1, "saturates": 0, "carbohydrate": 17, "sugars": 0.8, "protein": 2, "salt": 0}}`),
		oil: s.createIngredient(t, `{"name": "Oli d'oliva", "allergens": [], "animal_sources": [],
			"nutrition": {"energy_kcal": 884, "fat": 100, "saturates": 14, "carbohydrate": 0, "sugars": 0, "protein": 0, "salt": 0},
			"density_g_per_ml": 0.92}`),
		salt: s.createIngredient(t, `{"name": "Sal", "allergens": [], "animal_sources": [],
			"nutrition": {"energy_kcal": 0, "fat": 0, "saturates": 0, "carbohydrate": 0, "sugars": 0, "protein": 0, "salt": 100}}`),
	}
}

func (k kitchen) omelette() string {
	return `{
		"name": "Truita de patates",
		"description": "La de sempre.",
		"servings": 4,
		"prep_minutes": 15,
		"cook_minutes": 20,
		"source": "L'àvia",
		"lines": [
			{"ingredient_id": ` + itoa(k.egg) + `, "quantity": 6, "unit": "piece"},
			{"ingredient_id": ` + itoa(k.potato) + `, "quantity": 0.6, "unit": "kg", "note": "a daus"},
			{"ingredient_id": ` + itoa(k.oil) + `, "quantity": 100, "unit": "ml"},
			{"ingredient_id": ` + itoa(k.salt) + `}
		],
		"steps": ["Fregir les patates.", "Batre els ous i barrejar-ho.", "Quallar la truita."]
	}`
}

// createRecipe stores a recipe and returns its id.
func (s *testServer) createRecipe(t *testing.T, document string) int64 {
	t.Helper()
	res := s.doJSON(http.MethodPost, "/v1/recipes", document)
	body := readBody(t, res)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create recipe: status %d: %s", res.StatusCode, body)
	}
	var created api.Recipe
	decode(t, body, &created)
	return created.Id
}

func recipePath(id int64) string { return "/v1/recipes/" + itoa(id) }

// assertJSONFields compares only the top-level fields that want has, so that a
// test can ignore the fields it is not about.
func assertJSONFields(t *testing.T, got []byte, want string) {
	t.Helper()
	var gotFields, wantFields map[string]any
	decode(t, got, &gotFields)
	decode(t, []byte(want), &wantFields)
	for key, wantValue := range wantFields {
		if !reflect.DeepEqual(gotFields[key], wantValue) {
			gotJSON, _ := json.Marshal(gotFields[key])
			wantJSON, _ := json.Marshal(wantValue)
			t.Errorf("%s = %s, want %s", key, gotJSON, wantJSON)
		}
	}
}

func TestACreatedRecipeCanBeReadBackWithItsIngredientNames(t *testing.T) {
	k := newKitchen(t)

	res := k.doJSON(http.MethodPost, "/v1/recipes", k.omelette())
	body := assertMatchesSpec(t, http.MethodPost, "/v1/recipes", res)
	assertStatus(t, res, http.StatusCreated)
	var created api.Recipe
	decode(t, body, &created)

	path := recipePath(created.Id)
	res = k.do(http.MethodGet, path, testAPIKey)
	body = assertMatchesSpec(t, http.MethodGet, path, res)
	assertStatus(t, res, http.StatusOK)
	assertJSONFields(t, body, `{
		"id": `+itoa(created.Id)+`,
		"name": "Truita de patates",
		"description": "La de sempre.",
		"servings": 4,
		"prep_minutes": 15,
		"cook_minutes": 20,
		"source": "L'àvia",
		"lines": [
			{"ingredient_id": `+itoa(k.egg)+`, "ingredient_name": "Ou", "quantity": 6, "unit": "piece"},
			{"ingredient_id": `+itoa(k.potato)+`, "ingredient_name": "Patata", "quantity": 0.6, "unit": "kg", "note": "a daus"},
			{"ingredient_id": `+itoa(k.oil)+`, "ingredient_name": "Oli d'oliva", "quantity": 100, "unit": "ml"},
			{"ingredient_id": `+itoa(k.salt)+`, "ingredient_name": "Sal"}
		],
		"steps": ["Fregir les patates.", "Batre els ous i barrejar-ho.", "Quallar la truita."]
	}`)
}

func TestARecipeWithoutOptionalFieldsLeavesThemOut(t *testing.T) {
	k := newKitchen(t)
	id := k.createRecipe(t, `{"name": " Ou dur ", "servings": 1,
		"lines": [{"ingredient_id": `+itoa(k.egg)+`, "quantity": 1, "unit": "piece", "note": " "}],
		"steps": ["Bullir-lo 10 minuts."]}`)

	body := readBody(t, k.do(http.MethodGet, recipePath(id), testAPIKey))

	var fields map[string]any
	decode(t, body, &fields)
	for _, key := range []string{"description", "prep_minutes", "cook_minutes", "source"} {
		if _, present := fields[key]; present {
			t.Errorf("%s is present: %s", key, body)
		}
	}
	assertJSONFields(t, body, `{"name": "Ou dur",
		"lines": [{"ingredient_id": `+itoa(k.egg)+`, "ingredient_name": "Ou", "quantity": 1, "unit": "piece"}]}`)
}

func TestTwoRecipesCanShareAName(t *testing.T) {
	k := newKitchen(t)
	k.createRecipe(t, k.omelette())

	res := k.doJSON(http.MethodPost, "/v1/recipes", k.omelette())

	assertStatus(t, res, http.StatusCreated)
}

func TestCreatingARecipeReportsEveryInvalidField(t *testing.T) {
	k := newKitchen(t)
	for name, tc := range map[string]struct {
		document string
		fields   []string
	}{
		"empty": {`{}`, []string{"name", "servings", "lines", "steps"}},
		"recipe fields": {
			`{"name": "` + strings.Repeat("a", 201) + `", "servings": 101, "prep_minutes": -1, "cook_minutes": -1,
			"lines": [{"ingredient_id": ` + itoa(k.egg) + `}], "steps": ["Bullir.", " "]}`,
			[]string{"name", "servings", "prep_minutes", "cook_minutes", "steps[1]"},
		},
		"lines": {`{"name": "Truita", "servings": 2, "steps": ["Fer-la."], "lines": [
			{"ingredient_id": ` + itoa(k.egg) + `, "quantity": 0, "unit": "piece"},
			{"ingredient_id": ` + itoa(k.egg) + `, "quantity": 2},
			{"ingredient_id": ` + itoa(k.egg) + `, "unit": "piece"},
			{"ingredient_id": ` + itoa(k.egg) + `, "quantity": 2, "unit": "handful"},
			{"ingredient_id": 999, "quantity": 1, "unit": "g"}
		]}`, []string{"lines[0].quantity", "lines[1].unit", "lines[2].unit", "lines[3].unit", "lines[4].ingredient_id"}},
	} {
		t.Run(name, func(t *testing.T) {
			res := k.doJSON(http.MethodPost, "/v1/recipes", tc.document)

			body := assertMatchesSpec(t, http.MethodPost, "/v1/recipes", res)
			assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
			assertInvalidFields(t, body, tc.fields...)
		})
	}
}

func TestReadingAMissingRecipeIsNotFound(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/v1/recipes/999", testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, "/v1/recipes/999", res)
	assertProblem(t, res, body, http.StatusNotFound, "not_found")
}

func TestARecipeShowsTheAllergensAndAnimalSourcesOfItsIngredients(t *testing.T) {
	k := newKitchen(t)
	plantBased := k.createRecipe(t, `{"name": "Patates amb sal", "servings": 1, "steps": ["Bullir."],
		"lines": [{"ingredient_id": `+itoa(k.potato)+`, "quantity": 300, "unit": "g"}, {"ingredient_id": `+itoa(k.salt)+`}]}`)
	omelette := k.createRecipe(t, k.omelette())

	for id, want := range map[int64]string{
		plantBased: `{"allergens": [], "animal_sources": []}`,
		omelette:   `{"allergens": ["eggs"], "animal_sources": ["egg"]}`,
	} {
		path := recipePath(id)
		body := assertMatchesSpec(t, http.MethodGet, path, k.do(http.MethodGet, path, testAPIKey))
		assertJSONFields(t, body, want)
	}
}

func TestChangingAnIngredientChangesTheRecipesThatUseIt(t *testing.T) {
	k := newKitchen(t)
	id := k.createRecipe(t, k.omelette())
	res := k.doJSON(http.MethodPut, ingredientPath(k.salt), `{"name": "Sal", "allergens": ["celery"], "animal_sources": ["shellfish"]}`)
	assertStatus(t, res, http.StatusOK)

	body := readBody(t, k.do(http.MethodGet, recipePath(id), testAPIKey))

	assertJSONFields(t, body, `{"allergens": ["eggs", "celery"], "animal_sources": ["shellfish", "egg"]}`)
}

func TestARecipeShowsItsNutritionPerServingAndTheLinesLeftOut(t *testing.T) {
	k := newKitchen(t)
	id := k.createRecipe(t, k.omelette())
	path := recipePath(id)

	body := assertMatchesSpec(t, http.MethodGet, path, k.do(http.MethodGet, path, testAPIKey))

	// 300 g of egg, 600 g of potato and 92 g of oil (100 ml at 0.92 g/ml) make
	// 1,704.28 kcal for 4 servings. The salt is to taste.
	var recipe struct {
		Nutrition map[string]any `json:"nutrition_per_serving"`
	}
	decode(t, body, &recipe)
	got, _ := json.Marshal(map[string]any{
		"energy_kcal":      recipe.Nutrition["energy_kcal"],
		"energy_kj":        recipe.Nutrition["energy_kj"],
		"protein":          recipe.Nutrition["protein"],
		"complete":         recipe.Nutrition["complete"],
		"incomplete_lines": recipe.Nutrition["incomplete_lines"],
	})
	assertJSONEqual(t, got, `{"energy_kcal": 426.07, "energy_kj": 1782.68, "protein": 12.45, "complete": false,
		"incomplete_lines": [{"line": 3, "reason": "no_quantity"}]}`)
}

func TestARecipeCanBeReadScaledToAnotherNumberOfServings(t *testing.T) {
	k := newKitchen(t)
	id := k.createRecipe(t, k.omelette())
	unscaled := readBody(t, k.do(http.MethodGet, recipePath(id), testAPIKey))
	var original struct {
		Nutrition json.RawMessage `json:"nutrition_per_serving"`
	}
	decode(t, unscaled, &original)

	path := recipePath(id) + "?servings=6"
	res := k.do(http.MethodGet, path, testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, path, res)
	assertStatus(t, res, http.StatusOK)
	assertJSONFields(t, body, `{
		"servings": 6,
		"lines": [
			{"ingredient_id": `+itoa(k.egg)+`, "ingredient_name": "Ou", "quantity": 9, "unit": "piece"},
			{"ingredient_id": `+itoa(k.potato)+`, "ingredient_name": "Patata", "quantity": 0.9, "unit": "kg", "note": "a daus"},
			{"ingredient_id": `+itoa(k.oil)+`, "ingredient_name": "Oli d'oliva", "quantity": 150, "unit": "ml"},
			{"ingredient_id": `+itoa(k.salt)+`, "ingredient_name": "Sal"}
		],
		"nutrition_per_serving": `+string(original.Nutrition)+`
	}`)
	assertJSONFields(t, readBody(t, k.do(http.MethodGet, recipePath(id), testAPIKey)), `{"servings": 4}`)
}

func TestARecipeCannotBeScaledOutsideTheServingsBounds(t *testing.T) {
	k := newKitchen(t)
	id := k.createRecipe(t, k.omelette())
	path := recipePath(id) + "?servings=0"

	res := k.do(http.MethodGet, path, testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, path, res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "servings")
}

func (k kitchen) createRecipesNamed(t *testing.T, names ...string) map[string]int64 {
	t.Helper()
	ids := map[string]int64{}
	for _, name := range names {
		ids[name] = k.createRecipe(t, `{"name": "`+name+`", "servings": 2, "steps": ["Fer-ho."],
			"lines": [{"ingredient_id": `+itoa(k.egg)+`, "quantity": 2, "unit": "piece"}]}`)
	}
	return ids
}

func TestRecipesAreListedByNameWithOnlyTheirSummary(t *testing.T) {
	k := newKitchen(t)
	ids := k.createRecipesNamed(t, "Truita", "Ou ferrat", "Ànec")

	res := k.do(http.MethodGet, "/v1/recipes", testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, "/v1/recipes", res)
	assertStatus(t, res, http.StatusOK)
	assertJSONEqual(t, body, `{"total": 3, "items": [
		{"id": `+itoa(ids["Ànec"])+`, "name": "Ànec", "servings": 2},
		{"id": `+itoa(ids["Ou ferrat"])+`, "name": "Ou ferrat", "servings": 2},
		{"id": `+itoa(ids["Truita"])+`, "name": "Truita", "servings": 2}
	]}`)
}

func TestRecipesAreSearchedAndPaged(t *testing.T) {
	k := newKitchen(t)
	k.createRecipesNamed(t, "Truita de patates", "Truita francesa", "TRUITA d'espinacs", "Ou dur")

	path := "/v1/recipes?name=" + url.QueryEscape("truíta") + "&limit=2&offset=1"
	res := k.do(http.MethodGet, path, testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, path, res)
	names, total := listedNames(t, body)
	if want := []string{"Truita de patates", "Truita francesa"}; !slices.Equal(names, want) || total != 3 {
		t.Errorf("listed %v (total %d), want %v (total 3)", names, total, want)
	}
}

func TestListingRecipesRejectsAPageOutOfBounds(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/v1/recipes?limit=0", testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, "/v1/recipes", res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "limit")
}

func TestReplacingARecipeReplacesItsLinesAndSteps(t *testing.T) {
	k := newKitchen(t)
	id := k.createRecipe(t, k.omelette())
	path := recipePath(id)
	replacement := `{"name": "Truita d'ou", "servings": 1, "steps": ["Batre.", "Quallar."],
		"lines": [{"ingredient_id": ` + itoa(k.egg) + `, "quantity": 2, "unit": "piece"}, {"ingredient_id": ` + itoa(k.salt) + `}]}`
	want := `{"id": ` + itoa(id) + `, "name": "Truita d'ou", "servings": 1, "steps": ["Batre.", "Quallar."],
		"lines": [
			{"ingredient_id": ` + itoa(k.egg) + `, "ingredient_name": "Ou", "quantity": 2, "unit": "piece"},
			{"ingredient_id": ` + itoa(k.salt) + `, "ingredient_name": "Sal"}
		],
		"allergens": ["eggs"], "animal_sources": ["egg"]}`

	res := k.doJSON(http.MethodPut, path, replacement)

	body := assertMatchesSpec(t, http.MethodPut, path, res)
	assertStatus(t, res, http.StatusOK)
	assertJSONFields(t, body, want)
	stored := readBody(t, k.do(http.MethodGet, path, testAPIKey))
	assertJSONFields(t, stored, want)
	var fields map[string]any
	decode(t, stored, &fields)
	for _, key := range []string{"description", "prep_minutes", "cook_minutes", "source"} {
		if _, present := fields[key]; present {
			t.Errorf("%s survived the replacement: %s", key, stored)
		}
	}
}

func TestReplacingARecipeChecksItLikeCreatingOne(t *testing.T) {
	k := newKitchen(t)
	path := recipePath(k.createRecipe(t, k.omelette()))

	res := k.doJSON(http.MethodPut, path, `{"name": "Truita", "servings": 0, "steps": ["Fer-la."],
		"lines": [{"ingredient_id": 999}]}`)

	body := assertMatchesSpec(t, http.MethodPut, path, res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "servings", "lines[0].ingredient_id")
}

func TestReplacingAMissingRecipeIsNotFound(t *testing.T) {
	k := newKitchen(t)

	res := k.doJSON(http.MethodPut, "/v1/recipes/999", k.omelette())

	body := assertMatchesSpec(t, http.MethodPut, "/v1/recipes/999", res)
	assertProblem(t, res, body, http.StatusNotFound, "not_found")
}

func TestADeletedRecipeBehavesAsIfItWereGone(t *testing.T) {
	k := newKitchen(t)
	ids := k.createRecipesNamed(t, "Truita", "Ou dur")
	path := recipePath(ids["Truita"])

	res := k.do(http.MethodDelete, path, testAPIKey)
	assertMatchesSpec(t, http.MethodDelete, path, res)
	assertStatus(t, res, http.StatusNoContent)

	for _, req := range []struct{ method, document string }{
		{http.MethodGet, ""}, {http.MethodPut, k.omelette()}, {http.MethodDelete, ""},
	} {
		res := k.doJSON(req.method, path, req.document)
		body := assertMatchesSpec(t, req.method, path, res)
		assertProblem(t, res, body, http.StatusNotFound, "not_found")
	}
	names, total := listedNames(t, readBody(t, k.do(http.MethodGet, "/v1/recipes", testAPIKey)))
	if !slices.Equal(names, []string{"Ou dur"}) || total != 1 {
		t.Errorf("listed %v (total %d), want only Ou dur", names, total)
	}
}

func TestDeletedRecipesAreListedApart(t *testing.T) {
	k := newKitchen(t)
	ids := k.createRecipesNamed(t, "Truita", "Ou dur", "Ou ferrat")
	k.do(http.MethodDelete, recipePath(ids["Truita"]), testAPIKey)
	k.do(http.MethodDelete, recipePath(ids["Ou ferrat"]), testAPIKey)

	path := "/v1/recipes?deleted=true&name=ou"
	res := k.do(http.MethodGet, path, testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, path, res)
	names, total := listedNames(t, body)
	if !slices.Equal(names, []string{"Ou ferrat"}) || total != 1 {
		t.Errorf("listed %v (total %d), want only the deleted Ou ferrat", names, total)
	}
}

func TestARestoredRecipeComesBackAsItWas(t *testing.T) {
	k := newKitchen(t)
	id := k.createRecipe(t, k.omelette())
	path := recipePath(id)
	before := readBody(t, k.do(http.MethodGet, path, testAPIKey))
	k.do(http.MethodDelete, path, testAPIKey)

	res := k.do(http.MethodPost, path+"/restore", testAPIKey)

	assertMatchesSpec(t, http.MethodPost, path+"/restore", res)
	assertStatus(t, res, http.StatusNoContent)
	assertJSONEqual(t, readBody(t, k.do(http.MethodGet, path, testAPIKey)), string(before))
}

func TestRestoringARecipeThatIsNotDeletedChangesNothing(t *testing.T) {
	k := newKitchen(t)
	id := k.createRecipe(t, k.omelette())
	path := recipePath(id)
	before := readBody(t, k.do(http.MethodGet, path, testAPIKey))

	res := k.do(http.MethodPost, path+"/restore", testAPIKey)

	assertStatus(t, res, http.StatusNoContent)
	assertJSONEqual(t, readBody(t, k.do(http.MethodGet, path, testAPIKey)), string(before))
}

func TestRestoringAMissingRecipeIsNotFound(t *testing.T) {
	res := newTestServer(t).do(http.MethodPost, "/v1/recipes/999/restore", testAPIKey)

	body := assertMatchesSpec(t, http.MethodPost, "/v1/recipes/999/restore", res)
	assertProblem(t, res, body, http.StatusNotFound, "not_found")
}

func TestAnIngredientNoRecipeUsesCanBeDeleted(t *testing.T) {
	k := newKitchen(t)
	k.createRecipesNamed(t, "Ou dur")
	path := ingredientPath(k.potato)

	res := k.do(http.MethodDelete, path, testAPIKey)

	assertMatchesSpec(t, http.MethodDelete, path, res)
	assertStatus(t, res, http.StatusNoContent)
	res = k.do(http.MethodGet, path, testAPIKey)
	assertProblem(t, res, readBody(t, res), http.StatusNotFound, "not_found")
}

func TestAnIngredientInUseCannotBeDeletedEvenByADeletedRecipe(t *testing.T) {
	k := newKitchen(t)
	ids := k.createRecipesNamed(t, "Ou dur", "Ou ferrat")
	k.createRecipe(t, `{"name": "Patates", "servings": 1, "steps": ["Bullir."], "lines": [{"ingredient_id": `+itoa(k.potato)+`}]}`)
	k.do(http.MethodDelete, recipePath(ids["Ou ferrat"]), testAPIKey)
	path := ingredientPath(k.egg)

	res := k.do(http.MethodDelete, path, testAPIKey)

	body := assertMatchesSpec(t, http.MethodDelete, path, res)
	assertProblem(t, res, body, http.StatusConflict, "ingredient_in_use")
	var problem struct {
		Recipes json.RawMessage `json:"recipes"`
	}
	decode(t, body, &problem)
	assertJSONEqual(t, problem.Recipes, `[
		{"id": `+itoa(ids["Ou dur"])+`, "name": "Ou dur", "deleted": false},
		{"id": `+itoa(ids["Ou ferrat"])+`, "name": "Ou ferrat", "deleted": true}
	]`)
	assertStatus(t, k.do(http.MethodGet, path, testAPIKey), http.StatusOK)
}

func TestDeletingAMissingIngredientIsNotFound(t *testing.T) {
	res := newTestServer(t).do(http.MethodDelete, "/v1/ingredients/999", testAPIKey)

	body := assertMatchesSpec(t, http.MethodDelete, "/v1/ingredients/999", res)
	assertProblem(t, res, body, http.StatusNotFound, "not_found")
}

func TestAQuantityTooLargeToComputeNutritionIsInvalid(t *testing.T) {
	k := newKitchen(t)

	res := k.doJSON(http.MethodPost, "/v1/recipes", `{"name": "Massa", "servings": 1, "steps": ["Fer-ho."],
		"lines": [{"ingredient_id": `+itoa(k.egg)+`, "quantity": 1e308, "unit": "kg"}]}`)

	body := assertMatchesSpec(t, http.MethodPost, "/v1/recipes", res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "lines[0].quantity")
}

func TestARecipeWithEveryValueAtItsMaximumCanBeRead(t *testing.T) {
	s := newTestServer(t)
	dense := s.createIngredient(t, `{"name": "Dens", "allergens": [], "animal_sources": [],
		"nutrition": {"energy_kcal": 910, "fat": 100, "saturates": 100, "carbohydrate": 0, "sugars": 0, "protein": 0, "salt": 0},
		"density_g_per_ml": 10, "piece_weight_g": 100000}`)
	id := s.createRecipe(t, `{"name": "Enorme", "servings": 1, "steps": ["Fer-ho."], "lines": [
		{"ingredient_id": `+itoa(dense)+`, "quantity": 100000, "unit": "l"},
		{"ingredient_id": `+itoa(dense)+`, "quantity": 100000, "unit": "piece"}]}`)

	path := recipePath(id) + "?servings=100"
	res := s.do(http.MethodGet, path, testAPIKey)

	assertMatchesSpec(t, http.MethodGet, path, res)
	assertStatus(t, res, http.StatusOK)
}
