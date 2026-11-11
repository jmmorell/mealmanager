package httpadapter_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
)

const veganGlutenFree = `{
	"name": "Vegana sense gluten",
	"excluded_allergens": ["milk", "cereals_containing_gluten"],
	"excluded_animal_sources": ["meat", "fish", "shellfish", "dairy", "egg", "honey"],
	"goals": [{"nutrient": "energy_kcal", "min": 1800, "max": 2200}, {"nutrient": "salt", "max": 5}]
}`

// createDiet stores a diet and returns its id.
func (s *testServer) createDiet(t *testing.T, document string) int64 {
	t.Helper()
	res := s.doJSON(http.MethodPost, "/v1/diets", document)
	body := readBody(t, res)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create diet: status %d: %s", res.StatusCode, body)
	}
	var created api.Diet
	decode(t, body, &created)
	return created.Id
}

func dietPath(id int64) string { return "/v1/diets/" + itoa(id) }

func TestACreatedDietCanBeReadBack(t *testing.T) {
	server := newTestServer(t)

	res := server.doJSON(http.MethodPost, "/v1/diets", veganGlutenFree)
	body := assertMatchesSpec(t, http.MethodPost, "/v1/diets", res)
	assertStatus(t, res, http.StatusCreated)
	var created api.Diet
	decode(t, body, &created)

	path := dietPath(created.Id)
	res = server.do(http.MethodGet, path, testAPIKey)
	body = assertMatchesSpec(t, http.MethodGet, path, res)
	assertStatus(t, res, http.StatusOK)
	assertJSONEqual(t, body, `{
		"id": `+itoa(created.Id)+`,
		"name": "Vegana sense gluten",
		"excluded_allergens": ["cereals_containing_gluten", "milk"],
		"excluded_animal_sources": ["meat", "fish", "shellfish", "dairy", "egg", "honey"],
		"goals": [{"nutrient": "energy_kcal", "min": 1800, "max": 2200}, {"nutrient": "salt", "max": 5}]
	}`)
}

func TestADietWithoutGoalsHasAnEmptyList(t *testing.T) {
	server := newTestServer(t)
	id := server.createDiet(t, `{"name": "Vegetariana", "excluded_allergens": [], "excluded_animal_sources": ["meat", "fish", "shellfish"]}`)

	body := readBody(t, server.do(http.MethodGet, dietPath(id), testAPIKey))

	assertJSONFields(t, body, `{"goals": []}`)
}

func TestCreatingADietReportsEveryInvalidField(t *testing.T) {
	res := newTestServer(t).doJSON(http.MethodPost, "/v1/diets", `{
		"name": "",
		"excluded_allergens": ["gluten"],
		"goals": [{"nutrient": "protein"}, {"nutrient": "fat", "min": 80, "max": 60}]
	}`)

	body := assertMatchesSpec(t, http.MethodPost, "/v1/diets", res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "name", "excluded_allergens[0]", "excluded_animal_sources", "goals[0]", "goals[1].max")
}

func TestADietThatRestrictsNothingIsRejected(t *testing.T) {
	res := newTestServer(t).doJSON(http.MethodPost, "/v1/diets", `{"name": "Res", "excluded_allergens": [], "excluded_animal_sources": []}`)

	body := assertMatchesSpec(t, http.MethodPost, "/v1/diets", res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "goals")
}

func TestReadingAMissingDietIsNotFound(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/v1/diets/999", testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, "/v1/diets/999", res)
	assertProblem(t, res, body, http.StatusNotFound, "not_found")
}

func TestADietNameIsTakenRegardlessOfCaseAndAccents(t *testing.T) {
	server := newTestServer(t)
	id := server.createDiet(t, `{"name": "Hipocalòrica", "excluded_allergens": [], "excluded_animal_sources": [],
		"goals": [{"nutrient": "energy_kcal", "max": 1500}]}`)

	res := server.doJSON(http.MethodPost, "/v1/diets", `{"name": "HIPOCALORICA", "excluded_allergens": ["milk"], "excluded_animal_sources": []}`)

	body := assertMatchesSpec(t, http.MethodPost, "/v1/diets", res)
	assertProblem(t, res, body, http.StatusConflict, "diet_name_taken")
	var problem struct {
		Diet api.Diet `json:"diet"`
	}
	decode(t, body, &problem)
	if problem.Diet.Id != id || problem.Diet.Name != "Hipocalòrica" {
		t.Errorf("problem names diet %+v, want the existing Hipocalòrica (id %d)", problem.Diet, id)
	}
}

