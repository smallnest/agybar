package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/smallnest/agybar/internal/config"
	"github.com/smallnest/agybar/internal/render"
	"github.com/smallnest/agybar/internal/schema"
	"github.com/smallnest/agybar/internal/settings"
	"github.com/smallnest/agybar/internal/theme"
	"github.com/smallnest/agybar/internal/vcs"
)

var version = "0.4.0"

type cliOptions struct {
	theme        string
	style        string
	charset      string
	barStyle     string
	dirStyle     string
	configPath   string
	settingsPath string
	binPath      string
	showHelp     bool
	showVersion  bool
	positionals  []string
}

func parseArgs(args []string) (cliOptions, error) {
	var opts cliOptions
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-h" || arg == "--help" {
			opts.showHelp = true
			continue
		}
		if arg == "-v" || arg == "--version" {
			opts.showVersion = true
			continue
		}
		if strings.HasPrefix(arg, "--") {
			name := arg[2:]
			var val string
			hasEq := false
			if idx := strings.IndexByte(name, '='); idx >= 0 {
				val = name[idx+1:]
				name = name[:idx]
				hasEq = true
			}
			switch name {
			case "theme", "style", "charset", "bar", "dir-style", "config", "settings", "bin":
				if !hasEq {
					if i+1 >= len(args) {
						return opts, fmt.Errorf("flag --%s requires a value", name)
					}
					i++
					val = args[i]
				}
				switch name {
				case "theme":
					opts.theme = val
				case "style":
					opts.style = val
				case "charset":
					opts.charset = val
				case "bar":
					opts.barStyle = val
				case "dir-style":
					opts.dirStyle = val
				case "config":
					opts.configPath = val
				case "settings":
					opts.settingsPath = val
				case "bin":
					opts.binPath = val
				}
			default:
				return opts, fmt.Errorf("unknown flag --%s", name)
			}
			continue
		}
		opts.positionals = append(opts.positionals, arg)
	}
	return opts, nil
}

func applyOptionOverrides(cfg *config.Config, opts cliOptions) error {
	if opts.theme != "" {
		if !theme.Exists(opts.theme) {
			return fmt.Errorf("unknown theme %q (available: %s, custom)", opts.theme, strings.Join(theme.Names(), ", "))
		}
		cfg.Theme = strings.ToLower(strings.TrimSpace(opts.theme))
	}
	if opts.style != "" {
		norm, ok := config.NormalizeStyle(opts.style)
		if !ok {
			return fmt.Errorf("unknown style %q (available: %s)", opts.style, strings.Join(config.ValidStyles(), ", "))
		}
		cfg.Style = norm
	}
	if opts.charset != "" {
		norm, ok := config.NormalizeCharset(opts.charset)
		if !ok {
			return fmt.Errorf("unknown charset %q (available: %s)", opts.charset, strings.Join(config.ValidCharsets(), ", "))
		}
		cfg.Charset = norm
	}
	if opts.barStyle != "" {
		bs, ok := config.NormalizeBarStyle(opts.barStyle)
		if !ok {
			return fmt.Errorf("unknown bar style %q (available: %s)", opts.barStyle, strings.Join(config.ValidBarStyles(), ", "))
		}
		cfg.BarStyle = bs
	}
	if opts.dirStyle != "" {
		norm, ok := config.NormalizeDirStyle(opts.dirStyle)
		if !ok {
			return fmt.Errorf("unknown dir-style %q (available: %s)", opts.dirStyle, strings.Join(config.ValidDirStyles(), ", "))
		}
		cfg.DirStyle = norm
	}
	return nil
}

