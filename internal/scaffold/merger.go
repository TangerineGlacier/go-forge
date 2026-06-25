package scaffold

import (
	"os"
	"path/filepath"
	"sort"
)

// MergeOptions configures merge behavior.
type MergeOptions struct {
	Force  bool
	DryRun bool
}

// MergeProject writes files into an existing repository, respecting Force and DryRun.
func MergeProject(outputDir string, files map[string]string, opts MergeOptions) []FileResult {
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

		_, err := os.Stat(fullPath)
		exists := err == nil

		if exists && !opts.Force {
			result.Skipped = true
			results = append(results, result)
			continue
		}

		if opts.DryRun {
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
