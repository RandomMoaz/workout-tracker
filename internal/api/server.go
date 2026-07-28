// Package api is the HTTP layer. Handlers are thin: they parse the request,
// call the service, and translate results/errors into HTTP responses.
package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"workout-api/internal/repository"
	"workout-api/internal/service"
)

// Server holds the HTTP dependencies.
type Server struct {
	svc    *service.Service
	logger *log.Logger
	mux    *http.ServeMux
}

// Option configures a Server. This is the FUNCTIONAL OPTIONS pattern: callers
// pass only the options they care about, and new options can be added later
// without breaking existing call sites.
type Option func(*Server)

// WithLogger overrides the default logger.
func WithLogger(l *log.Logger) Option {
	return func(s *Server) { s.logger = l }
}

// NewServer builds the HTTP handler, applies options, registers routes, and
// wraps everything in the middleware chain.
func NewServer(svc *service.Service, opts ...Option) http.Handler {
	s := &Server{
		svc:    svc,
		logger: log.Default(),
		mux:    http.NewServeMux(),
	}
	for _, opt := range opts {
		opt(s)
	}
	s.routes()

	// Outermost first: RequestID -> Logging -> Recovery -> handler.
	return Chain(s.mux, RequestID, s.Logging, Recovery)
}

// routes registers every endpoint. Uses Go 1.22 method-aware patterns.
func (s *Server) routes() {
	// Exercises
	s.mux.HandleFunc("GET /api/exercises", s.listExercises)
	s.mux.HandleFunc("POST /api/exercises", s.createExercise)
	s.mux.HandleFunc("GET /api/exercises/{id}", s.getExercise)
	s.mux.HandleFunc("PUT /api/exercises/{id}", s.updateExercise)
	s.mux.HandleFunc("DELETE /api/exercises/{id}", s.deleteExercise)

	// Workouts
	s.mux.HandleFunc("GET /api/workouts", s.listWorkouts)
	s.mux.HandleFunc("POST /api/workouts", s.createWorkout)
	s.mux.HandleFunc("GET /api/workouts/{id}", s.getWorkout)
	s.mux.HandleFunc("DELETE /api/workouts/{id}", s.deleteWorkout)

	// Routines
	s.mux.HandleFunc("GET /api/routines", s.listRoutines)
	s.mux.HandleFunc("POST /api/routines", s.createRoutine)
	s.mux.HandleFunc("GET /api/routines/{id}", s.getRoutine)
	s.mux.HandleFunc("DELETE /api/routines/{id}", s.deleteRoutine)

	// Timers
	s.mux.HandleFunc("GET /api/timers", s.listTimers)
	s.mux.HandleFunc("POST /api/timers", s.createTimer)
	s.mux.HandleFunc("DELETE /api/timers/{id}", s.deleteTimer)
	s.mux.HandleFunc("GET /api/timers/{id}/run", s.runTimer)

	// Stats
	s.mux.HandleFunc("GET /api/stats/volume", s.volumeStats)
	s.mux.HandleFunc("GET /api/stats/exercises/{id}", s.exerciseStats)

	// Health
	s.mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}

// --- shared helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorResponse{Error: msg})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func pathID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

// writeServiceErr maps domain errors from the service to HTTP responses.
func writeServiceErr(w http.ResponseWriter, err error) {
	var ve service.ValidationError
	switch {
	case errors.As(err, &ve):
		writeError(w, http.StatusBadRequest, ve.Msg)
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}
