package registry

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	ErrNotFound = errors.New("blueprint not found")

	baseBlueprints = map[string]Blueprint{}
	features   = map[string]Feature{}
)

func init() {
	if err := load(blueprintFS); err != nil {
		panic(fmt.Sprintf("registry: load blueprints: %v", err))
	}
}

func load(fsys fs.FS) error {
	return fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() != "blueprint.yaml" {
			return nil
		}

		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}

		var bp Blueprint
		if err := yaml.Unmarshal(data, &bp); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		if bp.ID == "" {
			return fmt.Errorf("parse %s: missing id", path)
		}

		bp.rootPath = filepath.ToSlash(filepath.Dir(path))

		normalized := filepath.ToSlash(path)
		isFeature := strings.HasPrefix(normalized, "features/")

		if isFeature {
			if _, exists := features[bp.ID]; exists {
				return fmt.Errorf("duplicate feature id %q", bp.ID)
			}
			features[bp.ID] = Feature(bp)
			return nil
		}

		if _, exists := baseBlueprints[bp.ID]; exists {
			return fmt.Errorf("duplicate blueprint id %q", bp.ID)
		}
		baseBlueprints[bp.ID] = bp
		return nil
	})
}

// List returns all base blueprints sorted by name.
func List() []Blueprint {
	out := make([]Blueprint, 0, len(baseBlueprints))
	for _, bp := range baseBlueprints {
		out = append(out, bp)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

// Get returns a base blueprint by id.
func Get(id string) (Blueprint, error) {
	bp, ok := baseBlueprints[id]
	if !ok {
		return Blueprint{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	return bp, nil
}

// ListFeatures returns all feature add-ons sorted by name.
func ListFeatures() []Feature {
	out := make([]Feature, 0, len(features))
	for _, f := range features {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}

// GetFeature returns a feature add-on by id.
func GetFeature(id string) (Feature, error) {
	f, ok := features[id]
	if !ok {
		return Feature{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	return f, nil
}

// Compatible returns features listed in the blueprint's compatible_features field.
func Compatible(blueprintID string) []Feature {
	bp, err := Get(blueprintID)
	if err != nil {
		return nil
	}

	out := make([]Feature, 0, len(bp.CompatibleFeatures))
	for _, id := range bp.CompatibleFeatures {
		f, err := GetFeature(id)
		if err != nil {
			continue
		}
		out = append(out, f)
	}
	return out
}
