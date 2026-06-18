package management

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
)

type settingsStore struct {
	mu       sync.Mutex
	settings managementSettings
}

type managementSettings struct {
	LogsMaxTotalSizeMB int
	RequestLog         bool
	WebsocketAuth      bool
}

func newSettingsStore() *settingsStore {
	return &settingsStore{
		settings: managementSettings{LogsMaxTotalSizeMB: 100},
	}
}

func (s *settingsStore) snapshot() managementSettings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings
}

func (s *settingsStore) update(next managementSettings) {
	s.mu.Lock()
	s.settings = next
	s.mu.Unlock()
}

func parseSettingsForm(r *http.Request) (managementSettings, error) {
	logsMaxRaw := r.FormValue("logs_max_total_size_mb")
	logsMax, err := strconv.Atoi(logsMaxRaw)
	if err != nil || logsMax < 1 || logsMax > 10240 {
		return managementSettings{}, fmt.Errorf("logs max total size must be between 1 and 10240 MB")
	}
	return managementSettings{
		LogsMaxTotalSizeMB: logsMax,
		RequestLog:         r.FormValue("request_log") == "on",
		WebsocketAuth:      r.FormValue("websocket_auth") == "on",
	}, nil
}
