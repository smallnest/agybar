package render

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/smallnest/agybar/internal/config"
	"github.com/smallnest/agybar/internal/schema"
	"github.com/smallnest/agybar/internal/theme"
)

type segment struct {
	text  string
	color theme.SegmentColor
}

// Render turns an agy statusLine payload into a styled multi-line or single-line string.
func Render(p *schema.Payload, cfg config.Config) string {
	if p == nil {
		p = &schema.Payload{}
	}
	th := resolveTheme(cfg)
	sym := symbolsFor(cfg.Charset)
	compact := !cfg.ShowSecond || (p.TerminalWidth > 0 && p.TerminalWidth < cfg.CompactAt)

	style, ok := config.NormalizeStyle(cfg.Style)
	if !ok {
		style = "minimal"
	}

	if style == "tui" {
		return renderTUI(p, cfg, th, sym, compact)
	}

	padding := cfg.EffectivePadding()
	if compact {
		segs := buildCompactSegments(p, cfg, th, sym)
		if len(segs) == 0 {
			return " "
		}
		return renderSegments(segs, style, padding, sym)
	}

	line1 := buildLine1Segments(p, cfg, th, sym)
	line2 := buildLine2Segments(p, cfg, th, sym)

	if len(line1) == 0 && len(line2) == 0 {
		return " "
	}
	if len(line1) == 0 {
		return renderSegments(line2, style, padding, sym)
	}
	out1 := renderSegments(line1, style, padding, sym)
	if len(line2) == 0 {
		return out1
	}
	return out1 + "\n" + renderSegments(line2, style, padding, sym)
}

func resolveTheme(cfg config.Config) theme.Theme {
	baseName := cfg.Theme
	if strings.EqualFold(strings.TrimSpace(baseName), "custom") {
		baseName = "dark"
	}
	th := theme.Get(baseName)
	if len(cfg.Colors) > 0 {
		overrides := make(map[string]theme.SegmentOverride, len(cfg.Colors))
		for k, v := range cfg.Colors {
			overrides[k] = theme.SegmentOverride{
				Bg:   v.Bg,
				Fg:   v.Fg,
				Bold: v.Bold,
			}
		}
		th = theme.ApplyOverrides(th, overrides)
	}
	return th
}

func buildLine1Segments(p *schema.Payload, cfg config.Config, th theme.Theme, sym symbolSet) []segment {
	var segs []segment

	if dir := rawDir(p); dir != "" {
		segs = append(segs, segment{
			text:  formatDirPath(dir, cfg.DirStyle),
			color: th.Directory,
		})
	}
	if vcs := formatVCSPlain(p, sym); vcs != "" {
		segs = append(segs, segment{
			text:  vcs,
			color: th.Git,
		})
	}
	if mod := formatModelPlain(p, sym, false); mod != "" {
		segs = append(segs, segment{
			text:  mod,
			color: th.Model,
		})
	}
	if ctxSeg, ok := formatContextSegment(p, cfg, th, sym, 8, false); ok {
		segs = append(segs, ctxSeg)
	}

	return segs
}

func buildLine2Segments(p *schema.Payload, cfg config.Config, th theme.Theme, sym symbolSet) []segment {
	var segs []segment

	if st := formatStatePlain(p.AgentState, sym, false); st != "" {
		segs = append(segs, segment{
			text:  st,
			color: th.State,
		})
	}
	if cfg.ShowTokens {
		if tok := formatTokensPlain(p, sym); tok != "" {
			segs = append(segs, segment{
				text:  tok,
				color: th.Tokens,
			})
		}
	}
	if cfg.ShowQuota {
		if q := formatQuotaPlain(p, sym, 2, false); q != "" {
			segs = append(segs, segment{
				text:  q,
				color: th.Quota,
			})
		}
	}
	if cfg.ShowPlan {
		if plan := formatPlanPlain(p, sym); plan != "" {
			segs = append(segs, segment{
				text:  plan,
				color: th.Plan,
			})
		}
	}
	if sub := formatSubagentsPlain(p, sym); sub != "" {
		segs = append(segs, segment{
			text:  sub,
			color: th.Subagents,
		})
	}
	if p.TaskCount > 0 {
		segs = append(segs, segment{
			text:  fmt.Sprintf("%s %d", sym.tasks, p.TaskCount),
			color: th.Tasks,
		})
	}
	if p.ArtifactCount > 0 {
		segs = append(segs, segment{
			text:  fmt.Sprintf("%s %d", sym.artifacts, p.ArtifactCount),
			color: th.Artifacts,
		})
	}
	if p.Sandbox != nil && p.Sandbox.Enabled {
		segs = append(segs, segment{
			text:  sym.sandbox + " sandbox",
			color: th.Sandbox,
		})
	}
	if modeSeg, ok := formatCycleModeSegment(p.CycleMode, th, sym, false); ok {
		segs = append(segs, modeSeg)
	}

	return segs
}

