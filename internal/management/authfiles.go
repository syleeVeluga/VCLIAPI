package management

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"

	"github.com/router-for-me/VelugaCLIProxyAPI/v7/internal/management/pages"
)

type authFileEntry struct {
	Name           string
	Provider       string
	Status         string
	Note           string
	ExcludedModels string
	ModelAlias     string
}

type authFileStore struct {
	mu      sync.Mutex
	entries map[string]authFileEntry
}

func newAuthFileStore() *authFileStore {
	return &authFileStore{entries: map[string]authFileEntry{}}
}

func (s *authFileStore) list() []authFileEntry {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]authFileEntry, 0, len(s.entries))
	for _, entry := range s.entries {
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

func (s *authFileStore) upsert(entry authFileEntry) error {
	if s == nil {
		return fmt.Errorf("auth file store unavailable")
	}
	entry.Name = strings.TrimSpace(entry.Name)
	entry.Provider = strings.TrimSpace(entry.Provider)
	entry.Status = strings.TrimSpace(entry.Status)
	entry.Note = strings.TrimSpace(entry.Note)
	entry.ExcludedModels = strings.TrimSpace(entry.ExcludedModels)
	entry.ModelAlias = strings.TrimSpace(entry.ModelAlias)
	if err := validateAuthFileName(entry.Name); err != nil {
		return err
	}
	if entry.Provider == "" {
		entry.Provider = "oauth"
	}
	if entry.Status == "" {
		entry.Status = "ready"
	}
	s.mu.Lock()
	s.entries[entry.Name] = entry
	s.mu.Unlock()
	return nil
}

func (s *authFileStore) delete(name string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entries, strings.TrimSpace(name))
}

func validateAuthFileName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("auth file name is required")
	}
	if !strings.HasSuffix(strings.ToLower(name), ".json") {
		return fmt.Errorf("auth file name must end with .json")
	}
	if strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return fmt.Errorf("auth file name must not contain path segments")
	}
	return nil
}

// AuthFilesPage renders single-file credential operations.
func (h *Handler) AuthFilesPage(w http.ResponseWriter, r *http.Request) {
	h.renderAuthFilesPage(w, r, "")
}

// AuthFilesCreate creates a single server-side auth-file row.
func (h *Handler) AuthFilesCreate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	entry := authFileEntry{
		Name:     r.FormValue("name"),
		Provider: r.FormValue("provider"),
		Note:     r.FormValue("note"),
	}
	if err := h.authFiles.upsert(entry); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		h.renderAuthFilesPage(w, r, err.Error())
		return
	}
	http.Redirect(w, r, "/management/auth-files", http.StatusSeeOther)
}

// AuthFilesUpdate updates editable metadata for one auth-file row.
func (h *Handler) AuthFilesUpdate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	entry := authFileEntry{
		Name:           r.FormValue("name"),
		Provider:       r.FormValue("provider"),
		Status:         r.FormValue("status"),
		Note:           r.FormValue("note"),
		ExcludedModels: r.FormValue("excluded_models"),
		ModelAlias:     r.FormValue("model_alias"),
	}
	if err := h.authFiles.upsert(entry); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		h.renderAuthFilesPage(w, r, err.Error())
		return
	}
	http.Redirect(w, r, "/management/auth-files", http.StatusSeeOther)
}

// AuthFilesDelete deletes one auth-file row.
func (h *Handler) AuthFilesDelete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	h.authFiles.delete(r.FormValue("name"))
	http.Redirect(w, r, "/management/auth-files", http.StatusSeeOther)
}

func (h *Handler) renderAuthFilesPage(w http.ResponseWriter, r *http.Request, message string) {
	title, lang := h.pageContext(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = pages.AuthFilesPage(pages.AuthFilesPageData{
		Layout:      h.layoutData(title, lang, "/management/auth-files"),
		Heading:     T(lang, "auth_files.title"),
		Description: T(lang, "auth_files.description"),
		Error:       message,
		NameLabel:   T(lang, "auth_files.name"),
		Provider:    T(lang, "auth_files.provider"),
		Status:      T(lang, "auth_files.status"),
		Note:        T(lang, "auth_files.note"),
		AddLabel:    T(lang, "auth_files.add"),
		UpdateLabel: T(lang, "auth_files.update"),
		DeleteLabel: T(lang, "auth_files.delete"),
		EmptyText:   T(lang, "auth_files.empty"),
		Entries:     authFileViews(h.authFiles.list()),
	}).Render(r.Context(), w)
}

func (h *Handler) AuthFilesOAuthExcludedPage(w http.ResponseWriter, r *http.Request) {
	title, lang := h.pageContext(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = pages.AuthFilesOAuthExcludedPage(pages.AuthFilesOAuthExcludedPageData{
		Layout:      h.layoutData(title, lang, "/management/auth-files/oauth-excluded"),
		Heading:     T(lang, "auth_files.oauth_excluded.title"),
		Description: T(lang, "auth_files.oauth_excluded.description"),
		NameLabel:   T(lang, "auth_files.name"),
		ModelsLabel: T(lang, "auth_files.oauth_excluded.models"),
		SaveLabel:   T(lang, "auth_files.update"),
		Entries:     authFileViews(h.authFiles.list()),
	}).Render(r.Context(), w)
}

func (h *Handler) AuthFilesOAuthModelAliasPage(w http.ResponseWriter, r *http.Request) {
	title, lang := h.pageContext(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = pages.AuthFilesOAuthModelAliasPage(pages.AuthFilesOAuthModelAliasPageData{
		Layout:      h.layoutData(title, lang, "/management/auth-files/oauth-model-alias"),
		Heading:     T(lang, "auth_files.oauth_alias.title"),
		Description: T(lang, "auth_files.oauth_alias.description"),
		NameLabel:   T(lang, "auth_files.name"),
		AliasLabel:  T(lang, "auth_files.oauth_alias.alias"),
		SaveLabel:   T(lang, "auth_files.update"),
		Entries:     authFileViews(h.authFiles.list()),
	}).Render(r.Context(), w)
}

func authFileViews(entries []authFileEntry) []pages.AuthFileEntry {
	out := make([]pages.AuthFileEntry, 0, len(entries))
	for _, entry := range entries {
		out = append(out, pages.AuthFileEntry{
			Name:           entry.Name,
			Provider:       entry.Provider,
			Status:         entry.Status,
			Note:           entry.Note,
			ExcludedModels: entry.ExcludedModels,
			ModelAlias:     entry.ModelAlias,
		})
	}
	return out
}
