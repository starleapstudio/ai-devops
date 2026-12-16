package config

import (
	"os"
	"strconv"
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
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	return Config{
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
	}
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
