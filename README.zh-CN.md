<div align="center">

<img src="./assets/logo.svg" width="360" alt="agybar logo" />

**面向 Google Antigravity CLI (`agy`) 的高性能、高颜值、零依赖 Go Powerline 风格状态栏与实时用量条。**

<p>
  <a href="https://github.com/smallnest/agybar/releases"><img src="https://img.shields.io/github/v/release/smallnest/agybar?color=orange&label=release" alt="Release" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-brightgreen" alt="License" /></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white" alt="Go Version" /></a>
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey" alt="Platform" />
  <a href="https://github.com/smallnest/agybar/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/smallnest/agybar/ci.yml?branch=main&logo=github&label=ci" alt="CI" /></a>
</p>

<p>
  <a href="./README.md">English</a> ·
  <strong>简体中文</strong> ·
  <a href="./README.ja.md">日本語</a> ·
  <a href="./README.ko.md">한국어</a>
</p>

<img src="./assets/preview.svg" width="820" alt="agybar terminal preview" />

</div>

---

## 核心特性

- **零依赖、毫秒级启动** — 纯 Go 编译的单文件二进制，每次状态刷新仅需几毫秒，绝不卡顿 `agy`。
- **6 种视觉风格**（参考 [`claude-powerline`](https://github.com/Owloops/claude-powerline) 与 [Starship `catppuccin-powerline`](https://starship.rs/presets/catppuccin-powerline) 设计）— `minimal`（默认，连续纯色块拼接）、`powerline`（经典斜角箭头 ``）、`starship`（首尾圆角 `…` + 内部斜角箭头 ``）、`badge`（通用空格分隔纯色徽章，无需 Nerd Font）、`capsule`（圆角胶囊 `…`，兼容旧 `pill` 别名）和 `tui`（带边框的仪表盘面板）。
- **19 套内置 24-bit TrueColor 主题 + `custom`** — 浅色主题：`light`、`catppuccin-latte`、`ayu-light`、`rose-pine-dawn`、`tokyo-night-day`、`gruvbox-light`、`solarized-light`、`pastel-light`；深色主题：`dark`（默认）、`catppuccin-mocha`、`catppuccin-macchiato`、`catppuccin-frappe`、`catppuccin`、`nord`、`tokyo-night`、`rose-pine`、`gruvbox`、`everforest`、`mono`，支持通过 `colors` 按模块自定义 `#RRGGBB` 十六进制配色，并在 macOS 原生 Terminal 下自动回退至 256 色。
- **Unicode 与 ASCII 字符集** — 支持 `unicode`（默认）和 `text`（`--charset=text` 适配无 Nerd Font 的终端）。
- **6 种进度条样式** — `blocks`（`▰`）、`smooth`（`━╸─`）、`braille`（`⣿⣤⣀`）、`slider`（`──•──`）、`dots`（`•`）与 `micro`（`▪`），上下文占用超过 `75%` 自动切换告警色块、超过 `90%` 切换高危色块并提示 `→ /compact`。
- **真正的响应式布局** — 读取 `terminal_width`，宽屏优雅展示双行，窄屏（`<88` 列）自动折叠为紧凑单行，不换行炸版。
- **灵活的优先级覆盖** — `CLI 参数 > 环境变量 > 配置文件 > 默认值`。
- **完整 `agy` 状态栏指标** — 仅读取本地 stdin 状态栏 JSON（无任何网络上报）：工作区路径（`short` / `basename` / `fish` / `full`）、Git 分支与脏标记（支持本地 Git 回退探测）、当前模型与思维档位、上下文窗口占比与 Token 计数（`↑in ↓out`）、各模型配额剩余与重置倒计时、订阅套餐等级（`plan_tier`）、Agent 状态、子代理数、后台任务数、产物数、沙箱标识与执行模式（`plan` / `auto` / `accept-edits`）。

---

## 安装方式

### 方式 1：一行命令安装（推荐）

直接从 GitHub Releases 下载对应平台的预编译二进制（带 SHA-256 校验，无需安装 Go），自动写入 `~/.gemini/antigravity-cli/settings.json` 并注册 `agy` 插件：

```bash
curl -fsSL https://raw.githubusercontent.com/smallnest/agybar/main/install.sh | sh
```

也可以在安装时直接指定初始风格/主题（或在本地仓库中使用 `--local` 从源码编译安装）：

```bash
curl -fsSL https://raw.githubusercontent.com/smallnest/agybar/main/install.sh | sh -s -- --style=powerline --theme=tokyo-night
```

安装完成后重启 `agy` 即可生效。

### 方式 2：`agy plugin install` + 对话内激活

```bash
agy plugin install https://github.com/smallnest/agybar
```

随后打开 `agy` 并说一句 **“启用 agybar”**，内置 Skill 会自动帮你编译并配置好 `settings.json`。

### 方式 3：`go install` / 手动配置

```bash
go install github.com/smallnest/agybar/cmd/agybar@latest
agybar setup
```

`agybar setup` 会自动将 `statusLine` 合并写入 `~/.gemini/antigravity-cli/settings.json`（保留原有配置）。如需手动编辑，可加入以下内容（支持直接附带 `--style` / `--theme` 参数）：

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

*（如果 `agybar` 不在 `PATH` 中，请填写完整路径，例如 `~/.local/bin/agybar`。）*

---

## 个性化配置

### CLI 子命令与参数

切换主题或风格后**无需重启 `agy`**，下次状态栏刷新即刻生效：

| 命令 / 参数 | 说明 |
| :--- | :--- |
| `agybar preview` | 在终端预览全部 6 种风格、19 套主题、6 种进度条、高占用告警与窄屏模式 |
| `agybar setup` | 自动配置 `~/.gemini/antigravity-cli/settings.json`（支持 `--settings`、`--bin`） |
| `agybar theme <name>` | 持久化切换主题：浅色（`light`、`catppuccin-latte`、`ayu-light`、`rose-pine-dawn`、`tokyo-night-day`、`gruvbox-light`、`solarized-light`、`pastel-light`）、深色（`dark`、`catppuccin-mocha`、`catppuccin-macchiato`、`catppuccin-frappe`、`catppuccin`、`nord`、`tokyo-night`、`rose-pine`、`gruvbox`、`everforest`、`mono`）或 `custom` |
| `agybar style <style>` | 持久化切换风格：`minimal`、`powerline`、`starship`、`badge`、`capsule`（兼容 `pill`）、`tui` |
| `agybar charset <mode>` | 持久化切换字符集：`unicode` 或 `text` |
| `agybar bar <style>` | 持久化切换进度条：`blocks`、`smooth`、`braille`、`slider`、`dots`、`micro` |
| `agybar config` | 查看当前生效配置与配置文件路径 |
| `agybar --theme=... --style=...` | 临时覆盖参数（支持 `--flag=val` 与 `--flag val`，含 `--charset`、`--bar`、`--dir-style`、`--config`） |

### 环境变量

```bash
export AGYBAR_THEME="nord"
export AGYBAR_STYLE="powerline"
export AGYBAR_CHARSET="unicode"
export AGYBAR_BAR_STYLE="blocks"
export AGYBAR_DIR_STYLE="short"     # short | basename | fish | full
export AGYBAR_COLOR="truecolor"     # truecolor | 256 (Apple Terminal 自动回退)
export AGYBAR_CONFIG="/path/to/config.json"
```

### 配置文件

配置持久化在 `~/.config/agybar/config.json`（兼容 `XDG_CONFIG_HOME`）：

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

## 调试模式

如需查看 `agy` 实际传入 `agybar` 的原始 JSON 数据，可在配置中加上 `AGYBAR_DEBUG=1`：

```json
{
  "statusLine": {
    "type": "command",
    "command": "AGYBAR_DEBUG=1 agybar",
    "enabled": true
  }
}
```

最新一次的原始 JSON 会被保存到 `/tmp/agybar-last-payload.json`。

---

## 开源协议

[MIT](./LICENSE)
