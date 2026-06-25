package steps

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/TangerineGlacier/go-forge/internal/git"
	"github.com/TangerineGlacier/go-forge/internal/scaffold"
	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type writeStartMsg struct{}
type writeBatchMsg struct {
	results []scaffold.FileResult
	err     error
}
type fileResultMsg struct {
	result scaffold.FileResult
}
type writeCompleteMsg struct {
	err error
}
type gitDoneMsg struct {
	err error
}

type progressStep struct {
	spinner      spinner.Model
	pending      []scaffold.FileResult
	lines        []string
	scrollOffset int
	running      bool
	complete     bool
	gitRunning   bool
	gitErr       error
	err          error
	started      bool
	written      int
}

func (s *progressStep) Init() tea.Cmd {
	s.spinner = spinner.New()
	s.spinner.Spinner = spinner.Dot
	s.running = true
	s.complete = false
	s.started = false
	s.pending = nil
	s.lines = nil
	s.scrollOffset = 0
	s.written = 0
	return tea.Batch(s.spinner.Tick, func() tea.Msg { return writeStartMsg{} })
}

func runWriteCmd(state *wizard.WizardState) tea.Cmd {
	return func() tea.Msg {
		rendered, err := renderFilesForState(state)
		if err != nil {
			return writeBatchMsg{err: err}
		}
		dir := projectDir(state)
		if state.Mode == wizard.ModeScaffold {
			results := scaffold.MergeProject(dir, rendered, scaffold.MergeOptions{
				Force:  state.Force,
				DryRun: state.DryRun,
			})
			return writeBatchMsg{results: results}
		}
		results := scaffold.WriteProject(dir, rendered, state.DryRun)
		return writeBatchMsg{results: results}
	}
}

func scheduleFileResults(results []scaffold.FileResult) tea.Cmd {
	if len(results) == 0 {
		return func() tea.Msg { return writeCompleteMsg{} }
	}
	cmds := make([]tea.Cmd, 0, len(results)+1)
	for i, r := range results {
		res := r
		delay := time.Duration(i) * 40 * time.Millisecond
		cmds = append(cmds, tea.Tick(delay, func(time.Time) tea.Msg {
			return fileResultMsg{result: res}
		}))
	}
	cmds = append(cmds, tea.Tick(time.Duration(len(results))*40*time.Millisecond+20*time.Millisecond, func(time.Time) tea.Msg {
		return writeCompleteMsg{}
	}))
	return tea.Batch(cmds...)
}

func runGitCmd(state *wizard.WizardState) tea.Cmd {
	return func() tea.Msg {
		dir := projectDir(state)
		if err := git.InitRepo(dir); err != nil {
			return gitDoneMsg{err: err}
		}
		msg := fmt.Sprintf("chore: initial commit for %s", state.ProjectName)
		if state.Mode == wizard.ModeScaffold {
			msg = fmt.Sprintf("chore: add features to %s with go-forge", filepath.Base(dir))
		}
		if err := git.InitialCommit(dir, msg); err != nil {
			return gitDoneMsg{err: err}
		}
		return gitDoneMsg{}
	}
}

