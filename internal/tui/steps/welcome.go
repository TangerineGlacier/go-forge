package steps

import (
	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const logo = `
 ██████╗  ██████╗       ███████╗ ██████╗ ██████╗  ██████╗ ███████╗
 ██╔════╝ ██╔═══██╗     ██╔════╝██╔═══██╗██╔══██╗██╔════╝ ██╔════╝
 ██║  ███╗██║   ██║     █████╗  ██║   ██║██████╔╝██║  ███╗█████╗
 ██║   ██║██║   ██║     ██╔══╝  ██║   ██║██╔══██╗██║   ██║██╔══╝
 ╚██████╔╝╚██████╔╝     ██║     ╚██████╔╝██║  ██║╚██████╔╝███████╗
  ╚═════╝  ╚═════╝      ╚═╝      ╚═════╝ ╚═╝  ╚═╝ ╚═════╝ ╚══════╝`

const welcomeSubtitle = "scaffold anything. instantly."

type welcomeStep struct {
	typed      int
	done       bool
	ticking    bool
	subtitleOK bool
	blinkOn    bool
}

func (s *welcomeStep) Init() tea.Cmd {
	s.typed = 0
	s.done = false
	s.ticking = true
	s.subtitleOK = false
	s.blinkOn = true
	return tickEvery()
}

func (s *welcomeStep) Update(msg tea.Msg, state *wizard.WizardState) (wizard.Step, tea.Cmd) {
	switch msg.(type) {
	case tickMsg:
		if s.typed < len(welcomeSubtitle) {
			s.typed++
			return s, tickEvery()
		}
		s.ticking = false
		if !s.subtitleOK {
			s.subtitleOK = true
			return s, blinkEvery()
		}
		return s, nil
	case blinkTickMsg:
		if s.subtitleOK && !s.done {
			s.blinkOn = !s.blinkOn
			return s, blinkEvery()
		}
		return s, nil
	case tea.KeyMsg:
		s.done = true
		s.typed = len(welcomeSubtitle)
		s.ticking = false
		s.subtitleOK = true
		return s, nil
	}
	return s, nil
}

func (s *welcomeStep) Done() bool { return s.done }

func (s *welcomeStep) View(state *wizard.WizardState, width, height int) string {
	t := styles.DefaultTheme

	logoStyled := lipgloss.NewStyle().Foreground(t.Primary).Render(logo)
	sub := welcomeSubtitle[:s.typed]
	subStyled := t.SubtitleStyle.Render(sub)
	if s.ticking && s.typed < len(welcomeSubtitle) {
		subStyled += lipgloss.NewStyle().Foreground(t.Primary).Render("▌")
	}

	var hint string
	if s.subtitleOK {
		hintText := "Press Enter to continue"
		if s.blinkOn {
			hint = t.MutedStyle.Render(hintText)
		}
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		logoStyled,
		"",
		subStyled,
		"",
		hint,
	)

	return lipgloss.NewStyle().Width(width).Height(height).Padding(2, 4).Render(content)
}
