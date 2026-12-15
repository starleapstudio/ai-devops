package auth

import (
	"net/http"

	"github.com/starleapstudio/ai-devops/internal/api/adapters/outbound/crypto"
)

const CookieName = crypto.CookieName

type SessionManager = crypto.SessionManager

func NewSessionManager(secret string, secure bool) *SessionManager {
	return crypto.NewSessionManager(secret, secure)
}

// Ensure Issue/Clear/Parse available via type alias methods on crypto.SessionManager.
var _ = http.ErrNoCookie
