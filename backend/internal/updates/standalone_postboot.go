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
// is not a requirement for a healthy installed runtime. Board's monitor
// validates a stable local display when connected and a stopped renderer otherwise.
func (w StandaloneWorker) PostBootHealth(ctx context.Context, version string) error {
	data, err := os.ReadFile("/etc/masjidframe/components.env")
	if err != nil {
		return err
	}
	return w.postBootHealth(ctx, version, data, "http://127.0.0.1:8080")
}

func (w StandaloneWorker) postBootHealth(ctx context.Context, version string, data []byte, baseURL string) error {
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
		units = append(units, "masjidframe-display-monitor.service")
	}
	for _, unit := range units {
		if _, err := w.run(ctx, "/usr/bin/systemctl", "is-active", "--quiet", unit); err != nil {
			return fmt.Errorf("updates: %s is not active", unit)
		}
	}

	if board {
		if output, err := w.run(ctx, "/opt/masjidframe/bin/masjidframe-display-monitor", "--health"); err != nil {
			return fmt.Errorf("updates: standalone display health: %s: %w", strings.TrimSpace(string(output)), err)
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
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+endpoint, nil)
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
