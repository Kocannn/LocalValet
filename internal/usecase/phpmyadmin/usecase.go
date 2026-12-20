package phpmyadmin

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// UseCase manages the local phpMyAdmin PHP built-in server.
type UseCase struct {
	dir string

	mu  sync.Mutex
	cmd *exec.Cmd
	url string
}

// New creates a phpMyAdmin UseCase rooted at dir (e.g. "runtime/phpmyadmin").
func New(dir string) *UseCase {
	return &UseCase{dir: dir}
}

// EnsureConfig writes config.inc.php pointing to 127.0.0.1:mysqlPort.
func (u *UseCase) EnsureConfig(mysqlPort int) error {
	if mysqlPort <= 0 {
		mysqlPort = 3306
	}
	if err := os.MkdirAll(u.dir, 0o755); err != nil {
		return err
	}
	cfg := fmt.Sprintf(`<?php
$i = 0;
$i++;
$cfg['Servers'][$i]['auth_type'] = 'cookie';
$cfg['Servers'][$i]['host'] = '127.0.0.1';
$cfg['Servers'][$i]['port'] = '%d';
$cfg['Servers'][$i]['AllowNoPassword'] = true;
`, mysqlPort)
	return os.WriteFile(filepath.Join(u.dir, "config.inc.php"), []byte(cfg), 0o644)
}

// Start launches phpMyAdmin via PHP's built-in server and returns its URL.
func (u *UseCase) Start(phpBinary string, mysqlPort int) (string, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.cmd != nil && u.cmd.Process != nil {
		return u.url, nil
	}

	if _, err := os.Stat(filepath.Join(u.dir, "index.php")); os.IsNotExist(err) {
		return "", fmt.Errorf("phpMyAdmin not found in %s (place phpMyAdmin files there first)", u.dir)
	}

	if err := u.EnsureConfig(mysqlPort); err != nil {
		return "", err
	}

	if phpBinary == "" {
		phpBinary = "php"
	}

	port, err := findFreePort(8081, 8180)
	if err != nil {
		return "", err
	}

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	cmd := exec.Command(phpBinary, "-S", addr, "-t", u.dir)
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start phpMyAdmin server: %w", err)
	}

	u.cmd = cmd
	u.url = "http://" + addr
	return u.url, nil
}

// Stop terminates the running phpMyAdmin server if active.
func (u *UseCase) Stop() error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.cmd == nil || u.cmd.Process == nil {
		return nil
	}
	err := u.cmd.Process.Kill()
	_ = u.cmd.Wait()
	u.cmd = nil
	u.url = ""
	return err
}

// Status returns whether phpMyAdmin is running and its URL.
func (u *UseCase) Status() (bool, string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.cmd != nil && u.cmd.Process != nil, u.url
}

func findFreePort(start, end int) (int, error) {
	for p := start; p <= end; p++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err == nil {
			_ = ln.Close()
			return p, nil
		}
	}
	return 0, fmt.Errorf("no free port in range %d-%d", start, end)
}
