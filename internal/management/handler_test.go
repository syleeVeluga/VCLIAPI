package management

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestRegisterRoutesHealth(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{Title: "Test Console"}))

	req := httptest.NewRequest(http.MethodGet, "/management/healthz", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != "ok\n" {
		t.Fatalf("body = %q, want ok", got)
	}
}

func TestRegisterRoutesRootRedirect(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{}))

	req := httptest.NewRequest(http.MethodGet, "/management", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "/management/login" {
		t.Fatalf("Location = %q, want /management/login", got)
	}
}

func TestLoginPageEscapesTitle(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{Title: `<Console>`}))

	req := httptest.NewRequest(http.MethodGet, "/management/login", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if strings.Contains(body, `<Console>`) {
		t.Fatalf("body contains unescaped title: %s", body)
	}
	if !strings.Contains(body, `&lt;Console&gt;`) {
		t.Fatalf("body does not contain escaped title: %s", body)
	}
}

func TestDashboardRequiresSession(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{Password: "secret"}))

	req := httptest.NewRequest(http.MethodGet, "/management/dashboard", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "/management/login" {
		t.Fatalf("Location = %q, want /management/login", got)
	}
}

func TestLoginSubmitSetsSecureSessionCookie(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{
		Password:     "secret",
		CookieSecure: true,
		SessionTTL:   time.Hour,
	}))

	form := url.Values{"password": {"secret"}}
	req := httptest.NewRequest(http.MethodPost, "/management/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "/management/dashboard" {
		t.Fatalf("Location = %q, want /management/dashboard", got)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies len = %d, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != sessionCookieName {
		t.Fatalf("cookie name = %q, want %q", cookie.Name, sessionCookieName)
	}
	if !cookie.HttpOnly {
		t.Fatal("session cookie HttpOnly = false")
	}
	if !cookie.Secure {
		t.Fatal("session cookie Secure = false")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("SameSite = %v, want Lax", cookie.SameSite)
	}
	if cookie.Path != "/management" {
		t.Fatalf("Path = %q, want /management", cookie.Path)
	}
}

func TestAuthenticatedDashboard(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/management/dashboard", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "Management UI foundation is active.") {
		t.Fatalf("dashboard body missing placeholder: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `hx-get="/management/dashboard/stats"`) {
		t.Fatalf("dashboard body missing htmx stats refresh: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Active sessions") {
		t.Fatalf("dashboard body missing stat cards: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "/management/config") {
		t.Fatalf("dashboard body missing navigation links: %s", rec.Body.String())
	}
}

func TestDashboardStatsRequiresSession(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{Password: "secret"}))

	req := httptest.NewRequest(http.MethodGet, "/management/dashboard/stats", nil)
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "/management/login" {
		t.Fatalf("Location = %q, want /management/login", got)
	}
}

func TestDashboardStatsHXFragment(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/management/dashboard/stats", nil)
	req.Header.Set("HX-Request", "true")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if strings.Contains(body, "<!doctype html>") {
		t.Fatalf("fragment unexpectedly contains full page: %s", body)
	}
	if !strings.Contains(body, `id="dashboard-stats"`) {
		t.Fatalf("fragment missing dashboard-stats root: %s", body)
	}
	if !strings.Contains(body, "Active sessions") {
		t.Fatalf("fragment missing stats: %s", body)
	}
}

func TestDashboardStatsNormalRequestRedirectsToDashboard(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/management/dashboard/stats", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "/management/dashboard" {
		t.Fatalf("Location = %q, want /management/dashboard", got)
	}
}

func TestConfigPageRequiresSession(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{Password: "secret"}))

	req := httptest.NewRequest(http.MethodGet, "/management/config", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "/management/login" {
		t.Fatalf("Location = %q, want /management/login", got)
	}
}

func TestConfigPageRendersSettingsForm(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/management/config", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `name="logs_max_total_size_mb"`) {
		t.Fatalf("config body missing logs max input: %s", body)
	}
	if !strings.Contains(body, `value="100"`) {
		t.Fatalf("config body missing default value: %s", body)
	}
}

