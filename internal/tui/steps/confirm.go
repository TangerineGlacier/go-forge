package steps

import (
	"fmt"
	"strings"

	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type confirmStep struct {
	done bool
}

func (s *confirmStep) Init() tea.Cmd {
	s.done = false
	return nil
}

func (s *confirmStep) Update(msg tea.Msg, state *wizard.WizardState) (wizard.Step, tea.Cmd) {
	enter := key.NewBinding(key.WithKeys("enter"))
	if keyMsg, ok := msg.(tea.KeyMsg); ok && key.Matches(keyMsg, enter) {
		state.Confirmed = true
		s.done = true
	}
	return s, nil
}

func (s *confirmStep) Done() bool { return s.done }

func (s *confirmStep) View(state *wizard.WizardState, width, height int) string {
	t := styles.DefaultTheme

	bpName := "—"
	if state.Blueprint != nil {
		bpName = state.Blueprint.Name
	}

	rows := []string{
		fmt.Sprintf("  Project    %s", state.ProjectName),
		fmt.Sprintf("  Module     %s", state.ModulePath),
		fmt.Sprintf("  Blueprint  %s", bpName),
		fmt.Sprintf("  Features   %s", featureNames(state.Features)),
		fmt.Sprintf("  Output     %s", outputDisplay(state)),
		"",
		"        [ Create Project ]",
	}

	cardWidth := 60
	if width < cardWidth+8 {
		cardWidth = width - 8
	}
	if cardWidth < 40 {
		cardWidth = 40
	}

	inner := strings.Join(rows, "\n")
	box := renderForgeBox("Ready to forge", inner, cardWidth, t)
	centered := lipgloss.NewStyle().Width(width).Height(height).Align(lipgloss.Center, lipgloss.Center).Render(box)

	return centered
}

func renderForgeBox(title, content string, width int, t styles.Theme) string {
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Border).
		Padding(1, 2).
		Width(width)

	inner := style.Render(content)
	lines := strings.Split(inner, "\n")
	if len(lines) == 0 {
		return inner
	}

	titleLabel := "─ " + lipgloss.NewStyle().Foreground(t.Primary).Bold(true).Render(title) + " "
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
