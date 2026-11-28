package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// SegmentColorConfig lets users override a segment's background, foreground, and bold flag.
type SegmentColorConfig struct {
	Bg   string `json:"bg,omitempty"`
	Fg   string `json:"fg,omitempty"`
	Bold *bool  `json:"bold,omitempty"`
}

// Config controls the appearance and enabled modules of agybar.
type Config struct {
	Theme      string                        `json:"theme"`            // built-in theme name (e.g. dark, light, catppuccin-latte, ...) or custom
	Style      string                        `json:"style"`            // minimal | powerline | starship | badge | capsule | tui (pill aliases capsule)
	Charset    string                        `json:"charset"`          // unicode | text
	BarStyle   string                        `json:"bar_style"`        // blocks | smooth | braille | slider | dots | micro
	DirStyle   string                        `json:"dir_style"`        // short | basename | fish | full
	Padding    *int                          `json:"padding,omitempty"`
	ShowTokens bool                          `json:"show_tokens"`      // show ↑in ↓out token counters
	ShowQuota  bool                          `json:"show_quota"`       // show model quota buckets
	ShowPlan   bool                          `json:"show_plan"`        // show subscription plan tier
	ShowSecond bool                          `json:"show_second"`      // allow 2-line layout on wide terminals
	CompactAt  int                           `json:"compact_at"`       // collapse to 1-line when terminal_width < CompactAt
	Colors     map[string]SegmentColorConfig `json:"colors,omitempty"` // custom or per-segment hex color overrides
}

// Default returns the default configuration.
func Default() Config {
	pad := 1
	return Config{
		Theme:      "dark",
		Style:      "minimal",
		Charset:    "unicode",
		BarStyle:   "blocks",
		DirStyle:   "short",
		Padding:    &pad,
		ShowTokens: true,
		ShowQuota:  true,
		ShowPlan:   true,
		ShowSecond: true,
		CompactAt:  88,
	}
}

// EffectivePadding returns the configured horizontal padding, defaulting to 1.
func (c Config) EffectivePadding() int {
	if c.Padding == nil {
		return 1
	}
	if *c.Padding < 0 {
		return 0
	}
	return *c.Padding
}

// ValidStyles returns supported visual style names in display order.
func ValidStyles() []string {
	return []string{"minimal", "powerline", "starship", "badge", "capsule", "tui"}
}

// ValidCharsets returns supported character set modes.
func ValidCharsets() []string {
	return []string{"unicode", "text"}
}

// ValidBarStyles returns supported progress bar styles.
func ValidBarStyles() []string {
	return []string{"blocks", "smooth", "braille", "slider", "dots", "micro"}
}

// ValidDirStyles returns supported directory formatting styles.
func ValidDirStyles() []string {
	return []string{"short", "basename", "fish", "full"}
}

// NormalizeStyle validates a style name and maps legacy aliases (pill -> capsule).
func NormalizeStyle(s string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "minimal":
		return "minimal", true
	case "powerline":
		return "powerline", true
	case "starship":
		return "starship", true
	case "badge":
		return "badge", true
	case "capsule", "pill":
		return "capsule", true
	case "tui":
		return "tui", true
	default:
		return "", false
	}
}

// NormalizeBarStyle validates a progress bar style name.
func NormalizeBarStyle(s string) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(s))
	for _, valid := range ValidBarStyles() {
		if key == valid {
			return valid, true
		}
	}
	return "", false
}

// NormalizeCharset validates a charset name.
func NormalizeCharset(s string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "unicode":
		return "unicode", true
	case "text":
		return "text", true
	default:
		return "", false
	}
}

// NormalizeDirStyle validates a directory display style name.
func NormalizeDirStyle(s string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "short":
		return "short", true
	case "basename":
		return "basename", true
	case "fish":
		return "fish", true
	case "full":
		return "full", true
	default:
		return "", false
	}
}

// Path returns ~/.config/agybar/config.json (respecting XDG_CONFIG_HOME).
func Path() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "agybar", "config.json")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "agybar.json"
	}
	return filepath.Join(home, ".config", "agybar", "config.json")
}

// LoadFileFrom reads config from configPath (or Path() when empty) without applying env overrides.
func LoadFileFrom(configPath string) Config {
	cfg := Default()
	p := strings.TrimSpace(configPath)
	if p == "" {
		p = Path()
	}
	if data, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(data, &cfg)
	}
	normalizeDefaults(&cfg)
	return cfg
}

// LoadFileOnly reads config from Path() without applying environment variable overrides.
func LoadFileOnly() Config {
	return LoadFileFrom("")
}

// LoadFrom loads defaults, merges JSON from configPath (or AGYBAR_CONFIG / Path()),
// and applies environment variable overrides (AGYBAR_THEME, AGYBAR_STYLE, AGYBAR_CHARSET,
// AGYBAR_BAR_STYLE, AGYBAR_DIR_STYLE).
func LoadFrom(configPath string) Config {
	p := strings.TrimSpace(configPath)
	if p == "" {
		p = strings.TrimSpace(os.Getenv("AGYBAR_CONFIG"))
	}
	cfg := LoadFileFrom(p)

	if v := strings.TrimSpace(os.Getenv("AGYBAR_THEME")); v != "" {
		cfg.Theme = strings.ToLower(v)
	}
	if v := strings.TrimSpace(os.Getenv("AGYBAR_STYLE")); v != "" {
		if norm, ok := NormalizeStyle(v); ok {
			cfg.Style = norm
		}
	}
	if v := strings.TrimSpace(os.Getenv("AGYBAR_CHARSET")); v != "" {
		if norm, ok := NormalizeCharset(v); ok {
			cfg.Charset = norm
		}
	}
	if v := strings.TrimSpace(os.Getenv("AGYBAR_BAR_STYLE")); v != "" {
		if norm, ok := NormalizeBarStyle(v); ok {
			cfg.BarStyle = norm
		}
	}
	if v := strings.TrimSpace(os.Getenv("AGYBAR_DIR_STYLE")); v != "" {
		if norm, ok := NormalizeDirStyle(v); ok {
			cfg.DirStyle = norm
		}
	}

	normalizeDefaults(&cfg)
	return cfg
}

// Load reads config from disk with environment variable overrides applied.
func Load() Config {
	return LoadFrom("")
}

func normalizeDefaults(cfg *Config) {
	if cfg.Theme == "" {
		cfg.Theme = "dark"
	} else {
		cfg.Theme = strings.ToLower(strings.TrimSpace(cfg.Theme))
	}
	if norm, ok := NormalizeStyle(cfg.Style); ok {
		cfg.Style = norm
	} else {
		cfg.Style = "minimal"
	}
	if norm, ok := NormalizeCharset(cfg.Charset); ok {
		cfg.Charset = norm
	} else {
		cfg.Charset = "unicode"
	}
	if norm, ok := NormalizeBarStyle(cfg.BarStyle); ok {
		cfg.BarStyle = norm
	} else {
		cfg.BarStyle = "blocks"
	}
	if norm, ok := NormalizeDirStyle(cfg.DirStyle); ok {
		cfg.DirStyle = norm
	} else {
		cfg.DirStyle = "short"
	}
	if cfg.Padding == nil {
		pad := 1
		cfg.Padding = &pad
	} else if *cfg.Padding < 0 {
		pad := 0
		cfg.Padding = &pad
	}
	if cfg.CompactAt <= 0 {
		cfg.CompactAt = 88
	}
}

// Save writes config to ~/.config/agybar/config.json.
func Save(cfg Config) error {
	p := Path()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(data, '\n'), 0o644)
}
