package management

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"
	"sync"
	"time"
)

const sessionCookieName = "veluga_management_session"

type sessionStore struct {
	mu       sync.Mutex
	ttl      time.Duration
	sessions map[string]time.Time
}

func newSessionStore(ttl time.Duration) *sessionStore {
	if ttl <= 0 {
		ttl = 12 * time.Hour
	}
	return &sessionStore{
		ttl:      ttl,
		sessions: make(map[string]time.Time),
	}
}

func (s *sessionStore) create(now time.Time) (string, time.Time, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	expires := now.Add(s.ttl)

	s.mu.Lock()
	s.sessions[token] = expires
	s.mu.Unlock()

	return token, expires, nil
}

func (s *sessionStore) valid(token string, now time.Time) bool {
	if token == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	expires, ok := s.sessions[token]
	if !ok {
		return false
	}
	if !now.Before(expires) {
		delete(s.sessions, token)
		return false
	}
	return true
}

func (s *sessionStore) delete(token string) {
	if token == "" {
		return
	}
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
}

func (s *sessionStore) count(now time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	for token, expires := range s.sessions {
		if !now.Before(expires) {
			delete(s.sessions, token)
		}
	}
	return len(s.sessions)
}

func (h *Handler) authenticate(password string) bool {
	if h == nil || h.password == "" || password == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(password), []byte(h.password)) == 1
}

func (h *Handler) isAuthenticated(r *http.Request) bool {
	if h == nil || r == nil || h.sessions == nil {
		return false
	}
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return false
	}
	return h.sessions.valid(cookie.Value, time.Now())
}

func (h *Handler) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.isAuthenticated(r) {
			next(w, r)
			return
		}
		http.Redirect(w, r, "/management/login", http.StatusFound)
	}
}

func (h *Handler) setSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/management",
		Expires:  expires,
		HttpOnly: true,
		Secure:   h != nil && h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/management",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h != nil && h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func preferredLanguage(r *http.Request) string {
	if r == nil {
		return "en"
	}
	header := r.Header.Get("Accept-Language")
	if header == "" {
		return "en"
	}
	first := strings.Split(header, ",")[0]
	return normalizeLang(first)
}
