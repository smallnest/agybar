---
name: agybar
description: Install, activate, configure, preview, and customize themes or visual styles for the agybar statusline in Antigravity CLI (agy). Use when the user asks to enable, set up, configure, preview, or change the theme/style of agybar.
---

# agybar

`agybar` is a fast, zero-dependency Go powerline statusline & real-time usage bar for Antigravity CLI (`agy`), inspired by `Owloops/claude-powerline`.

## Auto-Activation Workflow (after `agy plugin install`)

When the user asks to **enable**, **activate**, or **set up** `agybar`:

1. **Ensure the `agybar` binary is installed** (prefer `~/.local/bin/agybar`):
   - Check if `agybar` is already on `PATH` or at `~/.local/bin/agybar`.
   - If not found, run `curl -fsSL https://raw.githubusercontent.com/smallnest/agybar/main/install.sh | sh` (downloads the prebuilt GitHub Release binary with checksum verification and automatically configures `~/.gemini/antigravity-cli/settings.json`).
2. **Update `~/.gemini/antigravity-cli/settings.json`** (preserve all existing keys!):
   Run `agybar setup` (or `~/.local/bin/agybar setup`), which atomically merges `statusLine` into `~/.gemini/antigravity-cli/settings.json` while preserving existing keys and `0600` permissions.
3. **Verify**: Run `agybar preview` or `agybar config` and tell the user to restart `agy` to see `agybar` active at the bottom of the terminal.

## Common Customization Commands
- Preview all styles and themes: `agybar preview`
- Switch theme (`light`, `catppuccin-latte`, `ayu-light`, `rose-pine-dawn`, `tokyo-night-day`, `gruvbox-light`, `solarized-light`, `pastel-light`, `dark`, `catppuccin-mocha`, `catppuccin-macchiato`, `catppuccin-frappe`, `catppuccin`, `nord`, `tokyo-night`, `rose-pine`, `gruvbox`, `everforest`, `mono`, `custom`): `agybar theme <name>`
- Switch style (`minimal`, `powerline`, `starship`, `badge`, `capsule`, `tui`; legacy `pill` aliases `capsule`): `agybar style <style>`
- Switch charset (`unicode`, `text`): `agybar charset <mode>`
- Switch progress bar (`blocks`, `smooth`, `braille`, `slider`, `dots`, `micro`): `agybar bar <bar>`
- Inspect current config: `agybar config`

## Inline Flags & Environment Variables
- CLI flags (override env and config file): `--theme`, `--style`, `--charset`, `--bar`, `--dir-style` (`short` | `basename` | `fish` | `full`), `--config`
- Environment variables: `AGYBAR_THEME`, `AGYBAR_STYLE`, `AGYBAR_CHARSET`, `AGYBAR_BAR_STYLE`, `AGYBAR_DIR_STYLE`, `AGYBAR_COLOR` (`truecolor` | `256`), `AGYBAR_CONFIG`
