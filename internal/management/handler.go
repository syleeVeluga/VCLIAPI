// Package management contains the server-rendered management UI.
package management

import (
	"embed"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/router-for-me/VelugaCLIProxyAPI/v7/internal/management/pages"
)

//go:embed static/*
var staticFS embed.FS

// Options configures the management UI handler.
type Options struct {
	Title        string
	Password     string
	CookieSecure bool
	SessionTTL   time.Duration
}

// Handler owns the server-rendered management UI routes.
type Handler struct {
	title        string
	password     string
	cookieSecure bool
	sessions     *sessionStore
}

// NewHandler creates a management UI handler.
func NewHandler(options Options) *Handler {
	title := strings.TrimSpace(options.Title)
	if title == "" {
		title = "Veluga Proxy"
	}
	return &Handler{
		title:        title,
		password:     strings.TrimSpace(options.Password),
		cookieSecure: options.CookieSecure,
		sessions:     newSessionStore(options.SessionTTL),
	}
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
	mux.HandleFunc("GET /management/login", handler.LoginPage)
	mux.HandleFunc("POST /management/login", handler.LoginSubmit)
	mux.HandleFunc("POST /management/logout", handler.Logout)
	mux.HandleFunc("GET /management/dashboard", handler.requireAuth(handler.Dashboard))
	mux.HandleFunc("GET /management/dashboard/stats", handler.requireAuth(handler.DashboardStats))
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
	if h.isAuthenticated(r) {
		http.Redirect(w, r, "/management/dashboard", http.StatusFound)
		return
	}
	http.Redirect(w, r, "/management/login", http.StatusFound)
}

// Health reports that the management UI handler is reachable.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

// LoginPage renders the management sign-in form.
func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	title := "Veluga Proxy"
	if h != nil && strings.TrimSpace(h.title) != "" {
		title = h.title
	}
	lang := preferredLanguage(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = pages.LoginPage(pages.LoginPageData{
		Title:         title,
		Lang:          lang,
		Heading:       T(lang, "login.title"),
		PasswordLabel: T(lang, "login.password"),
		SubmitLabel:   T(lang, "login.submit"),
	}).Render(r.Context(), w)
}

// LoginSubmit validates the management key and starts a cookie session.
func (h *Handler) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	if !h.authenticate(r.FormValue("password")) {
		lang := preferredLanguage(r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		_ = pages.LoginPage(pages.LoginPageData{
			Title:         h.title,
			Lang:          lang,
			Heading:       T(lang, "login.title"),
			PasswordLabel: T(lang, "login.password"),
			SubmitLabel:   T(lang, "login.submit"),
			Error:         T(lang, "login.invalid"),
		}).Render(r.Context(), w)
		return
	}

	token, expires, err := h.sessions.create(time.Now())
	if err != nil {
		http.Error(w, "failed to create session", http.StatusInternalServerError)
		return
	}
	h.setSessionCookie(w, token, expires)
	http.Redirect(w, r, "/management/dashboard", http.StatusFound)
}

// Logout clears the current management session.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		h.sessions.delete(cookie.Value)
	}
	h.clearSessionCookie(w)
	http.Redirect(w, r, "/management/login", http.StatusFound)
}

// Dashboard renders the first authenticated management page.
func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	title := "Veluga Proxy"
	if h != nil && strings.TrimSpace(h.title) != "" {
		title = h.title
	}
	lang := preferredLanguage(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = pages.DashboardPage(pages.DashboardPageData{
		Layout:          h.layoutData(title, lang, "/management/dashboard"),
		Heading:         T(lang, "dashboard.title"),
		Subtitle:        T(lang, "dashboard.subtitle"),
		OverviewHeading: T(lang, "dashboard.overview"),
		RefreshLabel:    T(lang, "dashboard.refresh"),
		Stats:           h.dashboardStats(lang),
	}).Render(r.Context(), w)
}

// DashboardStats renders the htmx-refreshable dashboard stat card fragment.
func (h *Handler) DashboardStats(w http.ResponseWriter, r *http.Request) {
	if !isHXRequest(r) {
		http.Redirect(w, r, "/management/dashboard", http.StatusFound)
		return
	}
	lang := preferredLanguage(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = pages.DashboardStats(h.dashboardStats(lang), T(lang, "dashboard.refresh")).Render(r.Context(), w)
}

func (h *Handler) layoutData(title, lang, activePath string) pages.LayoutData {
	return pages.LayoutData{
		Title:         title,
		Lang:          lang,
		Authenticated: true,
		NavItems: []pages.NavItem{
			{Path: "/management/dashboard", Label: T(lang, "nav.dashboard"), Active: activePath == "/management/dashboard"},
			{Path: "/management/config", Label: T(lang, "nav.config")},
			{Path: "/management/auth-files", Label: T(lang, "nav.auth_files")},
			{Path: "/management/quota", Label: T(lang, "nav.quota")},
			{Path: "/management/logs", Label: T(lang, "nav.logs")},
			{Path: "/management/system", Label: T(lang, "nav.system")},
		},
		NavLogout: T(lang, "nav.logout"),
	}
}

func (h *Handler) dashboardStats(lang string) []pages.DashboardStat {
	sessionCount := 0
	if h != nil && h.sessions != nil {
		sessionCount = h.sessions.count(time.Now())
	}
	return []pages.DashboardStat{
		{
			Label: T(lang, "dashboard.stat.sessions"),
			Value: formatCount(sessionCount),
			Hint:  T(lang, "dashboard.stat.sessions_hint"),
		},
		{
			Label: T(lang, "dashboard.stat.ui_mode"),
			Value: T(lang, "dashboard.stat.ui_mode_value"),
			Hint:  T(lang, "dashboard.stat.ui_mode_hint"),
		},
		{
			Label: T(lang, "dashboard.stat.assets"),
			Value: T(lang, "dashboard.stat.assets_value"),
			Hint:  T(lang, "dashboard.stat.assets_hint"),
		},
	}
}

func isHXRequest(r *http.Request) bool {
	return r != nil && strings.EqualFold(r.Header.Get("HX-Request"), "true")
}

func formatCount(value int) string {
	return strconv.Itoa(value)
}
