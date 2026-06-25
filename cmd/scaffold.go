package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/TangerineGlacier/go-forge/internal/git"
	"github.com/TangerineGlacier/go-forge/internal/registry"
	"github.com/TangerineGlacier/go-forge/internal/scaffold"
	"github.com/TangerineGlacier/go-forge/internal/tui"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var (
	scaffoldBlueprint string
	scaffoldFeatures  []string
	scaffoldForce     bool
)

var scaffoldCmd = &cobra.Command{
	Use:   "scaffold [path]",
	Short: "Scaffold features into a project",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runScaffold,
}

func runScaffold(cmd *cobra.Command, args []string) error {
	path := "."
	if len(args) > 0 {
		path = args[0]
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return wrap("resolve path", err)
	}

	var profile scaffold.RepoProfile
	if scaffoldBlueprint != "" {
		if _, err := registry.Get(scaffoldBlueprint); err != nil {
			return wrap("blueprint", err)
		}
		profile, err = scaffold.DetectRepo(absPath)
		if err != nil {
			return wrap("detect repo", err)
		}
		profile.DetectedFramework = scaffold.FrameworkFromBlueprint(scaffoldBlueprint)
	} else {
		profile, err = scaffold.DetectRepo(absPath)
		if err != nil {
			return wrap("detect repo", err)
		}
	}

	scaffold.PrintProfile(profile)

	if len(scaffoldFeatures) > 0 {
		return runScaffoldNonInteractive(absPath, profile, scaffoldFeatures)
	}

	if isInteractiveTerminal() {
		return tui.RunScaffold(tui.ScaffoldOptions{
			RepoDir: absPath,
			Profile: profile,
			DryRun:  dryRun,
			Force:   scaffoldForce,
			NoColor: noColor,
			GitInit: gitInit,
		})
	}

	return wrapMsg("scaffold", "non-interactive terminal: specify --feature flags to merge")
}

func runScaffoldNonInteractive(dir string, profile scaffold.RepoProfile, features []string) error {
	if profile.ModulePath == "" {
		return wrapMsg("scaffold", fmt.Sprintf("no module path found in %s/go.mod", dir))
	}
	projectName := filepath.Base(dir)
	results, err := scaffold.MergeFeatures(dir, profile.ModulePath, projectName, features, scaffold.MergeOptions{
		Force:  scaffoldForce,
		DryRun: dryRun,
	})
	if err != nil {
		return wrap("merge features", err)
	}
	scaffold.PrintResults(results)
	for _, r := range results {
		if r.Error != nil {
			return wrap("write file", r.Error)
		}
	}
	if gitInit && !dryRun {
		if err := runGitInit(dir, projectName); err != nil {
			return wrap("git", err)
		}
	}
	return nil
}

func isInteractiveTerminal() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

func runGitInit(dir, projectName string) error {
	if err := git.InitRepo(dir); err != nil {
		return err
	}
	return git.InitialCommit(dir, fmt.Sprintf("chore: scaffold %s with go-forge", projectName))
}

func init() {
	rootCmd.AddCommand(scaffoldCmd)

	scaffoldCmd.Flags().StringVar(&scaffoldBlueprint, "blueprint", "", "blueprint id (skips framework detection)")
	scaffoldCmd.Flags().StringSliceVar(&scaffoldFeatures, "feature", nil, "feature add-ons to merge")
	scaffoldCmd.Flags().BoolVar(&scaffoldForce, "force", false, "overwrite existing files")
}
