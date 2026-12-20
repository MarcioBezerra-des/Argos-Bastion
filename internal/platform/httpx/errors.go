// Package httpx holds the HTTP server, middleware and the JSON error contract.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/MarcioBezerra-des/Argos-Bastion/internal/platform/logging"
)

// ErrorBody is the JSON error contract returned by every API route.
//
//	{"error": {"code": "not_found", "message": "...", "trace_id": "..."}}
//
// Internal details never reach the client: the trace ID links the response to the server log.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail is the content of ErrorBody.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	TraceID string `json:"trace_id,omitempty"`
}

// WriteJSON writes v as JSON with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError writes a client-safe error. code is a stable machine-readable slug.
func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	WriteJSON(w, status, ErrorBody{Error: ErrorDetail{
		Code:    code,
		Message: message,
		TraceID: logging.RequestID(r.Context()),
	}})
}

// WriteInternal logs err with the request ID and returns a generic 500 to the client.
func WriteInternal(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	log.ErrorContext(r.Context(), "internal error",
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
		slog.Any("error", err),
	)
	WriteError(w, r, http.StatusInternalServerError, "internal", "Erro interno. Informe o código de rastreio ao suporte.")
}
