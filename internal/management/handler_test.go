package management

import (
	"context"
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

func TestAuthFilesRequiresSession(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{Password: "secret"}))

	req := httptest.NewRequest(http.MethodGet, "/management/auth-files", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "/management/login" {
		t.Fatalf("Location = %q, want /management/login", got)
	}
}

func TestAuthFilesSingleFileCRUD(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	create := url.Values{
		"name":     {"codex-user.json"},
		"provider": {"codex"},
		"note":     {`<private note>`},
	}
	req := httptest.NewRequest(http.MethodPost, "/management/auth-files", strings.NewReader(create.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("create status = %d, want %d", rec.Code, http.StatusSeeOther)
	}

	req = httptest.NewRequest(http.MethodGet, "/management/auth-files", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "codex-user.json") || !strings.Contains(body, "codex") {
		t.Fatalf("auth file body missing row: %s", body)
	}
	if strings.Contains(body, `<private note>`) || !strings.Contains(body, `&lt;private note&gt;`) {
		t.Fatalf("auth file note was not escaped: %s", body)
	}
	for _, forbidden := range []string{"multiple", "batch", "drag"} {
		if strings.Contains(strings.ToLower(body), forbidden) {
			t.Fatalf("auth files page contains excluded interaction %q: %s", forbidden, body)
		}
	}

	update := url.Values{
		"name":            {"codex-user.json"},
		"provider":        {"codex"},
		"status":          {"ready"},
		"note":            {"updated"},
		"excluded_models": {"gpt-4o-mini"},
		"model_alias":     {"codex-latest"},
	}
	req = httptest.NewRequest(http.MethodPost, "/management/auth-files/update", strings.NewReader(update.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("update status = %d, want %d", rec.Code, http.StatusSeeOther)
	}

	req = httptest.NewRequest(http.MethodGet, "/management/auth-files/oauth-excluded", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("oauth excluded status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `value="gpt-4o-mini"`) {
		t.Fatalf("oauth excluded body missing stored model: %s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/management/auth-files/oauth-model-alias", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("oauth alias status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `value="codex-latest"`) {
		t.Fatalf("oauth alias body missing stored alias: %s", rec.Body.String())
	}

	deleteForm := url.Values{"name": {"codex-user.json"}}
	req = httptest.NewRequest(http.MethodPost, "/management/auth-files/delete", strings.NewReader(deleteForm.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("delete status = %d, want %d", rec.Code, http.StatusSeeOther)
	}
	if entries := handler.authFiles.list(); len(entries) != 0 {
		t.Fatalf("auth files after delete = %#v, want empty", entries)
	}
}

func TestAuthFilesRejectUnsafeName(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	form := url.Values{"name": {"../secret.json"}}
	req := httptest.NewRequest(http.MethodPost, "/management/auth-files", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if !strings.Contains(rec.Body.String(), "must not contain path segments") {
		t.Fatalf("body missing validation message: %s", rec.Body.String())
	}
}

func TestOAuthPageStepRoutes(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/management/oauth", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("oauth status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "/management/oauth/start?provider=codex") {
		t.Fatalf("oauth body missing provider step link: %s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/management/oauth/start?provider=codex", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("oauth step status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"/v0/management/codex-auth-url?is_webui=true",
		"/v0/management/get-auth-status",
		"/v0/management/oauth-callback",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("oauth step body missing %q: %s", want, body)
		}
	}
}

func TestOAuthStartRejectsUnsupportedProvider(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/management/oauth/start?provider=unknown", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestLogsPageRequiresSession(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{Password: "secret"}))

	req := httptest.NewRequest(http.MethodGet, "/management/logs", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "/management/login" {
		t.Fatalf("Location = %q, want /management/login", got)
	}
}

func TestLogsPageFullAndHXFragmentEscapesLogData(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	handler.appendLog(logEntry{
		Time:    time.Date(2026, 6, 19, 1, 2, 3, 0, time.UTC),
		Level:   "error",
		Message: `<script>alert("token")</script>`,
	})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/management/logs?level=error", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("full status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<!doctype html>") {
		t.Fatalf("full logs page missing layout: %s", body)
	}
	if strings.Contains(body, `<script>alert("token")</script>`) || !strings.Contains(body, `&lt;script&gt;alert(&#34;token&#34;)&lt;/script&gt;`) {
		t.Fatalf("full logs page did not escape message: %s", body)
	}
	if !strings.Contains(body, `sse-connect="/management/logs/stream"`) {
		t.Fatalf("full logs page missing sse connection: %s", body)
	}

	req = httptest.NewRequest(http.MethodGet, "/management/logs?level=error", nil)
	req.Header.Set("HX-Request", "true")
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("fragment status = %d, want %d", rec.Code, http.StatusOK)
	}
	body = rec.Body.String()
	if strings.Contains(body, "<!doctype html>") {
		t.Fatalf("fragment unexpectedly contains full page: %s", body)
	}
	if !strings.Contains(body, `id="log-list"`) {
		t.Fatalf("fragment missing log-list root: %s", body)
	}
}

func TestLogsPaginationShowsNextLink(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	for i := 0; i < defaultLogsPageSize+1; i++ {
		handler.appendLog(logEntry{
			Time:    time.Date(2026, 6, 19, 1, 0, i, 0, time.UTC),
			Level:   "info",
			Message: "line " + formatCount(i),
		})
	}
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/management/logs", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `page=2`) {
		t.Fatalf("logs body missing next pagination link: %s", rec.Body.String())
	}
}

func TestLogsStreamHeadersAndEscaping(t *testing.T) {
	handler := NewHandler(Options{Password: "secret"})
	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)

	token, expires, err := handler.sessions.create(time.Now())
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, "/management/logs/stream", nil).WithContext(ctx)
	req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token, Path: "/management", Expires: expires})
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		mux.ServeHTTP(rec, req)
		close(done)
	}()

	waitForBody(t, rec, "event: ready")
	handler.appendLog(logEntry{
		Time:    time.Date(2026, 6, 19, 1, 2, 3, 0, time.UTC),
		Level:   "warn",
		Message: "<token>\nevent: injected",
	})
	waitForBody(t, rec, `&lt;token&gt;&#10;event: injected`)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("logs stream did not stop after context cancellation")
	}

	if got := rec.Header().Get("Content-Type"); !strings.Contains(got, "text/event-stream") {
		t.Fatalf("Content-Type = %q, want text/event-stream", got)
	}
	if got := rec.Header().Get("X-Accel-Buffering"); got != "no" {
		t.Fatalf("X-Accel-Buffering = %q, want no", got)
	}
	if strings.Contains(rec.Body.String(), `<token>`) || strings.Contains(rec.Body.String(), "\nevent: injected") {
		t.Fatalf("SSE body contains unescaped log message: %s", rec.Body.String())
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
		"nav.oauth",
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
		"auth_files.title",
		"auth_files.description",
		"auth_files.name",
		"auth_files.provider",
		"auth_files.status",
		"auth_files.note",
		"auth_files.add",
		"auth_files.update",
		"auth_files.delete",
		"auth_files.empty",
		"auth_files.oauth_excluded.title",
		"auth_files.oauth_excluded.description",
		"auth_files.oauth_excluded.models",
		"auth_files.oauth_alias.title",
		"auth_files.oauth_alias.description",
		"auth_files.oauth_alias.alias",
		"oauth.title",
		"oauth.description",
		"oauth.start",
		"oauth.step.title",
		"oauth.step.description",
		"oauth.back",
		"logs.title",
		"logs.description",
		"logs.filter",
		"logs.search",
		"logs.apply",
		"logs.empty",
		"logs.prev",
		"logs.next",
		"logs.page",
	}
	for _, lang := range []string{"en", "zh"} {
		for _, key := range required {
			if got := defaultTranslations.lookup(lang, key); got == "" {
				t.Fatalf("%s translation %q is missing", lang, key)
			}
		}
	}
}

func waitForBody(t *testing.T, rec *httptest.ResponseRecorder, needle string) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(rec.Body.String(), needle) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("body missing %q: %s", needle, rec.Body.String())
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
