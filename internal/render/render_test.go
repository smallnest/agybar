package render

import (
	"strings"
	"testing"

	"github.com/smallnest/agybar/internal/config"
	"github.com/smallnest/agybar/internal/schema"
	"github.com/smallnest/agybar/internal/theme"
)

func ptrF(v float64) *float64 { return &v }
func ptrI(v int64) *int64     { return &v }

func samplePayload(usedPct float64, width int) *schema.Payload {
	return &schema.Payload{
		CWD:        "/Users/presence/code/github/agybar",
		AgentState: "thinking",
		Model: &schema.ModelInfo{
			ID:          "gemini-4-neon",
			DisplayName: "Gemini 4 Neon",
			Effort:      "medium",
		},
		ContextWindow: &schema.ContextWindow{
			TotalInputTokens:  92400,
			TotalOutputTokens: 11600,
			ContextWindowSize: 200000,
			UsedPercentage:    ptrF(usedPct),
		},
		Quota: map[string]schema.QuotaBucket{
			"5h": {
				RemainingFraction: ptrF(0.82),
				ResetInSeconds:    ptrI(8100),
			},
			"weekly": {
				RemainingFraction: ptrF(0.64),
				ResetInSeconds:    ptrI(259200),
			},
		},
		VCS: &schema.VCSInfo{
			Branch: "main",
			Dirty:  true,
		},
		Subagents: []schema.SubagentInfo{
			{Name: "research", Status: "running"},
		},
		TaskCount:     1,
		TerminalWidth: width,
	}
}

func TestRenderWideAndCompact(t *testing.T) {
	cfg := config.Default()

	wide := Render(samplePayload(52, 120), cfg)
	if !strings.Contains(wide, "\n") {
		t.Fatalf("expected 2-line output on wide terminal, got: %q", stripANSI(wide))
	}
	plainWide := stripANSI(wide)
	for _, want := range []string{"Gemini 4 Neon", "52%", "5h:82%", "main ●", "thinking"} {
		if !strings.Contains(plainWide, want) {
			t.Errorf("wide output missing %q: %s", want, plainWide)
		}
	}

	narrow := Render(samplePayload(52, 72), cfg)
	if strings.Contains(narrow, "\n") {
		t.Fatalf("expected 1-line compact output on narrow terminal, got: %q", stripANSI(narrow))
	}
}

func TestRenderHighUsageCompactHint(t *testing.T) {
	cfg := config.Default()
	out := stripANSI(Render(samplePayload(93, 120), cfg))
	if !strings.Contains(out, "/compact") {
		t.Errorf("expected /compact hint at 93%% usage, got: %s", out)
	}
}

func TestRenderAllThemesAndStyles(t *testing.T) {
	p := samplePayload(68, 120)
	for _, th := range theme.Names() {
		for _, st := range append(config.ValidStyles(), "pill") {
			for _, cs := range config.ValidCharsets() {
				cfg := config.Default()
				cfg.Theme = th
				cfg.Style = st
				cfg.Charset = cs
				out := Render(p, cfg)
				if visibleLen(out) == 0 {
					t.Errorf("empty output for theme=%s style=%s charset=%s", th, st, cs)
				}
			}
		}
	}
}

