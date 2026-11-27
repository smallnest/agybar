package render

import (
	"math"
	"strings"

	"github.com/smallnest/agybar/internal/theme"
)

func barChars(style, charset string) (fillChar, halfChar, emptyChar string) {
	if strings.EqualFold(charset, "text") {
		return "=", "=", "-"
	}
	switch strings.ToLower(style) {
	case "smooth":
		return "━", "╸", "─"
	case "braille":
		return "⣿", "⣤", "⣀"
	default: // blocks
		return "▰", "▰", "▱"
	}
}

func clampPct(pct float64) float64 {
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

// ProgressBar renders a transparent-background semantic gradient progress bar (used in TUI panels).
func ProgressBar(pct float64, width int, style, charset string, th theme.Theme) string {
	if width <= 0 {
		return ""
	}
	pct = clampPct(pct)

	filledExact := (pct / 100.0) * float64(width)
	filledFull := int(math.Floor(filledExact))
	frac := filledExact - float64(filledFull)

	fillChar, halfChar, emptyChar := barChars(style, charset)

	startCol := th.Good
	endCol := th.UsageColor(pct)

	var b strings.Builder
	for i := 0; i < width; i++ {
		t := 0.0
		if width > 1 {
			t = float64(i) / float64(width-1)
		}
		cellCol := lerpRGB(startCol, endCol, t)

		switch {
		case i < filledFull:
			b.WriteString(fg(cellCol, fillChar))
		case i == filledFull && frac >= 0.35:
			b.WriteString(fg(cellCol, halfChar))
		default:
			b.WriteString(fg(th.Muted, emptyChar))
		}
	}
	return b.String()
}

// ProgressBarOnBg renders a progress bar inside a powerline/minimal/capsule segment
// using fg-only ANSI switches so the segment's background never resets mid-segment.
func ProgressBarOnBg(pct float64, width int, style, charset string, seg theme.SegmentColor) string {
	if width <= 0 {
		return ""
	}
	pct = clampPct(pct)

	filledExact := (pct / 100.0) * float64(width)
	filledFull := int(math.Floor(filledExact))
	frac := filledExact - float64(filledFull)

	fillChar, halfChar, emptyChar := barChars(style, charset)
	emptyCol := lerpRGB(seg.Bg, seg.Fg, 0.35)

	var b strings.Builder
	inEmpty := false
	b.WriteString(ansiFg(seg.Fg))
	for i := 0; i < width; i++ {
		filled := i < filledFull || (i == filledFull && frac >= 0.35)
		if filled {
			if inEmpty {
				b.WriteString(ansiFg(seg.Fg))
				inEmpty = false
			}
			if i < filledFull {
				b.WriteString(fillChar)
			} else {
				b.WriteString(halfChar)
			}
		} else {
			if !inEmpty {
				b.WriteString(ansiFg(emptyCol))
				inEmpty = true
			}
			b.WriteString(emptyChar)
		}
	}
	if inEmpty {
		b.WriteString(ansiFg(seg.Fg))
	}
	return b.String()
}
