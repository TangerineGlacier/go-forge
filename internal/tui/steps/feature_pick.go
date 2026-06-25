package steps

import (
	"fmt"
	"strings"

	"github.com/TangerineGlacier/go-forge/internal/registry"
	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type featureInitMsg struct{}

type featurePickStep struct {
	features []registry.Feature
	cursor   int
	selected map[string]bool
	done     bool
	skipped  bool
}

func (s *featurePickStep) Init() tea.Cmd {
	s.cursor = 0
	s.selected = make(map[string]bool)
	s.done = false
	s.skipped = false
	s.features = nil
	return func() tea.Msg { return featureInitMsg{} }
}

func (s *featurePickStep) loadFeatures(state *wizard.WizardState) {
	if s.features != nil {
		return
	}
	if state.Blueprint == nil {
		s.features = nil
		s.skipped = true
		s.done = true
		return
	}
	s.features = registry.Compatible(state.Blueprint.ID)
	if len(s.features) == 0 {
		s.skipped = true
		s.done = true
	}
}

func (s *featurePickStep) syncFeatures(state *wizard.WizardState) {
	var ids []string
	for _, f := range s.features {
		if s.selected[f.ID] {
			ids = append(ids, f.ID)
		}
	}
	state.Features = ids
}

func (s *featurePickStep) Update(msg tea.Msg, state *wizard.WizardState) (wizard.Step, tea.Cmd) {
	switch msg.(type) {
	case featureInitMsg:
		s.loadFeatures(state)
		return s, nil
	}

	s.loadFeatures(state)
	if s.skipped {
		return s, nil
	}

	up := key.NewBinding(key.WithKeys("up", "k"))
	down := key.NewBinding(key.WithKeys("down", "j"))
	toggle := key.NewBinding(key.WithKeys(" "))
	enter := key.NewBinding(key.WithKeys("enter"))

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, up) && s.cursor > 0:
			s.cursor--
		case key.Matches(msg, down) && s.cursor < len(s.features)-1:
			s.cursor++
		case key.Matches(msg, toggle):
			id := s.features[s.cursor].ID
			s.selected[id] = !s.selected[id]
			s.syncFeatures(state)
		case key.Matches(msg, enter):
			s.syncFeatures(state)
			s.done = true
		}
	}

	return s, nil
}

func (s *featurePickStep) Done() bool { return s.done }

func (s *featurePickStep) selectedCount() int {
	n := 0
	for _, on := range s.selected {
		if on {
			n++
		}
	}
	return n
}

func (s *featurePickStep) View(state *wizard.WizardState, width, height int) string {
	s.loadFeatures(state)
	if s.skipped {
		return ""
	}

	t := styles.DefaultTheme
	header := lipgloss.JoinHorizontal(lipgloss.Top,
		t.TitleStyle.Render("Feature add-ons"),
		lipgloss.NewStyle().Width(maxInt(1, width-30)).Align(lipgloss.Right).Render(
			styles.Badge(fmt.Sprintf("%d selected", s.selectedCount()), t.Primary),
		),
	)

	var b strings.Builder
	for i, f := range s.features {
		check := "[ ]"
		if s.selected[f.ID] {
			check = "[✓]"
		}

		prefix := "  "
		lineStyle := t.BodyStyle
		if i == s.cursor {
			prefix = "› "
			lineStyle = lipgloss.NewStyle().Foreground(t.Primary).Bold(true)
		}

		line := prefix + check + " " + f.Name
		b.WriteString(lineStyle.Render(line))
		b.WriteString("\n")
		b.WriteString("    " + t.MutedStyle.Render(f.Description) + "\n\n")
	}

	body := header + "\n\n" + b.String()
	return lipgloss.NewStyle().Width(width).Height(height).Padding(2, 4).Render(body)
}
