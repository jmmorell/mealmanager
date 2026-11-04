package httpadapter

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"net/http"
	"strings"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
)

// newAuthenticator returns middleware requiring the API key on every operation
// except those the spec marks public with `security: []`. A new operation is
// therefore protected unless its contract says otherwise.
func newAuthenticator(apiKey string) (api.MiddlewareFunc, error) {
	public, err := publicRoutes()
	if err != nil {
		return nil, err
	}
	want := sha256.Sum256([]byte(apiKey))

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if public[r.Pattern] || validKey(r, want) {
				next.ServeHTTP(w, r)
				return
			}
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeProblem(w, http.StatusUnauthorized, "unauthorized",
				"Send a valid API key in the Authorization header as a bearer token.")
		})
	}, nil
}

// publicRoutes returns the ServeMux patterns of the operations that opt out of
// authentication in the spec.
func publicRoutes() (map[string]bool, error) {
	spec, err := api.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load OpenAPI spec: %w", err)
	}
	public := map[string]bool{}
	for path, item := range spec.Paths.Map() {
		for method, operation := range item.Operations() {
			if operation.Security != nil && len(*operation.Security) == 0 {
				public[method+" "+path] = true
			}
		}
	}
	return public, nil
}

// validKey compares digests so that the comparison reveals nothing about the
// key, including its length.
func validKey(r *http.Request, want [sha256.Size]byte) bool {
	key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return false
	}
	got := sha256.Sum256([]byte(key))
	return subtle.ConstantTimeCompare(got[:], want[:]) == 1
}
