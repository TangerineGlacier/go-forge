package steps

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/TangerineGlacier/go-forge/internal/registry"
	"github.com/TangerineGlacier/go-forge/internal/scaffold"
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
	tea "github.com/charmbracelet/bubbletea"
)

const defaultGitHubUser = "user"

func suggestModulePath(name string) string {
	if name == "" {
		return "github.com/" + defaultGitHubUser + "/"
	}
	return "github.com/" + defaultGitHubUser + "/" + strings.ToLower(name)
}

func projectDir(state *wizard.WizardState) string {
	if state.Mode == wizard.ModeScaffold {
		return state.RepoDir
	}
	return filepath.Join(state.OutputDir, state.ProjectName)
}

func outputDisplay(state *wizard.WizardState) string {
	if state.Mode == wizard.ModeScaffold {
		return state.RepoDir
	}
	return "./" + state.ProjectName
}

func featureNames(ids []string) string {
	if len(ids) == 0 {
		return "none"
	}
	var names []string
	for _, id := range ids {
		f, err := registry.GetFeature(id)
		if err != nil {
			names = append(names, id)
			continue
		}
		names = append(names, f.Name)
	}
	return strings.Join(names, ", ")
}

func renderFeatureFiles(state *wizard.WizardState) (map[string]string, error) {
	if len(state.Features) == 0 {
		return map[string]string{}, nil
	}
	return scaffold.RenderFeatures(
		state.ModulePath,
		state.ProjectName,
		state.Features,
		state.Variables,
	)
}

func renderFilesForState(state *wizard.WizardState) (map[string]string, error) {
	if state.Mode == wizard.ModeScaffold {
		return renderFeatureFiles(state)
	}
	if state.Blueprint == nil {
		return nil, nil
	}
	bp := *state.Blueprint
	data := scaffold.BuildData(bp, state.ProjectName, state.ModulePath, state.Features, state.Variables)
	rendered, err := scaffold.RenderBlueprintFiles(bp, data)
	if err != nil {
		return nil, err
	}
	for _, id := range state.Features {
		feat, err := registry.GetFeature(id)
		if err != nil {
			return nil, err
		}
		files, err := scaffold.RenderBlueprintFiles(registry.Blueprint(feat), data)
		if err != nil {
			return nil, err
		}
		for dst, content := range files {
			rendered[dst] = content
		}
	}
	return rendered, nil
}

func renderProjectFiles(state *wizard.WizardState) (map[string]string, error) {
	return renderFilesForState(state)
}

func deltaFiles(state *wizard.WizardState, rendered map[string]string) map[string]string {
	dir := projectDir(state)
	delta := make(map[string]string)
	for dst, content := range rendered {
		full := filepath.Join(dir, dst)
		if _, err := os.Stat(full); os.IsNotExist(err) || state.Force {
			delta[dst] = content
		}
	}
	return delta
}

func tickEvery() tea.Cmd {
	return tea.Tick(40*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{} })
}

func blinkEvery() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(time.Time) tea.Msg { return blinkTickMsg{} })
}

type tickMsg struct{}
type blinkTickMsg struct{}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
