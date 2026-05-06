// Package main is the entry point for the gtags application.
//
//	@title			gtags API
//	@version		1.0
//	@description	API for auditing GitLab tags and their associated Jira tickets.
//
//	@contact.name	gtags
//	@contact.url	https://github.com/marckent04/gtags
//
//	@license.name	MIT
//
//	@host		localhost:8080
//	@BasePath	/
package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	_ "github.com/marckent04/gtags/docs"
	"github.com/marckent04/gtags/internal/api"
	"github.com/marckent04/gtags/internal/config"
	"github.com/marckent04/gtags/internal/tui"
	web "github.com/marckent04/gtags/web"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		runServer()
		return
	}

	p := tea.NewProgram(tui.InitialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Fatal error: %v", err)
		os.Exit(1)
	}
}

func runServer() {
	cfg := config.LoadConfig()
	h := api.NewHandler(cfg)

	// Serve the Vue SPA from the embedded dist directory.
	// Strip the leading "dist/" prefix so paths like /index.html work correctly.
	spaFS, err := fs.Sub(web.FS, "dist")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load embedded frontend: %v\n", err)
		os.Exit(1)
	}

	router := api.NewRouter(h, spaFS)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("GTAGS server  →  http://localhost:%s\n", port)
	fmt.Printf("API DOCS      →  http://localhost:%s/swagger/index.html\n", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}
