package config

import (
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Config holds process configuration loaded from the environment.
type Config struct {
	HTTPAddr               string
	AppBaseURL             string
	DBDSN                  string
	MigrationsDir          string
	GitDataDir             string
	ArtifactDataDir        string
	SessionSecret          string
	SecretsKey             string
	ArtifactTTLDays        int
	AgentHeartbeatTimeoutS int
	MaintenanceIntervalS   int
	GitGCIntervalHours     int
	ArtifactCleanupEveryS  int
	SSHAddr                string
	SSHHostKeyPath         string
	SSHPublicHost          string
	SSHPublicPort          int
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	cfg := Config{
		HTTPAddr:               getenv("HTTP_ADDR", ":8080"),
		AppBaseURL:             getenv("APP_BASE_URL", "http://127.0.0.1:8080"),
		DBDSN:                  getenv("DB_DSN", "ai:ai@tcp(localhost:3306)/ai_devops?parseTime=true&loc=Local&charset=utf8mb4"),
		MigrationsDir:          getenv("MIGRATIONS_DIR", "schemas/sql"),
		GitDataDir:             getenv("GIT_DATA_DIR", "./data/git"),
		ArtifactDataDir:        getenv("ARTIFACT_DATA_DIR", "./data/artifacts"),
		SessionSecret:          getenv("SESSION_SECRET", "dev-only-change-me"),
		SecretsKey:             getenv("SECRETS_KEY", "dev-only-secrets-key-change-me"),
		ArtifactTTLDays:        getenvInt("ARTIFACT_TTL_DAYS", 14),
		AgentHeartbeatTimeoutS: getenvInt("AGENT_HEARTBEAT_TIMEOUT_SEC", 90),
		MaintenanceIntervalS:   getenvInt("MAINTENANCE_INTERVAL_SEC", 30),
		GitGCIntervalHours:     getenvInt("GIT_GC_INTERVAL_HOURS", 24),
		ArtifactCleanupEveryS:  getenvInt("ARTIFACT_CLEANUP_INTERVAL_SEC", 3600),
		SSHAddr:                getenv("SSH_ADDR", ":2222"),
		SSHHostKeyPath:         getenv("SSH_HOST_KEY_PATH", ""),
		SSHPublicHost:          getenv("SSH_PUBLIC_HOST", ""),
		SSHPublicPort:          getenvInt("SSH_PUBLIC_PORT", 2222),
	}
	if cfg.SSHPublicHost == "" {
		cfg.SSHPublicHost = hostFromBaseURL(cfg.AppBaseURL)
	}
	return cfg
}

func hostFromBaseURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return "127.0.0.1"
	}
	return u.Hostname()
}

// SSHEnabled reports whether the Git SSH listener should start.
func (c Config) SSHEnabled() bool {
	v := strings.TrimSpace(strings.ToLower(c.SSHAddr))
	return v != "" && v != "off" && v != "-" && v != "disabled"
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
