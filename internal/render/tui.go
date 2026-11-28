package render

import (
	"fmt"
	"strings"

	"github.com/smallnest/agybar/internal/config"
	"github.com/smallnest/agybar/internal/schema"
	"github.com/smallnest/agybar/internal/theme"
)

const wsGuard = "\x1b[0m"

func renderTUI(p *schema.Payload, cfg config.Config, th theme.Theme, sym symbolSet, compact bool) string {
	panelWidth := 76
	if p.TerminalWidth > 0 {
		panelWidth = p.TerminalWidth
		if panelWidth < 36 {
			panelWidth = 36
		}
		if panelWidth > 96 {
			panelWidth = 96
		}
	}
	innerWidth := panelWidth - 2
	contentWidth := innerWidth - 2
	narrow := panelWidth < 55
	b := sym.box

	var rows []string

	// 1. Top title bar
	rows = append(rows, tuiTitleBar(p, cfg, th, sym, b, innerWidth, compact))

	// 2. Context row
	if ctxRow := tuiContextRow(p, cfg, th, sym, contentWidth, compact); ctxRow != "" {
		rows = append(rows, tuiContentRow(b, th.Border, ctxRow, innerWidth))
	}

	// 3. Metrics row (Tokens & Quota)
	tokText := ""
	if cfg.ShowTokens {
		if plain := formatTokensPlain(p, sym); plain != "" {
			tokText = fg(th.TuiFg(th.Tokens), plain)
		}
	}
	quotaText := ""
	if cfg.ShowQuota {
		quotaText = tuiQuotaText(p, th, sym, compact)
	}

	if tokText != "" || quotaText != "" {
		if narrow && tokText != "" && quotaText != "" {
			rows = append(rows, tuiContentRow(b, th.Border, tokText, innerWidth))
			rows = append(rows, tuiContentRow(b, th.Border, quotaText, innerWidth))
		} else {
			rows = append(rows, tuiContentRow(b, th.Border, spreadTwo(tokText, quotaText, contentWidth), innerWidth))
		}
	}

	// 4. Divider + Bottom workspace row
	if !compact {
		leftBottom := tuiBottomLeft(p, cfg, th, sym)
		rightBottom := tuiBottomRight(p, th, sym)
		if leftBottom != "" || rightBottom != "" {
			rows = append(rows, fg(th.Border, b.teeLeft+strings.Repeat(b.horizontal, innerWidth)+b.teeRight))
			if narrow && leftBottom != "" && rightBottom != "" {
				rows = append(rows, tuiContentRow(b, th.Border, leftBottom, innerWidth))
				rows = append(rows, tuiContentRow(b, th.Border, rightBottom, innerWidth))
			} else {
				rows = append(rows, tuiContentRow(b, th.Border, spreadTwo(leftBottom, rightBottom, contentWidth), innerWidth))
			}
		}
	}

	// 5. Bottom border
	rows = append(rows, fg(th.Border, b.bottomLeft+strings.Repeat(b.horizontal, innerWidth)+b.bottomRight))

	for i, r := range rows {
		rows[i] = wsGuard + r
	}
	return strings.Join(rows, "\n")
}

func tuiTitleBar(p *schema.Payload, cfg config.Config, th theme.Theme, sym symbolSet, b boxChars, innerWidth int, compact bool) string {
	leftPart := ""
	if mod := formatModelPlain(p, sym, false); mod != "" {
		leftPart = " " + fgBold(th.TuiFg(th.Model), mod) + " "
	}

	var rightTokens []string
	if !compact && cfg.ShowPlan {
		if plan := formatPlanPlain(p, sym); plan != "" {
			rightTokens = append(rightTokens, fg(th.TuiFg(th.Plan), plan))
		}
	}
	if st := formatStatePlain(p.AgentState, sym, false); st != "" {
		rightTokens = append(rightTokens, fg(th.TuiFg(th.State), st))
	}
	if compact {
		if icon, label, kind, ok := cycleModeInfo(p.CycleMode, sym, true); ok {
			rightTokens = append(rightTokens, fg(th.ModeTuiColor(kind), icon+" "+label))
		}
	}
	rightPart := ""
	if len(rightTokens) > 0 {
		rightPart = " " + strings.Join(rightTokens, " "+fg(th.Muted, sym.dot)+" ") + " "
	}

	leftLen := visibleLen(leftPart)
	rightLen := visibleLen(rightPart)

	// Ensure title tokens + at least 2 border dashes fit inside innerWidth.
	if leftLen+rightLen+2 > innerWidth {
		maxLeft := innerWidth - rightLen - 2
		if maxLeft < 4 && rightLen > 0 {
			rightPart = ""
			rightLen = 0
			maxLeft = innerWidth - 2
		}
		if leftLen > maxLeft {
			leftPart = truncateANSI(leftPart, maxLeft)
			leftLen = visibleLen(leftPart)
		}
	}

	if leftPart == "" && rightPart == "" {
		return fg(th.Border, b.topLeft+strings.Repeat(b.horizontal, innerWidth)+b.topRight)
	}

	lead := ""
	leadLen := 0
	if leftPart != "" {
		lead = fg(th.Border, b.horizontal)
		leadLen = 1
	}

	trail := ""
	trailLen := 0
	if rightPart != "" {
		trail = fg(th.Border, b.horizontal)
		trailLen = 1
	}

	midCount := innerWidth - leadLen - leftLen - rightLen - trailLen
	if midCount < 0 {
		midCount = 0
	}

	return fg(th.Border, b.topLeft) +
		lead +
		leftPart +
		fg(th.Border, strings.Repeat(b.horizontal, midCount)) +
		rightPart +
		trail +
		fg(th.Border, b.topRight)
}

