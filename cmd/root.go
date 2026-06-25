package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	dryRun  bool
	verbose bool
	noColor bool
	output  string
	gitInit bool
)

var rootCmd = &cobra.Command{
	Use:   "go-forge",
	Short: "Scaffold Go projects",
	SilenceUsage: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "print actions without executing")
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "enable verbose output")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "disable color output")
	rootCmd.PersistentFlags().StringVar(&output, "output", ".", "output directory")
	rootCmd.PersistentFlags().BoolVar(&gitInit, "git", false, "initialize git repository after scaffolding")
}
