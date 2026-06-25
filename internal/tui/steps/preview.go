package steps

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/glamour"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type previewLoadedMsg struct {
	files    []string
	contents map[string]string
	err      error
}

type previewStep struct {
	files        []string
	contents     map[string]string
	cursor       int
	focus        int
	scrollOffset int
	done         bool
	err          error
	loading      bool
}

func (s *previewStep) Init() tea.Cmd {
	s.cursor = 0
	s.focus = 0
	s.scrollOffset = 0
	s.done = false
	s.err = nil
	s.files = nil
	s.contents = nil
	s.loading = true
	return s.loadPreview()
}

func (s *previewStep) loadPreview() tea.Cmd {
	return func() tea.Msg {
		return previewLoadedMsg{}
	}
}

func (s *previewStep) ensureLoaded(state *wizard.WizardState) {
	if s.contents != nil || s.err != nil {
		return
	}
	rendered, err := renderProjectFiles(state)
	if err != nil {
		s.err = err
		s.loading = false
		return
	}
	s.contents = rendered
	s.files = make([]string, 0, len(rendered))
	for path := range rendered {
		s.files = append(s.files, path)
	}
	sort.Strings(s.files)
	s.loading = false
}

func (s *previewStep) Update(msg tea.Msg, state *wizard.WizardState) (wizard.Step, tea.Cmd) {
	switch msg.(type) {
	case previewLoadedMsg:
		s.ensureLoaded(state)
	}

	tab := key.NewBinding(key.WithKeys("tab"))
	up := key.NewBinding(key.WithKeys("up", "k"))
	down := key.NewBinding(key.WithKeys("down", "j"))
	enter := key.NewBinding(key.WithKeys("enter"))

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, tab):
			s.focus = 1 - s.focus
			s.scrollOffset = 0
		case key.Matches(msg, up):
			if s.focus == 0 && s.cursor > 0 {
				s.cursor--
				s.scrollOffset = 0
			} else if s.focus == 1 && s.scrollOffset > 0 {
				s.scrollOffset--
			}
		case key.Matches(msg, down):
			if s.focus == 0 && s.cursor < len(s.files)-1 {
				s.cursor++
				s.scrollOffset = 0
			} else if s.focus == 1 {
				s.scrollOffset++
			}
		case key.Matches(msg, enter):
			s.done = true
		}
	}

	return s, nil
}

func (s *previewStep) Done() bool { return s.done }

func (s *previewStep) View(state *wizard.WizardState, width, height int) string {
	t := styles.DefaultTheme
	leftW := maxInt(24, width*35/100)
	rightW := width - leftW - 6
	contentH := height - 4
	if contentH < 4 {
		contentH = 4
	}

	if s.loading {
		return lipgloss.NewStyle().Width(width).Height(height).Padding(2, 4).
			Render(t.MutedStyle.Render("Rendering preview..."))
	}
	if s.err != nil {
		return t.ErrorStyle.Render("preview error: " + s.err.Error())
	}
	if len(s.files) == 0 {
		return t.MutedStyle.Render("no files to preview")
	}

	var tree strings.Builder
	tree.WriteString(t.TitleStyle.Render("Files") + "\n\n")
	for i, path := range s.files {
		parts := strings.Split(path, "/")
		name := parts[len(parts)-1]
		depth := len(parts) - 1
		last := i == len(s.files)-1
		line := styles.FileTreeLine(name, false, depth, last)
		if i == s.cursor && s.focus == 0 {
			line = lipgloss.NewStyle().Background(t.Highlight).Render(line)
		}
		tree.WriteString(line + "\n")
	}

	selected := s.files[s.cursor]
	content := s.contents[selected]
	plainLines := strings.Split(content, "\n")
	rendered := formatPreviewContent(selected, content, rightW-2, contentH)
	if s.focus == 1 {
		rendered = scrollContent(rendered, plainLines, s.scrollOffset, contentH)
	}

	lang := languageLabel(selected)
	headerRight := lipgloss.JoinHorizontal(lipgloss.Top,
		t.TitleStyle.Render(filepath.Base(selected)),
		"  ",
		styles.Badge(lang, t.Primary),
	)

	border := t.Border
	if s.focus == 1 {
		border = t.Primary
	}
	rightPane := lipgloss.NewStyle().
		Width(rightW).
		Height(contentH).
		Border(lipgloss.NormalBorder()).
		BorderForeground(border).
		Padding(1, 2).
		Render(headerRight + "\n\n" + rendered)

	leftPane := lipgloss.NewStyle().Width(leftW).Height(contentH).Padding(1, 1).Render(tree.String())
	hint := t.MutedStyle.Render("tab switch pane · ↑↓ scroll/navigate · enter next")
	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, rightPane)
	return lipgloss.NewStyle().Width(width).Height(height).Padding(1, 2).Render(
		t.TitleStyle.Render("Preview") + "\n" + hint + "\n\n" + body,
	)
}

func formatPreviewContent(path, content string, width, maxHeight int) string {
	t := styles.DefaultTheme
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".md" {
		r, err := glamour.NewTermRenderer(
			glamour.WithStandardStyle("dark"),
			glamour.WithWordWrap(width),
		)
		if err == nil {
			out, err := r.Render(content)
			if err == nil {
				return out
			}
		}
	}
	lines := strings.Split(content, "\n")
	if len(lines) > maxHeight {
		lines = lines[:maxHeight]
	}
	return lipgloss.NewStyle().Foreground(t.TextPrimary).Render(strings.Join(lines, "\n"))
}

func scrollContent(rendered string, plainLines []string, offset, maxHeight int) string {
	if offset >= len(plainLines) {
		offset = len(plainLines) - 1
	}
	if offset < 0 {
		offset = 0
	}
	end := offset + maxHeight
	if end > len(plainLines) {
		end = len(plainLines)
	}
	return strings.Join(plainLines[offset:end], "\n")
}

func languageLabel(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go":
		return "Go"
	case ".md":
		return "Markdown"
	case ".yml", ".yaml":
		return "YAML"
	case ".json":
		return "JSON"
	case ".html", ".htm":
		return "HTML"
	case ".css":
		return "CSS"
	case ".tsx", ".jsx":
		return "TSX"
	case ".ts":
		return "TypeScript"
	case ".js":
		return "JavaScript"
	case ".toml":
		return "TOML"
	case ".mod":
		return "Go Mod"
	default:
		return "Text"
	}
}
