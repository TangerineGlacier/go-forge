package blueprints

import "embed"

//go:embed go-http-chi go-http-gin go-http-fiber go-http-echo go-tui go-cli go-library fullstack-htmx fullstack-react features
var FS embed.FS
