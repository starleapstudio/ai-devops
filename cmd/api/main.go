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

	"github.com/starleapstudio/ai-devops/internal/auth"
	"github.com/starleapstudio/ai-devops/internal/config"
	"github.com/starleapstudio/ai-devops/internal/db"
	"github.com/starleapstudio/ai-devops/internal/projects"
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
	authH := &auth.Handlers{Store: authStore, Session: sessions}
	projectH := &projects.Handlers{Store: projects.NewStore(sqlDB)}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"message":"ai-devops api"}`))
		})
		authH.Routes(api, authMW)
		projectH.Routes(api, authMW)
	})

	r.Route("/agent/v1", func(agent chi.Router) {
		agent.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"message":"agent protocol skeleton"}`))
		})
	})

	addr := cfg.HTTPAddr
	srv := &http.Server{Addr: addr, Handler: r}

	go func() {
		log.Printf("api listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
