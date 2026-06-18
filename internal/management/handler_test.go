package management

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
	if got := rec.Header().Get("Location"); got != "/management/hello" {
		t.Fatalf("Location = %q, want /management/hello", got)
	}
}

func TestRegisterRoutesHelloEscapesTitle(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, NewHandler(Options{Title: `<Console>`}))

	req := httptest.NewRequest(http.MethodGet, "/management/hello", nil)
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
	if !strings.Contains(rec.Body.String(), ".shell") {
		t.Fatalf("static css did not contain shell class: %s", rec.Body.String())
	}
}
