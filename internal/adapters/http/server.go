// Package httpadapter exposes the application over the REST API that
// api/openapi.yaml defines.
package httpadapter

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/jmmorell/mealmanager/internal/adapters/http/api"
	"github.com/jmmorell/mealmanager/internal/app"
)

// Deps are the collaborators of the API.
type Deps struct {
	Service *app.Service
	APIKey  string
	Logger  *slog.Logger
}

// New returns the handler for the whole API.
func New(deps Deps) (http.Handler, error) {
	authenticate, err := newAuthenticator(deps.APIKey)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	strict := api.NewStrictHandlerWithOptions(&server{service: deps.Service, logger: deps.Logger}, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			writeProblem(w, http.StatusBadRequest, "invalid_request", err.Error())
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			deps.Logger.ErrorContext(r.Context(), "handler failed", "error", err)
			writeInternalError(w)
		},
	})
	api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		BaseRouter:  mux,
		Middlewares: []api.MiddlewareFunc{authenticate},
	})

	return withObservability(deps.Logger, withUnroutedProblems(mux)), nil
}

// server implements the operations generated from the OpenAPI spec.
type server struct {
	service *app.Service
	logger  *slog.Logger
}

var _ api.StrictServerInterface = (*server)(nil)

func (s *server) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	if err := s.service.CheckHealth(ctx); err != nil {
		s.logger.ErrorContext(ctx, "health check failed", "error", err)
		return api.GetHealth503ApplicationProblemPlusJSONResponse{
			ServiceUnavailableApplicationProblemPlusJSONResponse: api.ServiceUnavailableApplicationProblemPlusJSONResponse(
				newProblem(http.StatusServiceUnavailable, "database_unavailable", "The database cannot be reached."),
			),
		}, nil
	}
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}

func (s *server) GetInfo(_ context.Context, _ api.GetInfoRequestObject) (api.GetInfoResponseObject, error) {
	info := s.service.Info()
	return api.GetInfo200JSONResponse{Name: info.Name, Version: info.Version}, nil
}
