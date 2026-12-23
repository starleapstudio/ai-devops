package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	agentcoord "github.com/starleapstudio/ai-devops/internal/api/agents/adapters/inbound"
	agentstore "github.com/starleapstudio/ai-devops/internal/api/agents/adapters/outbound"
	agentapp "github.com/starleapstudio/ai-devops/internal/api/agents/application"
	"github.com/starleapstudio/ai-devops/internal/api/auth/adapters/inbound"
	mysql "github.com/starleapstudio/ai-devops/internal/api/auth/adapters/outbound/mysql"
	application "github.com/starleapstudio/ai-devops/internal/api/auth/application"
	domainauth "github.com/starleapstudio/ai-devops/internal/api/auth/domain"
	boards "github.com/starleapstudio/ai-devops/internal/api/boards/adapters/inbound"
	boardstore "github.com/starleapstudio/ai-devops/internal/api/boards/adapters/outbound"
	boardapp "github.com/starleapstudio/ai-devops/internal/api/boards/application"
	pipelines "github.com/starleapstudio/ai-devops/internal/api/pipelines/adapters/inbound"
	pipestore "github.com/starleapstudio/ai-devops/internal/api/pipelines/adapters/outbound"
	pipeapp "github.com/starleapstudio/ai-devops/internal/api/pipelines/application"
	projects "github.com/starleapstudio/ai-devops/internal/api/projects/adapters/inbound"
	projstore "github.com/starleapstudio/ai-devops/internal/api/projects/adapters/outbound"
	projapp "github.com/starleapstudio/ai-devops/internal/api/projects/application"
	domainprojects "github.com/starleapstudio/ai-devops/internal/api/projects/domain"
	repos "github.com/starleapstudio/ai-devops/internal/api/repos/adapters/inbound"
	githttp "github.com/starleapstudio/ai-devops/internal/api/repos/adapters/inbound/githttp"
	gitssh "github.com/starleapstudio/ai-devops/internal/api/repos/adapters/inbound/gitssh"
	repostore "github.com/starleapstudio/ai-devops/internal/api/repos/adapters/outbound"
	"github.com/starleapstudio/ai-devops/internal/api/repos/adapters/outbound/gitstore"
	repoapp "github.com/starleapstudio/ai-devops/internal/api/repos/application"
	"github.com/starleapstudio/ai-devops/internal/api/shared/config"
	"github.com/starleapstudio/ai-devops/internal/api/shared/crypto"
	"github.com/starleapstudio/ai-devops/internal/api/shared/db"
	gitrepo "github.com/starleapstudio/ai-devops/internal/api/shared/git"
	interfaces "github.com/starleapstudio/ai-devops/internal/api/shared/ports"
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

	// --- outbound adapters (outermost layer; implement ports) ---
	authUserRepo := mysql.NewUserRepository(sqlDB)
	projRepo := projstore.NewStore(sqlDB)
	boardRepo := boardstore.NewStore(sqlDB)
	pipeRepo := pipestore.NewStore(sqlDB, cfg.ArtifactDataDir, cfg.GitDataDir)
	repoRepo := repostore.NewStore(sqlDB, cfg.GitDataDir, cfg.AppBaseURL).WithSSHClone(cfg.SSHPublicHost, cfg.SSHPublicPort)
	gitBrowser := gitstore.NewBrowser()
	gitMerger := gitstore.NewMerger()
	agentRepo := agentstore.NewStore(sqlDB)

	// --- crypto adapters ---
	passwordHasher := crypto.NewPasswordHasher()
	tokenHasher := crypto.NewTokenHasher()
	sessions := auth.NewSessionManager(cfg.SessionSecret, secureCookie)
	secretBox, err := crypto.NewSecretBox(cfg.SecretsKey)
	if err != nil {
		log.Fatalf("secrets key: %v", err)
	}

	// --- application services (depend on ports only) ---
	authSvc := application.NewAuthService(authUserRepo, passwordHasher, tokenHasher)
	projSvc := projapp.NewProjectsService(projRepo)
	secretsSvc := projapp.NewSecretsService(projSvc, projRepo, secretBox)
	boardSvc := boardapp.NewBoardsService(boardRepo, projSvc)
	pipeSvc := pipeapp.NewPipelinesService(pipeRepo, projSvc, cfg.AppBaseURL)
	repoSvc := repoapp.NewReposService(repoRepo, gitBrowser, projSvc).WithPulls(repoRepo, gitMerger).WithChecks(pipeSvc)
	agentSvc := agentapp.NewAgentsService(agentRepo, pipeRepo, projSvc, cfg.AppBaseURL, tokenHasher).WithSecrets(secretsSvc)
	agentSvc.PollWait = 25 * time.Second

	if _, err := agentSvc.EnsureDefaultPool(ctx); err != nil {
		log.Printf("ensure default agent pool: %v", err)
	}

	go runMaintenance(ctx, cfg, pipeSvc, agentSvc)

	// --- inbound adapters (depend on application services only) ---
	authMW := &auth.Middleware{Auth: authSvc, Session: sessions}
	authH := &auth.Handlers{Auth: authSvc, Session: sessions}
	projectH := &projects.Handlers{Svc: projSvc}
	secretsH := &projects.SecretsHandlers{Svc: secretsSvc}
	boardH := &boards.Handlers{Svc: boardSvc}
	repoH := &repos.Handlers{Svc: repoSvc}
	pipeH := &pipelines.Handlers{Svc: pipeSvc}
	agentH := &agentcoord.Handlers{Svc: agentSvc, TokenHash: tokenHasher.Hash}

	gitH := &githttp.Handler{
		Auth:     gitAuthAdapter{svc: authSvc},
		Projects: projectAccessAdapter{repo: projRepo},
		Repos:    repoPathAdapter{repo: repoRepo},
		ACL:      repoRepo,
		Agents:   agentH,
		Push:     pushTriggerAdapter{pipes: pipeSvc, repos: repoRepo, links: repoSvc},
		Tips:     tipReaderAdapter{},
	}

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
			secretsH.Routes(v1, authMW)
			repoH.Routes(v1, authMW)
			boardH.Routes(v1, authMW)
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

	var sshSrv *gitssh.Server
	if cfg.SSHEnabled() {
		keyPath := cfg.SSHHostKeyPath
		if keyPath == "" {
			keyPath = filepath.Join(cfg.GitDataDir, "ssh_host_ed25519_key")
		}
		signer, err := gitssh.LoadOrCreateHostKey(keyPath)
		if err != nil {
			log.Fatalf("ssh host key: %v", err)
		}
		sshSrv = &gitssh.Server{
			Addr:    cfg.SSHAddr,
			HostKey: signer,
			Git: &gitssh.Handler{
				Auth:  gitSSHAuthAdapter{svc: authSvc},
				Repos: gitSSHReposAdapter{svc: repoSvc},
				Push:  pushTriggerAdapter{pipes: pipeSvc, repos: repoRepo, links: repoSvc},
				Tips:  tipReaderAdapter{},
			},
		}
		if err := sshSrv.Listen(); err != nil {
			log.Fatalf("ssh listen: %v", err)
		}
		go func() {
			log.Printf("git ssh listening on %s (clone ssh://git@%s:%d/{project}/{repo}.git)", sshSrv.AddrString(), cfg.SSHPublicHost, cfg.SSHPublicPort)
			if err := sshSrv.Serve(); err != nil {
				log.Printf("ssh serve: %v", err)
			}
		}()
	}

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if sshSrv != nil {
		_ = sshSrv.Close()
	}
	_ = srv.Shutdown(shutdownCtx)
}

