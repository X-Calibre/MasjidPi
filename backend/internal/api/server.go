package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/components"
	"github.com/X-Calibre/MasjidFrame/backend/internal/display"
	"github.com/X-Calibre/MasjidFrame/backend/internal/listen"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/dailycontent"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/economic"
	masjidboardruntime "github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/runtime"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/selection"
	masjidnetwork "github.com/X-Calibre/MasjidFrame/backend/internal/network"
	"github.com/X-Calibre/MasjidFrame/backend/internal/playback"
	"github.com/X-Calibre/MasjidFrame/backend/internal/storage"
	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
	masjidtimezone "github.com/X-Calibre/MasjidFrame/backend/internal/timezone"
	"github.com/X-Calibre/MasjidFrame/backend/internal/updates"
	"github.com/X-Calibre/MasjidFrame/backend/internal/version"
)

type masjidBoardStatusProvider interface {
	Configured() bool
	Selection() selection.State
	Results() []masjidboardruntime.Result
}
type masjidBoardEconomicProvider interface{ EconomicIndicators() *economic.Indicators }
type masjidBoardDailyContentProvider interface{ DailyIslamicContent() *dailycontent.Content }

type timezoneController interface {
	Zones(string) ([]masjidtimezone.Zone, error)
	Current() (string, bool, error)
	Set(context.Context, string) error
}

type updateController interface {
	Status() (updates.State, error)
	Check(context.Context) (updates.State, error)
	Approve() (updates.State, error)
	Postpone(time.Time) (updates.State, error)
	StartInstall(bool, bool) (updates.State, error)
}

type Server struct {
	posters                     posterCache
	httpServer                  *http.Server
	logger                      *slog.Logger
	playback                    *playback.Manager
	listen                      *listen.Controller
	streams                     *stream.Store
	favourites                  *storage.Favourites
	preferences                 *storage.Preferences
	audioDeviceState            *storage.AudioDeviceState
	masjidBoardService          masjidBoardStatusProvider
	masjidBoardSelectionManager masjidBoardSelectionManager
	masjidBoardMaintenance      masjidBoardMaintenance
	masjidBoardHierarchyPath    string
	masjidBoardCataloguePath    string
	masjidBoardScopePath        string
	catalogueFile               string
	catalogueDataRoot           string
	installed                   components.Installed
	wifi                        masjidnetwork.WiFiManager
	displaySettings             *display.Controller
	timezoneController          timezoneController
	updateController            updateController
}

type Config struct {
	Address                  string
	Frontend                 string
	CatalogueFile            string
	CatalogueDataRoot        string
	PreferencesPath          string
	Installed                components.Installed
	MasjidBoardHierarchyPath string
	MasjidBoardCataloguePath string
	MasjidBoardScopePath     string
}

type Dependencies struct {
	Reset                  func() error
	Logger                 *slog.Logger
	Playback               *playback.Manager
	Listen                 *listen.Controller
	Streams                *stream.Store
	Favourites             *storage.Favourites
	Preferences            *storage.Preferences
	AudioDeviceState       *storage.AudioDeviceState
	WiFi                   masjidnetwork.WiFiManager
	DisplaySettings        *display.Controller
	Timezone               timezoneController
	Updates                updateController
	MasjidBoardService     masjidBoardStatusProvider
	MasjidBoardMaintenance masjidBoardMaintenance
}

