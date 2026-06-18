package management

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed i18n/*.json
var i18nFS embed.FS

type translations map[string]map[string]string

var defaultTranslations = translations{}

func init() {
	defaultTranslations = loadTranslations()
}

func loadTranslations() translations {
	out := translations{}
	entries, err := i18nFS.ReadDir("i18n")
	if err != nil {
		return out
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		raw, err := i18nFS.ReadFile("i18n/" + entry.Name())
		if err != nil {
			continue
		}
		values := map[string]string{}
		if err = json.Unmarshal(raw, &values); err != nil {
			continue
		}
		lang := strings.TrimSuffix(entry.Name(), ".json")
		out[lang] = values
	}
	return out
}

// T returns the localized string for key, falling back to English and then key.
func T(lang, key string, args ...any) string {
	lang = normalizeLang(lang)
	if value := defaultTranslations.lookup(lang, key); value != "" {
		if len(args) > 0 {
			return fmt.Sprintf(value, args...)
		}
		return value
	}
	if value := defaultTranslations.lookup("en", key); value != "" {
		if len(args) > 0 {
			return fmt.Sprintf(value, args...)
		}
		return value
	}
	return key
}

func (t translations) lookup(lang, key string) string {
	if t == nil {
		return ""
	}
	values := t[lang]
	if values == nil {
		return ""
	}
	return values[key]
}

func normalizeLang(lang string) string {
	lang = strings.TrimSpace(strings.ToLower(lang))
	if lang == "" {
		return "en"
	}
	if idx := strings.IndexAny(lang, "-_"); idx >= 0 {
		lang = lang[:idx]
	}
	return lang
}