// --- small adapters satisfying githttp's consumer-defined ports ---

// gitAuthAdapter adapts AuthService (AuthenticatePAT) to githttp.GitAuth.
type gitAuthAdapter struct{ svc *application.AuthService }

func (a gitAuthAdapter) AuthenticateGitToken(ctx context.Context, plaintext string) (domainauth.User, domainauth.PAT, error) {
	return a.svc.AuthenticatePAT(ctx, plaintext)
}

// gitSSHAuthAdapter adapts AuthService to gitssh.SSHAuth.
type gitSSHAuthAdapter struct{ svc *application.AuthService }

func (a gitSSHAuthAdapter) AuthenticateSSHFingerprint(ctx context.Context, fingerprint string) (domainauth.User, error) {
	return a.svc.AuthenticateSSHFingerprint(ctx, fingerprint)
}

// gitSSHReposAdapter adapts ReposService ACL checks to gitssh.GitRepos.
type gitSSHReposAdapter struct{ svc *repoapp.ReposService }

func (a gitSSHReposAdapter) AuthorizeGitSSH(ctx context.Context, userID int64, projectKey, repoName string, write bool) (string, error) {
	return a.svc.AuthorizeGitSSH(ctx, userID, projectKey, repoName, write)
}

// projectAccessAdapter adapts ProjectRepository to githttp.ProjectAccess.
type projectAccessAdapter struct{ repo interfaces.ProjectRepository }

