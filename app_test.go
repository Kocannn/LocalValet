package main

import (
	"testing"
)

func TestAppWiring(t *testing.T) {
	app := NewApp()
	if app == nil {
		t.Fatal("NewApp() returned nil")
	}

	services := app.GetAvailableServices()
	if len(services) == 0 {
		t.Fatal("GetAvailableServices() returned empty slice")
	}

	status := app.GetServiceStatus("nginx")
	if status.Name != "nginx" {
		t.Errorf("GetServiceStatus(\"nginx\").Name = %q, want %q", status.Name, "nginx")
	}

	info := app.GetSystemInfo()
	if info["os"] == "" {
		t.Errorf("GetSystemInfo() missing \"os\" key: %v", info)
	}

	_ = app.CheckSudoAccess()
	_ = app.GetActiveServiceVersion("php-fpm")
}
