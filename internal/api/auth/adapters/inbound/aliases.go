package auth

import (
	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/outbound"
)

type (
	User       = store.User
	PAT        = store.PAT
	CreatedPAT = store.CreatedPAT
	Store      = store.Store
)

var (
	ErrNotFound     = store.ErrNotFound
	ErrConflict     = store.ErrConflict
	ErrInvalidCreds = store.ErrInvalidCreds
	ErrInvalidInput = store.ErrInvalidInput
	ErrUnauthorized = store.ErrUnauthorized
	ErrForbidden    = store.ErrForbidden
	NewStore        = store.NewStore
)