func buildCompactSegments(p *schema.Payload, cfg config.Config, th theme.Theme, sym symbolSet) []segment {
	var segs []segment

	if mod := formatModelPlain(p, sym, true); mod != "" {
		segs = append(segs, segment{
			text:  mod,
			color: th.Model,
		})
	}
	if ctxSeg, ok := formatContextSegment(p, cfg, th, sym, 5, true); ok {
		segs = append(segs, ctxSeg)
	}
	if cfg.ShowQuota {
		if q := formatQuotaPlain(p, sym, 1, true); q != "" {
			segs = append(segs, segment{
				text:  q,
				color: th.Quota,
			})
		}
	}
	if st := formatStatePlain(p.AgentState, sym, true); st != "" {
		segs = append(segs, segment{
			text:  st,
			color: th.State,
		})
	}
	if modeSeg, ok := formatCycleModeSegment(p.CycleMode, th, sym, true); ok {
		segs = append(segs, modeSeg)
	}

	return segs
}

func writeSegmentBody(b *strings.Builder, seg segment, pad string) {
	b.WriteString(ansiBg(seg.color.Bg))
	b.WriteString(ansiFg(seg.color.Fg))
	if seg.color.Bold {
		b.WriteString(ansiBoldOn)
	}
	b.WriteString(pad)
	b.WriteString(seg.text)
	b.WriteString(pad)
	if seg.color.Bold {
		b.WriteString(ansiBoldOff)
	}
}

func renderPowerline(segs []segment, pad string, sym symbolSet, roundedCaps bool) string {
	var b strings.Builder
	if roundedCaps {
		b.WriteString(ansiFg(segs[0].color.Bg))
		b.WriteString(sym.capsuleLeft)
		b.WriteString(ansiReset)
	}
	for i, seg := range segs {
		writeSegmentBody(&b, seg, pad)
		b.WriteString(ansiReset)
		if i+1 < len(segs) {
			b.WriteString(ansiBg(segs[i+1].color.Bg))
			b.WriteString(ansiFg(seg.color.Bg))
			b.WriteString(sym.powerlineRight)
		} else {
			b.WriteString(ansiFg(seg.color.Bg))
			if roundedCaps {
				b.WriteString(sym.capsuleRight)
			} else {
				b.WriteString(sym.powerlineRight)
			}
			b.WriteString(ansiReset)
		}
	}
	return b.String()
}

func renderSegments(segs []segment, style string, padding int, sym symbolSet) string {
	if len(segs) == 0 {
		return ""
	}
	pad := strings.Repeat(" ", padding)
	var b strings.Builder

	switch style {
	case "powerline":
		return renderPowerline(segs, pad, sym, false)

	case "starship":
		return renderPowerline(segs, pad, sym, true)

	case "badge":
		for i, seg := range segs {
			if i > 0 {
				b.WriteByte(' ')
			}
			writeSegmentBody(&b, seg, pad)
			b.WriteString(ansiReset)
		}

	case "capsule":
		for i, seg := range segs {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(ansiFg(seg.color.Bg))
			b.WriteString(sym.capsuleLeft)
			b.WriteString(ansiReset)

			writeSegmentBody(&b, seg, pad)
			b.WriteString(ansiReset)

			b.WriteString(ansiFg(seg.color.Bg))
			b.WriteString(sym.capsuleRight)
			b.WriteString(ansiReset)
		}

	default: // minimal
		for _, seg := range segs {
			writeSegmentBody(&b, seg, pad)
		}
		b.WriteString(ansiReset)
	}

	return b.String()
}

