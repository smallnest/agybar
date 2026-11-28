<div align="center">

<img src="./assets/logo.svg" width="360" alt="agybar logo" />

**A fast, aesthetic, zero-dependency Go powerline statusline & real-time usage bar for Google Antigravity CLI (`agy`).**

<p>
  <a href="https://github.com/smallnest/agybar/releases"><img src="https://img.shields.io/github/v/release/smallnest/agybar?color=orange&label=release" alt="Release" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-brightgreen" alt="License" /></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white" alt="Go Version" /></a>
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey" alt="Platform" />
  <a href="https://github.com/smallnest/agybar/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/smallnest/agybar/ci.yml?branch=main&logo=github&label=ci" alt="CI" /></a>
</p>

<p>
  <strong>English</strong> ·
  <a href="./README.zh-CN.md">简体中文</a> ·
  <a href="./README.ja.md">日本語</a> ·
  <a href="./README.ko.md">한국어</a>
</p>

<img src="./assets/preview.svg" width="820" alt="agybar terminal preview" />

</div>

---

## Features

- **Zero dependencies, millisecond startup** — Single static Go binary; renders in milliseconds without slowing down `agy`.
- **6 visual styles** (inspired by [`claude-powerline`](https://github.com/Owloops/claude-powerline) & [Starship `catppuccin-powerline`](https://starship.rs/presets/catppuccin-powerline)) — `minimal` (default, contiguous colored blocks), `powerline` (slanted `` arrows), `starship` (rounded `…` outer caps with `` inner arrows), `badge` (universal space-separated colored badges, no Nerd Font required), `capsule` (rounded `…` pills; legacy `pill` alias supported), and `tui` (bordered multi-row dashboard panel).
- **19 built-in 24-bit TrueColor themes + `custom`** — Light themes: `light`, `catppuccin-latte`, `ayu-light`, `rose-pine-dawn`, `tokyo-night-day`, `gruvbox-light`, `solarized-light`, `pastel-light`; Dark themes: `dark` (default), `catppuccin-mocha`, `catppuccin-macchiato`, `catppuccin-frappe`, `catppuccin`, `nord`, `tokyo-night`, `rose-pine`, `gruvbox`, `everforest`, `mono`, plus per-segment `#RRGGBB` hex overrides via `colors` and automatic 256-color fallback on macOS Apple Terminal.
- **Unicode & ASCII charsets** — `unicode` (default) or `text` (`--charset=text` for terminals without Nerd Fonts/Unicode glyphs).
- **6 progress bar styles** — `blocks` (`▰`), `smooth` (`━╸─`), `braille` (`⣿⣤⣀`), `slider` (`──•──`), `dots` (`•`), and `micro` (`▪`) with automatic warning (`≥75%`) and critical (`≥90%` + `→ /compact`) context segment transitions.
- **Responsive layout** — Uses `terminal_width` to render 2 spacious lines on wide terminals and automatically collapse to 1 compact line on narrow panes (`<88` columns).
- **Override priority** — `CLI flags > Environment variables > Config file > Defaults`.
- **Rich `agy` statusline data** — Local stdin statusLine JSON (no network telemetry): workspace directory (`short` / `basename` / `fish` / `full`), Git branch/dirty status (with local Git fallback), model & effort level, context window usage & token counters (`↑in ↓out`), model quota buckets with reset countdowns, subscription plan tier (`plan_tier`), agent state, active subagents, background tasks, artifacts, sandbox indicator, and execution mode (`plan` / `auto` / `accept-edits`).

---

## Installation

### Option 1: One-Line Installer (Recommended)

Downloads the latest prebuilt binary from GitHub Releases (with SHA-256 verification), automatically configures `~/.gemini/antigravity-cli/settings.json`, and registers the `agy` plugin:

```bash
curl -fsSL https://raw.githubusercontent.com/smallnest/agybar/main/install.sh | sh
```

You can also pass initial style/theme options directly to `install.sh` (or `--local` when installing from a cloned repository):

```bash
curl -fsSL https://raw.githubusercontent.com/smallnest/agybar/main/install.sh | sh -s -- --style=powerline --theme=tokyo-night
```

Then restart `agy`.

### Option 2: `agy plugin install` + Activate in Chat

```bash
agy plugin install https://github.com/smallnest/agybar
```

Then open `agy` and say **"enable agybar"** — the bundled skill will build the binary and configure `settings.json` for you.

### Option 3: `go install` / Manual Setup

```bash
go install github.com/smallnest/agybar/cmd/agybar@latest
agybar setup
```

`agybar setup` automatically merges the `statusLine` entry into `~/.gemini/antigravity-cli/settings.json` while preserving all existing settings. Or add it manually:

```json
{
  "statusLine": {
    "type": "command",
    "command": "agybar --style=powerline --theme=tokyo-night",
    "enabled": true,
    "padding": 0,
    "stack_with_default": false
  }
}
```

*(If `agybar` is not in your `PATH`, use the full binary path such as `~/.local/bin/agybar`.)*

---

## Customization

### CLI Commands & Flags

| Command / Flag | Description |
| :--- | :--- |
| `agybar preview` | Preview all 6 styles, all 19 themes, 6 bar styles, high-usage warnings, and compact mode |
| `agybar setup` | Automatically configure `~/.gemini/antigravity-cli/settings.json` (`--settings`, `--bin`) |
| `agybar theme <name>` | Persist theme: light (`light`, `catppuccin-latte`, `ayu-light`, `rose-pine-dawn`, `tokyo-night-day`, `gruvbox-light`, `solarized-light`, `pastel-light`), dark (`dark`, `catppuccin-mocha`, `catppuccin-macchiato`, `catppuccin-frappe`, `catppuccin`, `nord`, `tokyo-night`, `rose-pine`, `gruvbox`, `everforest`, `mono`), or `custom` |
| `agybar style <style>` | Persist style: `minimal`, `powerline`, `starship`, `badge`, `capsule` (or `pill`), `tui` |
| `agybar charset <mode>` | Persist charset: `unicode` or `text` |
| `agybar bar <style>` | Persist progress bar: `blocks`, `smooth`, `braille`, `slider`, `dots`, `micro` |
| `agybar config` | Show active configuration and config file path |
| `agybar --theme=... --style=...` | Override theme/style/charset/bar/dir-style/config inline (`--flag=val` or `--flag val`) |

### Environment Variables

```bash
export AGYBAR_THEME="nord"
export AGYBAR_STYLE="powerline"
export AGYBAR_CHARSET="unicode"
export AGYBAR_BAR_STYLE="blocks"
export AGYBAR_DIR_STYLE="short"     # short | basename | fish | full
export AGYBAR_COLOR="truecolor"     # truecolor | 256 (auto-fallback on Apple Terminal)
export AGYBAR_CONFIG="/path/to/config.json"
```

### Configuration File

Settings are persisted at `~/.config/agybar/config.json` (respects `XDG_CONFIG_HOME`):

```json
{
  "theme": "dark",
  "style": "powerline",
  "charset": "unicode",
  "bar_style": "blocks",
  "dir_style": "short",
  "padding": 1,
  "show_tokens": true,
  "show_quota": true,
  "show_plan": true,
  "show_second": true,
  "compact_at": 88,
  "colors": {
    "model": { "bg": "#191b29", "fg": "#fca7ea", "bold": true }
  }
}
```

---

## Debugging

To inspect the raw JSON payload that `agy` pipes into `agybar`, run with `AGYBAR_DEBUG=1`:

```json
{
  "statusLine": {
    "type": "command",
    "command": "AGYBAR_DEBUG=1 agybar",
    "enabled": true
  }
}
```

The latest payload will be dumped to `/tmp/agybar-last-payload.json`.

---

## License

[MIT](./LICENSE)
