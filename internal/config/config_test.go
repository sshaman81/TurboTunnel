package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCLIConfigPrecedence(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "cli.json")
	if err := os.WriteFile(configPath, []byte(`{"port":3001,"server_addr":"http://file.example","route":"file-route","token":"file-token","quiet":false}`), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	t.Setenv("TT_PORT", "3002")
	t.Setenv("TT_SERVER_ADDR", "http://env.example")
	t.Setenv("TT_ROUTE", "env-route")
	t.Setenv("TT_TOKEN", "env-token")

	cfg, err := LoadCLIConfig([]string{
		"--config", configPath,
		"--port", "3003",
		"--server-addr", "http://flag.example",
		"--route", "flag-route",
		"--token", "flag-token",
		"--quiet",
	})
	if err != nil {
		t.Fatalf("LoadCLIConfig error: %v", err)
	}

	if cfg.Port != 3003 {
		t.Fatalf("expected port 3003, got %d", cfg.Port)
	}
	if cfg.ServerAddr != "http://flag.example" {
		t.Fatalf("expected flag server addr, got %s", cfg.ServerAddr)
	}
	if cfg.Route != "flag-route" {
		t.Fatalf("expected flag route, got %s", cfg.Route)
	}
	if cfg.Token != "flag-token" {
		t.Fatalf("expected flag token, got %s", cfg.Token)
	}
	if !cfg.Quiet {
		t.Fatal("expected quiet=true")
	}
}

func TestLoadCLIConfigRejectsInvalidRoute(t *testing.T) {
	_, err := LoadCLIConfig([]string{"--route", "Bad Route"})
	if err == nil {
		t.Fatal("expected route validation error")
	}
}
