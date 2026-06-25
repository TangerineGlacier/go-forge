package styles

import "github.com/charmbracelet/lipgloss"

// Theme holds the go-forge TUI color palette and base text styles.
type Theme struct {
	Border      lipgloss.Color
	Primary     lipgloss.Color
	Success     lipgloss.Color
	Warning     lipgloss.Color
	Error       lipgloss.Color
	TextPrimary lipgloss.Color
	TextMuted   lipgloss.Color
	TextFaint   lipgloss.Color
	Highlight   lipgloss.Color

	TitleStyle    lipgloss.Style
	SubtitleStyle lipgloss.Style
	BodyStyle     lipgloss.Style
	MutedStyle    lipgloss.Style
	ErrorStyle    lipgloss.Style
}

// DefaultTheme is the standard go-forge visual theme.
var DefaultTheme = newTheme()

func newTheme() Theme {
	t := Theme{
		Border:      lipgloss.Color("#30363d"),
		Primary:     lipgloss.Color("#58a6ff"),
		Success:     lipgloss.Color("#3fb950"),
		Warning:     lipgloss.Color("#d29922"),
		Error:       lipgloss.Color("#f85149"),
		TextPrimary: lipgloss.Color("#e6edf3"),
		TextMuted:   lipgloss.Color("#8b949e"),
		TextFaint:   lipgloss.Color("#484f58"),
		Highlight:   lipgloss.Color("#1f6feb"),
	}

	t.TitleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(t.TextPrimary).
		Height(1)

	t.SubtitleStyle = lipgloss.NewStyle().
		Foreground(t.TextMuted).
		Height(1)

	t.BodyStyle = lipgloss.NewStyle().
		Foreground(t.TextPrimary)

	t.MutedStyle = lipgloss.NewStyle().
		Foreground(t.TextMuted)

	t.ErrorStyle = lipgloss.NewStyle().
		Foreground(t.Error).
		Bold(true)

	return t
}

// BadgeStyle returns a pill style using the given accent color as background.
func BadgeStyle(color lipgloss.Color) lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(DefaultTheme.TextPrimary).
		Background(color).
		Padding(0, 1)
}