func New(config Config, dependencies Dependencies) *Server {
	mux := http.NewServeMux()
	fileServer := http.FileServer(http.Dir(config.Frontend))
	preferences := dependencies.Preferences
	if preferences == nil {
		preferences = storage.NewPreferences(config.PreferencesPath)
	}
	server := &Server{
		logger:                   dependencies.Logger,
		playback:                 dependencies.Playback,
		listen:                   dependencies.Listen,
		streams:                  dependencies.Streams,
		favourites:               dependencies.Favourites,
		preferences:              preferences,
		audioDeviceState:         dependencies.AudioDeviceState,
		masjidBoardService:       dependencies.MasjidBoardService,
		masjidBoardMaintenance:   dependencies.MasjidBoardMaintenance,
		masjidBoardHierarchyPath: config.MasjidBoardHierarchyPath,
		masjidBoardCataloguePath: config.MasjidBoardCataloguePath,
		masjidBoardScopePath:     config.MasjidBoardScopePath,
		catalogueFile:            config.CatalogueFile,
		catalogueDataRoot:        config.CatalogueDataRoot,
		installed:                config.Installed,
		wifi:                     dependencies.WiFi,
		displaySettings:          dependencies.DisplaySettings,
		timezoneController:       dependencies.Timezone,
		updateController:         dependencies.Updates,
		httpServer:               &http.Server{Addr: config.Address, Handler: mux},
	}
	server.SetMasjidBoardService(dependencies.MasjidBoardService)

	mux.Handle("/api/system/reset", &resetHandler{wifi: dependencies.WiFi, reset: dependencies.Reset, now: time.Now})
	mux.HandleFunc("/api/components", server.components)
	mux.HandleFunc("/api/version", server.version)
	mux.HandleFunc("/api/update/status", server.updateStatus)
	mux.HandleFunc("/api/update/check", server.updateCheck)
	mux.HandleFunc("/api/update/approve", server.updateApprove)
	mux.HandleFunc("/api/update/postpone", server.updatePostpone)
	mux.HandleFunc("/api/update/install", server.updateInstall)
	mux.HandleFunc("/api/update/restart", server.updateRestart)
	if config.Installed.Listen {
		mux.HandleFunc("/api/player/play", server.play)
		mux.HandleFunc("/api/player/stop", server.stop)
		mux.HandleFunc("/api/player/status", server.status)
		mux.HandleFunc("/api/player/volume", server.volume)
		mux.HandleFunc("/api/streams", server.streamsList)
		mux.HandleFunc("/api/favourites", server.favouritesHandler)
		mux.HandleFunc("/api/preferences", server.preferencesHandler)
		mux.HandleFunc("/api/catalogue/update", server.updateCatalogue)
		mux.HandleFunc("/api/listen/status", server.listenStatus)
		mux.HandleFunc("/api/listen/selection", server.listenSelection)
		mux.HandleFunc("/api/listen/power", server.listenPower)
		mux.HandleFunc("/api/listen/volume", server.listenVolume)
		mux.HandleFunc("/api/listen/radio-delay", server.listenRadioDelay)
		mux.HandleFunc("/api/listen/radio-schedule", server.listenRadioSchedule)
		mux.HandleFunc("/api/listen/adhaan", server.listenAdhaan)
		mux.HandleFunc("/api/listen/radio-mode", server.listenRadioMode)
		mux.HandleFunc("/api/listen/start", server.listenStart)
		mux.HandleFunc("/api/listen/stop", server.listenStop)
	}
	if config.Installed.Board {
		mux.HandleFunc("/appliance", server.applianceEntry)
		mux.HandleFunc("/api/setup/wifi/status", server.wifiStatus)
		mux.HandleFunc("/api/setup/wifi/networks", server.wifiNetworks)
		mux.HandleFunc("/api/setup/wifi/connect", server.wifiConnect)
		mux.HandleFunc("/api/setup/device-access", server.deviceAccess)
		mux.HandleFunc("/api/setup/clock", setupClock)
		mux.HandleFunc("/api/setup/timezones", server.timezones)
		mux.HandleFunc("/api/setup/timezone", server.timezone)
		mux.HandleFunc("/api/setup/board", server.boardSetup)
		mux.HandleFunc("/api/masjidboard/status", server.masjidBoardStatus)
		mux.HandleFunc("/api/masjidboard/boards/refresh", server.masjidBoardBoardsRefresh)
		mux.HandleFunc("/api/masjidboard/hidden-posters", server.masjidBoardHiddenPosters)
		mux.HandleFunc("/api/masjidboard/posters/", server.masjidBoardPoster)
		mux.HandleFunc("/api/masjidboard/display", server.masjidBoardDisplay)
		mux.HandleFunc("/api/masjidboard/hierarchy", server.masjidBoardHierarchy)
		mux.HandleFunc("/api/masjidboard/hierarchy/refresh", server.masjidBoardHierarchyRefresh)
		mux.HandleFunc("/api/masjidboard/scope", server.masjidBoardScope)
		mux.HandleFunc("/api/masjidboard/catalogue", server.masjidBoardCatalogue)
		mux.HandleFunc("/api/masjidboard/catalogue/refresh", server.masjidBoardCatalogueRefresh)
		mux.HandleFunc("/api/masjidboard/selection", server.masjidBoardSelection)
		mux.HandleFunc("/api/masjidboard/layout", server.masjidBoardLayout)
		mux.HandleFunc("/api/display/settings", server.displaySettingsHandler)
		mux.HandleFunc("/api/display/profile", server.displayProfileHandler)
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/index.html":
			if !config.Installed.Listen && config.Installed.Board {
				http.Redirect(w, r, "/masjidboard-config.html", http.StatusTemporaryRedirect)
				return
			}
		case "/masjidboard-config.html", "/masjidboard.html":
			if !config.Installed.Board {
				http.Redirect(w, r, "/index.html", http.StatusTemporaryRedirect)
				return
			}
		}
		w.Header().Set("X-Frame-Options", "DENY")
		fileServer.ServeHTTP(w, r)
	})
	return server
}

