package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/starleapstudio/ai-devops/internal/config"
	"github.com/starleapstudio/ai-devops/internal/db"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := db.Migrate(ctx, cfg); err != nil {
		log.Printf("migrate: %v (continuing; DB may be unavailable during scaffold)", err)
	}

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
			_, _ = w.Write([]byte(`{"message":"ai-devops api skeleton"}`))
		})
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

func init() {
	// Ensure data dirs exist when running outside Compose.
	for _, dir := range []string{
		os.Getenv("GIT_DATA_DIR"),
		os.Getenv("ARTIFACT_DATA_DIR"),
	} {
		if dir == "" {
			continue
		}
		_ = os.MkdirAll(dir, 0o755)
	}
}
