package scaffold

import (
	"fmt"

	"github.com/TangerineGlacier/go-forge/internal/registry"
)

// RenderFeatures renders templates for the given feature IDs.
func RenderFeatures(modulePath, projectName string, featureIDs []string, extraVars map[string]string) (map[string]string, error) {
	dummy := registry.Blueprint{}
	data := BuildData(dummy, projectName, modulePath, featureIDs, extraVars)
	rendered := make(map[string]string)

	for _, id := range featureIDs {
		feat, err := registry.GetFeature(id)
		if err != nil {
			return nil, fmt.Errorf("feature %s: %w", id, err)
		}
		ft := registry.Blueprint(feat)
		files, err := RenderBlueprintFiles(ft, data)
		if err != nil {
			return nil, err
		}
		for dst, content := range files {
			rendered[dst] = content
		}
	}

	return rendered, nil
}

// MergeFeatures renders and merges feature templates into dir.
func MergeFeatures(dir, modulePath, projectName string, featureIDs []string, opts MergeOptions) ([]FileResult, error) {
	files, err := RenderFeatures(modulePath, projectName, featureIDs, nil)
	if err != nil {
		return nil, err
	}
	results := MergeProject(dir, files, opts)
	return results, nil
}
