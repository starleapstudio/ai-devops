package httpx

import (
	"encoding/json"
	"errors"
	"net/http"

	kerneldomain "github.com/starleapstudio/ai-devops/internal/api/shared/domain"
)

// Package httpx is the shared inbound HTTP helper (JSON encode/decode).
// Legacy import path internal/httpx re-exports these symbols.

type ErrorBody struct {
	Error string `json:"error"`
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, ErrorBody{Error: msg})
}

// WriteErr renders err using its self-carried HTTP mapping (DomainError).
// One line replaces per-handler switch/case mapping; unknown errors become 500.
func WriteErr(w http.ResponseWriter, err error) {
	de := kerneldomain.FromError(err)
	if de.Cause != nil && de.HTTPStatus >= 500 {
		// keep the root cause visible in server logs, not in the response body
		logErr(de.Cause)
	}
	JSON(w, de.HTTPStatus, ErrorBody{Error: de.Description})
}

// Is reports whether err's chain contains the sentinel DomainError target.
func Is(err, target error) bool { return errors.Is(err, target) }

func DecodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// logErr is a tiny hook so this package stays dependency-free.
var logErr = func(err error) { _ = err }
