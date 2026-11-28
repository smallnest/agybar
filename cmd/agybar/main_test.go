package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseArgs(t *testing.T) {
	opts, err := parseArgs([]string{
		"--theme=tokyo-night",
		"--style", "powerline",
		"--charset=text",
		"--bar", "slider",
		"--dir-style=fish",
		"--config", "/tmp/cfg.json",
		"--settings=/tmp/settings.json",
		"--bin", "/usr/local/bin/agybar",
		"setup",
	})
	if err != nil {
		t.Fatalf("parseArgs failed: %v", err)
	}
	if opts.theme != "tokyo-night" || opts.style != "powerline" || opts.charset != "text" ||
		opts.barStyle != "slider" || opts.dirStyle != "fish" || opts.configPath != "/tmp/cfg.json" ||
		opts.settingsPath != "/tmp/settings.json" || opts.binPath != "/usr/local/bin/agybar" {
		t.Fatalf("unexpected parsed flags: %+v", opts)
	}
	if len(opts.positionals) != 1 || opts.positionals[0] != "setup" {
		t.Fatalf("unexpected positionals: %v", opts.positionals)
	}

	if _, err := parseArgs([]string{"--theme"}); err == nil {
		t.Error("expected error for missing flag value")
	}
	if _, err := parseArgs([]string{"--unknown=1"}); err == nil {
		t.Error("expected error for unknown flag")
	}
}

func TestResolveConfigPrecedence(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"theme":"nord","style":"minimal","charset":"unicode","bar_style":"blocks"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("AGYBAR_THEME", "gruvbox")
	t.Setenv("AGYBAR_STYLE", "capsule")
	t.Setenv("AGYBAR_BAR_STYLE", "dots")

	opts, err := parseArgs([]string{"--config", cfgPath, "--theme=everforest", "--style", "badge", "--bar=slider"})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := resolveConfig(opts)
	if err != nil {
		t.Fatalf("resolveConfig failed: %v", err)
	}
	if cfg.Theme != "everforest" || cfg.Style != "badge" || cfg.BarStyle != "slider" {
		t.Errorf("CLI flags should override env and file; got theme=%q style=%q bar=%q", cfg.Theme, cfg.Style, cfg.BarStyle)
	}

	// Legacy pill alias via CLI flag
	pillOpts, err := parseArgs([]string{"--config", cfgPath, "--style=pill"})
	if err != nil {
		t.Fatal(err)
	}
	pillCfg, err := resolveConfig(pillOpts)
	if err != nil {
		t.Fatal(err)
	}
	if pillCfg.Style != "capsule" {
		t.Errorf("expected --style=pill to normalize to capsule, got %q", pillCfg.Style)
	}
}
