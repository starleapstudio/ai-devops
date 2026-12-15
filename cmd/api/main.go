package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/starleapstudio/ai-devops/internal/api/shared/crypto"
	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/outbound/mysql"
	agentcoord "github.com/starleapstudio/ai-devops/internal/api/agents/adapters/inbound"
	application "github.com/starleapstudio/ai-devops/internal/api/auth/application"
	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	"github.com/starleapstudio/ai-devops/internal/api/boards/adapters/inbound"
	"github.com/starleapstudio/ai-devops/internal/api/shared/config"
	"github.com/starleapstudio/ai-devops/internal/api/shared/db"
	"github.com/starleapstudio/ai-devops/internal/api/repos/adapters/inbound/githttp"
	"github.com/starleapstudio/ai-devops/internal/api/pipelines/adapters/inbound"
	"github.com/starleapstudio/ai-devops/internal/api/projects/adapters/inbound"
	"github.com/starleapstudio/ai-devops/internal/api/repos/adapters/inbound"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	for _, dir := range []string{cfg.GitDataDir, cfg.ArtifactDataDir} {
		_ = os.MkdirAll(dir, 0o755)
	}

	if err := db.Migrate(ctx, cfg); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	sqlDB, err := db.Open(cfg)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer sqlDB.Close()
	if err := sqlDB.PingContext(ctx); err != nil {
		log.Fatalf("db ping: %v", err)
	}

	secureCookie := strings.HasPrefix(strings.ToLower(cfg.AppBaseURL), "https://")
	authStore := auth.NewStore(sqlDB)
	sessions := auth.NewSessionManager(cfg.SessionSecret, secureCookie)
	authMW := &auth.Middleware{Store: authStore, Session: sessions}
	authSvc := application.NewAuthService(
		mysql.NewUserRepository(sqlDB),
		crypto.NewPasswordHasher(),
		crypto.NewTokenHasher(),
	)
	authH := &auth.Handlers{Store: authStore, Session: sessions, Auth: authSvc}
	projectStore := projects.NewStore(sqlDB)
	projectH := &projects.Handlers{Store: projectStore}
	repoStore := repos.NewStore(sqlDB, cfg.GitDataDir, cfg.AppBaseURL)
	repoH := &repos.Handlers{Repos: repoStore, Projects: projectStore}
	boardsH := &boards.Handlers{Store: boards.NewStore(sqlDB), Projects: projectStore}
	pipeStore := pipelines.NewStore(sqlDB, cfg.ArtifactDataDir, cfg.GitDataDir)
	pipeH := &pipelines.Handlers{Store: pipeStore, Projects: projectStore}
	agentStore := agentcoord.NewStore(sqlDB)
	agentH := &agentcoord.Handlers{
		Store:      agentStore,
		Pipelines:  pipeStore,
		Projects:   projectStore,
		AppBaseURL: cfg.AppBaseURL,
		PollWait:   25 * time.Second,
	}
	if _, err := agentStore.EnsureDefaultPool(ctx); err != nil {
		log.Printf("ensure default agent pool: %v", err)
	}
	gitH := &githttp.Handler{Auth: authStore, Projects: projectStore, Repos: repoStore, Agents: agentH}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Group(func(api chi.Router) {
		api.Use(middleware.Timeout(60 * time.Second))
		api.Route("/api/v1", func(v1 chi.Router) {
			v1.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"message":"ai-devops api"}`))
			})
			authH.Routes(v1, authMW)
			projectH.Routes(v1, authMW)
			repoH.Routes(v1, authMW)
			boardsH.Routes(v1, authMW)
			pipeH.Routes(v1, authMW)
			agentH.UIRoutes(v1, authMW)
		})
		api.Route("/agent/v1", func(agent chi.Router) {
			agent.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"message":"agent protocol"}`))
			})
			agentH.AgentRoutes(agent)
		})
	})

	r.Group(func(git chi.Router) {
		git.Use(middleware.Timeout(10 * time.Minute))
		git.Handle("/git/*", gitH)
	})

	addr := cfg.HTTPAddr
	srv := &http.Server{Addr: addr, Handler: r}

	go func() {
		log.Printf("api listening on %s (git_data=%s)", addr, cfg.GitDataDir)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
