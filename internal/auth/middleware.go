package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/starleapstudio/ai-devops/internal/httpx"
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

type Middleware struct {
	Store   *Store
	Session *SessionManager
}

// RequireUser accepts session cookie or Authorization: Bearer <PAT>.
func (m *Middleware) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if uid, err := m.Session.Parse(r); err == nil {
			u, err := m.Store.GetUserByID(r.Context(), uid)
			if err == nil {
				next.ServeHTTP(w, r.WithContext(withUser(r.Context(), u)))
				return
			}
		}

		authz := r.Header.Get("Authorization")
		if strings.HasPrefix(strings.ToLower(authz), "bearer ") {
			token := strings.TrimSpace(authz[7:])
			u, _, err := m.Store.FindUserByPAT(r.Context(), HashPAT(token))
			if err == nil {
				next.ServeHTTP(w, r.WithContext(withUser(r.Context(), u)))
				return
			}
		}

		httpx.Error(w, http.StatusUnauthorized, "未登录")
	})
}