func formatModelPlain(p *schema.Payload, sym symbolSet, compact bool) string {
	name := p.DisplayModelName()
	if name == "" {
		return ""
	}
	out := sym.model + " " + name
	if !compact && p.Model != nil && p.Model.Effort != "" && !modelIncludesEffort(name, p.Model.Effort) {
		out += " " + sym.dot + " " + shortEffort(p.Model.Effort)
	}
	return out
}

func modelIncludesEffort(name, effort string) bool {
	nl := strings.ToLower(strings.TrimSpace(name))
	el := strings.ToLower(strings.TrimSpace(effort))
	if nl == "" || el == "" {
		return false
	}
	sh := shortEffort(el)
	for _, token := range []string{el, sh} {
		if strings.Contains(nl, "("+token+")") ||
			strings.Contains(nl, "["+token+"]") ||
			strings.HasSuffix(nl, " "+token) ||
			strings.Contains(nl, " "+token+" ") {
			return true
		}
	}
	return false
}

func formatContextSegment(p *schema.Payload, cfg config.Config, th theme.Theme, sym symbolSet, barWidth int, compact bool) (segment, bool) {
	pct, ok := p.ContextWindow.EffectiveUsedPct()
	if !ok {
		return segment{}, false
	}
	segColor := th.ContextSegmentColor(pct)
	bar := ProgressBarOnBg(pct, barWidth, cfg.BarStyle, cfg.Charset, segColor)
	txt := fmt.Sprintf("%s %s %s%.0f%%%s", sym.context, bar, ansiBoldOn, pct, ansiBoldOff)
	if !compact && p.ContextWindow != nil && p.ContextWindow.ContextWindowSize > 0 {
		used := p.ContextWindow.EffectiveUsedTokens()
		if used > 0 {
			txt += fmt.Sprintf(" (%s/%s)", formatCount(used), formatCount(p.ContextWindow.ContextWindowSize))
		}
	}
	if pct >= 90 {
		txt += fmt.Sprintf(" %s%s /compact%s", ansiBoldOn, sym.arrow, ansiBoldOff)
	}
	return segment{text: txt, color: segColor}, true
}

func formatTokensPlain(p *schema.Payload, sym symbolSet) string {
	if p.ContextWindow == nil {
		return ""
	}
	inTok := p.ContextWindow.TotalInputTokens
	outTok := p.ContextWindow.TotalOutputTokens
	if inTok == 0 && outTok == 0 {
		return ""
	}
	return sym.tokIn + formatCount(inTok) + " " + sym.tokOut + formatCount(outTok)
}

type quotaEntry struct {
	name   string
	remPct float64
	reset  string
	match  bool
	rank   int
}

func quotaWindowRank(rawKey string) int {
	k := strings.ToLower(strings.TrimSpace(rawKey))
	switch {
	case k == "5h" || strings.HasSuffix(k, "-5h") || strings.HasSuffix(k, "_5h") ||
		strings.Contains(k, "five_hour") || strings.Contains(k, "5_hour"):
		return 0
	case k == "7d" || strings.HasSuffix(k, "-7d") || strings.HasSuffix(k, "_7d") ||
		strings.Contains(k, "weekly") || strings.Contains(k, "7_day") || strings.Contains(k, "7day"):
		return 1
	default:
		return 2
	}
}

func bucketMatchesModel(bucketKeyLower, modelHintLower string) bool {
	if modelHintLower == "" {
		return false
	}
	for _, token := range []string{"gemini", "claude", "gpt", "pro", "flash", "neon", "opus", "sonnet", "haiku"} {
		if strings.Contains(bucketKeyLower, token) && strings.Contains(modelHintLower, token) {
			return true
		}
	}
	for _, token := range []string{"claude", "sonnet", "opus", "haiku", "gpt", "openai", "codex"} {
		if strings.Contains(modelHintLower, token) {
			return strings.Contains(bucketKeyLower, "3p") ||
				strings.Contains(bucketKeyLower, "claude") ||
				strings.Contains(bucketKeyLower, "gpt")
		}
	}
	for _, token := range []string{"gemini", "neon", "flash", "orchestrator"} {
		if strings.Contains(modelHintLower, token) {
			return strings.Contains(bucketKeyLower, "gemini")
		}
	}
	return false
}

