// Package api implements the MarianMap REST API described in
// docs/contract.md: routing, handlers, query validation and middleware.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

const (
	// defaultRequestTimeout bounds the work (mostly database queries) done
	// for one request when Config.RequestTimeout is zero.
	defaultRequestTimeout = 10 * time.Second
	// healthPingTimeout bounds the database ping made by /healthz.
	healthPingTimeout = 2 * time.Second
)

// Config holds the router's dependencies and settings.
type Config struct {
	// Store answers the data queries. Required.
	Store Store
	// Logger receives request and error logs. Defaults to slog.Default().
	Logger *slog.Logger
	// CORSOrigins are the browser origins allowed to call the API. Empty
	// disables CORS; "*" allows any origin.
	CORSOrigins []string
	// Ping, if set, is called by /healthz to check the database.
	Ping func(context.Context) error
	// RequestTimeout cancels a request's context after this long. Defaults
	// to defaultRequestTimeout.
	RequestTimeout time.Duration
}

// server carries the dependencies shared by the handlers.
type server struct {
	store  Store
	logger *slog.Logger
	ping   func(context.Context) error
}

// NewRouter builds the API handler with all routes and middleware applied.
func NewRouter(cfg Config) http.Handler {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}
	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = defaultRequestTimeout
	}
	s := &server{store: cfg.Store, logger: logger, ping: cfg.Ping}

	mux := http.NewServeMux()
	handleGet(mux, "/healthz", s.handleHealthz)
	handleGet(mux, "/api/apparitions", s.handleListApparitions)
	handleGet(mux, "/api/apparitions/{slug}", s.handleGetApparition)
	handleGet(mux, "/api/filters", s.handleFilters)
	handleGet(mux, "/api/stats", s.handleStats)
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})

	// Outermost first: log every request (including recovered panics and
	// CORS preflights), then recover, then answer CORS, then route.
	var h http.Handler = mux
	h = withTimeout(timeout, h)
	h = cors(cfg.CORSOrigins, h)
	h = recoverPanics(logger, h)
	h = logRequests(logger, h)
	return h
}

// handleGet registers h for GET (and so HEAD) on pattern, and a JSON 405 for
// any other method on the same path.
func handleGet(mux *http.ServeMux, pattern string, h http.HandlerFunc) {
	mux.HandleFunc("GET "+pattern, h)
	mux.HandleFunc(pattern, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	})
}

type health struct {
	Status   string `json:"status"`
	Database string `json:"database,omitempty"`
}

// handleHealthz reports liveness and, when a Ping is configured, whether the
// database answers. An unreachable database yields 503.
func (s *server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if s.ping == nil {
		writeJSON(w, http.StatusOK, contentTypeJSON, health{Status: "ok"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), healthPingTimeout)
	defer cancel()
	if err := s.ping(ctx); err != nil {
		s.logger.WarnContext(ctx, "health check: database ping failed", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, contentTypeJSON,
			health{Status: "unavailable", Database: "unreachable"})
		return
	}
	writeJSON(w, http.StatusOK, contentTypeJSON, health{Status: "ok", Database: "ok"})
}