func (s *Server) applianceEntry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	const profile = "appliance-720"
	if s.wifi != nil {
		status, err := s.wifi.Status(r.Context())
		if err == nil && status.Supported && !status.Configured {
			http.Redirect(w, r, "/setup.html?profile="+profile, http.StatusTemporaryRedirect)
			return
		}
	}
	if s.masjidBoardService == nil || !s.masjidBoardService.Configured() {
		if s.preferences != nil {
			preferences, err := s.preferences.Load()
			if err == nil && preferences.BoardSetupDeferred {
				http.Redirect(w, r, "/masjidboard.html?profile="+profile, http.StatusTemporaryRedirect)
				return
			}
			if err != nil && s.logger != nil {
				s.logger.Warn("Could not load Board setup preference", "error", err)
			}
		}
		http.Redirect(
			w,
			r,
			"/setup.html?profile="+profile+"&step=location",
			http.StatusTemporaryRedirect,
		)
		return
	}
	http.Redirect(w, r, "/masjidboard.html?profile="+profile, http.StatusTemporaryRedirect)
}

func (s *Server) SetAudioDeviceState(state *storage.AudioDeviceState) { s.audioDeviceState = state }
func (s *Server) SetMasjidBoardService(service masjidBoardStatusProvider) {
	s.masjidBoardService = service
	if manager, ok := service.(masjidBoardSelectionManager); ok {
		s.masjidBoardSelectionManager = manager
	} else {
		s.masjidBoardSelectionManager = nil
	}
}
func (s *Server) SetMasjidBoardMaintenance(service masjidBoardMaintenance) {
	s.masjidBoardMaintenance = service
}
func (s *Server) SetMasjidBoardConfigurationPaths(hierarchyPath, scopePath, cataloguePath string) {
	s.masjidBoardHierarchyPath = hierarchyPath
	s.masjidBoardScopePath = scopePath
	s.masjidBoardCataloguePath = cataloguePath
}
func (s *Server) SetMasjidBoardCataloguePath(path string) { s.masjidBoardCataloguePath = path }
func (s *Server) Start() error {
	s.logger.Info("Starting HTTP server", "address", s.httpServer.Addr)
	err := s.httpServer.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("Stopping HTTP server")
	return s.httpServer.Shutdown(ctx)
}
func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte(version.AppName + " is running\nVersion: " + version.Version + "\n"))
}
