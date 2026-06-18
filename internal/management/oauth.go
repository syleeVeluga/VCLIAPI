package management

import (
	"net/http"
	"strings"

	"github.com/router-for-me/VelugaCLIProxyAPI/v7/internal/management/pages"
)

type oauthProvider struct {
	Key     string
	Label   string
	APIPath string
}

var oauthProviders = []oauthProvider{
	{Key: "gemini", Label: "Gemini CLI", APIPath: "/v0/management/gemini-cli-auth-url"},
	{Key: "anthropic", Label: "Claude (Anthropic)", APIPath: "/v0/management/anthropic-auth-url"},
	{Key: "codex", Label: "Codex (OpenAI)", APIPath: "/v0/management/codex-auth-url"},
	{Key: "antigravity", Label: "Antigravity", APIPath: "/v0/management/antigravity-auth-url"},
	{Key: "kimi", Label: "Kimi", APIPath: "/v0/management/kimi-auth-url"},
	{Key: "xai", Label: "xAI", APIPath: "/v0/management/xai-auth-url"},
}

func (h *Handler) OAuthPage(w http.ResponseWriter, r *http.Request) {
	title, lang := h.pageContext(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = pages.OAuthPage(pages.OAuthPageData{
		Layout:      h.layoutData(title, lang, "/management/oauth"),
		Heading:     T(lang, "oauth.title"),
		Description: T(lang, "oauth.description"),
		StartLabel:  T(lang, "oauth.start"),
		Providers:   oauthProviderViews(oauthProviders),
	}).Render(r.Context(), w)
}

func (h *Handler) OAuthStartPage(w http.ResponseWriter, r *http.Request) {
	provider, ok := findOAuthProvider(r.URL.Query().Get("provider"))
	if !ok {
		http.Error(w, "unsupported oauth provider", http.StatusBadRequest)
		return
	}
	title, lang := h.pageContext(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = pages.OAuthStepPage(pages.OAuthStepPageData{
		Layout:       h.layoutData(title, lang, "/management/oauth"),
		Heading:      T(lang, "oauth.step.title", provider.Label),
		Description:  T(lang, "oauth.step.description"),
		Provider:     provider.Label,
		AuthURLPath:  provider.APIPath + "?is_webui=true",
		StatusPath:   "/v0/management/get-auth-status",
		CallbackPath: "/v0/management/oauth-callback",
		BackLabel:    T(lang, "oauth.back"),
	}).Render(r.Context(), w)
}

func findOAuthProvider(key string) (oauthProvider, bool) {
	key = strings.ToLower(strings.TrimSpace(key))
	for _, provider := range oauthProviders {
		if provider.Key == key {
			return provider, true
		}
	}
	return oauthProvider{}, false
}

func oauthProviderViews(providers []oauthProvider) []pages.OAuthProvider {
	out := make([]pages.OAuthProvider, 0, len(providers))
	for _, provider := range providers {
		out = append(out, pages.OAuthProvider{
			Key:   provider.Key,
			Label: provider.Label,
		})
	}
	return out
}
