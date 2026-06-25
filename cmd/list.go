package cmd

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/TangerineGlacier/go-forge/internal/registry"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var (
	listFeatures bool
	listJSON     bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available blueprints or features",
	RunE:  runList,
}

type blueprintRow struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Category string   `json:"category"`
	Tags     []string `json:"tags"`
}

type featureRow struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	CompatibleWith  []string `json:"compatible_with"`
}

func runList(cmd *cobra.Command, args []string) error {
	if listFeatures {
		return runListFeatures()
	}
	return runListBlueprints()
}

func runListBlueprints() error {
	bps := registry.List()
	sort.Slice(bps, func(i, j int) bool {
		if bps[i].Category != bps[j].Category {
			return bps[i].Category < bps[j].Category
		}
		return bps[i].Name < bps[j].Name
	})

	rows := make([]blueprintRow, len(bps))
	for i, bp := range bps {
		rows[i] = blueprintRow{
			ID:       bp.ID,
			Name:     bp.Name,
			Category: bp.Category,
			Tags:     bp.Tags,
		}
	}

	if listJSON {
		out, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			return wrap("encode json", err)
		}
		fmt.Println(string(out))
		return nil
	}

	printTable(
		[]string{"ID", "Name", "Category", "Tags"},
		func(i int) []string {
			return []string{
				rows[i].ID,
				rows[i].Name,
				rows[i].Category,
				strings.Join(rows[i].Tags, ", "),
			}
		},
		len(rows),
	)
	return nil
}

func runListFeatures() error {
	feats := registry.ListFeatures()
	rows := make([]featureRow, len(feats))
	for i, f := range feats {
		rows[i] = featureRow{
			ID:             f.ID,
			Name:           f.Name,
			CompatibleWith: compatibleBlueprints(f.ID),
		}
	}

	if listJSON {
		out, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			return wrap("encode json", err)
		}
		fmt.Println(string(out))
		return nil
	}

	printTable(
		[]string{"ID", "Name", "Compatible With"},
		func(i int) []string {
			compat := rows[i].CompatibleWith
			if len(compat) == 0 {
				compat = []string{"—"}
			}
			return []string{
				rows[i].ID,
				rows[i].Name,
				strings.Join(compat, ", "),
			}
		},
		len(rows),
	)
	return nil
}

func compatibleBlueprints(featureID string) []string {
	var ids []string
	for _, bp := range registry.List() {
		for _, id := range bp.CompatibleFeatures {
			if id == featureID {
				ids = append(ids, bp.ID)
				break
			}
		}
	}
	sort.Strings(ids)
	return ids
}

func printTable(headers []string, rowFn func(int) []string, n int) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	rows := make([][]string, n)
	for i := 0; i < n; i++ {
		rows[i] = rowFn(i)
		for j, cell := range rows[i] {
			if lipgloss.Width(cell) > widths[j] {
				widths[j] = lipgloss.Width(cell)
			}
		}
	}

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#58a6ff"))
	sep := strings.Repeat("─", sum(widths)+2*len(widths))

	var b strings.Builder
	b.WriteString(headerStyle.Render(formatRow(headers, widths)))
	b.WriteString("\n")
	b.WriteString(sep)
	b.WriteString("\n")
	for _, row := range rows {
		b.WriteString(formatRow(row, widths))
		b.WriteString("\n")
	}
	fmt.Print(b.String())
}

func formatRow(cells []string, widths []int) string {
	parts := make([]string, len(cells))
	for i, cell := range cells {
		pad := widths[i] - lipgloss.Width(cell)
		if pad < 0 {
			pad = 0
		}
		parts[i] = cell + strings.Repeat(" ", pad)
	}
	return strings.Join(parts, "  ")
}

func sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().BoolVar(&listFeatures, "features", false, "list feature add-ons instead of blueprints")
	listCmd.Flags().BoolVar(&listJSON, "json", false, "output JSON")
}
