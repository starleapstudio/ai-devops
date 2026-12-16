package auth

import (
	"context"
	"net/http"
	"strings"

	application "github.com/starleapstudio/ai-devops/internal/api/auth/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/domain"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

type ctxKey int

const userCtxKey ctxKey = 1

func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userCtxKey).(User)
	return u, ok
}

func withUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, userCtxKey, u)
}

// Middleware authenticates via session cookie or PAT bearer token. It depends
// on the AuthService application port implementation — never on stores.
type Middleware struct {
	Auth    *application.AuthService
	Session *SessionManager
}

// RequireUser accepts session cookie or Authorization: Bearer <PAT>.
func (m *Middleware) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if uid, err := m.Session.Parse(r); err == nil {
			u, err := m.Auth.GetMe(r.Context(), uid)
			if err == nil {
				next.ServeHTTP(w, r.WithContext(withUser(r.Context(), toWireUser(u))))
				return
			}
		}

		authz := r.Header.Get("Authorization")
		if strings.HasPrefix(strings.ToLower(authz), "bearer ") {
			token := strings.TrimSpace(authz[7:])
			u, _, err := m.Auth.AuthenticatePAT(r.Context(), token)
			if err == nil {
				next.ServeHTTP(w, r.WithContext(withUser(r.Context(), toWireUser(u))))
				return
			}
		}

		httpx.WriteErr(w, domain.ErrUnauthorized)
	})
}
