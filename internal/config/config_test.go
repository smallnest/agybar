package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeStyle(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"minimal", "minimal", true},
		{"powerline", "powerline", true},
		{"starship", "starship", true},
		{"capsule", "capsule", true},
		{"pill", "capsule", true},
		{"TUI", "tui", true},
		{"unknown", "", false},
	}
	for _, tc := range cases {
		got, ok := NormalizeStyle(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("NormalizeStyle(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestLoadFromAndEnvPrecedence(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "custom.json")
	content := `{
  "theme": "nord",
  "style": "pill",
  "charset": "text",
  "bar_style": "smooth",
  "dir_style": "fish",
  "padding": 2
}`
	if err := os.WriteFile(cfgPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	// File values + legacy pill -> capsule normalization
	fileOnly := LoadFileFrom(cfgPath)
	if fileOnly.Theme != "nord" || fileOnly.Style != "capsule" || fileOnly.Charset != "text" || fileOnly.DirStyle != "fish" || fileOnly.EffectivePadding() != 2 {
		t.Fatalf("unexpected fileOnly config: %+v", fileOnly)
	}

	// Env overrides win over config file
	t.Setenv("AGYBAR_THEME", "tokyo-night")
	t.Setenv("AGYBAR_STYLE", "powerline")
	t.Setenv("AGYBAR_CHARSET", "unicode")
	t.Setenv("AGYBAR_DIR_STYLE", "basename")

	loaded := LoadFrom(cfgPath)
	if loaded.Theme != "tokyo-night" || loaded.Style != "powerline" || loaded.Charset != "unicode" || loaded.DirStyle != "basename" {
		t.Fatalf("env overrides not applied: %+v", loaded)
	}

	// LoadFileFrom remains unaffected by env vars
	stillFile := LoadFileFrom(cfgPath)
	if stillFile.Theme != "nord" || stillFile.Style != "capsule" {
		t.Fatalf("LoadFileFrom should ignore env vars, got %+v", stillFile)
	}
}