func collectQuotaEntries(p *schema.Payload, maxBuckets int) []quotaEntry {
	if len(p.Quota) == 0 {
		return nil
	}
	modelHint := strings.ToLower(p.DisplayModelName())
	if p.Model != nil && p.Model.ID != "" {
		modelHint += " " + strings.ToLower(p.Model.ID)
	}

	var entries []quotaEntry
	for k, b := range p.Quota {
		if b.Disabled || b.RemainingFraction == nil {
			continue
		}
		remPct := *b.RemainingFraction * 100
		if remPct < 0 {
			remPct = 0
		}
		if remPct > 100 {
			remPct = 100
		}
		reset := ""
		if b.ResetInSeconds != nil && *b.ResetInSeconds > 0 {
			reset = formatDuration(*b.ResetInSeconds)
		} else if b.ResetTime != "" {
			if t, err := time.Parse(time.RFC3339, b.ResetTime); err == nil {
				if secs := int64(time.Until(t).Seconds()); secs > 0 {
					reset = formatDuration(secs)
				}
			}
		}
		kl := strings.ToLower(k)
		matched := bucketMatchesModel(kl, modelHint)
		entries = append(entries, quotaEntry{
			name:   shortBucketName(k),
			remPct: remPct,
			reset:  reset,
			match:  matched,
			rank:   quotaWindowRank(k),
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].match != entries[j].match {
			return entries[i].match
		}
		if entries[i].rank != entries[j].rank {
			return entries[i].rank < entries[j].rank
		}
		return entries[i].name < entries[j].name
	})

	if len(entries) > maxBuckets {
		entries = entries[:maxBuckets]
	}
	return entries
}

func formatQuotaPlain(p *schema.Payload, sym symbolSet, maxBuckets int, compact bool) string {
	if len(p.Quota) == 0 && p.AICredits == nil {
		return ""
	}
	entries := collectQuotaEntries(p, maxBuckets)
	var parts []string
	for _, e := range entries {
		seg := fmt.Sprintf("%s:%.0f%%", e.name, e.remPct)
		if !compact && e.reset != "" {
			seg += "(" + e.reset + ")"
		}
		parts = append(parts, seg)
	}
	if p.AICredits != nil && len(parts) < maxBuckets {
		parts = append(parts, fmt.Sprintf("cr:%.0f", *p.AICredits))
	}
	if len(parts) == 0 {
		return ""
	}
	return sym.quota + " " + strings.Join(parts, " "+sym.dot+" ")
}

func formatPlanPlain(p *schema.Payload, sym symbolSet) string {
	tier := strings.TrimSpace(p.PlanTier)
	if tier == "" {
		return ""
	}
	return sym.plan + " " + tier
}

func formatStatePlain(state string, sym symbolSet, compact bool) string {
	s := strings.ToLower(strings.TrimSpace(state))
	if s == "" {
		return ""
	}
	icon := sym.stateIcon(s)
	if compact {
		return icon
	}
	return icon + " " + s
}

func cycleModeInfo(mode string, sym symbolSet, compact bool) (icon, label, kind string, ok bool) {
	raw := strings.ToLower(strings.TrimSpace(mode))
	if raw == "" {
		return "", "", "", false
	}
	norm := strings.NewReplacer("_", "-", " ", "-").Replace(raw)
	switch norm {
	case "plan":
		return sym.modePlan, "plan", "plan", true
	case "auto":
		return sym.modeAuto, "auto", "auto", true
	case "accept-edits":
		if compact {
			return sym.modeEdits, "edits", "edits", true
		}
		return sym.modeEdits, "accept-edits", "edits", true
	case "default":
		if compact {
			return "", "", "", false
		}
		return sym.modeDefault, "default", "default", true
	default:
		if strings.Contains(norm, "bypass") || strings.Contains(norm, "yolo") || strings.Contains(norm, "always") {
			return sym.modeWarn, norm, "warn", true
		}
		return sym.modeDefault, norm, "default", true
	}
}

