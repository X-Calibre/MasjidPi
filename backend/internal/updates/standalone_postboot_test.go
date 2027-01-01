package updates

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestStandalonePostBootHealthDisplayOwnership(t *testing.T) {
	for _, tc := range []struct {
		name       string
		profile    string
		display    string
		displayErr error
		apiFailure bool
		wantErr    bool
	}{
		{name: "headless board", profile: "board", display: "No display connected; local display service is stopped."},
		{name: "connected board", profile: "listen,board", display: "Connected display service is stable."},
		{name: "unstable renderer", profile: "board", display: "Not stable", displayErr: errors.New("exit status 1"), wantErr: true},
		{name: "headless board API failed", profile: "board", display: "No display connected", apiFailure: true, wantErr: true},
		{name: "listen only", profile: "listen"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var endpoints []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				endpoints = append(endpoints, r.URL.Path)
				mu.Unlock()
				if tc.apiFailure && r.URL.Path == "/api/masjidboard/status" {
					http.Error(w, "Board unavailable", http.StatusServiceUnavailable)
					return
				}
				fmt.Fprint(w, `{"version":"v1.7.3"}`)
			}))
			defer server.Close()

			var commands []string
			worker := StandaloneWorker{
				command: func(_ context.Context, binary string, args ...string) ([]byte, error) {
					commands = append(commands, binary+" "+strings.Join(args, " "))
					if binary == "/opt/masjidframe/bin/masjidframe-display-monitor" {
						return []byte(tc.display), tc.displayErr
					}
					return nil, nil
				},
			}
			err := worker.postBootHealth(t.Context(), "v1.7.3", []byte("MASJIDFRAME_COMPONENTS="+tc.profile), server.URL)
			if (err != nil) != tc.wantErr {
				t.Fatalf("health error = %v, want error %t", err, tc.wantErr)
			}
			wantCommands := []string{
				"/usr/bin/systemctl is-active --quiet masjidframe.service",
				"/usr/bin/systemctl is-active --quiet masjidframe-standalone-recovery.service",
			}
			if strings.Contains(tc.profile, "board") {
				wantCommands = append(wantCommands,
					"/usr/bin/systemctl is-active --quiet masjidframe-display-monitor.service",
					"/opt/masjidframe/bin/masjidframe-display-monitor --health")
			}
			if !slices.Equal(commands, wantCommands) {
				t.Fatalf("commands = %v, want %v", commands, wantCommands)
			}
			mu.Lock()
			defer mu.Unlock()
			if tc.displayErr != nil {
				if len(endpoints) != 0 {
					t.Fatalf("unstable local display unexpectedly passed to API checks: %v", endpoints)
				}
				return
			}
			wantEndpoints := []string{"/api/version"}
			if strings.Contains(tc.profile, "listen") {
				wantEndpoints = append(wantEndpoints, "/api/player/status")
			}
			if strings.Contains(tc.profile, "board") {
				wantEndpoints = append(wantEndpoints, "/api/masjidboard/status")
			}
			if !slices.Equal(endpoints, wantEndpoints) {
				t.Fatalf("endpoints = %v, want %v", endpoints, wantEndpoints)
			}
		})
	}
}
