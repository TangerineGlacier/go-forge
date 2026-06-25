package steps

import (
	"regexp"

	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var projectNameRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)

type projectNameStep struct {
	input textinput.Model
	done  bool
}

func (s *projectNameStep) Init() tea.Cmd {
	s.input = textinput.New()
	s.input.Placeholder = "my-awesome-app"
	s.input.CharLimit = 64
	s.input.Width = 40
	s.input.Prompt = "› "
	s.input.Focus()
	s.done = false
	return textinput.Blink
}

func (s *projectNameStep) Update(msg tea.Msg, state *wizard.WizardState) (wizard.Step, tea.Cmd) {
	var cmd tea.Cmd
	s.input, cmd = s.input.Update(msg)

	name := s.input.Value()
	if name != "" {
		state.ModulePath = suggestModulePath(name)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, key.NewBinding(key.WithKeys("enter"))) {
			if projectNameRe.MatchString(name) {
				state.ProjectName = name
				state.ModulePath = suggestModulePath(name)
				s.done = true
			}
		}
	}

	return s, cmd
}

func (s *projectNameStep) Done() bool { return s.done }

func (s *projectNameStep) View(state *wizard.WizardState, width, height int) string {
	t := styles.DefaultTheme
	name := s.input.Value()

	var errLine string
	if name != "" && !projectNameRe.MatchString(name) {
		errLine = t.ErrorStyle.Render("must start with a letter and contain only letters, digits, _ or -")
	}

	body := lipgloss.JoinVertical(lipgloss.Left,
		t.TitleStyle.Render("Project name"),
		"",
		s.input.View(),
		errLine,
	)

	return lipgloss.NewStyle().Width(width).Height(height).Padding(2, 4).Render(body)
}
