package registry

// Blueprint describes a project scaffold manifest parsed from blueprint.yaml.
type Blueprint struct {
	ID                 string     `yaml:"id"`
	Name               string     `yaml:"name"`
	Description        string     `yaml:"description"`
	Category           string     `yaml:"category"`
	Tags               []string   `yaml:"tags"`
	Author             string     `yaml:"author"`
	CompatibleFeatures []string   `yaml:"compatible_features"`
	Variables          []Variable `yaml:"variables"`
	Files              []File     `yaml:"files"`
	PostHooks          []PostHook `yaml:"post_hooks"`

	rootPath string
}

// Feature is a feature add-on blueprint from blueprints/features/.
type Feature Blueprint

// Variable is a user-supplied template variable.
type Variable struct {
	Name    string `yaml:"name"`
	Prompt  string `yaml:"prompt"`
	Default string `yaml:"default"`
}

// File maps a template source file to a destination path.
type File struct {
	Src string `yaml:"src"`
	Dst string `yaml:"dst"`
}

// PostHook runs a command after scaffolding completes.
type PostHook struct {
	Cmd string `yaml:"cmd"`
	Cwd string `yaml:"cwd"`
}
