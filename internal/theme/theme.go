package theme

import (
	"math"
	"strconv"
	"strings"
)

// RGB represents a 24-bit TrueColor value.
type RGB struct {
	R, G, B uint8
}

// SegmentColor defines background, foreground, and optional bold styling for a segment.
type SegmentColor struct {
	Bg   RGB
	Fg   RGB
	Bold bool
}

// SegmentOverride defines optional hex color and bold overrides for a single segment.
type SegmentOverride struct {
	Bg   string
	Fg   string
	Bold *bool
}

// Theme defines per-segment powerline colors alongside semantic & TUI colors.
type Theme struct {
	Name    string
	IsLight bool

	Directory       SegmentColor
	Git             SegmentColor
	Model           SegmentColor
	Context         SegmentColor
	ContextWarning  SegmentColor
	ContextCritical SegmentColor
	Tokens          SegmentColor
	Quota           SegmentColor
	State           SegmentColor
	Subagents       SegmentColor
	Tasks           SegmentColor
	Artifacts       SegmentColor
	Sandbox         SegmentColor

	Border RGB
	Muted  RGB
	Good   RGB
	Warn   RGB
	High   RGB
	Crit   RGB
}

func mustHex(hex string) RGB {
	c, ok := ParseHex(hex)
	if !ok {
		panic("invalid hex color: " + hex)
	}
	return c
}

func seg(bgHex, fgHex string) SegmentColor {
	return SegmentColor{Bg: mustHex(bgHex), Fg: mustHex(fgHex)}
}

// ParseHex parses a #RGB or #RRGGBB hex string into an RGB color.
func ParseHex(hex string) (RGB, bool) {
	s := strings.TrimSpace(hex)
	if !strings.HasPrefix(s, "#") {
		return RGB{}, false
	}
	digits := s[1:]
	if len(digits) == 3 {
		digits = string([]byte{
			digits[0], digits[0],
			digits[1], digits[1],
			digits[2], digits[2],
		})
	}
	if len(digits) != 6 {
		return RGB{}, false
	}
	v, err := strconv.ParseUint(digits, 16, 32)
	if err != nil {
		return RGB{}, false
	}
	return RGB{
		R: uint8((v >> 16) & 0xff),
		G: uint8((v >> 8) & 0xff),
		B: uint8(v & 0xff),
	}, true
}

