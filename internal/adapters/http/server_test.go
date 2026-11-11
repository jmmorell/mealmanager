package httpadapter_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	httpadapter "github.com/jmmorell/mealmanager/internal/adapters/http"
	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
	"github.com/jmmorell/mealmanager/internal/adapters/sqlite"
	"github.com/jmmorell/mealmanager/internal/app"
)

const testAPIKey = "test-key"

// testServer is the real API on a real, temporary SQLite database.
type testServer struct {
	handler http.Handler
	db      *sqlite.DB
	logs    *bytes.Buffer
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	db, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	server := newServerWith(t, db)
	server.db = db
	return server
}

func newServerWith(t *testing.T, db app.Database) *testServer {
	t.Helper()
	logs := &bytes.Buffer{}
	handler, err := httpadapter.New(httpadapter.Deps{
		Service: app.NewService(db, "1.2.3"),
		APIKey:  testAPIKey,
		Logger:  slog.New(slog.NewJSONHandler(logs, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return &testServer{handler: handler, logs: logs}
}

func (s *testServer) do(method, path, apiKey string) *http.Response {
	req := httptest.NewRequest(method, path, http.NoBody)
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	rec := httptest.NewRecorder()
	s.handler.ServeHTTP(rec, req)
	return rec.Result()
}

// assertMatchesSpec fails unless the response is one openapi.yaml declares.
func assertMatchesSpec(t *testing.T, method, path string, res *http.Response) []byte {
	t.Helper()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}

	spec, err := api.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	spec.Servers = nil
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, path, http.NoBody)
	route, params, err := router.FindRoute(req)
	if err != nil {
		t.Fatal(err)
	}
	err = openapi3filter.ValidateResponse(context.Background(), &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{Request: req, Route: route, PathParams: params},
		Status:                 res.StatusCode,
		Header:                 res.Header,
		Body:                   io.NopCloser(bytes.NewReader(body)),
	})
	if err != nil {
		t.Errorf("response breaks the OpenAPI contract: %v", err)
	}
	return body
}

// assertProblem fails unless body is an RFC 9457 document with the given status and code.
func assertProblem(t *testing.T, res *http.Response, body []byte, status int, code string) {
	t.Helper()
	if res.StatusCode != status {
		t.Errorf("status = %d, want %d", res.StatusCode, status)
	}
	if got := res.Header.Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", got)
	}
	var problem api.Problem
	if err := json.Unmarshal(body, &problem); err != nil {
		t.Fatalf("body %q is not JSON: %v", body, err)
	}
	assertMatchesProblemSchema(t, body)
	if problem.Code != code {
		t.Errorf("code = %q, want %q", problem.Code, code)
	}
	if problem.Status != status {
		t.Errorf("status field = %d, want %d", problem.Status, status)
	}
	if problem.Type != "about:blank" {
		t.Errorf("type = %q, want about:blank", problem.Type)
	}
	if problem.Title != http.StatusText(status) {
		t.Errorf("title = %q, want %q", problem.Title, http.StatusText(status))
	}
}

// assertMatchesProblemSchema covers problems outside any operation, such as an
// unknown route, which assertMatchesSpec cannot look up.
func assertMatchesProblemSchema(t *testing.T, body []byte) {
	t.Helper()
	spec, err := api.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	var document any
	if err := json.Unmarshal(body, &document); err != nil {
		t.Fatal(err)
	}
	if err := spec.Components.Schemas["Problem"].Value.VisitJSON(document); err != nil {
		t.Errorf("problem breaks the OpenAPI schema: %v", err)
	}
}

func TestHealthIsPublicAndReportsOKWhenTheDatabaseAnswers(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/healthz", "")

	body := assertMatchesSpec(t, http.MethodGet, "/healthz", res)
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
	if want := `{"status":"ok"}`; strings.TrimSpace(string(body)) != want {
		t.Errorf("body = %s, want %s", body, want)
	}
}

func TestHealthReportsUnavailableWhenTheDatabaseFails(t *testing.T) {
	server := newTestServer(t)
	if err := server.db.Close(); err != nil {
		t.Fatal(err)
	}

	res := server.do(http.MethodGet, "/healthz", "")

	body := assertMatchesSpec(t, http.MethodGet, "/healthz", res)
	assertProblem(t, res, body, http.StatusServiceUnavailable, "database_unavailable")
}

