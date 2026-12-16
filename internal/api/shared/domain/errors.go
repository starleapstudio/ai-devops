// Package domain holds kernel-level sentinel errors wrapped as self-describing
// DomainErrors. Each error carries its own HTTP mapping (open-closed principle),
// so inbound adapters never need centralised switch/case mapping tables.
package domain

import (
	"errors"
	"fmt"
	"net/http"
)

// Error carries its own HTTP mapping information (open-closed principle):
// adding a new error never requires touching mapping code elsewhere.
// DomainError only stores the HTTP status as data; it does NOT depend on any
// transport — the value is interpreted by the inbound HTTP adapter.
type DomainError struct {
	Code        string // machine-readable, e.g. "Public.NotFound"
	HTTPStatus  int    // mapping hint consumed by inbound adapters
	Description string // user-visible message (already localised text)
	Cause       error  // underlying error for chain tracing
}

func (e *DomainError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Description, e.Cause)
	}
	return e.Description
}

// Unwrap keeps errors.Is/As working through the chain.
func (e *DomainError) Unwrap() error { return e.Cause }

// Wrap returns a new error carrying the underlying cause, chained so that
// errors.Is(newErr, sentinel) still holds: package-level sentinels can be
// reused safely via domain.ErrNotFound.Wrap(err).
func (e *DomainError) Wrap(cause error) *DomainError {
	if cause == nil {
		return e
	}
	return &DomainError{Code: e.Code, HTTPStatus: e.HTTPStatus, Description: e.Description, Cause: chain(e, cause)}
}

// chain links sentinel → cause so both errors.As(*DomainError) and
// errors.Is(err, sentinel) succeed on the wrapped error.
func chain(sentinel, cause error) error {
	return &chainedError{sentinel: sentinel, cause: cause}
}

type chainedError struct {
	sentinel error
	cause    error
}

func (c *chainedError) Error() string { return c.cause.Error() }
func (c *chainedError) Is(target error) bool {
	return target == c.sentinel || errors.Is(c.cause, target)
}
func (c *chainedError) Unwrap() error { return c.cause }

// Sentinel kernel errors, each with its own HTTP mapping.
var (
	ErrNotFound     = &DomainError{Code: "Public.NotFound", HTTPStatus: http.StatusNotFound, Description: "资源不存在"}
	ErrConflict     = &DomainError{Code: "Public.Conflict", HTTPStatus: http.StatusConflict, Description: "资源冲突"}
	ErrInvalidCreds = &DomainError{Code: "Auth.InvalidCredentials", HTTPStatus: http.StatusUnauthorized, Description: "认证失败"}
	ErrInvalidInput = &DomainError{Code: "Public.BadRequest", HTTPStatus: http.StatusBadRequest, Description: "请求参数不合法"}
	ErrUnauthorized = &DomainError{Code: "Public.Unauthorized", HTTPStatus: http.StatusUnauthorized, Description: "未认证"}
	ErrForbidden    = &DomainError{Code: "Public.Forbidden", HTTPStatus: http.StatusForbidden, Description: "无权限"}
	ErrInternal     = &DomainError{Code: "Public.Internal", HTTPStatus: http.StatusInternalServerError, Description: "服务器内部错误"}
)

// NewError creates a DomainError with explicit code/status/description.
func NewError(code string, status int, description string) *DomainError {
	return &DomainError{Code: code, HTTPStatus: status, Description: description}
}

// FromError extracts a *DomainError from err, or wraps unknown errors as an
// internal error (500). Inbound adapters use this once, centrally.
func FromError(err error) *DomainError {
	if err == nil {
		return nil
	}
	var de *DomainError
	if errors.As(err, &de) {
		return de
	}
	return &DomainError{Code: "Public.Internal", HTTPStatus: http.StatusInternalServerError, Description: "服务器内部错误", Cause: err}
}
