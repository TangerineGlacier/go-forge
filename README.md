```
██████╗  ██████╗       ███████╗ ██████╗ ██████╗  ██████╗ ███████╗
██╔════╝ ██╔═══██╗     ██╔════╝██╔═══██╗██╔══██╗██╔════╝ ██╔════╝
██║  ███╗██║   ██║     █████╗  ██║   ██║██████╔╝██║  ███╗█████╗
██║   ██║██║   ██║     ██╔══╝  ██║   ██║██╔══██╗██║   ██║██╔══╝
╚██████╔╝╚██████╔╝     ██║     ╚██████╔╝██║  ██║╚██████╔╝███████╗
 ╚═════╝  ╚═════╝      ╚═╝      ╚═════╝ ╚═╝  ╚═╝ ╚═════╝ ╚══════╝
```

<div align="center">

**scaffold anything. instantly.**

[![Go Version](https://img.shields.io/badge/go-1.22+-58a6ff?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-3fb950?style=flat-square)](LICENSE)
[![Built with Bubble Tea](https://img.shields.io/badge/built%20with-bubbletea-ff5f87?style=flat-square)](https://github.com/charmbracelet/bubbletea)

</div>

---

`go-forge` is a terminal-native scaffolding tool for Go projects. Spin up a new project in seconds through a polished TUI wizard — or point it at an existing repo and let it fill in the gaps.

No config files to write. No generator scripts to maintain. Drop a YAML and some templates in one folder and it's a blueprint.

---

## Install

```bash
# from source
go install github.com/TangerineGlacier/go-forge@latest

# homebrew
brew install tangerineglacier/tap/go-forge
```

> Make sure `$GOPATH/bin` is in your `$PATH`.

---

## Usage

### New project — interactive

```bash
go-forge create
```

Launches the TUI. Pick a blueprint, toggle features, preview every file before anything is written, then hit Enter.

### New project — flags only

```bash
go-forge create \
  --name    my-api \
  --blueprint go-http-chi \
  --module  github.com/you/my-api \
  --feature docker \
  --feature github-actions
```

No prompts. Writes the project immediately. Pipe-friendly.

### Scaffold an existing repo

```bash
# interactive — detects framework, shows what's missing, lets you pick
go-forge scaffold

# target a specific directory
go-forge scaffold ./some-old-repo

# non-interactive
go-forge scaffold ./some-old-repo --feature docker --feature air-reload
```

`scaffold` reads your `go.mod`, detects which framework you're using, checks for Dockerfiles / CI configs / Makefiles, and offers to add only what's absent. Existing files are never touched unless you pass `--force`.

---

## Blueprints

### HTTP Servers

| Blueprint | Framework | What you get |
|-----------|-----------|--------------|
| `go-http-chi` | [Chi](https://github.com/go-chi/chi) | server, routes, health check |
| `go-http-gin` | [Gin](https://github.com/gin-gonic/gin) | server, routes, health check |
| `go-http-fiber` | [Fiber](https://github.com/gofiber/fiber) | server, routes, health check |
| `go-http-echo` | [Echo](https://github.com/labstack/echo) | server, routes, health check |

### Beyond HTTP

| Blueprint | What you get |
|-----------|-------------|
| `go-tui` | Bubble Tea app — model/update/view, key bindings, Lipgloss theme, ready to run |
| `go-cli` | Cobra CLI — `root.go`, `version.go`, `--verbose` flag, Makefile |
| `go-library` | Importable package — `pkg/`, `examples/`, `doc.go`, README |
| `fullstack-htmx` | Go + Templ + HTMX, optional Tailwind |
| `fullstack-react` | Go API + Vite/React in `web/`, proxy config, Makefile |

### Feature Add-ons

Layer these on top of any base blueprint:

| Feature | What it adds |
|---------|-------------|
| `docker` | Multi-stage `Dockerfile`, `.dockerignore`, `docker-compose.yml` |
| `github-actions` | `.github/workflows/ci.yml` — vet, test, build |
| `db-postgres` | pgx connection pool + health check |
| `db-mysql` | MySQL driver + connection helper |
| `db-sqlite` | go-sqlite3 + migrations helper |
| `db-mongo` | MongoDB driver + collection helpers |
| `db-redis` | go-redis + cache helper |
| `websocket` | WS endpoint wired to your router |
| `air-reload` | `.air.toml` pre-configured for live reload |

---

## Preview before you commit

```bash
go-forge preview go-tui
```

Prints the full file tree and first few lines of every generated file. Nothing is written.

```bash
go-forge create --name myapp --blueprint go-tui --dry-run
```

Full dry run — renders every template and shows what *would* be created. Zero writes.

---

## List everything

```bash
go-forge list              # all blueprints
go-forge list --features   # all feature add-ons
go-forge list --json       # machine-readable
```

---

## Adding a Blueprint

You do not touch Go source to add a new blueprint. You add two things:

**1. A manifest**

```yaml
# blueprints/my-thing/blueprint.yaml
id: my-thing
name: "My Thing"
description: "Does the thing."
category: cli
tags: [thing, cool]

variables:
  - name: module_path
    prompt: "Go module path"
    default: "github.com/user/{{.ProjectName}}"

files:
  - src: main.go.tmpl
    dst: main.go
  - src: go.mod.tmpl
    dst: go.mod

post_hooks:
  - cmd: "go mod tidy"
    cwd: "."
```

**2. Templates alongside it**

```
blueprints/my-thing/templates/
├── main.go.tmpl
└── go.mod.tmpl
```

Templates are standard `text/template`. Available variables:

```
{{.ProjectName}}          the project name
{{.ModulePath}}           Go module path
{{.Year}}                 current year
{{hasFeature .Features "docker"}}   true if docker was selected
{{camelCase .ProjectName}}
{{snakeCase .ProjectName}}
{{kebabCase .ProjectName}}
```

**3. Rebuild**

```bash
go build -o go-forge .
```

The registry picks it up automatically. It appears in `go-forge list`, in the TUI picker, and works with `--blueprint my-thing`.

---

## How scaffold detection works

When you run `go-forge scaffold`, it:

1. Parses `go.mod` — finds your module path and Go version
2. Reads the `require` block — matches against known framework import paths to identify Chi / Gin / Fiber / Echo
3. Walks the directory — checks for `Dockerfile`, `Makefile`, `.github/workflows/`, `.air.toml`
4. Builds a list of what's present and what's missing
5. Opens the TUI pre-filtered to only show features you don't already have

The merger only writes new files. Existing files are untouched unless you pass `--force`.

---


## Global flags

```
--dry-run     Render everything, write nothing
--verbose     Extra output
--no-color    Plain text output
--output      Override output directory (default: ./<project-name>)
--git         Init a git repo and make an initial commit after scaffolding
--force       Overwrite existing files (scaffold mode only)
```

---

## License

MIT — see [LICENSE](LICENSE).

---

<div align="center">
built with <a href="https://github.com/charmbracelet/bubbletea">Bubble Tea</a> · inspired by <a href="https://github.com/Melkeydev/go-blueprint">go-blueprint</a>
</div>