package cmd

import (
	"github.com/TangerineGlacier/go-forge/internal/tui"
	"github.com/TangerineGlacier/go-forge/internal/tui/steps"
	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var (
	createName      string
	createBlueprint string
	createModule    string
	createFeatures  []string
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new project",
	RunE:  runCreate,
}

func runCreate(cmd *cobra.Command, args []string) error {
	if createName == "" && createBlueprint == "" {
		if err := validateOutputDir(output); err != nil {
			return err
		}
		if err := tui.ValidateOutputWritable(output); err != nil {
			return err
		}
		styles.SetNoColor(noColor)

		state := &wizard.WizardState{
			OutputDir: output,
			DryRun:    dryRun,
			GitInit:   gitInit,
			Mode:      wizard.ModeCreate,
			Variables: make(map[string]string),
		}

		wizardSteps := []tui.Step{
			steps.NewWelcome(),
			steps.NewProjectName(),
			steps.NewBlueprintPick(),
			steps.NewFeaturePick(),
			steps.NewPreview(),
			steps.NewConfirm(),
			steps.NewProgress(),
		}

		m := tui.NewRootModel(wizardSteps, state)
		p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
		if _, err := p.Run(); err != nil {
			return wrap("tui", err)
		}
		return nil
	}

	if createName == "" || createBlueprint == "" || createModule == "" {
		return wrapMsg("create", "--name, --blueprint, and --module are required for non-interactive mode")
	}

	if err := validateOutputDir(output); err != nil {
		return err
	}
	return tui.RunNonInteractive(createName, createBlueprint, createModule, createFeatures, output, dryRun, gitInit)
}

func init() {
	rootCmd.AddCommand(createCmd)

	createCmd.Flags().StringVar(&createName, "name", "", "project name")
	createCmd.Flags().StringVar(&createBlueprint, "blueprint", "", "blueprint id")
	createCmd.Flags().StringVar(&createModule, "module", "", "Go module path")
	createCmd.Flags().StringSliceVar(&createFeatures, "features", nil, "feature add-ons to include")
}
