package auth

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	application "github.com/starleapstudio/ai-devops/internal/api/auth/application"
	"github.com/starleapstudio/ai-devops/pkg/httpx"
)

type Handlers struct {
	Store   *Store
	Session *SessionManager
	Auth    *application.AuthService // hexagonal application port; preferred when set
}

type registerReq struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
}

type loginReq struct {
	Username string `json:"username"` // username or email
	Password string `json:"password"`
}

type patchMeReq struct {
	DisplayName *string `json:"displayName"`
	Email       *string `json:"email"`
}

type createPATReq struct {
	Name      string   `json:"name"`
	Scopes    []string `json:"scopes"`
	ExpiresAt *string  `json:"expiresAt"` // RFC3339 optional
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	if h.Auth != nil {
		u, err := h.Auth.Register(r.Context(), req.Username, req.Email, req.DisplayName, req.Password)
		if err != nil {
			if errors.Is(err, ErrInvalidInput) {
				httpx.Error(w, http.StatusBadRequest, "用户名、邮箱必填，密码至少 8 位")
				return
			}
			if errors.Is(err, ErrConflict) {
				httpx.Error(w, http.StatusConflict, "用户名或邮箱已存在")
				return
			}
			httpx.Error(w, http.StatusInternalServerError, "注册失败")
			return
		}
		if err := h.Session.Issue(w, u.ID); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "会话创建失败")
			return
		}
		httpx.JSON(w, http.StatusCreated, User{
			ID: u.ID, Username: u.Username, Email: u.Email, DisplayName: u.DisplayName,
			CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
		})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)
	if req.Username == "" || req.Email == "" || len(req.Password) < 8 {
		httpx.Error(w, http.StatusBadRequest, "用户名、邮箱必填，密码至少 8 位")
		return
	}
	hash, err := HashPassword(req.Password)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法处理密码")
		return
	}
	u, err := h.Store.CreateUser(r.Context(), req.Username, req.Email, req.DisplayName, hash)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			httpx.Error(w, http.StatusConflict, "用户名或邮箱已存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "注册失败")
		return
	}
	if err := h.Session.Issue(w, u.ID); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "会话创建失败")
		return
	}
	httpx.JSON(w, http.StatusCreated, u)
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	if h.Auth != nil {
		u, err := h.Auth.Login(r.Context(), req.Username, req.Password)
		if err != nil {
			httpx.Error(w, http.StatusUnauthorized, "用户名或密码错误")
			return
		}
		if err := h.Session.Issue(w, u.ID); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "会话创建失败")
			return
		}
		httpx.JSON(w, http.StatusOK, User{
			ID: u.ID, Username: u.Username, Email: u.Email, DisplayName: u.DisplayName,
			CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
		})
		return
	}
	u, err := h.Store.GetUserByLogin(r.Context(), req.Username)
	if err != nil || !CheckPassword(u.PasswordHash, req.Password) {
		httpx.Error(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	if err := h.Session.Issue(w, u.ID); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "会话创建失败")
		return
	}
	httpx.JSON(w, http.StatusOK, u)
}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	h.Session.Clear(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "未登录")
		return
	}
	httpx.JSON(w, http.StatusOK, u)
}

func (h *Handlers) PatchMe(w http.ResponseWriter, r *http.Request) {
	u, ok := UserFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "未登录")
		return
	}
	var req patchMeReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	display := u.DisplayName
	email := u.Email
	if req.DisplayName != nil {
		display = *req.DisplayName
	}
	if req.Email != nil {
		email = *req.Email
	}
	updated, err := h.Store.UpdateUser(r.Context(), u.ID, display, email)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			httpx.Error(w, http.StatusConflict, "邮箱已被占用")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "更新失败")
		return
	}
	httpx.JSON(w, http.StatusOK, updated)
}

func (h *Handlers) ListPATs(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	list, err := h.Store.ListPATs(r.Context(), u.ID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法列出令牌")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": list})
}

func (h *Handlers) CreatePAT(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	var req createPATReq
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的请求体")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httpx.Error(w, http.StatusBadRequest, "名称必填")
		return
	}
	if len(req.Scopes) == 0 {
		req.Scopes = []string{"repo:read", "repo:write", "pipeline:run"}
	}
	if err := ValidatePATScopes(req.Scopes); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	var expires *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "expiresAt 需为 RFC3339")
			return
		}
		expires = &t
	}
	plain, hash, prefix, err := NewPATToken()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "无法生成令牌")
		return
	}
	p, err := h.Store.CreatePAT(r.Context(), u.ID, req.Name, hash, prefix, req.Scopes, expires)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "创建失败")
		return
	}
	httpx.JSON(w, http.StatusCreated, CreatedPAT{PAT: p, Token: plain})
}

func (h *Handlers) DeletePAT(w http.ResponseWriter, r *http.Request) {
	u, _ := UserFromContext(r.Context())
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "无效的 id")
		return
	}
	if err := h.Store.DeletePAT(r.Context(), u.ID, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "令牌不存在")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "吊销失败")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Routes(r chi.Router, mw *Middleware) {
	r.Post("/auth/register", h.Register)
	r.Post("/auth/login", h.Login)
	r.Post("/auth/logout", h.Logout)

	r.Group(func(pr chi.Router) {
		pr.Use(mw.RequireUser)
		pr.Get("/me", h.Me)
		pr.Patch("/me", h.PatchMe)
		pr.Get("/me/pats", h.ListPATs)
		pr.Post("/me/pats", h.CreatePAT)
		pr.Delete("/me/pats/{id}", h.DeletePAT)
	})
}
