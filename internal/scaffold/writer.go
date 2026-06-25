package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// FileResult describes the outcome of writing a single scaffolded file.
type FileResult struct {
	DstPath string
	Content string
	Skipped bool
	Error   error
}

// WriteProject writes rendered files under outputDir.
func WriteProject(outputDir string, files map[string]string, dryRun bool) []FileResult {
	paths := make([]string, 0, len(files))
	for dst := range files {
		paths = append(paths, dst)
	}
	sort.Strings(paths)

	results := make([]FileResult, 0, len(paths))
	for _, dst := range paths {
		content := files[dst]
		fullPath := filepath.Join(outputDir, dst)
		result := FileResult{
			DstPath: fullPath,
			Content: content,
		}

		if _, err := os.Stat(fullPath); err == nil {
			result.Skipped = true
			results = append(results, result)
			continue
		}

		if dryRun {
			results = append(results, result)
			continue
		}

		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			result.Error = err
			results = append(results, result)
			continue
		}

		if err := os.WriteFile(fullPath, []byte(content), 0o644); err != nil {
			result.Error = err
		}
		results = append(results, result)
	}

	return results
}

// PrintResults prints a summary line per file.
func PrintResults(results []FileResult) {
	for _, r := range results {
		switch {
		case r.Error != nil:
			fmt.Printf("✗ %s (%v)\n", r.DstPath, r.Error)
		case r.Skipped:
			fmt.Printf("○ %s (skipped, already exists)\n", r.DstPath)
		default:
			fmt.Printf("✓ %s\n", r.DstPath)
		}
	}
}
