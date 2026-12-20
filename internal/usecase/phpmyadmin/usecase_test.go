package phpmyadmin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureConfigAndMissingIndex(t *testing.T) {
	dir := t.TempDir()
	uc := New(dir)

	if _, err := uc.Start("php", 3306); err == nil {
		t.Fatal("expected error when index.php is missing")
	}

	if err := uc.EnsureConfig(3307); err != nil {
		t.Fatalf("EnsureConfig failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "config.inc.php"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "'3307'") {
		t.Errorf("expected port 3307 in config.inc.php, got:\n%s", string(data))
	}
}
