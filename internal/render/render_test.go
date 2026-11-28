package render

import (
	"strings"
	"testing"
	"time"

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
	for _, barStyle := range []string{"blocks", "slider"} {
		for _, style := range []string{"powerline", "starship"} {
			cfg := config.Default()
			cfg.Style = style
			cfg.Theme = "tokyo-night"
			cfg.BarStyle = barStyle

			out := Render(p, cfg)
			if !strings.Contains(out, "\ue0b0") {
				t.Errorf("style=%s bar=%s expected powerline separator glyph in output: %q", style, barStyle, out)
			}

			// Inside each segment before its closing transition, the progress bar must not emit \x1b[0m.
			// Verify that the trailing /compact appears inside the context segment before the closing arrow/cap.
			lines := strings.Split(out, "\n")
			if len(lines) != 2 {
				t.Fatalf("style=%s bar=%s expected 2 lines, got %d", style, barStyle, len(lines))
			}
			parts := strings.Split(lines[0], "\ue0b0")
			if len(parts) < 4 {
				t.Fatalf("style=%s bar=%s expected at least 4 powerline segments on line 1, got %d", style, barStyle, len(parts))
			}
			ctxSeg := parts[3]
			resetIdx := strings.Index(ctxSeg, ansiReset)
			compactIdx := strings.Index(ctxSeg, "/compact")
			if compactIdx < 0 {
				t.Fatalf("style=%s bar=%s expected /compact in context segment: %q", style, barStyle, ctxSeg)
			}
			if resetIdx >= 0 && resetIdx < compactIdx {
				t.Errorf("style=%s bar=%s context segment leaked ansiReset inside segment body before /compact: %q", style, barStyle, ctxSeg)
			}
		}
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
	}
}

