package registry

import (
	"fmt"
	"io/fs"
	"path/filepath"
)

// ReadTemplates reads all template files for a blueprint from the embedded FS.
// It returns a map of destination path to raw template content.
func ReadTemplates(bp Blueprint) (map[string]string, error) {
	templates := make(map[string]string, len(bp.Files))

	for _, f := range bp.Files {
		src := f.Src
		dst := f.Dst
		if dst == "" {
			dst = src
		}
		if src == "" {
			src = dst
		}

		templatePath := filepath.ToSlash(filepath.Join(bp.rootPath, "templates", src))
		content, err := fs.ReadFile(blueprintFS, templatePath)
		if err != nil {
			return nil, fmt.Errorf("read template %s: %w", templatePath, err)
		}
		templates[dst] = string(content)
	}

	return templates, nil
}
