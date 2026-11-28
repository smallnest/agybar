package render

import (
	"math"
	"strings"

	"github.com/smallnest/agybar/internal/config"
	"github.com/smallnest/agybar/internal/theme"
)

// BarStyleNames returns all built-in progress bar style names in display order.
func BarStyleNames() []string {
	return config.ValidBarStyles()
}

// ResolveBarStyle normalizes a bar style name to its canonical built-in name.
func ResolveBarStyle(name string) (string, bool) {
	return config.NormalizeBarStyle(name)
}

func barChars(style, charset string) (fillChar, halfChar, emptyChar string) {
	normStyle := strings.ToLower(strings.TrimSpace(style))
	if strings.EqualFold(charset, "text") {
		switch normStyle {
		case "dots":
			return "*", "*", "."
		case "micro":
			return "#", "#", "-"
		default:
			return "=", "=", "-"
		}
	}
	switch normStyle {
	case "smooth":
		return "━", "╸", "─"
	case "braille":
		return "⣿", "⣤", "⣀"
	case "dots":
		return "•", "•", "•"
	case "micro":
		return "▪", "▪", "▪"
	default: // blocks — use uniform ▰ glyph for filled and empty cells to keep terminal alignment consistent
		return "▰", "▰", "▰"
	}
}

func sliderChars(charset string) (trackChar, thumbChar string) {
	if strings.EqualFold(charset, "text") {
		return "-", "o"
	}
	return "─", "•"
}

func sliderThumbIndex(pct float64, width int) int {
	if width <= 1 {
		return 0
	}
	idx := int(math.Round((pct / 100.0) * float64(width-1)))
	if idx < 0 {
		return 0
	}
	if idx >= width {
		return width - 1
	}
	return idx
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
	normStyle := strings.ToLower(strings.TrimSpace(style))

	startCol := th.Good
	endCol := th.UsageColor(pct)

	if normStyle == "slider" {
		trackChar, thumbChar := sliderChars(charset)
		thumbIdx := sliderThumbIndex(pct, width)

		var b strings.Builder
		for i := 0; i < width; i++ {
			if pct == 0 {
				if i == 0 {
					b.WriteString(fg(th.Muted, thumbChar))
				} else {
					b.WriteString(fg(th.Muted, trackChar))
				}
				continue
			}

			t := 0.0
			if width > 1 {
				t = float64(i) / float64(width-1)
			}
			cellCol := lerpRGB(startCol, endCol, t)

			switch {
			case i < thumbIdx:
				b.WriteString(fg(cellCol, trackChar))
			case i == thumbIdx:
				b.WriteString(fgBold(cellCol, thumbChar))
			default:
				b.WriteString(fg(th.Muted, trackChar))
			}
		}
		return b.String()
	}

	filledExact := (pct / 100.0) * float64(width)
	filledFull := int(math.Floor(filledExact))
	frac := filledExact - float64(filledFull)

	fillChar, halfChar, emptyChar := barChars(normStyle, charset)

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

// ProgressBarOnBg renders a progress bar inside a powerline/minimal/badge/capsule segment
// using fg-only ANSI switches so the segment's background never resets mid-segment.
func ProgressBarOnBg(pct float64, width int, style, charset string, seg theme.SegmentColor) string {
	if width <= 0 {
		return ""
	}
	pct = clampPct(pct)
	normStyle := strings.ToLower(strings.TrimSpace(style))
	emptyCol := lerpRGB(seg.Bg, seg.Fg, 0.35)

	if normStyle == "slider" {
		trackChar, thumbChar := sliderChars(charset)
		thumbIdx := sliderThumbIndex(pct, width)

		var b strings.Builder
		if pct == 0 {
			b.WriteString(ansiFg(emptyCol))
			for i := 0; i < width; i++ {
				if i == 0 {
					b.WriteString(thumbChar)
				} else {
					b.WriteString(trackChar)
				}
			}
			b.WriteString(ansiFg(seg.Fg))
			return b.String()
		}

		b.WriteString(ansiFg(seg.Fg))
		inEmpty := false
		for i := 0; i < width; i++ {
			switch {
			case i < thumbIdx:
				b.WriteString(trackChar)
			case i == thumbIdx:
				b.WriteString(ansiBoldOn)
				b.WriteString(thumbChar)
				b.WriteString(ansiBoldOff)
			default:
				if !inEmpty {
					b.WriteString(ansiFg(emptyCol))
					inEmpty = true
				}
				b.WriteString(trackChar)
			}
		}
		if inEmpty {
			b.WriteString(ansiFg(seg.Fg))
		}
		return b.String()
	}

	filledExact := (pct / 100.0) * float64(width)
	filledFull := int(math.Floor(filledExact))
	frac := filledExact - float64(filledFull)

	fillChar, halfChar, emptyChar := barChars(normStyle, charset)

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
