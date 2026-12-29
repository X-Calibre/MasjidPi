package updates

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// PostBootHealth uses local endpoints and systemd only. Internet availability
// is not a requirement for a healthy installed runtime. Board's existing
// local-display health checks remain in force until issue #134 is implemented.
func (w StandaloneWorker) PostBootHealth(ctx context.Context, version string) error {
	data, err := os.ReadFile("/etc/masjidframe/components.env")
	if err != nil {
		return err
	}
	var profile string
	for _, line := range strings.Split(string(data), "\n") {
		if value, found := strings.CutPrefix(line, "MASJIDFRAME_COMPONENTS="); found {
			if profile != "" {
				return fmt.Errorf("updates: ambiguous component profile")
			}
			profile = value
		}
	}
	var listen, board bool
	switch profile {
	case "listen":
		listen = true
	case "board":
		board = true
	case "listen,board", "board,listen", "both":
		listen, board = true, true
	default:
		return fmt.Errorf("updates: invalid installed component profile")
	}
	units := []string{"masjidframe.service", "masjidframe-standalone-recovery.service"}
	if board {
		units = append(units, "masjidframe-display.service")
	}
	for _, unit := range units {
		if _, err := w.run(ctx, "/usr/bin/systemctl", "is-active", "--quiet", unit); err != nil {
			return fmt.Errorf("updates: %s is not active", unit)
		}
	}

	endpoints := []string{"/api/version"}
	if listen {
		endpoints = append(endpoints, "/api/player/status")
	}
	if board {
		endpoints = append(endpoints, "/api/masjidboard/status")
	}
	client := &http.Client{
		Transport: &http.Transport{},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	defer client.CloseIdleConnections()
	for _, endpoint := range endpoints {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:8080"+endpoint, nil)
		if err != nil {
			return err
		}
		response, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("updates: post-reboot endpoint %s: %w", endpoint, err)
		}
		if response.StatusCode != http.StatusOK {
			response.Body.Close()
			return fmt.Errorf("updates: post-reboot endpoint %s returned HTTP %d", endpoint, response.StatusCode)
		}
		if endpoint == "/api/version" {
			var result struct {
				Version string `json:"version"`
			}
			err = json.NewDecoder(io.LimitReader(response.Body, 4096)).Decode(&result)
			response.Body.Close()
			if err != nil || result.Version != version {
				return fmt.Errorf("updates: post-reboot application version check failed")
			}
		} else {
			response.Body.Close()
		}
	}
	return nil
}
