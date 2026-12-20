package service

import (
	"fmt"
	"strings"
)

// VersionDef describes a single installable/runnable version of a service.
type VersionDef struct {
	Version    string            `yaml:"version" json:"version"`
	Binary     string            `yaml:"binary" json:"binary"`
	Args       []string          `yaml:"args,omitempty" json:"args,omitempty"`
	WorkingDir string            `yaml:"working_dir,omitempty" json:"workingDir,omitempty"`
	Env        map[string]string `yaml:"env,omitempty" json:"env,omitempty"`
}

// HealthCheckDef describes how to probe a service's health.
type HealthCheckDef struct {
	Type string `yaml:"type" json:"type"` // "tcp", "http", "process"
	Host string `yaml:"host,omitempty" json:"host,omitempty"`
	Port int    `yaml:"port,omitempty" json:"port,omitempty"`
}

// ConfigFileDef describes a user-editable configuration file for a service.
type ConfigFileDef struct {
	Path string `yaml:"path" json:"path"`
	Type string `yaml:"type" json:"type"` // "ini", "conf", "yaml"
}

// ServiceDefinition is the extensible YAML-backed definition of a managed service.
type ServiceDefinition struct {
	Name          string          `yaml:"name" json:"name"`
	DisplayName   string          `yaml:"display_name" json:"displayName"`
	Category      string          `yaml:"category" json:"category"`
	Versions      []VersionDef    `yaml:"versions" json:"versions"`
	ActiveVersion string          `yaml:"active_version" json:"activeVersion"`
	DefaultPort   int             `yaml:"default_port,omitempty" json:"defaultPort,omitempty"`
	HealthCheck   HealthCheckDef  `yaml:"health_check" json:"healthCheck"`
	Dependencies  []string        `yaml:"dependencies,omitempty" json:"dependencies,omitempty"`
	Configurable  bool            `yaml:"configurable,omitempty" json:"configurable,omitempty"`
	ConfigFiles   []ConfigFileDef `yaml:"config_files,omitempty" json:"configFiles,omitempty"`
}

// Validate checks a single ServiceDefinition for required fields and version consistency.
func (d ServiceDefinition) Validate() error {
	if strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf("service name is required")
	}
	if strings.TrimSpace(d.DisplayName) == "" {
		return fmt.Errorf("service %q: display_name is required", d.Name)
	}
	if len(d.Versions) == 0 {
		return fmt.Errorf("service %q: at least one version is required", d.Name)
	}

	seen := make(map[string]bool, len(d.Versions))
	activeFound := d.ActiveVersion == ""
	for _, v := range d.Versions {
		if strings.TrimSpace(v.Version) == "" {
			return fmt.Errorf("service %q: version string is required", d.Name)
		}
		if strings.TrimSpace(v.Binary) == "" {
			return fmt.Errorf("service %q version %q: binary is required", d.Name, v.Version)
		}
		if seen[v.Version] {
			return fmt.Errorf("service %q: duplicate version %q", d.Name, v.Version)
		}
		seen[v.Version] = true
		if v.Version == d.ActiveVersion {
			activeFound = true
		}
	}
	if !activeFound {
		return fmt.Errorf("service %q: active_version %q not found in versions", d.Name, d.ActiveVersion)
	}
	return nil
}

// ToConfig converts a ServiceDefinition into the legacy Config struct.
func (d ServiceDefinition) ToConfig() Config {
	hcType := d.HealthCheck.Type
	if hcType == "" {
		hcType = "process"
	}
	return Config{
		DisplayName:     d.DisplayName,
		ServiceName:     d.Name,
		DefaultPort:     d.DefaultPort,
		Category:        d.Category,
		Dependencies:    append([]string(nil), d.Dependencies...),
		HealthCheckType: hcType,
	}
}

// ValidateAll validates each definition and checks for circular dependencies.
func ValidateAll(defs []ServiceDefinition) error {
	byName := make(map[string]ServiceDefinition, len(defs))
	for _, d := range defs {
		if err := d.Validate(); err != nil {
			return err
		}
		if _, dup := byName[d.Name]; dup {
			return fmt.Errorf("duplicate service definition %q", d.Name)
		}
		byName[d.Name] = d
	}

	// 0 = unvisited, 1 = visiting, 2 = visited
	state := make(map[string]int, len(defs))
	var visit func(name string) error
	visit = func(name string) error {
		switch state[name] {
		case 1:
			return fmt.Errorf("circular dependency detected involving %q", name)
		case 2:
			return nil
		}
		state[name] = 1
		if def, ok := byName[name]; ok {
			for _, dep := range def.Dependencies {
				if err := visit(dep); err != nil {
					return err
				}
			}
		}
		state[name] = 2
		return nil
	}

	for _, d := range defs {
		if err := visit(d.Name); err != nil {
			return err
		}
	}
	return nil
}
