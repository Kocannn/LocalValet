package project

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config holds per-project overrides from .localvalet.yaml.
type Config struct {
	PHPVersion  string            `yaml:"php_version,omitempty" json:"phpVersion,omitempty"`
	NodeVersion string            `yaml:"node_version,omitempty" json:"nodeVersion,omitempty"`
	Env         map[string]string `yaml:"env,omitempty" json:"env,omitempty"`
	PathPrepend []string          `yaml:"path_prepend,omitempty" json:"pathPrepend,omitempty"`
}

// LoadProjectConfig reads .localvalet.yaml from projectDir.
// Returns an empty Config and nil error if the file does not exist.
func LoadProjectConfig(projectDir string) (Config, error) {
	path := filepath.Join(projectDir, ".localvalet.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Config{}, nil
		}
		return Config{}, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
