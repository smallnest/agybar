<div align="center">

<img src="./assets/logo.svg" width="360" alt="agybar logo" />

**Google Antigravity CLI (`agy`)를 위한 초고속·고감도·무의존성 Go Powerline 상태바 및 실시간 사용량 모니터.**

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
  <a href="./README.ja.md">日本語</a> ·
  <strong>한국어</strong>
</p>

<img src="./assets/preview.svg" width="820" alt="agybar terminal preview" />

</div>

---

## 주요 기능

- **무의존성 & 밀리초 단위 실행** — 단일 정적 Go 바이너리로 `agy`의 반응 속도를 전혀 저하시키지 않습니다.
- **6가지 비주얼 스타일** ([`claude-powerline`](https://github.com/Owloops/claude-powerline) 및 [Starship `catppuccin-powerline`](https://starship.rs/presets/catppuccin-powerline) 스타일 영감) — `minimal`(기본, 연속 컬러 블록), `powerline`(사선 화살표 ``), `starship`(양끝 둥근 캡 `…` + 내부 화살표 ``), `badge`(Nerd Font 없이도 동작하는 범용 컬러 배지), `capsule`(둥근 캡슐 `…`, 기존 `pill` 호환), `tui`(테두리가 있는 대시보드 패널).
- **19가지 24-bit TrueColor 테마 + `custom`** — 라이트: `light`, `catppuccin-latte`, `ayu-light`, `rose-pine-dawn`, `tokyo-night-day`, `gruvbox-light`, `solarized-light`, `pastel-light`; 다크: `dark`(기본), `catppuccin-mocha`, `catppuccin-macchiato`, `catppuccin-frappe`, `catppuccin`, `nord`, `tokyo-night`, `rose-pine`, `gruvbox`, `everforest`, `mono` 및 `colors`를 통한 세그먼트별 `#RRGGBB` 커스텀과 macOS Apple Terminal용 256색 자동 폴백 지원.
- **Unicode & ASCII 문자셋** — `unicode`(기본) 또는 `text`(`--charset=text`) 지원.
- **6가지 프로그레스 바** — `blocks`(`▰`), `smooth`(`━╸─`), `braille`(`⣿⣤⣀`), `slider`(`──•──`), `dots`(`•`), `micro`(`▪`). 컨텍스트 사용량이 `75%` 이상이면 경고 색상, `90%` 이상이면 위험 색상과 `→ /compact`를 표시합니다.
- **반응형 레이아웃** — `terminal_width`를 감지해 넓은 화면에서는 2줄, 좁은 창(`<88` 컬럼)에서는 자동으로 1줄 컴팩트 모드로 축소됩니다.
- **오버라이드 우선순위** — `CLI 플래그 > 환경 변수 > 설정 파일 > 기본값`.
- **풍부한 `agy` 상태 표시줄 정보** — 로컬 stdin JSON만 읽으며(네트워크 전송 없음) 작업 디렉터리, Git 브랜치(로컬 Git 폴백 지원), 모델/추론 강도, 컨텍스트 사용량, 쿼터 잔량, 구독 플랜(`plan_tier`), 에이전트 상태 및 실행 모드(`plan` / `auto` / `accept-edits`)를 표시합니다.

---

## 설치 방법

### 방법 1: 원라인 설치 스크립트 (권장)

GitHub Releases에서 최신 프리빌드 바이너리(SHA-256 검증 포함, Go 불필요)를 다운로드하고 `~/.gemini/antigravity-cli/settings.json` 설정 및 `agy` 플러그인 등록을 자동으로 완료합니다:

```bash
curl -fsSL https://raw.githubusercontent.com/smallnest/agybar/main/install.sh | sh
```

설치 시 초기 스타일과 테마를 바로 지정할 수도 있습니다(로컬 저장소에서는 `--local` 옵션으로 직접 빌드 가능):

```bash
curl -fsSL https://raw.githubusercontent.com/smallnest/agybar/main/install.sh | sh -s -- --style=powerline --theme=tokyo-night
```

설치 후 `agy`를 재시작하세요.

### 방법 2: `agy plugin install` + 채팅에서 활성화

```bash
agy plugin install https://github.com/smallnest/agybar
```

이후 `agy`를 열고 **"enable agybar"** 라고 입력하면 내장 스킬이 자동으로 빌드 및 설정을 완료합니다.

### 방법 3: `go install` / 수동 설정

```bash
go install github.com/smallnest/agybar/cmd/agybar@latest
agybar setup
```

`agybar setup`을 실행하면 기존 설정을 유지한 채 `~/.gemini/antigravity-cli/settings.json`에 `statusLine`이 자동 병합됩니다. 직접 편집하려면 다음 항목을 추가하세요:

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

## 커스터마이징

### CLI 명령어 및 플래그

```bash
agybar preview                     # 6가지 스타일, 19가지 테마, 6가지 바 형식, 경고 표시, 컴팩트 모드 미리보기
agybar theme catppuccin-latte      # 테마 변경 (light: light | catppuccin-latte | ayu-light | rose-pine-dawn | tokyo-night-day | gruvbox-light | solarized-light | pastel-light / dark: dark | catppuccin-mocha | catppuccin-macchiato | catppuccin-frappe | catppuccin | nord | tokyo-night | rose-pine | gruvbox | everforest | mono | custom)
agybar style starship              # 스타일 변경 (minimal | powerline | starship | badge | capsule | tui)
agybar charset unicode             # 문자셋 변경 (unicode | text)
agybar bar slider                  # 프로그레스 바 변경 (blocks | smooth | braille | slider | dots | micro)
agybar config                      # 현재 설정 확인
agybar --style=capsule --theme=nord  # 인라인 플래그로 즉시 덮어쓰기
```

환경 변수(`AGYBAR_THEME`, `AGYBAR_STYLE`, `AGYBAR_CHARSET`, `AGYBAR_BAR_STYLE`, `AGYBAR_DIR_STYLE`, `AGYBAR_COLOR`, `AGYBAR_CONFIG`)도 지원합니다. 설정은 `~/.config/agybar/config.json`에 저장됩니다.

---

## 디버깅

`agy`가 전달하는 원본 JSON 페이로드를 확인하려면 `AGYBAR_DEBUG=1`을 설정하세요. 최신 페이로드가 `/tmp/agybar-last-payload.json`에 저장됩니다.

---

## 라이선스

[MIT](./LICENSE)