// ColorDistance computes Euclidean RGB distance between two colors.
func ColorDistance(a, b RGB) float64 {
	dr := float64(a.R) - float64(b.R)
	dg := float64(a.G) - float64(b.G)
	db := float64(a.B) - float64(b.B)
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

var presets = map[string]Theme{
	"dark": {
		Name:            "dark",
		Directory:       seg("#8b4513", "#ffffff"),
		Git:             seg("#404040", "#ffffff"),
		Model:           seg("#2d2d2d", "#ffffff"),
		Context:         seg("#4a5568", "#cbd5e0"),
		ContextWarning:  seg("#92400e", "#fbbf24"),
		ContextCritical: seg("#991b1b", "#fca5a5"),
		State:           seg("#2a2a4a", "#b0a8e0"),
		Tokens:          seg("#202020", "#00ffff"),
		Quota:           seg("#2a2a3a", "#a0c4e8"),
		Subagents:       seg("#374151", "#d1d5db"),
		Tasks:           seg("#1f3a3a", "#7fd1c4"),
		Artifacts:       seg("#3a3a4a", "#b8b8d0"),
		Sandbox:         seg("#2d2d3d", "#d0a0d0"),
		Border:          mustHex("#4a5568"),
		Muted:           mustHex("#6b7280"),
		Good:            mustHex("#98fb98"),
		Warn:            mustHex("#fbbf24"),
		High:            mustHex("#f59e0b"),
		Crit:            mustHex("#fca5a5"),
	},
	"light": {
		Name:            "light",
		IsLight:         true,
		Directory:       seg("#ff6b47", "#ffffff"),
		Git:             seg("#4fb3d9", "#ffffff"),
		Model:           seg("#87ceeb", "#000000"),
		Context:         seg("#718096", "#ffffff"),
		ContextWarning:  seg("#d97706", "#ffffff"),
		ContextCritical: seg("#dc2626", "#ffffff"),
		State:           seg("#7c3aed", "#ffffff"),
		Tokens:          seg("#da70d6", "#ffffff"),
		Quota:           seg("#6366f1", "#ffffff"),
		Subagents:       seg("#10b981", "#ffffff"),
		Tasks:           seg("#0f766e", "#ffffff"),
		Artifacts:       seg("#8b7dd8", "#ffffff"),
		Sandbox:         seg("#6b7280", "#ffffff"),
		Border:          mustHex("#718096"),
		Muted:           mustHex("#9ca3af"),
		Good:            mustHex("#059669"),
		Warn:            mustHex("#d97706"),
		High:            mustHex("#ea580c"),
		Crit:            mustHex("#dc2626"),
	},
	"nord": {
		Name:            "nord",
		Directory:       seg("#434c5e", "#d8dee9"),
		Git:             seg("#3b4252", "#a3be8c"),
		Model:           seg("#4c566a", "#81a1c1"),
		Context:         seg("#5e81ac", "#eceff4"),
		ContextWarning:  seg("#d08770", "#2e3440"),
		ContextCritical: seg("#bf616a", "#eceff4"),
		State:           seg("#4c566a", "#b48ead"),
		Tokens:          seg("#2e3440", "#88c0d0"),
		Quota:           seg("#3b4252", "#88c0d0"),
		Subagents:       seg("#434c5e", "#a3be8c"),
		Tasks:           seg("#2e3440", "#8fbcbb"),
		Artifacts:       seg("#3b4252", "#ebcb8b"),
		Sandbox:         seg("#4c566a", "#d8dee9"),
		Border:          mustHex("#4c566a"),
		Muted:           mustHex("#616e88"),
		Good:            mustHex("#a3be8c"),
		Warn:            mustHex("#ebcb8b"),
		High:            mustHex("#d08770"),
		Crit:            mustHex("#bf616a"),
	},
	"tokyo-night": {
		Name:            "tokyo-night",
		Directory:       seg("#2f334d", "#82aaff"),
		Git:             seg("#1e2030", "#c3e88d"),
		Model:           seg("#191b29", "#fca7ea"),
		Context:         seg("#414868", "#c0caf5"),
		ContextWarning:  seg("#ff9e64", "#1a1b26"),
		ContextCritical: seg("#f7768e", "#1a1b26"),
		State:           seg("#2d2b55", "#bb9af7"),
		Tokens:          seg("#222436", "#86e1fc"),
		Quota:           seg("#2d3748", "#7aa2f7"),
		Subagents:       seg("#1f2e2a", "#9ece6a"),
		Tasks:           seg("#2a3d3d", "#73daca"),
		Artifacts:       seg("#292e42", "#bb9af7"),
		Sandbox:         seg("#24283b", "#fca7ea"),
		Border:          mustHex("#414868"),
		Muted:           mustHex("#565f89"),
		Good:            mustHex("#9ece6a"),
		Warn:            mustHex("#e0af68"),
		High:            mustHex("#ff9e64"),
		Crit:            mustHex("#f7768e"),
	},
	"rose-pine": {
		Name:            "rose-pine",
		Directory:       seg("#26233a", "#c4a7e7"),
		Git:             seg("#1f1d2e", "#9ccfd8"),
		Model:           seg("#191724", "#ebbcba"),
		Context:         seg("#393552", "#e0def4"),
		ContextWarning:  seg("#f6c177", "#191724"),
		ContextCritical: seg("#eb6f92", "#191724"),
		State:           seg("#2a273f", "#c4a7e7"),
		Tokens:          seg("#26233a", "#f6c177"),
		Quota:           seg("#21202e", "#9ccfd8"),
		Subagents:       seg("#2a273f", "#eb6f92"),
		Tasks:           seg("#1f2d2e", "#9ccfd8"),
		Artifacts:       seg("#524f67", "#e0def4"),
		Sandbox:         seg("#26233a", "#908caa"),
		Border:          mustHex("#524f67"),
		Muted:           mustHex("#6e6a86"),
		Good:            mustHex("#9ccfd8"),
		Warn:            mustHex("#f6c177"),
		High:            mustHex("#ea9a97"),
		Crit:            mustHex("#eb6f92"),
	},
	"gruvbox": {
		Name:            "gruvbox",
		Directory:       seg("#504945", "#ebdbb2"),
		Git:             seg("#3c3836", "#b8bb26"),
		Model:           seg("#665c54", "#83a598"),
		Context:         seg("#458588", "#ebdbb2"),
		ContextWarning:  seg("#d79921", "#282828"),
		ContextCritical: seg("#cc241d", "#ebdbb2"),
		State:           seg("#3c3046", "#d3869b"),
		Tokens:          seg("#282828", "#8ec07c"),
		Quota:           seg("#3c3836", "#fabd2f"),
		Subagents:       seg("#504945", "#b8bb26"),
		Tasks:           seg("#2f3b34", "#8ec07c"),
		Artifacts:       seg("#3c3836", "#fe8019"),
		Sandbox:         seg("#504945", "#d3869b"),
		Border:          mustHex("#665c54"),
		Muted:           mustHex("#7c6f64"),
		Good:            mustHex("#b8bb26"),
		Warn:            mustHex("#fabd2f"),
		High:            mustHex("#fe8019"),
		Crit:            mustHex("#cc241d"),
	},
	"catppuccin": {
		Name:            "catppuccin",
		Directory:       seg("#45475a", "#89b4fa"),
		Git:             seg("#313244", "#a6e3a1"),
		Model:           seg("#1e1e2e", "#cba6f7"),
		Context:         seg("#585b70", "#cdd6f4"),
		ContextWarning:  seg("#fab387", "#1e1e2e"),
		ContextCritical: seg("#f38ba8", "#1e1e2e"),
		State:           seg("#313244", "#cba6f7"),
		Tokens:          seg("#1e1e2e", "#94e2d5"),
		Quota:           seg("#313244", "#f9e2af"),
		Subagents:       seg("#45475a", "#cba6f7"),
		Tasks:           seg("#313244", "#94e2d5"),
		Artifacts:       seg("#45475a", "#a6adc8"),
		Sandbox:         seg("#313244", "#6c7086"),
		Border:          mustHex("#585b70"),
		Muted:           mustHex("#6c7086"),
		Good:            mustHex("#a6e3a1"),
		Warn:            mustHex("#f9e2af"),
		High:            mustHex("#fab387"),
		Crit:            mustHex("#f38ba8"),
	},
	"mono": {
		Name:            "mono",
		Directory:       seg("#484848", "#f0f0f0"),
		Git:             seg("#343434", "#d8d8d8"),
		Model:           seg("#222222", "#ffffff"),
		Context:         seg("#545454", "#f5f5f5"),
		ContextWarning:  seg("#d7af5f", "#1a1a1a"),
		ContextCritical: seg("#f38ba8", "#1a1a1a"),
		State:           seg("#383838", "#e0e0e0"),
		Tokens:          seg("#242424", "#c8c8c8"),
		Quota:           seg("#3c3c3c", "#e8e8e8"),
		Subagents:       seg("#2c2c2c", "#d0d0d0"),
		Tasks:           seg("#424242", "#e0e0e0"),
		Artifacts:       seg("#303030", "#b8b8b8"),
		Sandbox:         seg("#222222", "#909090"),
		Border:          mustHex("#545454"),
		Muted:           mustHex("#767676"),
		Good:            mustHex("#d2d2d2"),
		Warn:            mustHex("#ebcb8b"),
		High:            mustHex("#fab387"),
		Crit:            mustHex("#f38ba8"),
	},
}

// Get returns the named built-in theme, falling back to dark if unknown.
func Get(name string) Theme {
	if t, ok := presets[strings.ToLower(strings.TrimSpace(name))]; ok {
		return t
	}
	return presets["dark"]
}

// Exists reports whether name is a built-in theme or "custom".
func Exists(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "custom" {
		return true
	}
	_, ok := presets[n]
	return ok
}

// Names returns all built-in theme names in display order.
func Names() []string {
	return []string{
		"dark",
		"light",
		"nord",
		"tokyo-night",
		"rose-pine",
		"gruvbox",
		"catppuccin",
		"mono",
	}
}

// ApplyOverrides overlays hex/bold segment overrides onto a base theme.
func ApplyOverrides(base Theme, overrides map[string]SegmentOverride) Theme {
	if len(overrides) == 0 {
		return base
	}
	apply := func(target *SegmentColor, ov SegmentOverride) {
		if ov.Bg != "" {
			if c, ok := ParseHex(ov.Bg); ok {
				target.Bg = c
			}
		}
		if ov.Fg != "" {
			if c, ok := ParseHex(ov.Fg); ok {
				target.Fg = c
			}
		}
		if ov.Bold != nil {
			target.Bold = *ov.Bold
		}
	}
	for k, ov := range overrides {
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "directory":
			apply(&base.Directory, ov)
		case "git":
			apply(&base.Git, ov)
		case "model":
			apply(&base.Model, ov)
		case "context":
			apply(&base.Context, ov)
		case "context_warning", "contextwarning":
			apply(&base.ContextWarning, ov)
		case "context_critical", "contextcritical":
			apply(&base.ContextCritical, ov)
		case "tokens":
			apply(&base.Tokens, ov)
		case "quota":
			apply(&base.Quota, ov)
		case "state":
			apply(&base.State, ov)
		case "subagents":
			apply(&base.Subagents, ov)
		case "tasks":
			apply(&base.Tasks, ov)
		case "artifacts":
			apply(&base.Artifacts, ov)
		case "sandbox":
			apply(&base.Sandbox, ov)
		}
	}
	return base
}

