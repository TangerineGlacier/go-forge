package steps

import (
	"strings"

	"github.com/TangerineGlacier/go-forge/internal/registry"
	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type category struct {
	label string
	key   string
}

var categories = []category{
	{label: "HTTP", key: "http"},
	{label: "TUI", key: "tui"},
	{label: "CLI", key: "cli"},
	{label: "Library", key: "library"},
	{label: "Fullstack", key: "fullstack"},
}

type blueprintPickStep struct {
	catIndex int
	bpIndex  int
	focusCol int
	done     bool
}

func (s *blueprintPickStep) Init() tea.Cmd {
	s.catIndex = 0
	s.bpIndex = 0
	s.focusCol = 0
	s.done = false
	return nil
}

func (s *blueprintPickStep) blueprintsForCategory(key string) []registry.Blueprint {
	all := registry.List()
	var out []registry.Blueprint
	for _, bp := range all {
		if strings.EqualFold(bp.Category, key) {
			out = append(out, bp)
		}
	}
	return out
}

func (s *blueprintPickStep) syncBlueprint(state *wizard.WizardState) {
	bps := s.blueprintsForCategory(categories[s.catIndex].key)
	if len(bps) == 0 {
		state.Blueprint = nil
		return
	}
	if s.bpIndex >= len(bps) {
		s.bpIndex = len(bps) - 1
	}
	bp := bps[s.bpIndex]
	state.Blueprint = copyBlueprint(bp)
}

func (s *blueprintPickStep) Update(msg tea.Msg, state *wizard.WizardState) (wizard.Step, tea.Cmd) {
	bps := s.blueprintsForCategory(categories[s.catIndex].key)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		left := key.NewBinding(key.WithKeys("left", "h"))
		right := key.NewBinding(key.WithKeys("right", "l", "tab"))
		up := key.NewBinding(key.WithKeys("up", "k"))
		down := key.NewBinding(key.WithKeys("down", "j"))
		enter := key.NewBinding(key.WithKeys("enter"))

		switch {
		case key.Matches(msg, left):
			s.focusCol = 0
		case key.Matches(msg, right):
			if len(bps) > 0 {
				s.focusCol = 1
			}
		case key.Matches(msg, up):
			if s.focusCol == 0 && s.catIndex > 0 {
				s.catIndex--
				s.bpIndex = 0
			} else if s.focusCol == 1 && s.bpIndex > 0 {
				s.bpIndex--
			}
		case key.Matches(msg, down):
			if s.focusCol == 0 && s.catIndex < len(categories)-1 {
				s.catIndex++
				s.bpIndex = 0
			} else if s.focusCol == 1 && s.bpIndex < len(bps)-1 {
				s.bpIndex++
			}
		case key.Matches(msg, enter):
			if len(bps) > 0 {
				s.syncBlueprint(state)
				s.done = true
			}
		}
	}

	s.syncBlueprint(state)
	return s, nil
}

func (s *blueprintPickStep) Done() bool { return s.done }

func (s *blueprintPickStep) View(state *wizard.WizardState, width, height int) string {
	t := styles.DefaultTheme
	leftW := maxInt(20, width*28/100)
	rightW := width - leftW - 4

	var left strings.Builder
	left.WriteString(t.TitleStyle.Render("Category") + "\n\n")
	for i, cat := range categories {
		label := cat.label
		style := t.BodyStyle.PaddingLeft(1)
		if i == s.catIndex {
			style = lipgloss.NewStyle().
				Foreground(t.Primary).
				Bold(s.focusCol == 0).
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderForeground(t.Primary).
				PaddingLeft(1)
		}
		left.WriteString(style.Render(label) + "\n")
	}

	bps := s.blueprintsForCategory(categories[s.catIndex].key)
	var right strings.Builder
	right.WriteString(t.TitleStyle.Render("Blueprints") + "\n\n")
	if len(bps) == 0 {
		right.WriteString(t.MutedStyle.Render("No blueprints in this category yet."))
	} else {
		for i, bp := range bps {
			selected := i == s.bpIndex
			card := renderBlueprintCard(bp, selected, rightW-4, s.focusCol == 1)
			right.WriteString(card + "\n\n")
		}
	}

	leftPane := lipgloss.NewStyle().Width(leftW).Padding(1, 2).Render(left.String())
	rightPane := lipgloss.NewStyle().Width(rightW).Padding(1, 2).Render(right.String())
	columns := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)

	header := t.TitleStyle.Render("Pick a blueprint")
	return lipgloss.NewStyle().Width(width).Height(height).Padding(1, 2).Render(
		header + "\n\n" + columns,
	)
}

func renderBlueprintCard(bp registry.Blueprint, selected bool, cardWidth int, focused bool) string {
	t := styles.DefaultTheme
	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Border).
		Padding(0, 2).
		Width(cardWidth)

	if selected {
		style = style.BorderForeground(t.Primary)
		if focused {
			style = style.Background(t.Highlight)
		}
	}

	title := lipgloss.NewStyle().Bold(true).Foreground(t.Primary).Render(bp.Name)
	desc := t.MutedStyle.Width(cardWidth - 4).Render(bp.Description)
	var badges string
	for _, tag := range bp.Tags {
		badges += styles.Badge(tag, t.TextFaint) + " "
	}

	content := title + "\n" + desc + "\n" + badges
	return style.Render(content)
}

func copyBlueprint(bp registry.Blueprint) *registry.Blueprint {
	c := bp
	return &c
}
