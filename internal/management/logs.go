package management

import (
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/router-for-me/VelugaCLIProxyAPI/v7/internal/management/pages"
)

const defaultLogsPageSize = 20

type logEntry struct {
	Time    time.Time
	Level   string
	Message string
}

type logStore struct {
	mu      sync.Mutex
	entries []logEntry
}

func newLogStore() *logStore {
	return &logStore{}
}

func (s *logStore) add(entry logEntry) {
	if s == nil {
		return
	}
	entry.Level = strings.ToLower(strings.TrimSpace(entry.Level))
	if entry.Level == "" {
		entry.Level = "info"
	}
	if entry.Time.IsZero() {
		entry.Time = time.Now()
	}
	s.mu.Lock()
	s.entries = append(s.entries, entry)
	s.mu.Unlock()
}

func (s *logStore) page(level, query string, page, pageSize int) logsPage {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = defaultLogsPageSize
	}
	level = strings.ToLower(strings.TrimSpace(level))
	query = strings.ToLower(strings.TrimSpace(query))

	s.mu.Lock()
	defer s.mu.Unlock()

	filtered := make([]logEntry, 0, len(s.entries))
	for i := len(s.entries) - 1; i >= 0; i-- {
		entry := s.entries[i]
		if level != "" && !strings.EqualFold(entry.Level, level) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(entry.Message), query) {
			continue
		}
		filtered = append(filtered, entry)
	}

	start := (page - 1) * pageSize
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	return logsPage{
		Entries: filtered[start:end],
		Page:    page,
		HasPrev: page > 1,
		HasNext: end < len(filtered),
	}
}

type logsPage struct {
	Entries []logEntry
	Page    int
	HasPrev bool
	HasNext bool
}

type logBroker struct {
	mu          sync.Mutex
	subscribers map[chan logEntry]struct{}
}

func newLogBroker() *logBroker {
	return &logBroker{subscribers: map[chan logEntry]struct{}{}}
}

func (b *logBroker) subscribe() chan logEntry {
	ch := make(chan logEntry, 8)
	if b == nil {
		return ch
	}
	b.mu.Lock()
	b.subscribers[ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

func (b *logBroker) unsubscribe(ch chan logEntry) {
	if b == nil || ch == nil {
		return
	}
	b.mu.Lock()
	delete(b.subscribers, ch)
	close(ch)
	b.mu.Unlock()
}

func (b *logBroker) publish(entry logEntry) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subscribers {
		select {
		case ch <- entry:
		default:
		}
	}
}

func (h *Handler) LogsPage(w http.ResponseWriter, r *http.Request) {
	title, lang := h.pageContext(r)
	page := parsePositiveInt(r.URL.Query().Get("page"), 1)
	current := h.logs.page(r.URL.Query().Get("level"), r.URL.Query().Get("q"), page, defaultLogsPageSize)
	data := pages.LogsPageData{
		Layout:        h.layoutData(title, lang, "/management/logs"),
		Heading:       T(lang, "logs.title"),
		Description:   T(lang, "logs.description"),
		FilterLabel:   T(lang, "logs.filter"),
		SearchLabel:   T(lang, "logs.search"),
		ApplyLabel:    T(lang, "logs.apply"),
		EmptyText:     T(lang, "logs.empty"),
		PrevLabel:     T(lang, "logs.prev"),
		NextLabel:     T(lang, "logs.next"),
		PageLabel:     T(lang, "logs.page", current.Page),
		StreamURL:     "/management/logs/stream",
		SelectedLevel: r.URL.Query().Get("level"),
		SearchQuery:   r.URL.Query().Get("q"),
		Entries:       logEntryViews(current.Entries),
		HasPrev:       current.HasPrev,
		HasNext:       current.HasNext,
		PrevURL:       logsPageURL(r, current.Page-1),
		NextURL:       logsPageURL(r, current.Page+1),
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if isHXRequest(r) {
		_ = pages.LogsList(data).Render(r.Context(), w)
		return
	}
	_ = pages.LogsPage(data).Render(r.Context(), w)
}

func (h *Handler) LogsStream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	ch := h.logBroker.subscribe()
	defer h.logBroker.unsubscribe(ch)

	_, _ = fmt.Fprint(w, "event: ready\ndata: connected\n\n")
	flusher.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case entry := <-ch:
			_, _ = fmt.Fprintf(w, "event: new-log\ndata: %s\n\n", sseLogFragment(entry))
			flusher.Flush()
		}
	}
}

func (h *Handler) appendLog(entry logEntry) {
	if h == nil {
		return
	}
	h.logs.add(entry)
	h.logBroker.publish(entry)
}

func logEntryViews(entries []logEntry) []pages.LogEntry {
	out := make([]pages.LogEntry, 0, len(entries))
	for _, entry := range entries {
		out = append(out, pages.LogEntry{
			Time:    entry.Time.Format("2006-01-02 15:04:05"),
			Level:   entry.Level,
			Message: entry.Message,
		})
	}
	return out
}

func sseLogFragment(entry logEntry) string {
	level := escapeSSEHTML(entry.Level)
	message := escapeSSEHTML(entry.Message)
	timestamp := escapeSSEHTML(entry.Time.Format("2006-01-02 15:04:05"))
	return `<div class="log-line level-` + level + `"><span>` + timestamp + `</span><strong>` + level + `</strong><code>` + message + `</code></div>`
}

func escapeSSEHTML(value string) string {
	escaped := html.EscapeString(value)
	escaped = strings.ReplaceAll(escaped, "\r\n", "&#10;")
	escaped = strings.ReplaceAll(escaped, "\r", "&#10;")
	escaped = strings.ReplaceAll(escaped, "\n", "&#10;")
	return escaped
}

func parsePositiveInt(raw string, fallback int) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func logsPageURL(r *http.Request, page int) string {
	if page < 1 {
		page = 1
	}
	q := r.URL.Query()
	q.Set("page", strconv.Itoa(page))
	return "/management/logs?" + q.Encode()
}
