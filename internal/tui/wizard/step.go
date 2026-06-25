package wizard

import tea "github.com/charmbracelet/bubbletea"

// Step is a single wizard screen.
type Step interface {
	Init() tea.Cmd
	Update(msg tea.Msg, state *WizardState) (Step, tea.Cmd)
	View(state *WizardState, width, height int) string
	Done() bool
}
