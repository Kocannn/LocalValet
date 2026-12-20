package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadProjectConfig(t *testing.T) {
	dir := t.TempDir()

	// Missing file returns empty config without error
	cfg, err := LoadProjectConfig(dir)
	if err != nil {
		t.Fatalf("expected nil error for missing .localvalet.yaml, got %v", err)
	}
	if cfg.PHPVersion != "" {
		t.Errorf("expected empty PHPVersion, got %q", cfg.PHPVersion)
	}

	yamlContent := `php_version: "8.3"
node_version: "20"
env:
  APP_ENV: local
path_prepend:
  - /usr/local/bin
`
	if err := os.WriteFile(filepath.Join(dir, ".localvalet.yaml"), []byte(yamlContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err = LoadProjectConfig(dir)
	if err != nil {
		t.Fatalf("LoadProjectConfig failed: %v", err)
	}
	if cfg.PHPVersion != "8.3" || cfg.NodeVersion != "20" || cfg.Env["APP_ENV"] != "local" || len(cfg.PathPrepend) != 1 {
		t.Errorf("unexpected config: %+v", cfg)
	}
}
