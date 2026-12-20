package php

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// LogMessage represents a user-facing PHP management operation log.
type LogMessage struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Message   string `json:"message"`
}

// Extension represents a PHP extension entry in php.ini.
type Extension struct {
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
}

// CommandRunner abstracts OS package manager command execution for testing.
type CommandRunner interface {
	Run(name string, args ...string) ([]byte, error)
}

type execRunner struct{}

func (execRunner) Run(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

// UseCase handles PHP version installation, uninstallation, extensions, and php.ini config.
type UseCase struct {
	runtimeDir string
	runner     CommandRunner
}

// New creates a PHP UseCase rooted at runtimeDir (e.g. "runtime/linux/php").
func New(runtimeDir string) *UseCase {
	return &UseCase{
		runtimeDir: runtimeDir,
		runner:     execRunner{},
	}
}

// NewWithRunner creates a PHP UseCase with a custom CommandRunner (for tests).
func NewWithRunner(runtimeDir string, runner CommandRunner) *UseCase {
	return &UseCase{
		runtimeDir: runtimeDir,
		runner:     runner,
	}
}

func nowStr() string {
	return time.Now().Format("15:04:05")
}

// ListInstalledVersions returns sorted PHP version directories under runtimeDir.
func (u *UseCase) ListInstalledVersions() ([]string, error) {
	entries, err := os.ReadDir(u.runtimeDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	var versions []string
	for _, e := range entries {
		if e.IsDir() {
			versions = append(versions, e.Name())
		}
	}
	sort.Strings(versions)
	return versions, nil
}

// InstallPHP installs a PHP version using the available OS package manager.
func (u *UseCase) InstallPHP(version string) LogMessage {
	version = strings.TrimSpace(version)
	if version == "" {
		return LogMessage{Timestamp: nowStr(), Level: "error", Message: "PHP version is required"}
	}

	var cmd string
	var args []string
	switch {
	case commandExists("apt-get"):
		cmd = "pkexec"
		args = []string{"apt-get", "install", "-y", fmt.Sprintf("php%s-fpm", version), fmt.Sprintf("php%s-cli", version)}
	case commandExists("dnf"):
		cmd = "pkexec"
		args = []string{"dnf", "install", "-y", fmt.Sprintf("php%s-php-fpm", strings.ReplaceAll(version, ".", ""))}
	case commandExists("pacman"):
		cmd = "pkexec"
		args = []string{"pacman", "-S", "--noconfirm", "php", "php-fpm"}
	default:
		return LogMessage{Timestamp: nowStr(), Level: "error", Message: "No supported OS package manager (apt-get, dnf, pacman) found"}
	}

	out, err := u.runner.Run(cmd, args...)
	if err != nil {
		return LogMessage{
			Timestamp: nowStr(),
			Level:     "error",
			Message:   fmt.Sprintf("Failed to install PHP %s: %v (%s)", version, err, strings.TrimSpace(string(out))),
		}
	}

	return LogMessage{
		Timestamp: nowStr(),
		Level:     "success",
		Message:   fmt.Sprintf("PHP %s installed via %s", version, args[0]),
	}
}

// UninstallPHP removes the PHP version directory from runtimeDir.
// If affectedProjects is non-empty, the returned message includes a warning.
func (u *UseCase) UninstallPHP(version string, affectedProjects []string) LogMessage {
	version = strings.TrimSpace(version)
	if version == "" {
		return LogMessage{Timestamp: nowStr(), Level: "error", Message: "PHP version is required"}
	}

	target := filepath.Join(u.runtimeDir, version)
	if _, err := os.Stat(target); os.IsNotExist(err) {
		return LogMessage{Timestamp: nowStr(), Level: "error", Message: fmt.Sprintf("PHP %s is not installed", version)}
	}

	if err := os.RemoveAll(target); err != nil {
		return LogMessage{Timestamp: nowStr(), Level: "error", Message: fmt.Sprintf("Failed to uninstall PHP %s: %v", version, err)}
	}

	if len(affectedProjects) > 0 {
		return LogMessage{
			Timestamp: nowStr(),
			Level:     "warning",
			Message:   fmt.Sprintf("PHP %s uninstalled. Warning: still referenced by %d project(s): %s", version, len(affectedProjects), strings.Join(affectedProjects, ", ")),
		}
	}

	return LogMessage{
		Timestamp: nowStr(),
		Level:     "success",
		Message:   fmt.Sprintf("PHP %s uninstalled", version),
	}
}

func (u *UseCase) iniPath(version string) string {
	return filepath.Join(u.runtimeDir, version, "etc", "php.ini")
}

// ListExtensions reads extension= and ;extension= lines from php.ini.
func (u *UseCase) ListExtensions(version string) ([]Extension, error) {
	data, err := os.ReadFile(u.iniPath(version))
	if err != nil {
		return nil, err
	}

	var exts []Extension
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "extension=") {
			name := strings.TrimSpace(strings.TrimPrefix(trimmed, "extension="))
			if name != "" {
				exts = append(exts, Extension{Name: name, Enabled: true})
			}
		} else if strings.HasPrefix(trimmed, ";extension=") {
			name := strings.TrimSpace(strings.TrimPrefix(trimmed, ";extension="))
			if name != "" {
				exts = append(exts, Extension{Name: name, Enabled: false})
			}
		}
	}
	return exts, nil
}