func resolveConfig(opts cliOptions) (config.Config, error) {
	cfg := config.LoadFrom(opts.configPath)
	if err := applyOptionOverrides(&cfg, opts); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if opts.showHelp {
		printHelp()
		return
	}
	if opts.showVersion {
		fmt.Printf("agybar %s\n", version)
		return
	}

	if len(opts.positionals) > 0 {
		switch opts.positionals[0] {
		case "preview":
			cfg, err := resolveConfig(opts)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
			runPreview(cfg, opts.style)
			return
		case "setup":
			runSetup(opts)
			return
		case "theme":
			runSetTheme(opts.positionals[1:])
			return
		case "style":
			runSetStyle(opts.positionals[1:])
			return
		case "charset":
			runSetCharset(opts.positionals[1:])
			return
		case "bar":
			runSetBar(opts.positionals[1:])
			return
		case "config":
			runShowConfig(opts)
			return
		case "version":
			fmt.Printf("agybar %s\n", version)
			return
		case "help":
			printHelp()
			return
		}
	}

	cfg, err := resolveConfig(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	runStatusLine(cfg)
}

func runStatusLine(cfg config.Config) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		return
	}
	if os.Getenv("AGYBAR_DEBUG") == "1" {
		_ = os.WriteFile("/tmp/agybar-last-payload.json", data, 0o644)
	}

	payload, err := schema.Parse(data)
	if err != nil {
		// Never break the CLI UI if stdin contains unexpected data.
		fmt.Printf(" ✦ agybar (parse error)\n")
		return
	}

	payload.VCS = vcs.Resolve(payload.VCS, payload.EffectiveDir())

	fmt.Println(render.Render(payload, cfg))
}

func runPreview(cfg config.Config, styleFlag string) {
	ptrF := func(v float64) *float64 { return &v }
	ptrI := func(v int64) *int64 { return &v }

	demoNormal := &schema.Payload{
		CWD:        "/Users/presence/code/github/agybar",
		AgentState: "thinking",
		CycleMode:  "auto",
		PlanTier:   "Pro",
		Model: &schema.ModelInfo{
			ID:          "gemini-4-neon",
			DisplayName: "Gemini 4 Neon",
			Effort:      "medium",
		},
		ContextWindow: &schema.ContextWindow{
			TotalInputTokens:  92400,
			TotalOutputTokens: 11600,
			ContextWindowSize: 200000,
			UsedPercentage:    ptrF(52),
		},
		Quota: map[string]schema.QuotaBucket{
			"5h":     {RemainingFraction: ptrF(0.82), ResetInSeconds: ptrI(8100)},
			"weekly": {RemainingFraction: ptrF(0.64), ResetInSeconds: ptrI(259200)},
		},
		VCS:           &schema.VCSInfo{Branch: "main", Dirty: true},
		Subagents:     []schema.SubagentInfo{{Name: "research", Status: "running"}, {Name: "review", Status: "running"}},
		TaskCount:     1,
		TerminalWidth: 120,
	}

	demoHigh := &schema.Payload{
		CWD:        "/Users/presence/code/github/agybar",
		AgentState: "tool_use",
		CycleMode:  "plan",
		PlanTier:   "Ultra",
		Model: &schema.ModelInfo{
			ID:          "claude-sonnet",
			DisplayName: "Claude Sonnet",
			Effort:      "high",
		},
		ContextWindow: &schema.ContextWindow{
			TotalInputTokens:  168000,
			TotalOutputTokens: 18500,
			ContextWindowSize: 200000,
			UsedPercentage:    ptrF(93),
		},
		Quota: map[string]schema.QuotaBucket{
			"5h":     {RemainingFraction: ptrF(0.14), ResetInSeconds: ptrI(2700)},
			"weekly": {RemainingFraction: ptrF(0.38), ResetInSeconds: ptrI(172800)},
		},
		VCS:           &schema.VCSInfo{Branch: "feat/hud", Dirty: false},
		Sandbox:       &schema.SandboxInfo{Enabled: true},
		TerminalWidth: 120,
	}

	demoNarrow := *demoNormal
	demoNarrow.TerminalWidth = 72

	fmt.Printf("\x1b[1m=== agybar preview (theme=%s, style=%s, charset=%s, bar=%s) ===\x1b[0m\n\n",
		cfg.Theme, cfg.Style, cfg.Charset, cfg.BarStyle)

	fmt.Printf("\x1b[1mStyles (theme: %s)\x1b[0m\n", cfg.Theme)
	for _, st := range config.ValidStyles() {
		c := cfg
		c.Style = st
		fmt.Printf("\x1b[2m── style: %s ──\x1b[0m\n", st)
		fmt.Println(render.Render(demoNormal, c))
		fmt.Println()
	}

	themePreviewStyle := "starship"
	if styleFlag != "" {
		themePreviewStyle = cfg.Style
	}
	fmt.Printf("\x1b[1mThemes (style: %s)\x1b[0m\n", themePreviewStyle)
	for _, th := range theme.Names() {
		c := cfg
		c.Theme = th
		c.Style = themePreviewStyle
		tag := ""
		if theme.Get(th).IsLight {
			tag = " (light)"
		}
		fmt.Printf("\x1b[2m── theme: %s%s ──\x1b[0m\n", th, tag)
		fmt.Println(render.Render(demoNormal, c))
		fmt.Println()
	}

	fmt.Printf("\x1b[2m── high usage warning (>90%%) · theme: %s · style: %s ──\x1b[0m\n", cfg.Theme, cfg.Style)
	fmt.Println(render.Render(demoHigh, cfg))
	fmt.Println()

	fmt.Printf("\x1b[2m── compact mode (narrow terminal <88 cols) · theme: %s · style: %s ──\x1b[0m\n", cfg.Theme, cfg.Style)
	fmt.Println(render.Render(&demoNarrow, cfg))
	fmt.Println()

	fmt.Printf("\x1b[1mProgress Bar Styles (theme: %s)\x1b[0m\n", cfg.Theme)
	pal := theme.Get(cfg.Theme)
	for _, bs := range render.BarStyleNames() {
		fmt.Printf("  %-8s %s 4%%   %s 52%%   %s 93%%\n",
			bs,
			render.ProgressBar(4, 10, bs, cfg.Charset, pal),
			render.ProgressBar(52, 10, bs, cfg.Charset, pal),
			render.ProgressBar(93, 10, bs, cfg.Charset, pal),
		)
	}
	fmt.Println()
}