func TestRenderPowerlineTransitionsAndNoBgResetLeak(t *testing.T) {
	p := samplePayload(93, 120)
	cfg := config.Default()
	cfg.Style = "powerline"
	cfg.Theme = "tokyo-night"

	out := Render(p, cfg)
	if !strings.Contains(out, "\ue0b0") {
		t.Errorf("expected powerline separator glyph in output: %q", out)
	}

	// Inside each segment before its closing transition, the progress bar must not emit \x1b[0m.
	// Verify that the trailing /compact appears inside the context segment before the closing arrow.
	lines := strings.Split(out, "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
	parts := strings.Split(lines[0], "\ue0b0")
	if len(parts) < 4 {
		t.Fatalf("expected at least 4 powerline segments on line 1, got %d", len(parts))
	}
	ctxSeg := parts[3]
	resetIdx := strings.Index(ctxSeg, ansiReset)
	compactIdx := strings.Index(ctxSeg, "/compact")
	if compactIdx < 0 {
		t.Fatalf("expected /compact in context segment: %q", ctxSeg)
	}
	if resetIdx >= 0 && resetIdx < compactIdx {
		t.Errorf("context segment leaked ansiReset inside segment body before /compact: %q", ctxSeg)
	}
}

func TestRenderStarshipStyle(t *testing.T) {
	p := samplePayload(93, 120)
	for _, th := range []string{"catppuccin-latte", "catppuccin-mocha"} {
		cfg := config.Default()
		cfg.Style = "starship"
		cfg.Theme = th

		out := Render(p, cfg)
		lines := strings.Split(out, "\n")
		if len(lines) != 2 {
			t.Fatalf("theme=%s expected 2 lines, got %d", th, len(lines))
		}
		for i, line := range lines {
			if !strings.Contains(line, "\ue0b6") {
				t.Errorf("theme=%s line %d missing leading capsule glyph: %q", th, i, line)
			}
			if !strings.Contains(line, "\ue0b0") {
				t.Errorf("theme=%s line %d missing inner powerline glyph: %q", th, i, line)
			}
			if !strings.Contains(line, "\ue0b4") {
				t.Errorf("theme=%s line %d missing trailing capsule glyph: %q", th, i, line)
			}
		}

		parts := strings.Split(lines[0], "\ue0b0")
		if len(parts) < 4 {
			t.Fatalf("theme=%s expected at least 4 powerline segments on line 1, got %d", th, len(parts))
		}
		ctxSeg := parts[3]
		resetIdx := strings.Index(ctxSeg, ansiReset)
		compactIdx := strings.Index(ctxSeg, "/compact")
		if compactIdx < 0 {
			t.Fatalf("theme=%s expected /compact in context segment: %q", th, ctxSeg)
		}
		if resetIdx >= 0 && resetIdx < compactIdx {
			t.Errorf("theme=%s context segment leaked ansiReset inside segment body before /compact: %q", th, ctxSeg)
		}
	}
}

func TestRenderCapsuleAndLegacyPill(t *testing.T) {
	p := samplePayload(52, 120)

	capCfg := config.Default()
	capCfg.Style = "capsule"
	capOut := Render(p, capCfg)

	pillCfg := config.Default()
	pillCfg.Style = "pill"
	pillOut := Render(p, pillCfg)

	if capOut != pillOut {
		t.Errorf("expected legacy pill style to match capsule style")
	}
	if !strings.Contains(capOut, "\ue0b6") || !strings.Contains(capOut, "\ue0b4") {
		t.Errorf("expected capsule glyphs in output: %q", capOut)
	}
}

func TestRenderTUIAlignment(t *testing.T) {
	for _, width := range []int{48, 76, 120} {
		p := samplePayload(93, width)
		cfg := config.Default()
		cfg.Style = "tui"
		cfg.Theme = "nord"

		out := Render(p, cfg)
		lines := strings.Split(out, "\n")
		if len(lines) < 4 {
			t.Fatalf("expected TUI box with >=4 lines for width=%d, got %d", width, len(lines))
		}

		expectedWidth := visibleLen(lines[0])
		for i, line := range lines {
			if !strings.HasPrefix(line, wsGuard) {
				t.Errorf("line %d missing wsGuard prefix", i)
			}
			if w := visibleLen(line); w != expectedWidth {
				t.Errorf("width=%d line %d visibleLen=%d, want %d\nline=%q", width, i, w, expectedWidth, stripANSI(line))
			}
		}
	}
}

func TestRenderCharsetsAndDirStyles(t *testing.T) {
	p := samplePayload(52, 120)
	p.CWD = "/Users/presence/workspace/projects/agybar"

	textCfg := config.Default()
	textCfg.Charset = "text"
	textCfg.DirStyle = "basename"
	out := stripANSI(Render(p, textCfg))
	if !strings.Contains(out, "agybar") || strings.Contains(out, "workspace") {
		t.Errorf("expected basename directory in output, got: %s", out)
	}
	if !strings.Contains(out, "~ main *") || !strings.Contains(out, "M Gemini 4 Neon") {
		t.Errorf("expected ASCII symbols in text charset output, got: %s", out)
	}

	fishCfg := config.Default()
	fishCfg.DirStyle = "fish"
	fishOut := stripANSI(Render(p, fishCfg))
	if !strings.Contains(fishOut, "/U/p/w/p/agybar") {
		t.Errorf("expected fish-abbreviated path, got: %s", fishOut)
	}
}

func TestRenderEmptyPayload(t *testing.T) {
	for _, st := range config.ValidStyles() {
		cfg := config.Default()
		cfg.Style = st
		out := Render(&schema.Payload{}, cfg)
		if out == "" {
			t.Errorf("expected non-empty safe render on empty payload for style=%s", st)
		}
	}
}

func TestModelEffortDedup(t *testing.T) {
	p := samplePayload(40, 120)
	p.Model.DisplayName = "Gemini 4 Neon (Medium)"
	p.Model.Effort = "medium"

	minimalOut := stripANSI(Render(p, config.Default()))
	if strings.Contains(minimalOut, "· med") {
		t.Errorf("expected duplicate · med to be omitted, got: %s", minimalOut)
	}

	p.Model.DisplayName = "Gemini 4 Neon"
	withEffort := stripANSI(Render(p, config.Default()))
	if !strings.Contains(withEffort, "· med") {
		t.Errorf("expected · med when not in display name, got: %s", withEffort)
	}
}