func TestRenderBadgeStyle(t *testing.T) {
	p := samplePayload(52, 120)
	cfg := config.Default()
	cfg.Style = "badge"

	badgeOut := Render(p, cfg)
	if !strings.Contains(badgeOut, "48;") {
		t.Errorf("badge output should contain background SGR: %q", badgeOut)
	}
	for _, glyph := range []string{"\ue0b6", "\ue0b4", "\ue0b0"} {
		if strings.Contains(badgeOut, glyph) {
			t.Errorf("badge output should not contain Nerd Font PUA glyph %q: %q", glyph, badgeOut)
		}
	}
	lines := strings.Split(badgeOut, "\n")
	if len(lines) != 2 {
		t.Fatalf("badge output expected 2 lines, got %d", len(lines))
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
		p.CycleMode = "plan"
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

func TestRenderCycleModeLine2CompactAndTUI(t *testing.T) {
	t.Setenv("COLORTERM", "truecolor")
	t.Setenv("TERM_PROGRAM", "iTerm.app")
	t.Setenv("AGYBAR_COLOR", "")

	cases := []struct {
		mode     string
		wantText string
	}{
		{mode: "plan", wantText: "❖ plan"},
		{mode: "auto", wantText: "» auto"},
		{mode: "accept-edits", wantText: "✎ accept-edits"},
		{mode: "accept_edits", wantText: "✎ accept-edits"},
		{mode: "default", wantText: "◇ default"},
		{mode: "always-proceed", wantText: "⚠ always-proceed"},
		{mode: "custom", wantText: "◇ custom"},
	}

	for _, tc := range cases {
		p := samplePayload(52, 120)
		p.ArtifactCount = 2
		p.Sandbox = &schema.SandboxInfo{Enabled: true}
		p.CycleMode = tc.mode

		for _, st := range config.ValidStyles() {
			cfg := config.Default()
			cfg.Style = st

			raw := Render(p, cfg)
			plain := stripANSI(raw)
			if !strings.Contains(plain, tc.wantText) {
				t.Errorf("mode=%q style=%s missing %q in %q", tc.mode, st, tc.wantText, plain)
			}

			if st != "tui" {
				lines := strings.Split(plain, "\n")
				if len(lines) != 2 {
					t.Fatalf("mode=%q style=%s expected 2 lines, got %d: %q", tc.mode, st, len(lines), plain)
				}
				line2 := lines[1]
				sandboxIdx := strings.LastIndex(line2, "⊘ sandbox")
				modeIdx := strings.LastIndex(line2, tc.wantText)
				if sandboxIdx < 0 || modeIdx <= sandboxIdx {
					t.Errorf("mode=%q style=%s expected %q after sandbox on line 2, got: %q", tc.mode, st, tc.wantText, line2)
				}
			}
		}
	}

	// Empty cycle_mode should omit mode segment.
	pEmpty := samplePayload(52, 120)
	pEmpty.Sandbox = &schema.SandboxInfo{Enabled: true}
	pEmpty.CycleMode = ""
	for _, st := range config.ValidStyles() {
		if st == "tui" {
			continue
		}
		cfg := config.Default()
		cfg.Style = st
		lines := strings.Split(stripANSI(Render(pEmpty, cfg)), "\n")
		trimmed := strings.TrimRight(lines[1], " \ue0b0\ue0b4")
		if !strings.HasSuffix(trimmed, "⊘ sandbox") {
			t.Errorf("style=%s empty cycle_mode should end with sandbox, got: %q", st, lines[1])
		}
	}

	// Compact mode: accept-edits shortens to edits, default is omitted, tui renders in title bar.
	compactCases := []struct {
		mode      string
		wantText  string
		omitTexts []string
	}{
		{mode: "plan", wantText: "❖ plan"},
		{mode: "auto", wantText: "» auto"},
		{mode: "accept-edits", wantText: "✎ edits", omitTexts: []string{"accept-edits"}},
		{mode: "default", omitTexts: []string{"default", "◇"}},
	}

	for _, tc := range compactCases {
		pNarrow := samplePayload(52, 72)
		pNarrow.CycleMode = tc.mode
		for _, st := range config.ValidStyles() {
			cfg := config.Default()
			cfg.Style = st
			out := stripANSI(Render(pNarrow, cfg))
			if st != "tui" && strings.Contains(out, "\n") {
				t.Errorf("mode=%q style=%s compact mode should stay 1 line, got: %q", tc.mode, st, out)
			}
			if tc.wantText != "" && !strings.Contains(out, tc.wantText) {
				t.Errorf("mode=%q style=%s compact mode missing %q in %q", tc.mode, st, tc.wantText, out)
			}
			for _, omit := range tc.omitTexts {
				if strings.Contains(out, omit) {
					t.Errorf("mode=%q style=%s compact mode should omit %q, got: %q", tc.mode, st, omit, out)
				}
			}
		}
	}

	// Text charset mode labels.
	pText := samplePayload(52, 120)
	pText.CycleMode = "plan"
	cfgText := config.Default()
	cfgText.Charset = "text"
	if out := stripANSI(Render(pText, cfgText)); !strings.Contains(out, "P plan") {
		t.Errorf("expected text charset mode label 'P plan', got: %q", out)
	}
}

func TestQuotaModelMatchingAndResetTimeFallback(t *testing.T) {
	future := time.Now().Add(2*time.Hour + 30*time.Minute).UTC().Format(time.RFC3339)
	p := &schema.Payload{
		Model: &schema.ModelInfo{ID: "Orchestrator (Neon)", DisplayName: "Orchestrator (Neon)"},
		Quota: map[string]schema.QuotaBucket{
			"3p-5h":         {RemainingFraction: ptrF(0.10), ResetInSeconds: ptrI(1800)},
			"3p-weekly":     {RemainingFraction: ptrF(0.20), ResetInSeconds: ptrI(36000)},
			"gemini-5h":     {RemainingFraction: ptrF(0.95), ResetTime: future},
			"gemini-weekly": {RemainingFraction: ptrF(0.90), ResetInSeconds: ptrI(86400)},
		},
		TerminalWidth: 120,
	}

	out := stripANSI(Render(p, config.Default()))
	if !strings.Contains(out, "gemini-5h:95%(2h") || !strings.Contains(out, "gemini-7d:90%(1d)") {
		t.Errorf("expected gemini buckets prioritized with reset_time fallback for Orchestrator (Neon), got: %s", out)
	}
	if strings.Contains(out, "3p-5h") {
		t.Errorf("did not expect 3p-5h when 2 gemini buckets match: %s", out)
	}

	p.Model = &schema.ModelInfo{ID: "claude-sonnet", DisplayName: "Claude Sonnet"}
	outClaude := stripANSI(Render(p, config.Default()))
	if !strings.Contains(outClaude, "3p-5h:10%") || !strings.Contains(outClaude, "3p-7d:20%") {
		t.Errorf("expected 3p buckets prioritized for Claude Sonnet, got: %s", outClaude)
	}
}

func TestTerminalAppFallbackTo256Color(t *testing.T) {
	t.Setenv("TERM_PROGRAM", "Apple_Terminal")
	t.Setenv("AGYBAR_COLOR", "")

	p := samplePayload(68, 120)
	p.CycleMode = "plan"
	for _, th := range theme.Names() {
		for _, st := range config.ValidStyles() {
			cfg := config.Default()
			cfg.Theme = th
			cfg.Style = st
			out := Render(p, cfg)
			if strings.Contains(out, "38;2;") || strings.Contains(out, "48;2;") {
				t.Errorf("Apple_Terminal output must not emit 24-bit SGR (theme=%s style=%s): %q", th, st, out)
			}
			if !strings.Contains(out, "38;5;") {
				t.Errorf("Apple_Terminal output missing 256-color fg SGR (theme=%s style=%s): %q", th, st, out)
			}
			if st != "tui" && !strings.Contains(out, "48;5;") {
				t.Errorf("Apple_Terminal %s output missing 256-color bg SGR (theme=%s): %q", st, th, out)
			}
		}
	}
}

func TestRGBToANSI256(t *testing.T) {
	cases := []struct {
		c    theme.RGB
		want uint8
	}{
		{theme.RGB{R: 49, G: 50, B: 68}, 237},
		{theme.RGB{R: 255, G: 255, B: 255}, 231},
		{theme.RGB{R: 0, G: 0, B: 0}, 16},
		{theme.RGB{R: 158, G: 206, B: 106}, 149},
	}
	for _, tc := range cases {
		if got := rgbToANSI256(tc.c); got != tc.want {
			t.Errorf("rgbToANSI256(%+v) = %d, want %d", tc.c, got, tc.want)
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

func TestRenderPlanTier(t *testing.T) {
	for _, st := range config.ValidStyles() {
		p := samplePayload(52, 120)
		p.PlanTier = "Google AI Pro"
		p.Sandbox = &schema.SandboxInfo{Enabled: true}
		p.CycleMode = "plan"

		cfg := config.Default()
		cfg.Style = st
		out := Render(p, cfg)
		plain := stripANSI(out)

		if !strings.Contains(plain, "★ Google AI Pro") {
			t.Errorf("style=%s missing plan tier in %q", st, plain)
		}

		if st != "tui" {
			lines := strings.Split(plain, "\n")
			if len(lines) != 2 {
				t.Fatalf("style=%s expected 2 lines, got %d: %q", st, len(lines), plain)
			}
			line2 := lines[1]
			quotaIdx := strings.Index(line2, "5h:82%")
			planIdx := strings.Index(line2, "★ Google AI Pro")
			agentIdx := strings.Index(line2, "◇ 1 agent")
			if quotaIdx < 0 || planIdx <= quotaIdx || agentIdx <= planIdx {
				t.Errorf("style=%s expected plan between quota and subagents on line 2, got: %q", st, line2)
			}
		} else {
			for _, width := range []int{48, 76, 120} {
				pw := samplePayload(52, width)
				pw.PlanTier = "Google AI Pro"
				tuiOut := Render(pw, cfg)
				rows := strings.Split(tuiOut, "\n")
				wantW := visibleLen(rows[0])
				for i, r := range rows {
					if gotW := visibleLen(r); gotW != wantW {
						t.Errorf("tui width=%d row %d visibleLen=%d, want %d (%q)", width, i, gotW, wantW, stripANSI(r))
					}
				}
			}
		}

		// ShowPlan=false hides plan_tier across all styles.
		cfgNoPlan := cfg
		cfgNoPlan.ShowPlan = false
		if noPlan := stripANSI(Render(p, cfgNoPlan)); strings.Contains(noPlan, "Google AI Pro") || strings.Contains(noPlan, "★") {
			t.Errorf("style=%s ShowPlan=false should hide plan_tier, got: %q", st, noPlan)
		}

		// Empty/whitespace PlanTier omits segment cleanly.
		pEmpty := samplePayload(52, 120)
		pEmpty.PlanTier = "   "
		if emptyOut := stripANSI(Render(pEmpty, cfg)); strings.Contains(emptyOut, "★") {
			t.Errorf("style=%s empty PlanTier should omit plan icon, got: %q", st, emptyOut)
		}

		// Compact mode omits plan_tier.
		pNarrow := samplePayload(52, 72)
		pNarrow.PlanTier = "Google AI Pro"
		if narrowOut := stripANSI(Render(pNarrow, cfg)); strings.Contains(narrowOut, "Google AI Pro") || strings.Contains(narrowOut, "★") {
			t.Errorf("style=%s compact mode should omit plan_tier, got: %q", st, narrowOut)
		}
	}

	// Text charset uses '*' icon.
	pText := samplePayload(52, 120)
	pText.PlanTier = "Pro"
	cfgText := config.Default()
	cfgText.Charset = "text"
	if out := stripANSI(Render(pText, cfgText)); !strings.Contains(out, "* Pro") {
		t.Errorf("expected text charset plan '* Pro', got: %q", out)
	}
}

func TestQuotaStableOrder5hBefore7d(t *testing.T) {
	checkOrder := func(name string, p *schema.Payload, first, second string) {
		t.Helper()
		for _, st := range []string{"minimal", "powerline", "tui"} {
			cfg := config.Default()
			cfg.Style = st
			out := stripANSI(Render(p, cfg))
			i1 := strings.Index(out, first)
			i2 := strings.Index(out, second)
			if i1 < 0 || i2 < 0 || i1 >= i2 {
				t.Errorf("%s style=%s expected %q before %q, got: %q", name, st, first, second, out)
			}
		}
	}

	// 7d lower remaining percentage than 5h: 5h must still appear first.
	pLower7d := &schema.Payload{
		Model: &schema.ModelInfo{ID: "gemini-4-neon", DisplayName: "Gemini 4 Neon"},
		Quota: map[string]schema.QuotaBucket{
			"gemini-weekly": {RemainingFraction: ptrF(0.68), ResetInSeconds: ptrI(435600)},
			"gemini-5h":     {RemainingFraction: ptrF(0.90), ResetInSeconds: ptrI(15900)},
		},
		TerminalWidth: 120,
	}
	checkOrder("gemini-lower-7d", pLower7d, "gemini-5h:90%", "gemini-7d:68%")

	// Generic 5h / weekly keys with lower weekly percentage: 5h must still appear first.
	pGeneric := samplePayload(52, 120) // 5h=82%, weekly=64%
	checkOrder("generic-lower-weekly", pGeneric, "5h:82%", "7d:64%")

	// Reverse percentages (5h lower than 7d): 5h remains first.
	pLower5h := &schema.Payload{
		Model: &schema.ModelInfo{ID: "gemini-4-neon", DisplayName: "Gemini 4 Neon"},
		Quota: map[string]schema.QuotaBucket{
			"gemini-weekly": {RemainingFraction: ptrF(0.80), ResetInSeconds: ptrI(435600)},
			"gemini-5h":     {RemainingFraction: ptrF(0.20), ResetInSeconds: ptrI(15900)},
		},
		TerminalWidth: 120,
	}
	checkOrder("gemini-lower-5h", pLower5h, "gemini-5h:20%", "gemini-7d:80%")
}
