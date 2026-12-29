package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/listen"
	"github.com/X-Calibre/MasjidFrame/backend/internal/playback"
	"github.com/X-Calibre/MasjidFrame/backend/internal/storage"
)

func TestListenStatusIncludesActiveAudioDevice(t *testing.T) {
	player := &apiTestPlayer{volume: 100}
	manager := playback.New(player, playback.Config{})
	const audioDevice = "alsa/plughw:CARD=vc4hdmi0,DEV=0"
	if err := manager.AudioDevice(audioDevice); err != nil {
		t.Fatalf("set audio device: %v", err)
	}

	server := &Server{
		listen:   listen.New(nil, nil),
		playback: manager,
	}
	request := httptest.NewRequest(http.MethodGet, "/api/listen/status", nil)
	response := httptest.NewRecorder()

	server.listenStatus(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", response.Code, http.StatusOK)
	}
	var status listenStatusResponse
	if err := json.NewDecoder(response.Body).Decode(&status); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if status.MasjidAvailability != listen.MasjidUnknown || status.MasjidStatusFeed != "unknown" || status.MasjidOnline {
		t.Fatalf("unexpected masjid availability: %+v", status)
	}
	if status.AudioDevice != audioDevice {
		t.Fatalf("audio device = %q, want %q", status.AudioDevice, audioDevice)
	}
}

func TestAdhaanPreference(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	server := &Server{listen: listen.New(nil, nil), preferences: storage.NewPreferences(path)}
	save := func(body string) int {
		response := httptest.NewRecorder()
		server.listenAdhaan(response, httptest.NewRequest(http.MethodPut, "/api/listen/adhaan", strings.NewReader(body)))
		return response.Code
	}
	if save(`{"enabled":true}`) != http.StatusServiceUnavailable {
		t.Fatal("missing recording should prevent enabling")
	}
	server.listen.ConfigureAdhaan("adhaan.mp3", func(time.Time) time.Time { return time.Time{} }, false)
	if save(`{}`) != http.StatusBadRequest || save(`{"enabled":true}`) != http.StatusOK {
		t.Fatal("invalid Adhaan preference response")
	}
	prefs, err := storage.NewPreferences(path).Load()
	if err != nil || !prefs.AdhaanEnabled || !server.listen.Status().AdhaanEnabled {
		t.Fatal("Adhaan setting did not persist")
	}
	if save(`{"enabled":false}`) != http.StatusOK || server.listen.Status().AdhaanEnabled {
		t.Fatal("could not disable Adhaan")
	}
}
