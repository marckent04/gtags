package api

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"strings"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// NewRouter wires all API routes and wraps the mux in CORS middleware.
// staticFS is the embedded frontend build; pass nil to serve API only.
func NewRouter(h *Handler, staticFS fs.FS) http.Handler {
	mux := http.NewServeMux()


	mux.HandleFunc("GET /api/v1/projects", h.ListProjects)
	mux.HandleFunc("GET /api/v1/projects/{name}", h.GetProjectInfo)
	mux.HandleFunc("GET /api/v1/projects/{name}/tags", h.ListTags)
	mux.HandleFunc("GET /api/v1/projects/{name}/patterns", h.ListPatterns)
	mux.HandleFunc("GET /api/v1/projects/{name}/audit/single", h.AuditSingle)
	mux.HandleFunc("GET /api/v1/projects/{name}/audit/compare", h.AuditCompare)
	mux.HandleFunc("GET /api/v1/projects/{name}/audit/pattern", h.AuditPattern)
	mux.HandleFunc("GET /api/v1/projects/{name}/jira/tickets/{key}", h.SearchTicketByKey)
	mux.HandleFunc("/api/", apiNotFoundHandler)

	// Swagger UI available at /swagger/index.html
	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	if staticFS != nil {
		mux.HandleFunc("/", spaHandler(staticFS))
	}

	return withCORS(mux)
}

// withCORS adds permissive CORS headers for development and direct API access.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func apiNotFoundHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "api endpoint not found"})
}

// spaHandler serves static files from the embedded FS.
// For any path that does not correspond to a real file, it falls back to
// index.html so the Vue router handles client-side navigation.
func spaHandler(staticFS fs.FS) http.HandlerFunc {
	fileServer := http.FileServer(http.FS(staticFS))
	return func(w http.ResponseWriter, r *http.Request) {
		// fs.FS paths must NOT start with "/". Translate the URL path.
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" {
			name = "."
		}
		info, err := fs.Stat(staticFS, name)
		if err != nil || info.IsDir() {
			// File not found or is a directory → serve index.html without
			// any redirects (ServeFileFS passes redirect=false internally).
			http.ServeFileFS(w, r, staticFS, "index.html")
			return
		}
		fileServer.ServeHTTP(w, r)
	}
}
