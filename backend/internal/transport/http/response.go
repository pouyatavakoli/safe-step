package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/pouyatavakoli/safe-step/backend/internal/service"
)

// maxBodyBytes is the largest request body the API reads.
const maxBodyBytes = 1 << 20

// api holds what the handlers and middleware share.
type api struct {
	logger *slog.Logger
	// siteURL is the address of the front end. Its requests are trusted.
	siteURL string
}

// errorBody is the one error shape of the API.
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeJSON sends value as a JSON response with the given status.
func (a *api) writeJSON(w http.ResponseWriter, status int, value any) {
	// Encode before writing the status, so a failure can still become a 500.
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(value); err != nil {
		a.logger.Error("encode response", "error", err)
		a.writeErrorStatus(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	// A write error means the client has gone; there is nobody left to tell.
	_, _ = w.Write(buf.Bytes())
}

func (a *api) writeErrorStatus(w http.ResponseWriter, status int, code, message string) {
	a.writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

// writeError maps a service error to its response. The client only gets a fixed
// message, because service errors can wrap database errors. Anything that is not
// a shared service error is logged.
func (a *api) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalid):
		a.writeErrorStatus(w, http.StatusBadRequest, "invalid", "invalid request")
	case errors.Is(err, service.ErrNotAllowed):
		a.writeErrorStatus(w, http.StatusForbidden, "not_allowed", "not allowed")
	case errors.Is(err, service.ErrNotFound):
		a.writeErrorStatus(w, http.StatusNotFound, "not_found", "not found")
	case errors.Is(err, service.ErrConflict):
		a.writeErrorStatus(w, http.StatusConflict, "conflict", "conflict")
	default:
		a.logger.Error("internal error", "error", err)
		a.writeErrorStatus(w, http.StatusInternalServerError, "internal", "internal error")
	}
}

// readJSON decodes a request body holding exactly one JSON value into dst. A
// body over maxBodyBytes, an unknown field or malformed JSON is ErrInvalid.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("%w: decode body: %w", service.ErrInvalid, err)
	}
	// Reading on to EOF rejects trailing data and counts it against the limit.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: body must hold one JSON value", service.ErrInvalid)
	}
	return nil
}