// ContextSegmentColor picks the normal, warning, or critical context segment color.
func (t Theme) ContextSegmentColor(usedPct float64) SegmentColor {
	switch {
	case usedPct >= 90:
		return t.ContextCritical
	case usedPct >= 75:
		return t.ContextWarning
	default:
		return t.Context
	}
}

// UsageColor picks a semantic color based on used percentage [0, 100].
func (t Theme) UsageColor(usedPct float64) RGB {
	switch {
	case usedPct >= 90:
		return t.Crit
	case usedPct >= 75:
		return t.High
	case usedPct >= 50:
		return t.Warn
	default:
		return t.Good
	}
}

// QuotaRemainingColor picks a semantic color based on remaining percentage [0, 100].
func (t Theme) QuotaRemainingColor(remPct float64) RGB {
	switch {
	case remPct <= 10:
		return t.Crit
	case remPct <= 25:
		return t.High
	case remPct <= 50:
		return t.Warn
	default:
		return t.Good
	}
}

// TuiFg resolves a readable foreground color for background-less TUI panels.
func (t Theme) TuiFg(seg SegmentColor) RGB {
	terminalRef := RGB{30, 30, 30}
	if t.IsLight {
		terminalRef = RGB{240, 240, 240}
	}
	if ColorDistance(seg.Fg, terminalRef) < 60 {
		return seg.Bg
	}
	return seg.Fg
}
