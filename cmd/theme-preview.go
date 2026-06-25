package cmd

import (
	"fmt"

	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/spf13/cobra"
)

var themePreviewCmd = &cobra.Command{
	Use:    "_theme",
	Hidden: true,
	Short:  "Preview TUI theme components",
	RunE: func(cmd *cobra.Command, args []string) error {
		styles.SetNoColor(noColor)
		fmt.Print(styles.Preview())
		return nil
	},
}

func init() {
	rootCmd.AddCommand(themePreviewCmd)
}
