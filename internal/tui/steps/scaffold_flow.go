package steps

import (
	"fmt"
	"sort"
	"strings"

	"github.com/TangerineGlacier/go-forge/internal/registry"
	"github.com/TangerineGlacier/go-forge/internal/scaffold"
	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type detectedProfileStep struct {
	done bool
}

func (s *detectedProfileStep) Init() tea.Cmd {
	s.done = false
	return nil
}

func (s *detectedProfileStep) Update(msg tea.Msg, state *wizard.WizardState) (wizard.Step, tea.Cmd) {
	enter := key.NewBinding(key.WithKeys("enter"))
	if keyMsg, ok := msg.(tea.KeyMsg); ok && key.Matches(keyMsg, enter) {
		s.done = true
	}
	return s, nil
}

func (s *detectedProfileStep) Done() bool { return s.done }

func (s *detectedProfileStep) View(state *wizard.WizardState, width, height int) string {
	t := styles.DefaultTheme
	if state.Profile == nil {
		return t.ErrorStyle.Render("no repository profile")
	}

	p := *state.Profile
	framework := p.DetectedFramework
	if framework == "" {
		framework = "unknown"
	}
	module := p.ModulePath
	if module == "" {
		module = "—"
	}

	summary := fmt.Sprintf(
		"Module:    %s\nGo:        %s\nFramework: %s\n\nDetected:  %s\nMissing:   %s\n\nDockerfile: %s\nMakefile:   %s\nGitHub CI:  %s\nAir:        %s",
		module,
		orDash(p.GoVersion),
		framework,
		joinOrNone(p.DetectedFeatures),
		joinOrNone(p.MissingFeatures),
		yesNo(p.HasDockerfile),
		yesNo(p.HasMakefile),
		yesNo(p.HasGitHubCI),
		yesNo(p.HasAir),
	)

	body := lipgloss.JoinVertical(lipgloss.Left,
		t.TitleStyle.Render("Detected repository"),
		"",
		scaffold.RenderProfileCard(summary),
		"",
		t.MutedStyle.Render("enter to continue"),
	)
	return lipgloss.NewStyle().Width(width).Height(height).Padding(2, 4).Render(body)
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func joinOrNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}

func yesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

type scaffoldFeatureEntry struct {
	feature    registry.Feature
	compatible bool
	reason     string
}

type scaffoldFeaturePickStep struct {
	entries  []scaffoldFeatureEntry
	cursor   int
	selected map[string]bool
	done     bool
}

func (s *scaffoldFeaturePickStep) Init() tea.Cmd {
	s.cursor = 0
	s.selected = make(map[string]bool)
	s.entries = nil
	s.done = false
	return nil
}

func (s *scaffoldFeaturePickStep) loadEntries(state *wizard.WizardState) {
	if s.entries != nil || state.Profile == nil {
		return
	}
	missing := make(map[string]bool, len(state.Profile.MissingFeatures))
	for _, id := range state.Profile.MissingFeatures {
		missing[id] = true
	}

	for _, f := range registry.ListFeatures() {
		entry := scaffoldFeatureEntry{feature: f}
		if missing[f.ID] {
			entry.compatible = true
		} else {
			entry.compatible = false
			entry.reason = "already present in repo"
		}
		s.entries = append(s.entries, entry)
	}
}

func (s *scaffoldFeaturePickStep) syncFeatures(state *wizard.WizardState) {
	var ids []string
	for _, e := range s.entries {
		if s.selected[e.feature.ID] && e.compatible {
			ids = append(ids, e.feature.ID)
		}
	}
	state.Features = ids
}

func (s *scaffoldFeaturePickStep) Update(msg tea.Msg, state *wizard.WizardState) (wizard.Step, tea.Cmd) {
	s.loadEntries(state)

	up := key.NewBinding(key.WithKeys("up", "k"))
	down := key.NewBinding(key.WithKeys("down", "j"))
	toggle := key.NewBinding(key.WithKeys(" "))
	enter := key.NewBinding(key.WithKeys("enter"))

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, up) && s.cursor > 0:
			s.cursor--
		case key.Matches(msg, down) && s.cursor < len(s.entries)-1:
			s.cursor++
		case key.Matches(msg, toggle):
			e := s.entries[s.cursor]
			if e.compatible {
				s.selected[e.feature.ID] = !s.selected[e.feature.ID]
				s.syncFeatures(state)
			}
		case key.Matches(msg, enter):
			s.syncFeatures(state)
			s.done = true
		}
	}
	return s, nil
}

func (s *scaffoldFeaturePickStep) Done() bool { return s.done }

func (s *scaffoldFeaturePickStep) selectedCount() int {
	n := 0
	for _, on := range s.selected {
		if on {
			n++
		}
	}
	return n
}

func (s *scaffoldFeaturePickStep) View(state *wizard.WizardState, width, height int) string {
	s.loadEntries(state)
	t := styles.DefaultTheme

	header := lipgloss.JoinHorizontal(lipgloss.Top,
		t.TitleStyle.Render("Add features"),
		lipgloss.NewStyle().Width(maxInt(1, width-30)).Align(lipgloss.Right).Render(
			styles.Badge(fmt.Sprintf("%d selected", s.selectedCount()), t.Primary),
		),
	)

	var b strings.Builder
	for i, e := range s.entries {
		check := "[ ]"
		if s.selected[e.feature.ID] && e.compatible {
			check = "[✓]"
		}
		prefix := "  "
		if i == s.cursor {
			prefix = "› "
		}
		line := prefix + check + " " + e.feature.Name
		if e.compatible {
			if i == s.cursor {
				b.WriteString(lipgloss.NewStyle().Foreground(t.Primary).Bold(true).Render(line))
			} else {
				b.WriteString(t.BodyStyle.Render(line))
			}
			b.WriteString("\n    " + t.MutedStyle.Render(e.feature.Description) + "\n\n")
		} else {
			b.WriteString(t.MutedStyle.Render(line+" — "+e.reason) + "\n\n")
		}
	}

	return lipgloss.NewStyle().Width(width).Height(height).Padding(2, 4).Render(
		header + "\n\n" + b.String() + t.MutedStyle.Render("space toggle · enter continue"),
	)
}

