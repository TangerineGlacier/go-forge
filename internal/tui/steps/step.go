package steps

import (
	"github.com/TangerineGlacier/go-forge/internal/tui/wizard"
)

// NewWelcome returns the welcome step.
func NewWelcome() wizard.Step { return &welcomeStep{} }

// NewProjectName returns the project name step.
func NewProjectName() wizard.Step { return &projectNameStep{} }

// NewBlueprintPick returns the blueprint picker step.
func NewBlueprintPick() wizard.Step { return &blueprintPickStep{} }

// NewFeaturePick returns the feature picker step.
func NewFeaturePick() wizard.Step { return &featurePickStep{} }

// NewPreview returns the preview step.
func NewPreview() wizard.Step { return &previewStep{} }

// NewConfirm returns the confirm step.
func NewConfirm() wizard.Step { return &confirmStep{} }

// NewProgress returns the progress step.
func NewProgress() wizard.Step { return &progressStep{} }

// ScaffoldAll returns the scaffold-into-existing-repo step sequence.
func ScaffoldAll() []wizard.Step {
	return []wizard.Step{
		&detectedProfileStep{},
		&scaffoldFeaturePickStep{},
		&scaffoldPreviewStep{},
		&scaffoldConfirmStep{},
		NewProgress(),
	}
}