func runSetup(opts cliOptions) {
	binPath := strings.TrimSpace(opts.binPath)
	if binPath == "" {
		exe, err := os.Executable()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to resolve executable path: %v\n", err)
			os.Exit(1)
		}
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		binPath = exe
	} else if !filepath.IsAbs(binPath) {
		if abs, err := filepath.Abs(binPath); err == nil {
			binPath = abs
		}
	}

	updatedPath, err := settings.ConfigureStatusLine(opts.settingsPath, binPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to configure settings.json: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Updated %s (command: %s)\n", updatedPath, binPath)

	if opts.theme != "" || opts.style != "" || opts.charset != "" || opts.barStyle != "" || opts.dirStyle != "" {
		cfg := config.LoadFileOnly()
		if err := applyOptionOverrides(&cfg, opts); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		if err := config.Save(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to save config: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Updated %s\n", config.Path())
	}
}

func runSetTheme(args []string) {
	if len(args) == 0 {
		fmt.Printf("Available themes: %s, custom\n", strings.Join(theme.Names(), ", "))
		return
	}
	name := strings.ToLower(strings.TrimSpace(args[0]))
	if !theme.Exists(name) {
		fmt.Fprintf(os.Stderr, "Unknown theme %q. Available: %s, custom\n", name, strings.Join(theme.Names(), ", "))
		os.Exit(1)
	}
	cfg := config.LoadFileOnly()
	cfg.Theme = name
	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save config: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Theme set to %s (%s)\n", name, config.Path())
}

func runSetStyle(args []string) {
	if len(args) == 0 {
		fmt.Printf("Available styles: %s\n", strings.Join(config.ValidStyles(), ", "))
		return
	}
	st, ok := config.NormalizeStyle(args[0])
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown style %q. Available: %s\n", args[0], strings.Join(config.ValidStyles(), ", "))
		os.Exit(1)
	}
	cfg := config.LoadFileOnly()
	cfg.Style = st
	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save config: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Style set to %s (%s)\n", st, config.Path())
}