func (s *progressStep) Update(msg tea.Msg, state *wizard.WizardState) (wizard.Step, tea.Cmd) {
	switch msg := msg.(type) {
	case writeStartMsg:
		if !s.started {
			s.started = true
			return s, runWriteCmd(state)
		}
	case writeBatchMsg:
		if msg.err != nil {
			s.running = false
			s.err = msg.err
			s.complete = true
			return s, nil
		}
		s.pending = msg.results
		return s, scheduleFileResults(msg.results)
	case fileResultMsg:
		s.lines = append(s.lines, formatResultLine(msg.result))
		if msg.result.Error == nil && !msg.result.Skipped {
			s.written++
		}
		visible := stateHeight(state)
		if len(s.lines) > visible {
			s.scrollOffset = len(s.lines) - visible
		}
	case writeCompleteMsg:
		s.running = false
		if state.GitInit && !state.DryRun && s.err == nil {
			s.gitRunning = true
			s.running = true
			return s, tea.Batch(s.spinner.Tick, runGitCmd(state))
		}
		s.complete = true
	case gitDoneMsg:
		s.gitRunning = false
		s.running = false
		s.gitErr = msg.err
		s.complete = true
		if msg.err != nil {
			s.lines = append(s.lines, lipgloss.NewStyle().Foreground(styles.DefaultTheme.Error).Render("✗ git: "+msg.err.Error()))
		} else {
			s.lines = append(s.lines, lipgloss.NewStyle().Foreground(styles.DefaultTheme.Success).Render("✓ git repository initialized"))
		}
	case spinner.TickMsg:
		if s.running {
			var cmd tea.Cmd
			s.spinner, cmd = s.spinner.Update(msg)
			return s, cmd
		}
	}

	if s.complete {
		if _, ok := msg.(tea.KeyMsg); ok {
			return s, tea.Quit
		}
	}

	return s, nil
}

func stateHeight(state *wizard.WizardState) int {
	return 12
}

func formatResultLine(r scaffold.FileResult) string {
	t := styles.DefaultTheme
	rel := r.DstPath
	if rel == "" {
		rel = filepath.Base(r.DstPath)
	}
	switch {
	case r.Error != nil:
		reason := r.Error.Error()
		if strings.Contains(strings.ToLower(reason), "exist") {
			return lipgloss.NewStyle().Foreground(t.Warning).Render(fmt.Sprintf("✗  %s  (already exists)", rel))
		}
		return lipgloss.NewStyle().Foreground(t.Error).Render("✗  " + rel + "  (" + reason + ")")
	case r.Skipped:
		return lipgloss.NewStyle().Foreground(t.Warning).Render("○  " + rel + "  (skipped)")
	default:
		return lipgloss.NewStyle().Foreground(t.Success).Render("✓  " + rel)
	}
}

func (s *progressStep) Done() bool { return false }

func (s *progressStep) View(state *wizard.WizardState, width, height int) string {
	t := styles.DefaultTheme
	var b strings.Builder

	if s.running {
		status := "forging project..."
		if s.gitRunning {
			status = "initializing git repository..."
		}
		b.WriteString(s.spinner.View() + " " + t.MutedStyle.Render(status))
		b.WriteString("\n\n")
	}

	visible := height - 10
	if visible < 3 {
		visible = 3
	}
	start := s.scrollOffset
	if start > len(s.lines) {
		start = 0
	}
	end := start + visible
	if end > len(s.lines) {
		end = len(s.lines)
	}
	for _, line := range s.lines[start:end] {
		b.WriteString(line)
		b.WriteString("\n")
	}

	if s.err != nil {
		b.WriteString("\n")
		b.WriteString(t.ErrorStyle.Render("error: " + s.err.Error()))
	}

	if s.complete && s.err == nil && s.gitErr == nil {
		b.WriteString("\n")
		box := renderSuccessBox(state, s.written, width, t)
		b.WriteString(box)
	}

	return lipgloss.NewStyle().Width(width).Height(height).Padding(2, 4).Render(b.String())
}

func renderSuccessBox(state *wizard.WizardState, written, width int, t styles.Theme) string {
	cardW := 50
	if width < cardW+8 {
		cardW = width - 8
	}
	if cardW < 36 {
		cardW = 36
	}

	var nextSteps string
	if state.Mode == wizard.ModeScaffold {
		nextSteps = fmt.Sprintf("  cd %s\n  go mod tidy", state.RepoDir)
	} else {
		nextSteps = fmt.Sprintf("  cd %s\n  go mod tidy\n  go run .", state.ProjectName)
	}

	content := strings.Join([]string{
		"",
		fmt.Sprintf("  ✓  %d files written", written),
		"",
		"  Get started:",
		nextSteps,
		"",
		"  Press any key to exit",
	}, "\n")

	return renderForgeBox("Project created", content, cardW, t)
}