// ToggleExtension enables or disables an extension in php.ini.
func (u *UseCase) ToggleExtension(version, ext string, enable bool) LogMessage {
	path := u.iniPath(version)
	data, err := os.ReadFile(path)
	if err != nil {
		return LogMessage{Timestamp: nowStr(), Level: "error", Message: fmt.Sprintf("Failed to read php.ini: %v", err)}
	}

	lines := strings.Split(string(data), "\n")
	found := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "extension="+ext || trimmed == ";extension="+ext {
			if enable {
				lines[i] = "extension=" + ext
			} else {
				lines[i] = ";extension=" + ext
			}
			found = true
			break
		}
	}

	if !found && enable {
		lines = append(lines, "extension="+ext)
	} else if !found && !enable {
		return LogMessage{Timestamp: nowStr(), Level: "warning", Message: fmt.Sprintf("Extension %s not found in php.ini", ext)}
	}

	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return LogMessage{Timestamp: nowStr(), Level: "error", Message: fmt.Sprintf("Failed to write php.ini: %v", err)}
	}

	state := "disabled"
	if enable {
		state = "enabled"
	}
	return LogMessage{Timestamp: nowStr(), Level: "success", Message: fmt.Sprintf("Extension %s %s for PHP %s", ext, state, version)}
}

// GetConfig returns key-value pairs from php.ini (ignoring comments and section headers).
func (u *UseCase) GetConfig(version string) (map[string]string, error) {
	data, err := os.ReadFile(u.iniPath(version))
	if err != nil {
		return nil, err
	}

	cfg := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "[") {
			continue
		}
		parts := strings.SplitN(trimmed, "=", 2)
		if len(parts) == 2 {
			cfg[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return cfg, nil
}

// SetConfig updates or appends key = value in php.ini.
func (u *UseCase) SetConfig(version, key, value string) LogMessage {
	key = strings.TrimSpace(key)
	value = strings.TrimSpace(value)
	if key == "" {
		return LogMessage{Timestamp: nowStr(), Level: "error", Message: "Config key is required"}
	}

	path := u.iniPath(version)
	data, err := os.ReadFile(path)
	if err != nil {
		return LogMessage{Timestamp: nowStr(), Level: "error", Message: fmt.Sprintf("Failed to read php.ini: %v", err)}
	}

	lines := strings.Split(string(data), "\n")
	updated := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "[") {
			continue
		}
		parts := strings.SplitN(trimmed, "=", 2)
		if len(parts) == 2 && strings.TrimSpace(parts[0]) == key {
			lines[i] = fmt.Sprintf("%s = %s", key, value)
			updated = true
			break
		}
	}
	if !updated {
		lines = append(lines, fmt.Sprintf("%s = %s", key, value))
	}

	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return LogMessage{Timestamp: nowStr(), Level: "error", Message: fmt.Sprintf("Failed to write php.ini: %v", err)}
	}

	return LogMessage{Timestamp: nowStr(), Level: "success", Message: fmt.Sprintf("Updated %s = %s for PHP %s", key, value, version)}
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
