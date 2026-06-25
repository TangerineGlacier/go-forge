package wizard

import (
	"github.com/TangerineGlacier/go-forge/internal/registry"
	"github.com/TangerineGlacier/go-forge/internal/scaffold"
)

const Version = "0.1.0"

const (
	ModeCreate   = "create"
	ModeScaffold = "scaffold"
)

// WizardState holds shared wizard data across steps.
type WizardState struct {
	ProjectName string
	ModulePath  string
	OutputDir   string
	Blueprint   *registry.Blueprint
	Features    []string
	Variables   map[string]string
	DryRun      bool

	// Extended fields for scaffold flow and git.
	RepoDir   string
	Profile   *scaffold.RepoProfile
	Force     bool
	GitInit   bool
	Mode      string
	Confirmed bool
}
