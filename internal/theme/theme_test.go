package theme

import "testing"

func TestParseHex(t *testing.T) {
	cases := []struct {
		in   string
		want RGB
		ok   bool
	}{
		{"#ffffff", RGB{255, 255, 255}, true},
		{"#000000", RGB{0, 0, 0}, true},
		{"#8B4513", RGB{139, 69, 19}, true},
		{"#abc", RGB{0xaa, 0xbb, 0xcc}, true},
		{" #1e2030 ", RGB{0x1e, 0x20, 0x30}, true},
		{"ffffff", RGB{}, false},
		{"#12345", RGB{}, false},
		{"#zzzzzz", RGB{}, false},
	}
	for _, tc := range cases {
		got, ok := ParseHex(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ParseHex(%q) = (%v, %v), want (%v, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestBuiltinThemes(t *testing.T) {
	names := Names()
	if len(names) != 18 {
		t.Fatalf("expected 18 built-in themes, got %d", len(names))
	}
	lightExpected := map[string]bool{
		"light":           true,
		"catppuccin-latte": true,
		"ayu-light":       true,
		"rose-pine-dawn":  true,
		"tokyo-night-day": true,
		"gruvbox-light":   true,
		"solarized-light": true,
		"pastel-light":    true,
	}
	lightCount := 0
	darkCount := 0
	for _, n := range names {
		if !Exists(n) {
			t.Errorf("Exists(%q) = false", n)
		}
		th := Get(n)
		if th.Name != n {
			t.Errorf("Get(%q).Name = %q", n, th.Name)
		}
		if th.IsLight != lightExpected[n] {
			t.Errorf("Get(%q).IsLight = %v, want %v", n, th.IsLight, lightExpected[n])
		}
		if th.IsLight {
			lightCount++
		} else {
			darkCount++
		}
	}
	if lightCount != 8 || darkCount != 10 {
		t.Errorf("expected 8 light and 10 dark themes, got light=%d dark=%d", lightCount, darkCount)
	}
	if !Exists("custom") {
		t.Error("expected custom to be recognized by Exists")
	}
	if Exists("nonexistent") {
		t.Error("did not expect nonexistent theme to exist")
	}
	if got := Get("nonexistent"); got.Name != "dark" {
		t.Errorf("expected fallback to dark, got %q", got.Name)
	}
}

func TestThemeContrastAndTuiLegibility(t *testing.T) {
	for _, n := range Names() {
		th := Get(n)
		allSegs := []struct {
			name string
			seg  SegmentColor
		}{
			{"Directory", th.Directory},
			{"Git", th.Git},
			{"Model", th.Model},
			{"Context", th.Context},
			{"ContextWarning", th.ContextWarning},
			{"ContextCritical", th.ContextCritical},
			{"Tokens", th.Tokens},
			{"Quota", th.Quota},
			{"State", th.State},
			{"Subagents", th.Subagents},
			{"Tasks", th.Tasks},
			{"Artifacts", th.Artifacts},
			{"Sandbox", th.Sandbox},
		}
		for _, item := range allSegs {
			if dist := ColorDistance(item.seg.Fg, item.seg.Bg); dist < 80 {
				t.Errorf("theme %q segment %s has low Fg/Bg distance: %.1f", n, item.name, dist)
			}
		}

		terminalRef := RGB{30, 30, 30}
		if th.IsLight {
			terminalRef = RGB{240, 240, 240}
		}
		primarySegs := []struct {
			name string
			seg  SegmentColor
		}{
			{"Directory", th.Directory},
			{"Git", th.Git},
			{"Model", th.Model},
			{"Context", th.Context},
			{"State", th.State},
			{"Tokens", th.Tokens},
			{"Quota", th.Quota},
		}
		for _, item := range primarySegs {
			resolved := th.TuiFg(item.seg)
			if dist := ColorDistance(resolved, terminalRef); dist < 60 {
				t.Errorf("theme %q primary segment %s TuiFg %v too close to terminalRef %v (dist=%.1f)", n, item.name, resolved, terminalRef, dist)
			}
		}
	}
}

func TestContextSegmentThresholds(t *testing.T) {
	th := Get("dark")
	if c := th.ContextSegmentColor(50); c != th.Context {
		t.Errorf("50%% should use normal context color")
	}
	if c := th.ContextSegmentColor(75); c != th.ContextWarning {
		t.Errorf("75%% should use warning context color")
	}
	if c := th.ContextSegmentColor(90); c != th.ContextCritical {
		t.Errorf("90%% should use critical context color")
	}
}

func TestTuiFgContrastFallback(t *testing.T) {
	light := Get("light")
	// Light theme uses #ffffff fg on colorful bg; on a light terminal (#f0f0f0),
	// TuiFg should fall back to seg.Bg for legibility.
	got := light.TuiFg(light.Directory)
	if got != light.Directory.Bg {
		t.Errorf("expected light TuiFg to fall back to Bg %v, got %v", light.Directory.Bg, got)
	}

	dark := Get("dark")
	if got := dark.TuiFg(dark.Tokens); got != dark.Tokens.Fg {
		t.Errorf("expected dark TuiFg to keep Fg %v, got %v", dark.Tokens.Fg, got)
	}
}

func TestApplyOverrides(t *testing.T) {
	bold := true
	base := Get("dark")
	overridden := ApplyOverrides(base, map[string]SegmentOverride{
		"model":   {Bg: "#112233", Fg: "#abcdef", Bold: &bold},
		"context": {Bg: "invalid", Fg: "#00ff00"},
	})
	if overridden.Model.Bg != (RGB{0x11, 0x22, 0x33}) || overridden.Model.Fg != (RGB{0xab, 0xcd, 0xef}) || !overridden.Model.Bold {
		t.Errorf("unexpected model override: %+v", overridden.Model)
	}
	if overridden.Context.Bg != base.Context.Bg || overridden.Context.Fg != (RGB{0x00, 0xff, 0x00}) {
		t.Errorf("unexpected context override: %+v", overridden.Context)
	}
}
