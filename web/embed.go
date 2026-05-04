package web

import "embed"

// FS holds the compiled Vue SPA assets.
// Run `npm run build` inside the web/ directory before `go build` to populate dist/.
//
//go:embed all:dist
var FS embed.FS
