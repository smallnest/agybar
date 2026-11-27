package render

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/smallnest/agybar/internal/theme"
)

const (
	ansiReset   = "\x1b[0m"
	ansiBoldOn  = "\x1b[1m"
	ansiBoldOff = "\x1b[22m"
)

func ansiBg(c theme.RGB) string {
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c.R, c.G, c.B)
}

func ansiFg(c theme.RGB) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", c.R, c.G, c.B)
}

func fg(c theme.RGB, s string) string {
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s%s", c.R, c.G, c.B, s, ansiReset)
}

func fgBold(c theme.RGB, s string) string {
	return fmt.Sprintf("\x1b[1;38;2;%d;%d;%dm%s%s", c.R, c.G, c.B, s, ansiReset)
}

func bgFg(bg, fgCol theme.RGB, s string) string {
	return fmt.Sprintf("\x1b[48;2;%d;%d;%d;38;2;%d;%d;%dm%s%s", bg.R, bg.G, bg.B, fgCol.R, fgCol.G, fgCol.B, s, ansiReset)
}

// lerpRGB linearly interpolates between two RGB colors for t in [0, 1].
func lerpRGB(a, b theme.RGB, t float64) theme.RGB {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	return theme.RGB{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
	}
}

// stripANSI removes ANSI CSI escape sequences for width calculations.
func stripANSI(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inEsc := false
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			inEsc = true
			i++
			continue
		}
		if inEsc {
			if (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= 'a' && s[i] <= 'z') {
				inEsc = false
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// visibleLen estimates terminal column width of a styled string.
func visibleLen(s string) int {
	return utf8.RuneCountInString(stripANSI(s))
}

// truncateANSI truncates a styled string to at most maxWidth visible runes,
// preserving CSI sequences and appending an ellipsis + reset when truncated.
func truncateANSI(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if visibleLen(s) <= maxWidth {
		return s
	}
	var b strings.Builder
	vis := 0
	limit := maxWidth - 1
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) {
				if (s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z') {
					j++
					break
				}
				j++
			}
			b.WriteString(s[i:j])
			i = j
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if vis >= limit {
			b.WriteRune('…')
			b.WriteString(ansiReset)
			return b.String()
		}
		b.WriteRune(r)
		vis++
		i += size
	}
	return b.String()
}

// padRight pads s on the right with spaces to reach width visible columns.
func padRight(s string, width int) string {
	v := visibleLen(s)
	if v >= width {
		return s
	}
	return s + strings.Repeat(" ", width-v)
}

// spreadTwo aligns left and right strings on opposite ends of a line of totalWidth columns.
func spreadTwo(left, right string, totalWidth int) string {
	if right == "" {
		return left
	}
	if left == "" {
		return right
	}
	leftW := visibleLen(left)
	rightW := visibleLen(right)
	gap := totalWidth - leftW - rightW
	if gap < 2 {
		return left + "  " + right
	}
	return left + strings.Repeat(" ", gap) + right
}
