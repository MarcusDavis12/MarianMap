package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

const (
	contentTypeJSON    = "application/json; charset=utf-8"
	contentTypeGeoJSON = "application/geo+json"
)

// errorBody is the JSON shape of every error response (docs/contract.md).
type errorBody struct {
	Error string `json:"error"`
}

// writeJSON encodes v and writes it with the given status and content type.
// The body is marshalled before anything is written, so an encoding failure
// still produces a clean 500 instead of a truncated 200.
func writeJSON(w http.ResponseWriter, status int, contentType string, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		slog.Error("encode response", "err", err)
		contentType, status = contentTypeJSON, http.StatusInternalServerError
		body = []byte(`{"error":"internal server error"}`)
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_, _ = w.Write(append(body, '\n'))
}

// writeError writes {"error": msg} with the given status.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, contentTypeJSON, errorBody{Error: msg})
}

// serverError logs err and sends a generic 500, so internal details (SQL,
// connection strings) never reach the client.
func serverError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	logger.ErrorContext(r.Context(), "request failed",
		"method", r.Method,
		"path", r.URL.Path,
		"err", err,
	)
	writeError(w, http.StatusInternalServerError, "internal server error")
}
