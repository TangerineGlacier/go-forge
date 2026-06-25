package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/TangerineGlacier/go-forge/internal/registry"
	"github.com/TangerineGlacier/go-forge/internal/scaffold"
	"github.com/TangerineGlacier/go-forge/internal/tui/styles"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

const (
	previewProject = "example-project"
	previewModule  = "github.com/TangerineGlacier/example-project"
)

var previewFull bool

var previewCmd = &cobra.Command{
	Use:   "preview <blueprint-id>",
	Short: "Preview rendered blueprint files",
	Args:  cobra.ExactArgs(1),
	RunE:  runPreview,
}

func runPreview(cmd *cobra.Command, args []string) error {
	bp, err := registry.Get(args[0])
	if err != nil {
		return wrap("blueprint", err)
	}

	data := scaffold.BuildData(bp, previewProject, previewModule, nil, nil)
	files, err := scaffold.RenderBlueprintFiles(bp, data)
	if err != nil {
		return wrap("render", err)
	}

	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	t := styles.DefaultTheme
	fmt.Println(t.TitleStyle.Render(bp.Name))
	fmt.Println(t.MutedStyle.Render(fmt.Sprintf("blueprint: %s · %d files", bp.ID, len(paths))))
	fmt.Println()

	for _, path := range paths {
		content := files[path]
		fmt.Println(styles.FileTreeLine(path, false, 0, false))
		printFileContent(content, previewFull)
		fmt.Println()
	}

	return nil
}

func printFileContent(content string, full bool) {
	t := styles.DefaultTheme
	lines := strings.Split(content, "\n")
	limit := 5
	if full {
		limit = len(lines)
	}
	if limit > len(lines) {
		limit = len(lines)
	}

	var b strings.Builder
	for i := 0; i < limit; i++ {
		b.WriteString("    ")
		b.WriteString(lipgloss.NewStyle().Foreground(t.TextFaint).Render(lines[i]))
		b.WriteString("\n")
	}
	if !full && len(lines) > 5 {
		b.WriteString(t.MutedStyle.Render(fmt.Sprintf("    … (%d more lines)", len(lines)-5)))
		b.WriteString("\n")
	}
	fmt.Print(b.String())
}

func init() {
	rootCmd.AddCommand(previewCmd)
	previewCmd.Flags().BoolVar(&previewFull, "full", false, "print complete file contents")
}
