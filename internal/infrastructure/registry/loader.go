package registry

import (
	servicedomain "LocalValet/internal/domain/service"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// LoadDir reads all *.yaml / *.yml service definitions from dir, validates them,
// and returns them sorted by service name.
func LoadDir(dir string) ([]servicedomain.ServiceDefinition, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read service registry dir %q: %w", dir, err)
	}

	var defs []servicedomain.ServiceDefinition
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".yaml" && ext != ".yml" {
			continue
		}

		fullPath := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(fullPath)
		if err != nil {
			return nil, fmt.Errorf("read %q: %w", fullPath, err)
		}

		var def servicedomain.ServiceDefinition
		if err := yaml.Unmarshal(data, &def); err != nil {
			return nil, fmt.Errorf("parse %q: %w", fullPath, err)
		}
		defs = append(defs, def)
	}

	if err := servicedomain.ValidateAll(defs); err != nil {
		return nil, err
	}

	sort.Slice(defs, func(i, j int) bool {
		return defs[i].Name < defs[j].Name
	})
	return defs, nil
}

// LoadConfigs loads service definitions from dir and converts them to Config.
// Falls back to servicedomain.DefaultConfigs() if dir is missing or has no YAML files.
func LoadConfigs(dir string) []servicedomain.Config {
	defs, err := LoadDir(dir)
	if err != nil || len(defs) == 0 {
		return servicedomain.DefaultConfigs()
	}
	configs := make([]servicedomain.Config, 0, len(defs))
	for _, d := range defs {
		configs = append(configs, d.ToConfig())
	}
	return configs
}