type scaffoldPreviewStep struct {
	files    []string
	contents map[string]string
	cursor   int
	focus    int
	done     bool
	err      error
}

func (s *scaffoldPreviewStep) Init() tea.Cmd {
	s.cursor = 0
	s.focus = 0
	s.done = false
	s.contents = nil
	s.files = nil
	s.err = nil
	return nil
}

func (s *scaffoldPreviewStep) ensureLoaded(state *wizard.WizardState) {
	if s.contents != nil {
		return
	}
	rendered, err := renderFeatureFiles(state)
	if err != nil {
		s.err = err
		return
	}
	delta := deltaFiles(state, rendered)
	s.contents = delta
	s.files = make([]string, 0, len(delta))
	for path := range delta {
		s.files = append(s.files, path)
	}
	sort.Strings(s.files)
}

func (s *scaffoldPreviewStep) Update(msg tea.Msg, state *wizard.WizardState) (wizard.Step, tea.Cmd) {
	s.ensureLoaded(state)
	tab := key.NewBinding(key.WithKeys("tab"))
	up := key.NewBinding(key.WithKeys("up", "k"))
	down := key.NewBinding(key.WithKeys("down", "j"))
	enter := key.NewBinding(key.WithKeys("enter"))

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, tab):
			s.focus = 1 - s.focus
		case key.Matches(msg, up) && s.focus == 0 && s.cursor > 0:
			s.cursor--
		case key.Matches(msg, down) && s.focus == 0 && s.cursor < len(s.files)-1:
			s.cursor++
		case key.Matches(msg, enter):
			s.done = true
		}
	}
	return s, nil
}

func (s *scaffoldPreviewStep) Done() bool { return s.done }

func (s *scaffoldPreviewStep) View(state *wizard.WizardState, width, height int) string {
	t := styles.DefaultTheme
	leftW := maxInt(24, width*35/100)
	rightW := width - leftW - 6

	if s.err != nil {
		return t.ErrorStyle.Render("preview error: " + s.err.Error())
	}
	if len(s.files) == 0 {
		return lipgloss.NewStyle().Width(width).Height(height).Padding(2, 4).Render(
			t.TitleStyle.Render("Preview changes") + "\n\n" + t.MutedStyle.Render("no new files to add"),
		)
	}

	var tree strings.Builder
	tree.WriteString(t.TitleStyle.Render("New files") + "\n\n")
	for i, path := range s.files {
		parts := strings.Split(path, "/")
		line := styles.FileTreeLine(parts[len(parts)-1], false, len(parts)-1, i == len(s.files)-1)
		if i == s.cursor && s.focus == 0 {
			line = lipgloss.NewStyle().Background(t.Highlight).Render(line)
		}
		tree.WriteString(line + "\n")
	}

	selected := s.files[s.cursor]
	rendered := formatPreviewContent(selected, s.contents[selected], rightW-2, height-6)
	border := t.Border
	if s.focus == 1 {
		border = t.Primary
	}
	rightPane := lipgloss.NewStyle().Width(rightW).Border(lipgloss.NormalBorder()).BorderForeground(border).Padding(1, 2).
		Render(t.TitleStyle.Render(selected) + "\n\n" + rendered)

	header := t.TitleStyle.Render("Preview changes") + "\n" + t.MutedStyle.Render("delta only · tab switch pane · enter continue")
	return lipgloss.NewStyle().Width(width).Height(height).Padding(1, 2).Render(
		header + "\n\n" + lipgloss.JoinHorizontal(lipgloss.Top,
			lipgloss.NewStyle().Width(leftW).Padding(1, 1).Render(tree.String()),
			rightPane,
		),
	)
}

type scaffoldConfirmStep struct {
	done bool
}

func (s *scaffoldConfirmStep) Init() tea.Cmd {
	s.done = false
	return nil
}

func (s *scaffoldConfirmStep) Update(msg tea.Msg, state *wizard.WizardState) (wizard.Step, tea.Cmd) {
	enter := key.NewBinding(key.WithKeys("enter"))
	if keyMsg, ok := msg.(tea.KeyMsg); ok && key.Matches(keyMsg, enter) {
		state.Confirmed = true
		s.done = true
	}
	return s, nil
}

func (s *scaffoldConfirmStep) Done() bool { return s.done }

func (s *scaffoldConfirmStep) View(state *wizard.WizardState, width, height int) string {
	t := styles.DefaultTheme

	rows := []string{
		fmt.Sprintf("  Repo       %s", state.RepoDir),
		fmt.Sprintf("  Module     %s", state.ModulePath),
		fmt.Sprintf("  Features   %s", featureNames(state.Features)),
		fmt.Sprintf("  Dry-run    %t", state.DryRun),
		fmt.Sprintf("  Force      %t", state.Force),
		"",
		"        [ Merge Features ]",
	}

	cardWidth := 60
	if width < cardWidth+8 {
		cardWidth = width - 8
	}
	box := renderForgeBox("Confirm scaffold", strings.Join(rows, "\n"), cardWidth, t)
	return lipgloss.NewStyle().Width(width).Height(height).Align(lipgloss.Center, lipgloss.Center).Render(box)
}
