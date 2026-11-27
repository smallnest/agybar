package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestConfigureStatusLineCreatesNewFile(t *testing.T) {
	tmp := t.TempDir()
	target := filepath.Join(tmp, "nested", "antigravity-cli", "settings.json")
	binPath := filepath.Join(tmp, "bin", "agybar")

	gotPath, err := ConfigureStatusLine(target, binPath)
	if err != nil {
		t.Fatalf("ConfigureStatusLine failed: %v", err)
	}
	if gotPath != target {
		t.Fatalf("got path %q, want %q", gotPath, target)
	}

	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat failed: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("expected mode 0600, got %o", info.Mode().Perm())
	}

	raw, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	sl, ok := doc["statusLine"].(map[string]any)
	if !ok {
		t.Fatalf("missing statusLine object: %#v", doc)
	}
	if sl["type"] != "command" || sl["command"] != binPath || sl["enabled"] != true || sl["padding"] != float64(0) || sl["stack_with_default"] != false {
		t.Errorf("unexpected statusLine contents: %#v", sl)
	}
}

func TestConfigureStatusLineMergesExistingFileAndPreservesPerm(t *testing.T) {
	tmp := t.TempDir()
	target := filepath.Join(tmp, "settings.json")
	initial := `{
  "model": "Orchestrator (Neon)",
  "notifications": true,
  "permissions": {
    "allow": ["command(go test)"]
  },
  "statusLine": {
    "type": "command",
    "command": "/old/path/agybar",
    "customNote": "keep-me"
  },
  "trustedWorkspaces": ["/tmp/ws"]
}
`
	if err := os.WriteFile(target, []byte(initial), 0o640); err != nil {
		t.Fatal(err)
	}

	newBin := filepath.Join(tmp, "agybar")
	if _, err := ConfigureStatusLine(target, newBin); err != nil {
		t.Fatalf("ConfigureStatusLine failed: %v", err)
	}

	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o640 {
		t.Errorf("expected preserved mode 0640, got %o", info.Mode().Perm())
	}

	raw, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["model"] != "Orchestrator (Neon)" || doc["notifications"] != true {
		t.Errorf("lost top-level keys: %#v", doc)
	}
	if _, ok := doc["permissions"].(map[string]any); !ok {
		t.Errorf("lost permissions key: %#v", doc)
	}
	if _, ok := doc["trustedWorkspaces"].([]any); !ok {
		t.Errorf("lost trustedWorkspaces key: %#v", doc)
	}

	sl := doc["statusLine"].(map[string]any)
	if sl["command"] != newBin || sl["customNote"] != "keep-me" || sl["enabled"] != true {
		t.Errorf("unexpected merged statusLine: %#v", sl)
	}
}

func TestConfigureStatusLineRejectsInvalidJSON(t *testing.T) {
	tmp := t.TempDir()
	target := filepath.Join(tmp, "settings.json")
	bad := "{not-valid-json"
	if err := os.WriteFile(target, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := ConfigureStatusLine(target, "/tmp/agybar"); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
	after, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != bad {
		t.Errorf("invalid settings file was modified: %q", string(after))
	}
}