func (s *testServer) createDietsNamed(t *testing.T, names ...string) map[string]int64 {
	t.Helper()
	ids := map[string]int64{}
	for _, name := range names {
		ids[name] = s.createDiet(t, `{"name": "`+name+`", "excluded_allergens": ["milk"], "excluded_animal_sources": []}`)
	}
	return ids
}

func TestDietsAreListedByNameAndSearchedAndPaged(t *testing.T) {
	server := newTestServer(t)
	server.createDietsNamed(t, "Vegana", "Sense gluten", "Vegetariana", "Àpat lleuger")

	for path, want := range map[string]struct {
		names []string
		total int
	}{
		"/v1/diets":                  {[]string{"Àpat lleuger", "Sense gluten", "Vegana", "Vegetariana"}, 4},
		"/v1/diets?name=VEG":         {[]string{"Vegana", "Vegetariana"}, 2},
		"/v1/diets?limit=2&offset=1": {[]string{"Sense gluten", "Vegana"}, 4},
		"/v1/diets?name=apat":        {[]string{"Àpat lleuger"}, 1},
	} {
		res := server.do(http.MethodGet, path, testAPIKey)
		body := assertMatchesSpec(t, http.MethodGet, path, res)
		names, total := listedNames(t, body)
		if !slices.Equal(names, want.names) || total != want.total {
			t.Errorf("%s listed %v (total %d), want %v (total %d)", path, names, total, want.names, want.total)
		}
	}
}

func TestListingDietsRejectsAPageOutOfBounds(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/v1/diets?limit=201", testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, "/v1/diets", res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "limit")
}

func TestReplacingADietStoresTheNewOne(t *testing.T) {
	server := newTestServer(t)
	id := server.createDiet(t, veganGlutenFree)
	path := dietPath(id)
	want := `{"id": ` + itoa(id) + `, "name": "vegana sense gluten", "excluded_allergens": [],
		"excluded_animal_sources": ["egg"], "goals": [{"nutrient": "protein", "min": 90}]}`

	res := server.doJSON(http.MethodPut, path, `{"name": "vegana sense gluten", "excluded_allergens": [],
		"excluded_animal_sources": ["egg"], "goals": [{"nutrient": "protein", "min": 90}]}`)

	body := assertMatchesSpec(t, http.MethodPut, path, res)
	assertStatus(t, res, http.StatusOK)
	assertJSONEqual(t, body, want)
	assertJSONEqual(t, readBody(t, server.do(http.MethodGet, path, testAPIKey)), want)
}

func TestReplacingADietChecksItsNameAndValues(t *testing.T) {
	server := newTestServer(t)
	ids := server.createDietsNamed(t, "Vegana", "Vegetariana")
	path := dietPath(ids["Vegetariana"])

	for document, check := range map[string]func(*testing.T, *http.Response, []byte){
		`{"name": "VEGANA", "excluded_allergens": ["milk"], "excluded_animal_sources": []}`: func(t *testing.T, res *http.Response, body []byte) {
			assertProblem(t, res, body, http.StatusConflict, "diet_name_taken")
		},
		`{"name": "Vegetariana", "excluded_allergens": [], "excluded_animal_sources": []}`: func(t *testing.T, res *http.Response, body []byte) {
			assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
			assertInvalidFields(t, body, "goals")
		},
	} {
		res := server.doJSON(http.MethodPut, path, document)
		check(t, res, assertMatchesSpec(t, http.MethodPut, path, res))
	}
}

func TestReplacingAMissingDietIsNotFoundEvenWithATakenName(t *testing.T) {
	server := newTestServer(t)
	server.createDietsNamed(t, "Vegana")

	res := server.doJSON(http.MethodPut, "/v1/diets/999", `{"name": "Vegana", "excluded_allergens": ["milk"], "excluded_animal_sources": []}`)

	body := assertMatchesSpec(t, http.MethodPut, "/v1/diets/999", res)
	assertProblem(t, res, body, http.StatusNotFound, "not_found")
}

