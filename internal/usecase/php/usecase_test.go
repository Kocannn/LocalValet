package php

import (
	"os"
	"path/filepath"
	"testing"
)

type mockRunner struct {
	calls [][]string
	err   error
}

func (m *mockRunner) Run(name string, args ...string) ([]byte, error) {
	m.calls = append(m.calls, append([]string{name}, args...))
	return []byte("ok"), m.err
}

func setupFakePHP(t *testing.T, root, version, iniContent string) {
	t.Helper()
	etcDir := filepath.Join(root, version, "etc")
	if err := os.MkdirAll(etcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(etcDir, "php.ini"), []byte(iniContent), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestListAndUninstallPHP(t *testing.T) {
	root := t.TempDir()
	setupFakePHP(t, root, "8.3", "")
	setupFakePHP(t, root, "8.4", "")

	uc := NewWithRunner(root, &mockRunner{})
	versions, err := uc.ListInstalledVersions()
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 2 || versions[0] != "8.3" || versions[1] != "8.4" {
		t.Fatalf("unexpected versions: %v", versions)
	}

	msg := uc.UninstallPHP("8.3", []string{"my-laravel"})
	if msg.Level != "warning" {
		t.Errorf("expected warning level when projects affected, got %q (%s)", msg.Level, msg.Message)
	}
	if _, err := os.Stat(filepath.Join(root, "8.3")); !os.IsNotExist(err) {
		t.Error("expected PHP 8.3 directory to be removed")
	}
}

func TestExtensionsAndConfig(t *testing.T) {
	root := t.TempDir()
	ini := "[PHP]\nmemory_limit = 128M\n;extension=gd\nextension=mbstring\n"
	setupFakePHP(t, root, "8.4", ini)

	uc := NewWithRunner(root, &mockRunner{})

	exts, err := uc.ListExtensions("8.4")
	if err != nil {
		t.Fatal(err)
	}
	if len(exts) != 2 || exts[0].Name != "gd" || exts[0].Enabled || !exts[1].Enabled {
		t.Fatalf("unexpected extensions: %+v", exts)
	}

	msg := uc.ToggleExtension("8.4", "gd", true)
	if msg.Level != "success" {
		t.Fatalf("ToggleExtension failed: %s", msg.Message)
	}

	exts, _ = uc.ListExtensions("8.4")
	if !exts[0].Enabled {
		t.Error("expected gd to be enabled")
	}

	if msg := uc.SetConfig("8.4", "memory_limit", "512M"); msg.Level != "success" {
		t.Fatalf("SetConfig failed: %s", msg.Message)
	}
	cfg, err := uc.GetConfig("8.4")
	if err != nil {
		t.Fatal(err)
	}
	if cfg["memory_limit"] != "512M" {
		t.Errorf("memory_limit = %q, want 512M", cfg["memory_limit"])
	}
}