func TestInfoRejectsARequestWithoutAValidAPIKey(t *testing.T) {
	for name, apiKey := range map[string]string{"missing": "", "wrong": "wrong-key"} {
		t.Run(name, func(t *testing.T) {
			res := newTestServer(t).do(http.MethodGet, "/v1/info", apiKey)

			body := assertMatchesSpec(t, http.MethodGet, "/v1/info", res)
			assertProblem(t, res, body, http.StatusUnauthorized, "unauthorized")
			if got := res.Header.Get("WWW-Authenticate"); got != "Bearer" {
				t.Errorf("WWW-Authenticate = %q, want Bearer", got)
			}
		})
	}
}

func TestInfoReturnsTheServiceIdentityWithAValidAPIKey(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/v1/info", testAPIKey)

	body := assertMatchesSpec(t, http.MethodGet, "/v1/info", res)
	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", res.StatusCode)
	}
	if want := `{"name":"mealmanager","version":"1.2.3"}`; strings.TrimSpace(string(body)) != want {
		t.Errorf("body = %s, want %s", body, want)
	}
}

func TestUnknownRouteReturnsAProblem(t *testing.T) {
	res := newTestServer(t).do(http.MethodGet, "/nope", "")

	body, _ := io.ReadAll(res.Body)
	assertProblem(t, res, body, http.StatusNotFound, "not_found")
}

func TestWrongMethodReturnsAProblemListingAllowedMethods(t *testing.T) {
	res := newTestServer(t).do(http.MethodPost, "/healthz", "")

	body, _ := io.ReadAll(res.Body)
	assertProblem(t, res, body, http.StatusMethodNotAllowed, "method_not_allowed")
	if got := res.Header.Get("Allow"); !strings.Contains(got, http.MethodGet) {
		t.Errorf("Allow = %q, want it to include GET", got)
	}
}

// panickingDatabase panics on Ping; it embeds the port so that the other
// operations exist, and would fail loudly if called.
type panickingDatabase struct{ app.Database }

func (panickingDatabase) Ping(context.Context) error { panic("boom") }

func TestPanicBecomesAnInternalErrorProblemAndIsLogged(t *testing.T) {
	server := newServerWith(t, panickingDatabase{})

	res := server.do(http.MethodGet, "/healthz", "")

	body := assertMatchesSpec(t, http.MethodGet, "/healthz", res)
	assertProblem(t, res, body, http.StatusInternalServerError, "internal_error")
	if strings.Contains(string(body), "boom") {
		t.Errorf("body leaks the panic value: %s", body)
	}
	if !strings.Contains(server.logs.String(), "boom") {
		t.Errorf("logs do not record the panic: %s", server.logs)
	}
}

func TestEveryRequestIsLoggedAsJSONUnderTheRequestIDItReturns(t *testing.T) {
	server := newTestServer(t)

	res := server.do(http.MethodGet, "/healthz", "")

	requestID := res.Header.Get("X-Request-ID")
	if requestID == "" {
		t.Fatal("response has no X-Request-ID header")
	}
	var entry struct {
		RequestID string `json:"request_id"`
		Method    string `json:"method"`
		Path      string `json:"path"`
		Status    int    `json:"status"`
	}
	if err := json.Unmarshal(server.logs.Bytes(), &entry); err != nil {
		t.Fatalf("log %q is not one JSON entry: %v", server.logs, err)
	}
	if entry.RequestID != requestID {
		t.Errorf("logged request_id = %q, want %q", entry.RequestID, requestID)
	}
	if entry.Method != http.MethodGet || entry.Path != "/healthz" || entry.Status != http.StatusOK {
		t.Errorf("logged %+v, want GET /healthz 200", entry)
	}
}

func TestFailuresAreLoggedUnderTheRequestIDTheClientReceives(t *testing.T) {
	server := newTestServer(t)
	if err := server.db.Close(); err != nil {
		t.Fatal(err)
	}

	res := server.do(http.MethodGet, "/healthz", "")

	requestID := res.Header.Get("X-Request-ID")
	decoder := json.NewDecoder(server.logs)
	messages := map[string]string{}
	for decoder.More() {
		var entry struct {
			Msg       string `json:"msg"`
			RequestID string `json:"request_id"`
		}
		if err := decoder.Decode(&entry); err != nil {
			t.Fatal(err)
		}
		messages[entry.Msg] = entry.RequestID
	}
	if got, logged := messages["health check failed"]; !logged || got != requestID {
		t.Errorf("failure logged under request_id %q (logged: %v), want %q", got, logged, requestID)
	}
}

func TestTheContractIsValidIncludingItsExamples(t *testing.T) {
	spec, err := api.GetSpec()
	if err != nil {
		t.Fatal(err)
	}

	if err := spec.Validate(context.Background()); err != nil {
		t.Errorf("api/openapi.yaml is invalid: %v", err)
	}
}