func TestADeletedDietIsGone(t *testing.T) {
	server := newTestServer(t)
	path := dietPath(server.createDiet(t, veganGlutenFree))

	res := server.do(http.MethodDelete, path, testAPIKey)
	assertMatchesSpec(t, http.MethodDelete, path, res)
	assertStatus(t, res, http.StatusNoContent)

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		res := server.do(method, path, testAPIKey)
		body := assertMatchesSpec(t, method, path, res)
		assertProblem(t, res, body, http.StatusNotFound, "not_found")
	}
}

func TestARecipeSaysWhetherItFitsADietAndWhyNot(t *testing.T) {
	k := newKitchen(t)
	omelette := k.createRecipe(t, k.omelette())
	vegan := k.createDiet(t, veganGlutenFree)
	noPeanuts := k.createDiet(t, `{"name": "Sense cacauets", "excluded_allergens": ["peanuts"], "excluded_animal_sources": ["meat"]}`)

	for path, want := range map[string]string{
		recipePath(omelette) + "?diet=" + itoa(vegan): `{"diet_fit": {"diet_id": ` + itoa(vegan) + `, "fits": false,
			"violations": [{"excluded_animal_source": "egg", "lines": [0]}]}}`,
		recipePath(omelette) + "?diet=" + itoa(noPeanuts) + "&servings=2": `{"servings": 2,
			"diet_fit": {"diet_id": ` + itoa(noPeanuts) + `, "fits": true, "violations": []}}`,
	} {
		res := k.do(http.MethodGet, path, testAPIKey)
		body := assertMatchesSpec(t, http.MethodGet, path, res)
		assertStatus(t, res, http.StatusOK)
		assertJSONFields(t, body, want)
	}
}

func TestARecipeReadWithoutADietHasNoFit(t *testing.T) {
	k := newKitchen(t)
	path := recipePath(k.createRecipe(t, k.omelette()))

	var fields map[string]any
	decode(t, readBody(t, k.do(http.MethodGet, path, testAPIKey)), &fields)

	if _, present := fields["diet_fit"]; present {
		t.Errorf("diet_fit is present without a diet: %v", fields["diet_fit"])
	}
}

func TestCheckingARecipeAgainstAMissingDietIsAnInvalidRequestOnTheDiet(t *testing.T) {
	k := newKitchen(t)
	path := recipePath(k.createRecipe(t, k.omelette())) + "?diet=999"

	res := k.do(http.MethodGet, path, testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, path, res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "diet")
}

func TestRecipesAreFilteredToThoseThatFitADiet(t *testing.T) {
	k := newKitchen(t)
	k.createRecipe(t, k.omelette())
	ids := k.createRecipesNamed(t, "Ou dur", "Ou ferrat")
	k.createRecipe(t, `{"name": "Patates bullides", "servings": 2, "steps": ["Bullir."],
		"lines": [{"ingredient_id": `+itoa(k.potato)+`, "quantity": 500, "unit": "g"}, {"ingredient_id": `+itoa(k.salt)+`}]}`)
	k.createRecipe(t, `{"name": "Patates fregides", "servings": 2, "steps": ["Fregir."],
		"lines": [{"ingredient_id": `+itoa(k.potato)+`, "quantity": 500, "unit": "g"}, {"ingredient_id": `+itoa(k.oil)+`, "quantity": 2, "unit": "tablespoon"}]}`)
	k.createRecipe(t, `{"name": "Patates amb salsa", "servings": 2, "steps": ["Bullir."],
		"lines": [{"ingredient_id": `+itoa(k.potato)+`, "quantity": 500, "unit": "g"}, {"ingredient_id": `+itoa(k.egg)+`}]}`)
	k.do(http.MethodDelete, recipePath(ids["Ou ferrat"]), testAPIKey)
	vegan := itoa(k.createDiet(t, veganGlutenFree))
	noEggs := itoa(k.createDiet(t, `{"name": "Sense ous", "excluded_allergens": ["eggs"], "excluded_animal_sources": []}`))
	noMeat := itoa(k.createDiet(t, `{"name": "Sense carn", "excluded_allergens": [], "excluded_animal_sources": ["meat"]}`))

	for path, want := range map[string]struct {
		names []string
		total int
	}{
		"/v1/recipes?diet=" + vegan:                        {[]string{"Patates bullides", "Patates fregides"}, 2},
		"/v1/recipes?diet=" + noEggs + "&name=fregides":    {[]string{"Patates fregides"}, 1},
		"/v1/recipes?diet=" + noMeat + "&limit=2&offset=1": {[]string{"Patates amb salsa", "Patates bullides"}, 5},
		"/v1/recipes?diet=" + noMeat + "&deleted=true":     {[]string{"Ou ferrat"}, 1},
		"/v1/recipes?diet=" + vegan + "&deleted=true":      {[]string{}, 0},
	} {
		res := k.do(http.MethodGet, path, testAPIKey)
		body := assertMatchesSpec(t, http.MethodGet, path, res)
		names, total := listedNames(t, body)
		if !slices.Equal(names, want.names) || total != want.total {
			t.Errorf("%s listed %v (total %d), want %v (total %d)", path, names, total, want.names, want.total)
		}
	}
}