func runSetCharset(args []string) {
	if len(args) == 0 {
		fmt.Printf("Available charsets: %s\n", strings.Join(config.ValidCharsets(), ", "))
		return
	}
	cs, ok := config.NormalizeCharset(args[0])
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown charset %q. Available: %s\n", args[0], strings.Join(config.ValidCharsets(), ", "))
		os.Exit(1)
	}
	cfg := config.LoadFileOnly()
	cfg.Charset = cs
	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save config: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Charset set to %s (%s)\n", cs, config.Path())
}

func runSetBar(args []string) {
	if len(args) == 0 {
		fmt.Printf("Available bar styles: %s\n", strings.Join(config.ValidBarStyles(), ", "))
		return
	}
	bs, ok := config.NormalizeBarStyle(args[0])
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown bar style %q. Available: %s\n", strings.TrimSpace(args[0]), strings.Join(config.ValidBarStyles(), ", "))
		os.Exit(1)
	}
	cfg := config.LoadFileOnly()
	cfg.BarStyle = bs
	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to save config: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Bar style set to %s (%s)\n", bs, config.Path())
}

func runShowConfig(opts cliOptions) {
	cfgPath := opts.configPath
	if cfgPath == "" {
		if envCfg := os.Getenv("AGYBAR_CONFIG"); envCfg != "" {
			cfgPath = envCfg
		} else {
			cfgPath = config.Path()
		}
	}
	cfg, err := resolveConfig(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Config file: %s\n", cfgPath)
	fmt.Printf("  theme:       %s\n", cfg.Theme)
	fmt.Printf("  style:       %s\n", cfg.Style)
	fmt.Printf("  charset:     %s\n", cfg.Charset)
	fmt.Printf("  bar_style:   %s\n", cfg.BarStyle)
	fmt.Printf("  dir_style:   %s\n", cfg.DirStyle)
	fmt.Printf("  padding:     %d\n", cfg.EffectivePadding())
	fmt.Printf("  show_tokens: %v\n", cfg.ShowTokens)
	fmt.Printf("  show_quota:  %v\n", cfg.ShowQuota)
	fmt.Printf("  show_plan:   %v\n", cfg.ShowPlan)
	fmt.Printf("  show_second: %v\n", cfg.ShowSecond)
	fmt.Printf("  compact_at:  %d\n", cfg.CompactAt)
}

func printHelp() {
	fmt.Printf(`agybar %s — A fast, aesthetic powerline statusline & usage bar for Antigravity CLI (agy)

Usage:
  agybar [flags]                        Read agy statusLine JSON from stdin and render
  agybar preview [flags]                Preview all styles, themes, and responsive layouts
  agybar setup [flags]                  Configure ~/.gemini/antigravity-cli/settings.json
  agybar theme <name>                   Set persistent theme
  agybar style <style>                  Set persistent style (%s)
  agybar charset <unicode|text>         Set persistent charset
  agybar bar <%s>  Set persistent progress bar style
  agybar config                         Show active configuration
  agybar version                        Print version

Flags (override config file & env vars):
  --theme <name>          %s, custom
  --style <style>         minimal (default), powerline, starship, badge, capsule, tui
  --charset <charset>     unicode (default), text
  --bar <style>           blocks (default), smooth, braille, slider, dots, micro
  --dir-style <style>     short (default), basename, fish, full
  --config <path>         Custom config file path
  --settings <path>       Custom agy settings.json path (for setup)
  --bin <path>            Custom agybar binary path (for setup)
  -v, --version           Print version
  -h, --help              Show help

Environment Variables:
  AGYBAR_THEME            Override theme
  AGYBAR_STYLE            Override style
  AGYBAR_CHARSET          Override charset
  AGYBAR_BAR_STYLE        Override progress bar style
  AGYBAR_DIR_STYLE        Override directory display style
  AGYBAR_COLOR            Force color mode (truecolor | 256)
  AGYBAR_CONFIG           Custom config file path
  AGYBAR_DEBUG=1          Dump raw stdin JSON to /tmp/agybar-last-payload.json
`, version, strings.Join(config.ValidStyles(), " | "), strings.Join(config.ValidBarStyles(), "|"), strings.Join(theme.Names(), ", "))
}
