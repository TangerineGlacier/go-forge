package tui

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/TangerineGlacier/go-forge/internal/git"
	"github.com/TangerineGlacier/go-forge/internal/registry"
	"github.com/TangerineGlacier/go-forge/internal/scaffold"
	"github.com/TangerineGlacier/go-forge/internal/tui/steps"
	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Options configures the create wizard.
type Options struct {
	Output  string
	DryRun  bool
	NoColor bool
	GitInit bool
}

// RootModel orchestrates the wizard steps.
type RootModel struct {
	steps   []wizard.Step
	current int
	state   *wizard.WizardState
	width   int
	height  int
	keys    GlobalKeyMap
}

// NewRootModel creates a wizard with the given step sequence.
func NewRootModel(stepList []wizard.Step, state *wizard.WizardState) *RootModel {
	if state.Variables == nil {
		state.Variables = make(map[string]string)
	}
	if state.OutputDir == "" {
		state.OutputDir = "."
	}
	if state.Mode == "" {
		state.Mode = wizard.ModeCreate
	}

	return &RootModel{
		steps:   stepList,
		state:   state,
		width:   80,
		height:  24,
		keys:    DefaultKeys,
		current: 0,
	}
}

// NewScaffoldRootModel creates a wizard for scaffolding into an existing repo.
func NewScaffoldRootModel(state *wizard.WizardState) *RootModel {
	state.Mode = wizard.ModeScaffold
	return NewRootModel(steps.ScaffoldAll(), state)
}

func (m *RootModel) Init() tea.Cmd {
	if len(m.steps) == 0 {
		return nil
	}
	return m.steps[m.current].Init()
}

func (m *RootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, m.keys.Quit) {
			return m, tea.Quit
		}
		if key.Matches(msg, m.keys.Back) && m.current > 0 {
			m.current--
			return m, m.steps[m.current].Init()
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	if len(m.steps) == 0 {
		return m, nil
	}

	step := m.steps[m.current]
	newStep, cmd := step.Update(msg, m.state)
	m.steps[m.current] = newStep

	if newStep.Done() {
		if m.current < len(m.steps)-1 {
			m.current++
			nextInit := m.steps[m.current].Init()
			if cmd != nil {
				return m, tea.Batch(cmd, nextInit)
			}
			return m, nextInit
		}
		return m, tea.Quit
	}

	return m, cmd
}

func (m *RootModel) View() string {
	t := styles.DefaultTheme
	if len(m.steps) == 0 {
		return ""
	}

	topBar := lipgloss.NewStyle().Width(m.width).Padding(0, 2).Render(
		lipgloss.JoinHorizontal(lipgloss.Top,
			lipgloss.NewStyle().Foreground(t.Primary).Bold(true).Render("go-forge"),
			lipgloss.NewStyle().Width(max(1, m.width-20)).Align(lipgloss.Right).
				Foreground(t.Primary).Render(fmt.Sprintf("%d / %d", m.current+1, len(m.steps))),
		),
	)

	contentH := m.height - 4
	if contentH < 1 {
		contentH = 1
	}
	middle := m.steps[m.current].View(m.state, m.width, contentH)

	bottomBar := lipgloss.NewStyle().
		Width(m.width).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(t.Border).
		Padding(0, 2).
		Render(t.MutedStyle.Render("↑↓ navigate · enter confirm · esc back · ctrl+c quit"))

	return lipgloss.JoinVertical(lipgloss.Left, topBar, middle, bottomBar)
}

// ScaffoldOptions configures the scaffold wizard.
type ScaffoldOptions struct {
	RepoDir string
	Profile scaffold.RepoProfile
	DryRun  bool
	Force   bool
	NoColor bool
	GitInit bool
}

// RunScaffold launches the interactive scaffold wizard.
func RunScaffold(opts ScaffoldOptions) (err error) {
	defer recoverTUI(&err)
	styles.SetNoColor(opts.NoColor)
	profile := opts.Profile
	state := &wizard.WizardState{
		RepoDir:     opts.RepoDir,
		OutputDir:   opts.RepoDir,
		ModulePath:  profile.ModulePath,
		ProjectName: filepath.Base(opts.RepoDir),
		Profile:     &profile,
		DryRun:      opts.DryRun,
		Force:       opts.Force,
		GitInit:     opts.GitInit,
		Mode:        wizard.ModeScaffold,
		Variables:   make(map[string]string),
	}
	m := NewScaffoldRootModel(state)
	_, err = tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	return wrapTUI(err)
}

// RunNonInteractive scaffolds a project from CLI flags.
func RunNonInteractive(name, blueprintID, module string, features []string, output string, dryRun, gitInit bool) error {
	bp, err := registry.Get(blueprintID)
	if err != nil {
		return fmt.Errorf("go-forge: blueprint: %w", err)
	}

	data := scaffold.BuildData(bp, name, module, features, nil)
	rendered, err := scaffold.RenderBlueprintFiles(bp, data)
	if err != nil {
		return fmt.Errorf("go-forge: render: %w", err)
	}
	for _, id := range features {
		feat, err := registry.GetFeature(id)
		if err != nil {
			return fmt.Errorf("go-forge: feature: %w", err)
		}
		files, err := scaffold.RenderBlueprintFiles(registry.Blueprint(feat), data)
		if err != nil {
			return fmt.Errorf("go-forge: render: %w", err)
		}
		for dst, content := range files {
			rendered[dst] = content
		}
	}

	projectDir := filepath.Join(output, name)
	results := scaffold.WriteProject(projectDir, rendered, dryRun)
	scaffold.PrintResults(results)

	for _, r := range results {
		if r.Error != nil {
			return fmt.Errorf("go-forge: write file: %w", r.Error)
		}
	}

	if gitInit && !dryRun {
		if err := git.InitRepo(projectDir); err != nil {
			return fmt.Errorf("go-forge: git: %w", err)
		}
		if err := git.InitialCommit(projectDir, fmt.Sprintf("chore: initial commit for %s", name)); err != nil {
			return fmt.Errorf("go-forge: git: %w", err)
		}
	}
	return nil
}

// ValidateOutputWritable ensures the output directory exists and is writable.
func ValidateOutputWritable(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("go-forge: output directory: %w", err)
	}
	info, err := os.Stat(abs)
	if os.IsNotExist(err) {
		if err := os.MkdirAll(abs, 0o755); err != nil {
			return fmt.Errorf("go-forge: create output directory: %w", err)
		}
		info, err = os.Stat(abs)
	}
	if err != nil {
		return fmt.Errorf("go-forge: output directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("go-forge: output directory: %s is not a directory", abs)
	}
	f, err := os.CreateTemp(abs, ".go-forge-write-*")
	if err != nil {
		return fmt.Errorf("go-forge: output directory not writable: %w", err)
	}
	_ = f.Close()
	_ = os.Remove(f.Name())
	return nil
}

func recoverTUI(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("go-forge: tui: %v", r)
	}
}

func wrapTUI(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("go-forge: tui: %w", err)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