func TestTheDietFilterFollowsChangesToIngredientsAndDiets(t *testing.T) {
	k := newKitchen(t)
	k.createRecipe(t, `{"name": "Patates bullides", "servings": 2, "steps": ["Bullir."],
		"lines": [{"ingredient_id": `+itoa(k.potato)+`, "quantity": 500, "unit": "g"}, {"ingredient_id": `+itoa(k.salt)+`}]}`)
	diet := k.createDiet(t, `{"name": "Sense api", "excluded_allergens": ["celery"], "excluded_animal_sources": []}`)
	path := "/v1/recipes?diet=" + itoa(diet)
	listed := func() []string {
		names, _ := listedNames(t, readBody(t, k.do(http.MethodGet, path, testAPIKey)))
		return names
	}

	if got := listed(); !slices.Equal(got, []string{"Patates bullides"}) {
		t.Fatalf("before any change, listed %v", got)
	}
	k.doJSON(http.MethodPut, ingredientPath(k.salt), `{"name": "Sal", "allergens": ["celery"], "animal_sources": []}`)
	if got := listed(); len(got) != 0 {
		t.Errorf("after the salt gained celery, listed %v, want nothing", got)
	}
	k.doJSON(http.MethodPut, dietPath(diet), `{"name": "Sense api", "excluded_allergens": ["mustard"], "excluded_animal_sources": []}`)
	if got := listed(); !slices.Equal(got, []string{"Patates bullides"}) {
		t.Errorf("after the diet stopped excluding celery, listed %v", got)
	}
}

func TestFilteringRecipesByAMissingDietIsAnInvalidRequestOnTheDiet(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/v1/recipes?diet=999", testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, "/v1/recipes?diet=999", res)
	assertProblem(t, res, body, http.StatusBadRequest, "invalid_request")
	assertInvalidFields(t, body, "diet")
}

func TestTheFitOfARecipeFollowsChangesToIngredientsAndDiets(t *testing.T) {
	k := newKitchen(t)
	recipe := k.createRecipe(t, `{"name": "Patates bullides", "servings": 2, "steps": ["Bullir."],
		"lines": [{"ingredient_id": `+itoa(k.potato)+`, "quantity": 500, "unit": "g"}, {"ingredient_id": `+itoa(k.salt)+`}]}`)
	diet := k.createDiet(t, `{"name": "Sense api", "excluded_allergens": ["celery"], "excluded_animal_sources": []}`)
	fit := func() []byte {
		var detail struct {
			Fit json.RawMessage `json:"diet_fit"`
		}
		decode(t, readBody(t, k.do(http.MethodGet, recipePath(recipe)+"?diet="+itoa(diet), testAPIKey)), &detail)
		return detail.Fit
	}

	k.doJSON(http.MethodPut, ingredientPath(k.salt), `{"name": "Sal", "allergens": ["celery"], "animal_sources": []}`)
	assertJSONEqual(t, fit(), `{"diet_id": `+itoa(diet)+`, "fits": false, "violations": [{"excluded_allergen": "celery", "lines": [1]}]}`)

	k.doJSON(http.MethodPut, dietPath(diet), `{"name": "Sense api", "excluded_allergens": ["mustard"], "excluded_animal_sources": []}`)
	assertJSONEqual(t, fit(), `{"diet_id": `+itoa(diet)+`, "fits": true, "violations": []}`)
}
