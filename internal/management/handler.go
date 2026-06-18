// Package management contains the server-rendered management UI.
package management

import (
	"embed"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed static/*
var staticFS embed.FS

// Options configures the management UI handler.
type Options struct {
	Title string
}

// Handler owns the server-rendered management UI routes.
type Handler struct {
	title string
}

// NewHandler creates a management UI handler.
func NewHandler(options Options) *Handler {
	title := strings.TrimSpace(options.Title)
	if title == "" {
		title = "Veluga Proxy"
	}
	return &Handler{title: title}
}

// RegisterRoutes attaches the initial management UI routes to mux.
func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
	if mux == nil {
		return
	}
	if handler == nil {
		handler = NewHandler(Options{})
	}

	mux.Handle("GET /static/", http.StripPrefix("/static/", handler.StaticHandler()))
	mux.HandleFunc("GET /management", handler.Redirect)
	mux.HandleFunc("GET /management/healthz", handler.Health)
	mux.HandleFunc("GET /management/hello", handler.Hello)
}

// StaticHandler serves embedded management UI static assets.
func (h *Handler) StaticHandler() http.Handler {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "management static assets unavailable", http.StatusInternalServerError)
		})
	}
	return http.FileServer(http.FS(sub))
}

// Redirect sends the management root to the current placeholder page.
func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/management/hello", http.StatusFound)
}

// Health reports that the management UI handler is reachable.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

// Hello renders the temporary Phase 0 placeholder page.
func (h *Handler) Hello(w http.ResponseWriter, r *http.Request) {
	title := "Veluga Proxy"
	if h != nil && strings.TrimSpace(h.title) != "" {
		title = h.title
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>%s</title>
  <link rel="stylesheet" href="/static/app.css">
</head>
<body>
  <main class="shell">
    <h1>%s</h1>
    <p>Management UI Phase 0 skeleton is active.</p>
  </main>
</body>
</html>
`, html.EscapeString(title), html.EscapeString(title))
}
