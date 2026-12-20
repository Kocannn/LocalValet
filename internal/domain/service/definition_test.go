package service

import (
	"testing"
)

func TestServiceDefinition_Validate(t *testing.T) {
	valid := ServiceDefinition{
		Name:          "php-fpm",
		DisplayName:   "PHP-FPM",
		Category:      "Runtime",
		ActiveVersion: "8.4",
		DefaultPort:   9074,
		HealthCheck:   HealthCheckDef{Type: "tcp", Host: "127.0.0.1", Port: 9074},
		Versions: []VersionDef{
			{Version: "8.4", Binary: "runtime/linux/php/8.4/sbin/php-fpm"},
		},
	}

	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid definition, got %v", err)
	}

	cfg := valid.ToConfig()
	if cfg.ServiceName != "php-fpm" || cfg.DefaultPort != 9074 || cfg.HealthCheckType != "tcp" {
		t.Errorf("unexpected ToConfig() result: %+v", cfg)
	}

	invalidActive := valid
	invalidActive.ActiveVersion = "9.0"
	if err := invalidActive.Validate(); err == nil {
		t.Error("expected error for missing active_version in versions")
	}
}

func TestValidateAll_CircularDependency(t *testing.T) {
	defs := []ServiceDefinition{
		{
			Name:         "a",
			DisplayName:  "A",
			Dependencies: []string{"b"},
			Versions:     []VersionDef{{Version: "1", Binary: "bin/a"}},
		},
		{
			Name:         "b",
			DisplayName:  "B",
			Dependencies: []string{"a"},
			Versions:     []VersionDef{{Version: "1", Binary: "bin/b"}},
		},
	}

	if err := ValidateAll(defs); err == nil {
		t.Fatal("expected circular dependency error, got nil")
	}
}