func TestConfigSubmitValidatesLogsMax(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	form := url.Values{"logs_max_total_size_mb": {"0"}}
	req := httptest.NewRequest(http.MethodPost, "/management/config", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if !strings.Contains(rec.Body.String(), "between 1 and 10240 MB") {
		t.Fatalf("body missing validation message: %s", rec.Body.String())
	}
}

func TestConfigSubmitPersistsSettings(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	form := url.Values{
		"logs_max_total_size_mb": {"256"},
		"request_log":            {"on"},
		"websocket_auth":         {"on"},
	}
	req := httptest.NewRequest(http.MethodPost, "/management/config", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	if got := rec.Header().Get("Location"); got != "/management/config" {
		t.Fatalf("Location = %q, want /management/config", got)
	}
	settings := handler.settings.snapshot()
	if settings.LogsMaxTotalSizeMB != 256 || !settings.RequestLog || !settings.WebsocketAuth {
		t.Fatalf("settings = %#v", settings)
	}
}

func TestSimplePagesRender(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	for _, tc := range []struct {
		path string
		want string
	}{
		{path: "/management/quota", want: "Quota provider sections"},
		{path: "/management/system", want: "Server-rendered management UI runtime details."},
		{path: "/management/placeholder", want: "later slices"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want %d", tc.path, rec.Code, http.StatusOK)
		}
		if !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("%s body missing %q: %s", tc.path, tc.want, rec.Body.String())
		}
	}
}

func TestTranslationsContainRequiredKeys(t *testing.T) {
	required := []string{
		"app.title",
		"nav.dashboard",
		"nav.logout",
		"login.title",
		"login.password",
		"login.submit",
		"login.invalid",
		"dashboard.title",
		"dashboard.subtitle",
		"dashboard.overview",
		"dashboard.refresh",
		"dashboard.stat.sessions",
		"dashboard.stat.sessions_hint",
		"dashboard.stat.ui_mode",
		"dashboard.stat.ui_mode_value",
		"dashboard.stat.ui_mode_hint",
		"dashboard.stat.assets",
		"dashboard.stat.assets_value",
		"dashboard.stat.assets_hint",
		"nav.config",
		"nav.auth_files",
		"nav.quota",
		"nav.logs",
		"nav.system",
		"nav.placeholder",
		"config.title",
		"config.description",
		"config.logs_max_total_size_mb",
		"config.request_log",
		"config.websocket_auth",
		"config.save",
		"quota.title",
		"quota.description",
		"quota.provider",
		"quota.status",
		"quota.status.pending",
		"system.title",
		"system.description",
		"system.ui_mode",
		"system.htmx",
		"system.templates",
		"placeholder.title",
		"placeholder.description",
	}
	for _, lang := range []string{"en", "zh"} {
		for _, key := range required {
			if got := defaultTranslations.lookup(lang, key); got == "" {
				t.Fatalf("%s translation %q is missing", lang, key)
			}
		}
	}
}

func TestStaticHandlerServesEmbeddedCSS(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{}))

	req := httptest.NewRequest(http.MethodGet, "/static/app.css", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if contentType := rec.Header().Get("Content-Type"); !strings.Contains(contentType, "text/css") {
		t.Fatalf("Content-Type = %q, want text/css", contentType)
	}
	if !strings.Contains(rec.Body.String(), ".app-shell") {
		t.Fatalf("static css did not contain app shell class: %s", rec.Body.String())
	}
}

func TestStaticHandlerServesEmbeddedHTMX(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{}))

	req := httptest.NewRequest(http.MethodGet, "/static/htmx.min.js", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if contentType := rec.Header().Get("Content-Type"); !strings.Contains(contentType, "javascript") {
		t.Fatalf("Content-Type = %q, want javascript", contentType)
	}
	if !strings.Contains(rec.Body.String(), "htmx") {
		t.Fatalf("static htmx asset did not contain htmx marker")
	}
}
