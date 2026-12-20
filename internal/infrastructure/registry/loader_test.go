package registry

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDir(t *testing.T) {
	dir := t.TempDir()

	phpYAML := `name: php-fpm
display_name: PHP-FPM
category: Runtime
active_version: "8.4"
default_port: 9074
health_check:
  type: tcp
  host: 127.0.0.1
  port: 9074
versions:
  - version: "8.4"
    binary: runtime/linux/php/8.4/sbin/php-fpm
`
	nginxYAML := `name: nginx
display_name: Nginx
category: Web
active_version: "1.26"
default_port: 8080
dependencies:
  - php-fpm
health_check:
  type: http
  host: 127.0.0.1
  port: 8080
versions:
  - version: "1.26"
    binary: runtime/linux/nginx/1.26/sbin/nginx
`

	if err := os.WriteFile(filepath.Join(dir, "php-fpm.yaml"), []byte(phpYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "nginx.yaml"), []byte(nginxYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	// Non-YAML file should be ignored
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# ignore"), 0o644); err != nil {
		t.Fatal(err)
	}

	defs, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}
	if len(defs) != 2 {
		t.Fatalf("expected 2 definitions, got %d", len(defs))
	}
	if defs[0].Name != "nginx" || defs[1].Name != "php-fpm" {
		t.Errorf("unexpected order/names: %s, %s", defs[0].Name, defs[1].Name)
	}
}
