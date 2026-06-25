package scaffold

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/TangerineGlacier/go-forge/internal/registry"
)

// RepoProfile describes a detected Go repository.
type RepoProfile struct {
	HasGoMod          bool
	ModulePath        string
	GoVersion         string
	DetectedFramework string
	DetectedFeatures  []string
	MissingFeatures   []string
	HasDockerfile     bool
	HasMakefile       bool
	HasGitHubCI       bool
	HasAir            bool
}

var frameworkModules = map[string]string{
	"github.com/go-chi/chi":     "chi",
	"github.com/gin-gonic/gin":  "gin",
	"github.com/gofiber/fiber":  "fiber",
	"github.com/labstack/echo":  "echo",
	"github.com/gorilla/mux":   "gorilla",
}

// DetectRepo inspects dir and returns a repository profile.
func DetectRepo(dir string) (RepoProfile, error) {
	dir = filepath.Clean(dir)
	info, err := os.Stat(dir)
	if err != nil {
		return RepoProfile{}, fmt.Errorf("stat repo: %w", err)
	}
	if !info.IsDir() {
		return RepoProfile{}, fmt.Errorf("%s is not a directory", dir)
	}

	profile := RepoProfile{}
	gomodPath := filepath.Join(dir, "go.mod")
	if data, err := os.ReadFile(gomodPath); err == nil {
		profile.HasGoMod = true
		profile.ModulePath, profile.GoVersion = parseGoMod(string(data))
		profile.DetectedFramework = detectFramework(string(data))
	}

	if err := walkRepo(dir, &profile); err != nil {
		return RepoProfile{}, err
	}

	profile.DetectedFeatures = detectFeatureIDs(profile)
	profile.MissingFeatures = missingFeatureIDs(profile.DetectedFeatures)
	return profile, nil
}

func parseGoMod(content string) (modulePath, goVersion string) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	inBlock := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if strings.HasPrefix(line, "module ") {
			modulePath = strings.TrimSpace(strings.TrimPrefix(line, "module "))
			continue
		}
		if strings.HasPrefix(line, "go ") {
			goVersion = strings.TrimSpace(strings.TrimPrefix(line, "go "))
			continue
		}
		if line == "require (" {
			inBlock = true
			continue
		}
		if inBlock && line == ")" {
			inBlock = false
		}
	}
	return modulePath, goVersion
}

func detectFramework(content string) string {
	for prefix, name := range frameworkModules {
		if strings.Contains(content, prefix) {
			return name
		}
	}
	return ""
}

func walkRepo(dir string, profile *RepoProfile) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "vendor", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}

		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		switch filepath.Base(path) {
		case "Dockerfile":
			profile.HasDockerfile = true
		case "Makefile":
			profile.HasMakefile = true
		case ".air.toml":
			profile.HasAir = true
		}

		if strings.HasPrefix(rel, ".github/workflows/") {
			ext := strings.ToLower(filepath.Ext(path))
			if ext == ".yml" || ext == ".yaml" {
				profile.HasGitHubCI = true
			}
		}
		return nil
	})
}

func detectFeatureIDs(profile RepoProfile) []string {
	var ids []string
	if profile.HasDockerfile {
		ids = append(ids, "docker")
	}
	if profile.HasGitHubCI {
		ids = append(ids, "github-actions")
	}
	if profile.HasAir {
		ids = append(ids, "air-reload")
	}
	return ids
}

func missingFeatureIDs(detected []string) []string {
	present := make(map[string]bool, len(detected))
	for _, id := range detected {
		present[id] = true
	}

	var missing []string
	for _, f := range registry.ListFeatures() {
		if !present[f.ID] {
			missing = append(missing, f.ID)
		}
	}
	return missing
}

// PrintProfile prints a summary card for a detected repository.
func PrintProfile(profile RepoProfile) {
	framework := profile.DetectedFramework
	if framework == "" {
		framework = "unknown"
	}
	module := profile.ModulePath
	if module == "" {
		module = "—"
	}
	goVer := profile.GoVersion
	if goVer == "" {
		goVer = "—"
	}

	summary := fmt.Sprintf(
		"Module:    %s\nGo:        %s\nFramework: %s\n\nDetected:  %s\nMissing:   %s\n\nDockerfile: %s\nMakefile:   %s\nGitHub CI:  %s\nAir:        %s",
		module,
		goVer,
		framework,
		strings.Join(orNone(profile.DetectedFeatures), ", "),
		strings.Join(orNone(profile.MissingFeatures), ", "),
		boolLabel(profile.HasDockerfile),
		boolLabel(profile.HasMakefile),
		boolLabel(profile.HasGitHubCI),
		boolLabel(profile.HasAir),
	)

	fmt.Println(RenderProfileCard(summary))
}

func boolLabel(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

func orNone(items []string) []string {
	if len(items) == 0 {
		return []string{"none"}
	}
	return items
}

// RenderProfileCard formats profile text as a bordered card.
func RenderProfileCard(summary string) string {
	return "╭─ detected repo ─────────────────╮\n" +
		strings.ReplaceAll(summary, "\n", "\n│ ") + "\n" +
		"╰─────────────────────────────────╯"
}

// FrameworkFromBlueprint maps a blueprint id to a framework name.
func FrameworkFromBlueprint(id string) string {
	switch id {
	case "go-http-chi":
		return "chi"
	case "go-http-gin":
		return "gin"
	case "go-http-fiber":
		return "fiber"
	case "go-http-echo":
		return "echo"
	default:
		return ""
	}
}
