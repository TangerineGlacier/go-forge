package scaffold

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
	"time"
	"unicode"

	"github.com/TangerineGlacier/go-forge/internal/registry"
)

// TemplateData is passed to every blueprint template.
type TemplateData struct {
	ProjectName string
	ModulePath  string
	Year        int
	Features    map[string]bool
	Vars        map[string]string
}

// BuildData constructs template data for a scaffold run.
func BuildData(bp registry.Blueprint, projectName, modulePath string, features []string, extraVars map[string]string) TemplateData {
	featMap := make(map[string]bool, len(features))
	for _, f := range features {
		featMap[f] = true
	}

	vars := make(map[string]string, len(bp.Variables)+len(extraVars)+2)
	for _, v := range bp.Variables {
		vars[v.Name] = v.Default
	}
	vars["module_path"] = modulePath
	vars["project_name"] = projectName
	for k, v := range extraVars {
		vars[k] = v
	}

	return TemplateData{
		ProjectName: projectName,
		ModulePath:  modulePath,
		Year:        time.Now().Year(),
		Features:    featMap,
		Vars:        vars,
	}
}

// Render executes a template string with the given data.
func Render(templateSrc string, data TemplateData) (string, error) {
	tmpl, err := template.New("scaffold").Funcs(funcMap()).Parse(templateSrc)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}
	return buf.String(), nil
}

// RenderPath renders a destination path template when it contains template actions.
func RenderPath(path string, data TemplateData) (string, error) {
	if !strings.Contains(path, "{{") {
		return path, nil
	}
	return Render(path, data)
}

// RenderBlueprintFiles renders all files from a blueprint manifest.
func RenderBlueprintFiles(bp registry.Blueprint, data TemplateData) (map[string]string, error) {
	templates, err := registry.ReadTemplates(bp)
	if err != nil {
		return nil, err
	}
	rendered := make(map[string]string, len(templates))
	for dst, tmpl := range templates {
		renderedDst, err := RenderPath(dst, data)
		if err != nil {
			return nil, fmt.Errorf("render path %s: %w", dst, err)
		}
		content, err := Render(tmpl, data)
		if err != nil {
			return nil, fmt.Errorf("render %s: %w", renderedDst, err)
		}
		rendered[renderedDst] = content
	}
	return rendered, nil
}

func funcMap() template.FuncMap {
	return template.FuncMap{
		"title":      title,
		"lower":      strings.ToLower,
		"upper":      strings.ToUpper,
		"camelCase":  camelCase,
		"snakeCase":  snakeCase,
		"kebabCase":  kebabCase,
		"hasFeature": hasFeature,
		"year":       func() int { return time.Now().Year() },
	}
}

func hasFeature(features map[string]bool, id string) bool {
	return features[id]
}

func title(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}
	return string(runes)
}

func camelCase(s string) string {
	parts := splitWords(s)
	if len(parts) == 0 {
		return ""
	}
	var b strings.Builder
	for i, part := range parts {
		part = strings.ToLower(part)
		if i == 0 {
			b.WriteString(part)
			continue
		}
		if part == "" {
			continue
		}
		b.WriteString(title(part))
	}
	return b.String()
}

func snakeCase(s string) string {
	parts := splitWords(s)
	for i, part := range parts {
		parts[i] = strings.ToLower(part)
	}
	return strings.Join(parts, "_")
}

func kebabCase(s string) string {
	parts := splitWords(s)
	for i, part := range parts {
		parts[i] = strings.ToLower(part)
	}
	return strings.Join(parts, "-")
}

func splitWords(s string) []string {
	s = strings.NewReplacer("-", " ", "_", " ").Replace(s)
	fields := strings.Fields(s)
	if len(fields) > 0 {
		return fields
	}
	return []string{s}
}
