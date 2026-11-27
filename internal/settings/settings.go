package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultPath returns ~/.gemini/antigravity-cli/settings.json.
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".gemini", "antigravity-cli", "settings.json")
	}
	return filepath.Join(home, ".gemini", "antigravity-cli", "settings.json")
}

// ConfigureStatusLine merges the agybar statusLine block into settings.json atomically,
// preserving existing top-level keys, extra keys inside statusLine, and file permissions (0600 by default).
func ConfigureStatusLine(settingsPath, binPath string) (string, error) {
	p := strings.TrimSpace(settingsPath)
	if p == "" {
		p = DefaultPath()
	}

	cmd := strings.TrimSpace(binPath)
	if cmd == "" {
		exe, err := os.Executable()
		if err != nil {
			return "", fmt.Errorf("resolve executable path: %w", err)
		}
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		cmd = exe
	} else if !filepath.IsAbs(cmd) {
		abs, err := filepath.Abs(cmd)
		if err != nil {
			return "", fmt.Errorf("resolve binary path: %w", err)
		}
		cmd = abs
	}

	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create settings directory: %w", err)
	}

	perm := os.FileMode(0o600)
	data := map[string]any{}

	if info, err := os.Stat(p); err == nil {
		if m := info.Mode().Perm(); m != 0 {
			perm = m
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return "", fmt.Errorf("read settings file: %w", err)
		}
		trimmed := strings.TrimSpace(string(raw))
		if trimmed != "" {
			if err := json.Unmarshal([]byte(trimmed), &data); err != nil {
				return "", fmt.Errorf("parse existing settings JSON: %w", err)
			}
			if data == nil {
				data = map[string]any{}
			}
		}
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("stat settings file: %w", err)
	}

	statusLine := map[string]any{}
	if existing, ok := data["statusLine"].(map[string]any); ok && existing != nil {
		for k, v := range existing {
			statusLine[k] = v
		}
	}
	statusLine["type"] = "command"
	statusLine["command"] = cmd
	statusLine["enabled"] = true
	statusLine["padding"] = 0
	statusLine["stack_with_default"] = false
	data["statusLine"] = statusLine

	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal settings JSON: %w", err)
	}
	encoded = append(encoded, '\n')

	tmp, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return "", fmt.Errorf("create temp settings file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("chmod temp settings file: %w", err)
	}
	if _, err := tmp.Write(encoded); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("write temp settings file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("close temp settings file: %w", err)
	}
	if err := os.Rename(tmpPath, p); err != nil {
		return "", fmt.Errorf("replace settings file: %w", err)
	}
	cleanupTmp = false

	return p, nil
}