func tuiContentRow(b boxChars, borderCol theme.RGB, content string, innerWidth int) string {
	maxContent := innerWidth - 2
	if maxContent < 0 {
		maxContent = 0
	}
	clipped := truncateANSI(content, maxContent)
	padded := padRight(clipped, maxContent)
	return fg(borderCol, b.vertical) + " " + padded + " " + fg(borderCol, b.vertical)
}

func tuiContextRow(p *schema.Payload, cfg config.Config, th theme.Theme, sym symbolSet, contentWidth int, compact bool) string {
	pct, ok := p.ContextWindow.EffectiveUsedPct()
	if !ok {
		return ""
	}

	label := fg(th.TuiFg(th.Context), sym.context+" Context")
	if compact {
		label = fg(th.TuiFg(th.Context), sym.context)
	}
	pctStr := fgBold(th.UsageColor(pct), fmt.Sprintf("%.0f%%", pct))

	suffix := pctStr
	if !compact && p.ContextWindow != nil && p.ContextWindow.ContextWindowSize > 0 {
		used := p.ContextWindow.EffectiveUsedTokens()
		if used > 0 {
			suffix += " " + fg(th.Muted, fmt.Sprintf("(%s/%s)", formatCount(used), formatCount(p.ContextWindow.ContextWindowSize)))
		}
	}
	if pct >= 90 {
		suffix += " " + fgBold(th.Crit, sym.arrow+" /compact")
	}

	fixedWidth := visibleLen(label) + 1 + 1 + visibleLen(suffix)
	barWidth := contentWidth - fixedWidth
	if barWidth > 28 {
		barWidth = 28
	}
	if barWidth < 6 {
		barWidth = 6
	}

	bar := ProgressBar(pct, barWidth, cfg.BarStyle, cfg.Charset, th)
	return label + " " + bar + " " + suffix
}

func tuiQuotaText(p *schema.Payload, th theme.Theme, sym symbolSet, compact bool) string {
	if len(p.Quota) == 0 && p.AICredits == nil {
		return ""
	}
	maxBuckets := 2
	if compact {
		maxBuckets = 1
	}
	entries := collectQuotaEntries(p, maxBuckets)

	var parts []string
	for _, e := range entries {
		col := th.QuotaRemainingColor(e.remPct)
		seg := fg(th.TuiFg(th.Quota), e.name+":") + fgBold(col, fmt.Sprintf("%.0f%%", e.remPct))
		if !compact && e.reset != "" {
			seg += fg(th.Muted, "("+e.reset+")")
		}
		parts = append(parts, seg)
	}
	if p.AICredits != nil && len(parts) < maxBuckets {
		parts = append(parts, fg(th.TuiFg(th.Quota), "cr:")+fgBold(th.Good, fmt.Sprintf("%.0f", *p.AICredits)))
	}
	if len(parts) == 0 {
		return ""
	}
	return fg(th.Warn, sym.quotaTui) + " " + strings.Join(parts, " "+fg(th.Muted, sym.dot)+" ")
}

func tuiBottomLeft(p *schema.Payload, cfg config.Config, th theme.Theme, sym symbolSet) string {
	var parts []string
	if dir := rawDir(p); dir != "" {
		parts = append(parts, fg(th.TuiFg(th.Directory), formatDirPath(dir, cfg.DirStyle)))
	}
	if vcs := formatVCSPlain(p, sym); vcs != "" {
		parts = append(parts, fg(th.TuiFg(th.Git), vcs))
	}
	return strings.Join(parts, "  ")
}

func tuiBottomRight(p *schema.Payload, th theme.Theme, sym symbolSet) string {
	var parts []string
	if sub := formatSubagentsPlain(p, sym); sub != "" {
		parts = append(parts, fg(th.TuiFg(th.Subagents), sub))
	}
	if p.TaskCount > 0 {
		parts = append(parts, fg(th.TuiFg(th.Tasks), fmt.Sprintf("%s %d", sym.tasks, p.TaskCount)))
	}
	if p.ArtifactCount > 0 {
		parts = append(parts, fg(th.TuiFg(th.Artifacts), fmt.Sprintf("%s %d", sym.artifacts, p.ArtifactCount)))
	}
	if p.Sandbox != nil && p.Sandbox.Enabled {
		parts = append(parts, fg(th.Muted, sym.sandbox+" sandbox"))
	}
	if icon, label, kind, ok := cycleModeInfo(p.CycleMode, sym, false); ok {
		parts = append(parts, fg(th.ModeTuiColor(kind), icon+" "+label))
	}
	return strings.Join(parts, " "+fg(th.Muted, sym.dot)+" ")
}
