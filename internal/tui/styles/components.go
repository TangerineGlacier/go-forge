package styles

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const defaultWidth = 72

// BoxStyle returns a bordered box style. Use RenderBox to draw a titled box.
func BoxStyle(title string) lipgloss.Style {
	_ = title
	t := DefaultTheme
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Border).
		Padding(0, 1)
}

// RenderBox draws a bordered box with the title embedded in the top-left edge.
func RenderBox(title, content string) string {
	t := DefaultTheme
	style := BoxStyle(title)
	inner := style.Render(content)
	lines := strings.Split(inner, "\n")
	if len(lines) == 0 {
		return inner
	}

	titleLabel := " " + lipgloss.NewStyle().Foreground(t.Primary).Render(title) + " "
	top := lines[0]
	if lipgloss.Width(top) > lipgloss.Width(titleLabel)+2 {
		top = replaceTopBorderTitle(top, titleLabel)
	}
	lines[0] = top
	return strings.Join(lines, "\n")
}

func replaceTopBorderTitle(top, title string) string {
	runes := []rune(top)
	titleRunes := []rune(title)
	if len(runes) < 4 || len(titleRunes) > len(runes)-4 {
		return top
	}
	copy(runes[2:2+len(titleRunes)], titleRunes)
	return string(runes)
}

// CardStyle returns a card container style with an optional selected state.
func CardStyle(selected bool) lipgloss.Style {
	t := DefaultTheme
	style := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(t.Border).
		Padding(0, 2).
		Width(28)

	if selected {
		style = style.
			BorderForeground(t.Primary).
			Background(t.Highlight)
	}

	return style
}

// StatusBar renders a full-width status bar with left and right sections.
func StatusBar(left, right string) string {
	t := DefaultTheme
	width := defaultWidth

	leftRendered := t.MutedStyle.Render(left)
	rightRendered := t.MutedStyle.Render(right)
	gap := width - lipgloss.Width(leftRendered) - lipgloss.Width(rightRendered)
	if gap < 1 {
		gap = 1
	}

	bar := lipgloss.NewStyle().
		Foreground(t.TextMuted).
		Width(width).
		Render(leftRendered + strings.Repeat(" ", gap) + rightRendered)

	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(t.Border).
		Width(width).
		Render(bar)
}

// ProgressBar renders a horizontal progress indicator.
func ProgressBar(percent float64, width int) string {
	if width < 3 {
		width = 3
	}
	if percent < 0 {
		percent = 0
	}
	if percent > 1 {
		percent = 1
	}

	t := DefaultTheme
	filled := int(float64(width) * percent)
	if filled > width {
		filled = width
	}
	empty := width - filled

	filledStr := lipgloss.NewStyle().Foreground(t.Primary).Render(strings.Repeat("█", filled))
	emptyStr := lipgloss.NewStyle().Foreground(t.TextFaint).Render(strings.Repeat("░", empty))
	label := t.MutedStyle.Render(fmt.Sprintf(" %3.0f%%", percent*100))

	return filledStr + emptyStr + label
}

// FileTreeLine renders a single tree line with branch characters.
func FileTreeLine(name string, isDir bool, depth int, last bool) string {
	t := DefaultTheme
	indent := strings.Repeat("│   ", depth)
	branch := "├── "
	if last {
		branch = "└── "
	}

	icon := t.MutedStyle.Render("• ")
	if isDir {
		icon = lipgloss.NewStyle().Foreground(t.Primary).Render("▸ ")
	}

	label := t.BodyStyle.Render(name)
	if isDir {
		label = t.TitleStyle.Copy().Bold(false).Foreground(t.Primary).Render(name)
	}

	return indent + lipgloss.NewStyle().Foreground(t.TextFaint).Render(branch) + icon + label
}

// Badge renders a colored pill label.
func Badge(text string, color lipgloss.Color) string {
	return BadgeStyle(color).Render(text)
}
