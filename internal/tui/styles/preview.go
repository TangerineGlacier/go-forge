package styles

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Preview renders every theme component for visual verification.
func Preview() string {
	t := DefaultTheme
	var b strings.Builder

	b.WriteString(t.TitleStyle.Render("go-forge theme preview"))
	b.WriteString("\n")
	b.WriteString(t.SubtitleStyle.Render("Design system component gallery"))
	b.WriteString("\n\n")

	b.WriteString(section("Text styles"))
	b.WriteString(t.TitleStyle.Render("TitleStyle"))
	b.WriteString("\n")
	b.WriteString(t.SubtitleStyle.Render("SubtitleStyle"))
	b.WriteString("\n")
	b.WriteString(t.BodyStyle.Render("BodyStyle — primary body copy for descriptions and content."))
	b.WriteString("\n")
	b.WriteString(t.MutedStyle.Render("MutedStyle — secondary hints and metadata."))
	b.WriteString("\n")
	b.WriteString(t.ErrorStyle.Render("ErrorStyle — something went wrong."))
	b.WriteString("\n\n")

	b.WriteString(section("Badges"))
	b.WriteString(Badge("http", t.Primary))
	b.WriteString(" ")
	b.WriteString(Badge("ready", t.Success))
	b.WriteString(" ")
	b.WriteString(Badge("pending", t.Warning))
	b.WriteString(" ")
	b.WriteString(Badge("failed", t.Error))
	b.WriteString("\n\n")

	b.WriteString(section("Box"))
	b.WriteString(RenderBox("create", "Select a blueprint to scaffold your project.\n\n  go-http-chi\n  go-tui"))
	b.WriteString("\n\n")

	b.WriteString(section("Cards"))
	b.WriteString(CardStyle(false).Render("go-http-chi\nChi HTTP API"))
	b.WriteString("  ")
	b.WriteString(CardStyle(true).Render("go-tui ✓\nBubble Tea app"))
	b.WriteString("\n\n")

	b.WriteString(section("Progress"))
	b.WriteString(ProgressBar(0.0, 24))
	b.WriteString("\n")
	b.WriteString(ProgressBar(0.42, 24))
	b.WriteString("\n")
	b.WriteString(ProgressBar(1.0, 24))
	b.WriteString("\n\n")

	b.WriteString(section("File tree"))
	b.WriteString(FileTreeLine("myapp", true, 0, false))
	b.WriteString("\n")
	b.WriteString(FileTreeLine("cmd", true, 1, false))
	b.WriteString("\n")
	b.WriteString(FileTreeLine("main.go", false, 2, false))
	b.WriteString("\n")
	b.WriteString(FileTreeLine("internal", true, 1, true))
	b.WriteString("\n")
	b.WriteString(FileTreeLine("ui", true, 2, true))
	b.WriteString("\n\n")

	b.WriteString(section("Status bar"))
	b.WriteString(StatusBar("go-forge create", "step 2/5 · enter"))
	b.WriteString("\n")

	return b.String()
}

func section(name string) string {
	t := DefaultTheme
	line := strings.Repeat("─", defaultWidth-2)
	return t.MutedStyle.Render(line) + "\n" +
		t.SubtitleStyle.Render(name) + "\n" +
		t.MutedStyle.Render(line) + "\n"
}

// SetNoColor disables color output for previews and screens.
func SetNoColor(enabled bool) {
	if enabled {
		lipgloss.SetColorProfile(termenv.Ascii)
	}
}
