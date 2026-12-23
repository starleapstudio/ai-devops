package config

import (
	"os"
	"testing"
)

func TestLoadMaintenanceDefaults(t *testing.T) {
	t.Setenv("ARTIFACT_TTL_DAYS", "")
	t.Setenv("AGENT_HEARTBEAT_TIMEOUT_SEC", "")
	t.Setenv("MAINTENANCE_INTERVAL_SEC", "")
	t.Setenv("GIT_GC_INTERVAL_HOURS", "")
	t.Setenv("ARTIFACT_CLEANUP_INTERVAL_SEC", "")
	cfg := Load()
	if cfg.ArtifactTTLDays != 14 || cfg.AgentHeartbeatTimeoutS != 90 {
		t.Fatalf("%+v", cfg)
	}
	if cfg.MaintenanceIntervalS != 30 || cfg.GitGCIntervalHours != 24 || cfg.ArtifactCleanupEveryS != 3600 {
		t.Fatalf("%+v", cfg)
	}
}

func TestGetenvIntInvalidFallsBack(t *testing.T) {
	_ = os.Setenv("ARTIFACT_TTL_DAYS", "nope")
	t.Cleanup(func() { _ = os.Unsetenv("ARTIFACT_TTL_DAYS") })
	cfg := Load()
	if cfg.ArtifactTTLDays != 14 {
		t.Fatal(cfg.ArtifactTTLDays)
	}
}
