<div align="center">

<img src="./assets/logo.svg" width="360" alt="agybar logo" />

**Google Antigravity CLI (`agy`) 向けの高速・高デザイン・依存関係ゼロな Go 製 Powerline ステータスライン＆使用量モニター。**

<p>
  <a href="https://github.com/smallnest/agybar/releases"><img src="https://img.shields.io/github/v/release/smallnest/agybar?color=orange&label=release" alt="Release" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-brightgreen" alt="License" /></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white" alt="Go Version" /></a>
  <img src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey" alt="Platform" />
  <a href="https://github.com/smallnest/agybar/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/smallnest/agybar/ci.yml?branch=main&logo=github&label=ci" alt="CI" /></a>
</p>

<p>
  <a href="./README.md">English</a> ·
  <a href="./README.zh-CN.md">简体中文</a> ·
  <strong>日本語</strong> ·
  <a href="./README.ko.md">한국어</a>
</p>

<img src="./assets/preview.svg" width="820" alt="agybar terminal preview" />

</div>

---

## 主な機能

- **依存関係ゼロ＆ミリ秒起動** — 単一の静的 Go バイナリ。`agy` の操作感を損なわず瞬時に描画します。
- **6 つのビジュアルスタイル**（[`claude-powerline`](https://github.com/Owloops/claude-powerline) と [Starship `catppuccin-powerline`](https://starship.rs/presets/catppuccin-powerline) に着想）— `minimal`（デフォルト・連続カラーブロック）、`powerline`（Powerline `` セパレーター）、`starship`（両端 `…` + 内側 ``）、`badge`（Nerd Font 不要の汎用カラーバッジ）、`capsule`（角丸カプセル `…`、旧 `pill` 互換）、`tui`（枠線付きダッシュボードパネル）。
- **19 種類の 24-bit TrueColor テーマ + `custom`** — ライト：`light`、`catppuccin-latte`、`ayu-light`、`rose-pine-dawn`、`tokyo-night-day`、`gruvbox-light`、`solarized-light`、`pastel-light`；ダーク：`dark`（デフォルト）、`catppuccin-mocha`、`catppuccin-macchiato`、`catppuccin-frappe`、`catppuccin`、`nord`、`tokyo-night`、`rose-pine`、`gruvbox`、`everforest`、`mono`、さらに `colors` でセグメントごとの `#RRGGBB` カスタム配色と Apple Terminal 向け 256 色自動フォールバックに対応。
- **Unicode / ASCII 切替** — `unicode`（デフォルト）と `text`（`--charset=text`）に対応。
- **6 種類のプログレスバー** — `blocks`（`▰`）、`smooth`（`━╸─`）、`braille`（`⣿⣤⣀`）、`slider`（`──•──`）、`dots`（`•`）、`micro`（`▪`）。コンテキスト使用率 `75%` 以上で警告色、`90%` 以上で危険色と `→ /compact` を表示します。
- **レスポンシブレイアウト** — `terminal_width` を検知し、広い画面では 2 行、狭いペイン（`<88` 桁）では自動的に 1 行のコンパクト表示へ切り替わります。
- **優先順位** — `CLI フラグ > 環境変数 > 設定ファイル > デフォルト`。
- **豊富な `agy` ステータスライン情報** — ローカル stdin JSON のみを読み取り（外部送信なし）、ワークスペースパス、Git ブランチ（ローカル Git フォールバック対応）、モデル・推論強度、コンテキスト使用率とトークン数、クォータ残量、サブスクリプションプラン（`plan_tier`）、エージェント状態、実行モード（`plan` / `auto` / `accept-edits`）を表示します。

---

## インストール

### 方法 1：ワンライナー・インストーラー（推奨）

GitHub Releases から最新プラットフォーム向けビルド済みバイナリ（SHA-256 検証付き・Go 不要）をダウンロードし、`~/.gemini/antigravity-cli/settings.json` の設定と `agy` プラグイン登録を自動で行います：

```bash
curl -fsSL https://raw.githubusercontent.com/smallnest/agybar/main/install.sh | sh
```

初期スタイルやテーマを同時に指定することもできます（クローン済みリポジトリでは `--local` でローカルビルド可能）：

```bash
curl -fsSL https://raw.githubusercontent.com/smallnest/agybar/main/install.sh | sh -s -- --style=powerline --theme=tokyo-night
```

完了後、`agy` を再起動してください。

### 方法 2：`agy plugin install` + チャットで有効化

```bash
agy plugin install https://github.com/smallnest/agybar
```

その後 `agy` を起動し、**「enable agybar」** と入力すると同梱の Skill がビルドと設定を自動実行します。

### 方法 3：`go install` / 手動設定

```bash
go install github.com/smallnest/agybar/cmd/agybar@latest
agybar setup
```

`agybar setup` を実行すると、`~/.gemini/antigravity-cli/settings.json` に既存のキーを保持したまま `statusLine` が自動設定されます。手動で設定する場合は以下を追加してください：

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

---

## カスタマイズ

### CLI コマンド＆フラグ

```bash
agybar preview                     # 全 6 スタイル・19 テーマ・6 バー形式・高負荷警告・コンパクト表示をプレビュー
agybar theme catppuccin-latte      # テーマ切替 (light: light | catppuccin-latte | ayu-light | rose-pine-dawn | tokyo-night-day | gruvbox-light | solarized-light | pastel-light / dark: dark | catppuccin-mocha | catppuccin-macchiato | catppuccin-frappe | catppuccin | nord | tokyo-night | rose-pine | gruvbox | everforest | mono | custom)
agybar style starship              # スタイル切替 (minimal | powerline | starship | badge | capsule | tui)
agybar charset unicode             # 文字セット切替 (unicode | text)
agybar bar slider                  # バー形式切替 (blocks | smooth | braille | slider | dots | micro)
agybar config                      # 現在の設定を表示
agybar --style=capsule --theme=nord  # インラインフラグで上書き
```

環境変数（`AGYBAR_THEME`、`AGYBAR_STYLE`、`AGYBAR_CHARSET`、`AGYBAR_BAR_STYLE`、`AGYBAR_DIR_STYLE`、`AGYBAR_COLOR`、`AGYBAR_CONFIG`）にも対応しています。設定ファイルは `~/.config/agybar/config.json` に保存されます。

---

## デバッグ

`agy` から渡される生の JSON ペイロードを確認したい場合は、`AGYBAR_DEBUG=1` を付けて実行してください。最新のペイロードが `/tmp/agybar-last-payload.json` に保存されます。

---

## ライセンス

[MIT](./LICENSE)
