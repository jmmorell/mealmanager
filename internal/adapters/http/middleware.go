package httpadapter

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// withObservability gives every request an ID, returned in X-Request-ID, and a
// JSON log entry under that ID. It also turns panics into 500 problems, so that
// the entry records the status the client really received.
func withObservability(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := rand.Text()
		log := logger.With("request_id", requestID)
		w.Header().Set("X-Request-ID", requestID)
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		r = r.WithContext(context.WithValue(r.Context(), loggerKey{}, log))

		defer func() {
			if recovered := recover(); recovered != nil {
				if err, ok := recovered.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(recovered)
				}
				log.ErrorContext(r.Context(), "request panicked", "panic", recovered)
				if !recorder.wroteHeader {
					writeInternalError(recorder)
				}
			}
			log.InfoContext(r.Context(), "request served",
				"method", r.Method,
				"path", r.URL.Path,
				"status", recorder.status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}()
		next.ServeHTTP(recorder, r)
	})
}

type loggerKey struct{}

// loggerFrom returns the logger carrying the current request's ID.
func loggerFrom(ctx context.Context) *slog.Logger {
	if log, ok := ctx.Value(loggerKey{}).(*slog.Logger); ok {
		return log
	}
	return slog.Default()
}

type statusRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.wroteHeader = true
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	r.wroteHeader = true
	return r.ResponseWriter.Write(b)
}

// withUnroutedProblems replaces the plain-text 404 and 405 answers of mux with
// problem documents, keeping the Allow header mux computes.
func withUnroutedProblems(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fallback, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}

		probe := &headerProbe{header: w.Header()}
		fallback.ServeHTTP(probe, r)
		w.Header().Del("X-Content-Type-Options")

		switch probe.status {
		case http.StatusMethodNotAllowed:
			writeProblem(w, http.StatusMethodNotAllowed, "method_not_allowed",
				"This path does not accept "+r.Method+". See the Allow header.")
		case http.StatusNotFound:
			writeProblem(w, http.StatusNotFound, "not_found", "No operation matches this path.")
		default:
			// A redirect mux computed, such as path cleaning: its headers are set.
			w.WriteHeader(probe.status)
		}
	})
}

// headerProbe keeps the headers and status of a mux fallback, dropping its body.
type headerProbe struct {
	header http.Header
	status int
}

func (p *headerProbe) Header() http.Header         { return p.header }
func (p *headerProbe) WriteHeader(status int)      { p.status = status }
func (p *headerProbe) Write(b []byte) (int, error) { return len(b), nil }