func (a projectAccessAdapter) RoleInProject(ctx context.Context, projectKey string, userID int64) (domainprojects.Role, error) {
	p, err := a.repo.GetByKey(ctx, projectKey)
	if err != nil {
		return "", err
	}
	return a.repo.RoleOf(ctx, p.ID, userID)
}

// repoPathAdapter adapts RepoRepository to githttp.RepoLookup.
type repoPathAdapter struct{ repo interfaces.RepoRepository }

func (a repoPathAdapter) RepoAbsPath(ctx context.Context, projectKey, repoName string) (string, error) {
	repo, err := a.repo.GetByProjectKeyAndName(ctx, projectKey, repoName)
	if err != nil {
		return "", err
	}
	return a.repo.AbsPath(repo.DiskPath), nil
}

func (a repoPathAdapter) RepoID(ctx context.Context, projectKey, repoName string) (int64, error) {
	repo, err := a.repo.GetByProjectKeyAndName(ctx, projectKey, repoName)
	if err != nil {
		return 0, err
	}
	return repo.ID, nil
}

// tipReaderAdapter adapts shared/git BranchTips to githttp.TipReader.
type tipReaderAdapter struct{}

func (tipReaderAdapter) BranchTips(absPath string) (map[string]string, error) {
	return gitrepo.BranchTips(absPath)
}

// pushTriggerAdapter enqueues pipeline runs after git push.
type pushTriggerAdapter struct {
	pipes *pipeapp.PipelinesService
	repos interfaces.RepoRepository
	links *repoapp.ReposService
}

func (a pushTriggerAdapter) OnGitPush(ctx context.Context, projectKey, repoName string, branchTips map[string]string) {
	repo, err := a.repos.GetByProjectKeyAndName(ctx, projectKey, repoName)
	if err != nil {
		log.Printf("push trigger: repo %s/%s: %v", projectKey, repoName, err)
		return
	}
	if a.links != nil {
		if err := a.links.HandlePushedCommits(ctx, projectKey, repoName, branchTips); err != nil {
			log.Printf("push commit links: %s/%s: %v", projectKey, repoName, err)
		}
	}
	for branch, sha := range branchTips {
		runs, err := a.pipes.HandlePush(ctx, repo.ProjectID, repo.ID, branch, sha)
		if err != nil {
			log.Printf("push trigger: handle %s@%s: %v", branch, sha[:min(7, len(sha))], err)
			continue
		}
		if len(runs) > 0 {
			log.Printf("push trigger: %s/%s %s → %d run(s)", projectKey, repoName, branch, len(runs))
		}
	}
}

func runMaintenance(ctx context.Context, cfg config.Config, pipes *pipeapp.PipelinesService, agents *agentapp.AgentsService) {
	interval := time.Duration(cfg.MaintenanceIntervalS) * time.Second
	if interval <= 0 {
		interval = 30 * time.Second
	}
	gcEvery := time.Duration(cfg.GitGCIntervalHours) * time.Hour
	if gcEvery <= 0 {
		gcEvery = 24 * time.Hour
	}
	artEvery := time.Duration(cfg.ArtifactCleanupEveryS) * time.Second
	if artEvery <= 0 {
		artEvery = time.Hour
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var lastGC, lastArt time.Time
	runOnce := func() {
		if n, err := agents.ReclaimStale(ctx, cfg.AgentHeartbeatTimeoutS); err != nil {
			log.Printf("heartbeat reclaim: %v", err)
		} else if n > 0 {
			log.Printf("heartbeat reclaim: requeued %d run(s)", n)
		}
		if lastArt.IsZero() || time.Since(lastArt) >= artEvery {
			if n, err := pipes.ExpireArtifacts(ctx, cfg.ArtifactTTLDays); err != nil {
				log.Printf("artifact ttl: %v", err)
			} else if n > 0 {
				log.Printf("artifact ttl: removed %d artifact(s)", n)
			}
			lastArt = time.Now()
		}
		if lastGC.IsZero() || time.Since(lastGC) >= gcEvery {
			if n, err := gitrepo.GCAll(cfg.GitDataDir); err != nil {
				log.Printf("git gc: %v", err)
			} else if n > 0 {
				log.Printf("git gc: %d repo(s)", n)
			}
			lastGC = time.Now()
		}
	}
	runOnce()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runOnce()
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
