package httpadapter

import (
	"encoding/json"
	"net/http"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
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
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	// The status is already sent, so an encoding failure cannot be reported.
	_ = json.NewEncoder(w).Encode(newProblem(status, code, detail))
}

func writeInternalError(w http.ResponseWriter) {
	writeProblem(w, http.StatusInternalServerError, "internal_error", "The service failed unexpectedly.")
}

// writeInvalidRequest answers a request the generated code could not decode. No
// operation has inputs yet: the first one must also fill the problem's `errors`.
func writeInvalidRequest(w http.ResponseWriter, _ *http.Request, err error) {
	writeProblem(w, http.StatusBadRequest, "invalid_request", err.Error())
}