func formatCycleModeSegment(mode string, th theme.Theme, sym symbolSet, compact bool) (segment, bool) {
	icon, label, kind, ok := cycleModeInfo(mode, sym, compact)
	if !ok {
		return segment{}, false
	}
	return segment{
		text:  icon + " " + label,
		color: th.ModeSegmentColor(kind),
	}, true
}

func formatVCSPlain(p *schema.Payload, sym symbolSet) string {
	if p.VCS == nil || p.VCS.Branch == "" {
		return ""
	}
	out := sym.branch + " " + p.VCS.Branch
	if p.VCS.Dirty {
		out += " " + sym.dirty
	}
	return out
}

func formatSubagentsPlain(p *schema.Payload, sym symbolSet) string {
	n := p.ActiveSubagentCount()
	if n == 0 {
		return ""
	}
	label := "agent"
	if n > 1 {
		label = "agents"
	}
	return fmt.Sprintf("%s %d %s", sym.agents, n, label)
}

func rawDir(p *schema.Payload) string {
	return p.EffectiveDir()
}

func formatDirPath(dir, style string) string {
	if dir == "" {
		return ""
	}
	cleaned := filepath.Clean(dir)
	switch strings.ToLower(strings.TrimSpace(style)) {
	case "basename":
		return filepath.Base(cleaned)
	case "full":
		return collapseHome(cleaned)
	case "fish":
		return fishPath(collapseHome(cleaned))
	default: // short
		return shortenPath(cleaned)
	}
}

func collapseHome(p string) string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" && strings.HasPrefix(p, home) {
		rest := strings.TrimPrefix(p, home)
		if rest == "" || strings.HasPrefix(rest, string(filepath.Separator)) {
			return "~" + rest
		}
	}
	return p
}

func fishPath(p string) string {
	sep := string(filepath.Separator)
	parts := strings.Split(p, sep)
	if len(parts) <= 1 {
		return p
	}
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		if part == "" || part == "~" {
			continue
		}
		if strings.HasPrefix(part, ".") && len([]rune(part)) > 1 {
			parts[i] = string([]rune(part)[:2])
		} else {
			parts[i] = string([]rune(part)[:1])
		}
	}
	return strings.Join(parts, sep)
}

func shortenPath(p string) string {
	p = collapseHome(p)
	parts := strings.Split(filepath.Clean(p), string(filepath.Separator))
	if len(parts) <= 3 {
		return p
	}
	return filepath.Join(parts[0], "…", parts[len(parts)-2], parts[len(parts)-1])
}

func shortEffort(e string) string {
	switch strings.ToLower(strings.TrimSpace(e)) {
	case "medium":
		return "med"
	case "minimal":
		return "min"
	default:
		return strings.ToLower(strings.TrimSpace(e))
	}
}

func shortBucketName(k string) string {
	s := strings.ToLower(strings.TrimSpace(k))
	s = strings.TrimPrefix(s, "quota_")
	s = strings.TrimPrefix(s, "bucket_")
	replacer := strings.NewReplacer(
		"gemini_pro", "g-pro",
		"gemini-pro", "g-pro",
		"gemini_flash", "g-flash",
		"gemini-flash", "g-flash",
		"five_hour", "5h",
		"5_hour", "5h",
		"weekly", "7d",
	)
	s = replacer.Replace(s)
	if len(s) > 12 {
		s = s[:12]
	}
	return s
}

func formatCount(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1fk", float64(n)/1_000)
	default:
		return fmt.Sprintf("%d", n)
	}
}

func formatDuration(sec int64) string {
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	mins := sec / 60
	if mins < 60 {
		return fmt.Sprintf("%dm", mins)
	}
	hours := mins / 60
	remMins := mins % 60
	if hours >= 24 {
		days := hours / 24
		remHours := hours % 24
		if remHours == 0 {
			return fmt.Sprintf("%dd", days)
		}
		return fmt.Sprintf("%dd%dh", days, remHours)
	}
	if remMins == 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dh%dm", hours, remMins)
}
