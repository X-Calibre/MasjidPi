package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/api"
	"github.com/X-Calibre/MasjidFrame/backend/internal/catalogue"
	"github.com/X-Calibre/MasjidFrame/backend/internal/components"
	"github.com/X-Calibre/MasjidFrame/backend/internal/config"
	"github.com/X-Calibre/MasjidFrame/backend/internal/display"
	"github.com/X-Calibre/MasjidFrame/backend/internal/listen"
	"github.com/X-Calibre/MasjidFrame/backend/internal/livestatus"
	"github.com/X-Calibre/MasjidFrame/backend/internal/logger"
	masjidnetwork "github.com/X-Calibre/MasjidFrame/backend/internal/network"
	"github.com/X-Calibre/MasjidFrame/backend/internal/playback"
	"github.com/X-Calibre/MasjidFrame/backend/internal/player"
	"github.com/X-Calibre/MasjidFrame/backend/internal/radio"
	"github.com/X-Calibre/MasjidFrame/backend/internal/storage"
	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
	masjidtimezone "github.com/X-Calibre/MasjidFrame/backend/internal/timezone"
	"github.com/X-Calibre/MasjidFrame/backend/internal/updates"
	"github.com/X-Calibre/MasjidFrame/backend/internal/version"
)

const (
	audioDeviceMissingCheckInterval = 2 * time.Second
	audioDeviceErrorCheckInterval   = 10 * time.Second
	audioDeviceHealthyCheckInterval = 30 * time.Second
)

func Run() error {
	log := logger.New()
	log.Info("Starting application", "name", version.AppName, "version", version.Version)

	paths, err := config.RuntimePaths()
	if err != nil {
		return fmt.Errorf("resolve runtime paths: %w", err)
	}
	cfg, err := config.Load(paths.Config)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	log.Info("Configuration loaded")

	installed := components.Current()
	log.Info("Installed component profile", "listen", installed.Listen, "board", installed.Board)
	if !installed.Listen && !installed.Board {
		return fmt.Errorf("no MasjidFrame components are installed")
	}
	if resetSupported(installed.Board) {
		if err := resumeReset(paths, resetSystemSettings); err != nil {
			return fmt.Errorf("finish settings reset: %w", err)
		}
	}
	timezoneController := masjidtimezone.NewController(paths.TimezoneState)
	if restored, err := timezoneController.Restore(context.Background()); err != nil {
		log.Warn("Could not restore saved timezone", "error", err)
	} else if restored {
		log.Info("Restored saved timezone")
	}

	displaySettings := display.NewController(paths.DisplaySettingsState, "")
	if err := displaySettings.Restore(); err != nil {
		log.Warn("Could not restore display brightness", "error", err)
	}

	platform := updates.DetectUpdatePlatform(version.Version)
	releaseSource := updates.GitHubClient{}
	if platform.Kind == updates.PlatformStandalone {
		releaseSource.StandaloneArchitecture = platform.Architecture
	}
	updateController := updates.NewController(
		updates.NewStore(paths.UpdateState),
		releaseSource,
		version.Version,
	)
	updateController.SetPlatform(platform)
	log.Info("Update platform", "kind", platform.Kind, "architecture", platform.Architecture, "supported", platform.Supported, "reason", platform.Reason)

	applianceUpdateController := newApplianceUpdates(updateController)
	if platform.Supported && platform.Kind == updates.PlatformApplianceAB {
		updateController.SetBundlePreparer(updates.Downloader{
			Directory: paths.UpdateDownloads,
			Verifier:  updates.CommandVerifier{},
		})
		updateController.SetInstaller(
			updates.CommandInstaller{Directory: paths.UpdateDownloads},
			updates.CommandRebooter{},
		)
		applianceUpdateController.SetTrialStatusSource(updates.CommandTrialStatus{})
		applianceUpdateController.SetReleaseRecordPath(updates.DefaultReleaseRecordPath)
	} else if platform.Supported && platform.Kind == updates.PlatformStandalone {
		updateController.SetBundlePreparer(updates.StandaloneDownloader{
			Directory:    paths.UpdateDownloads,
			Architecture: platform.Architecture,
		})
		updateController.SetStandaloneWorker(updates.StandaloneWorker{Directory: paths.UpdateDownloads})
		updateController.SetStandaloneRebooter(updates.CommandRebooter{})
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if !installed.Listen {
		masjidBoardService, masjidBoardMaintenance := startMasjidBoard(ctx, paths, log)
		applianceUpdateController.SetSafetyProviders(nil, masjidBoardService)
		if platform.Supported {
			go monitorUpdateChecks(ctx, applianceUpdateController, log)
		}
		server := newAPIServer(cfg, paths, installed, api.Dependencies{
			Logger:                 log,
			WiFi:                   masjidnetwork.NewNetworkManager(),
			MasjidBoardService:     masjidBoardService,
			MasjidBoardMaintenance: masjidBoardMaintenance,
			DisplaySettings:        displaySettings,
			Timezone:               timezoneController,
			Updates:                applianceUpdateController,
		})
		return runHTTPServer(ctx, server, log)
	}

	streamStore, err := stream.New(paths.Catalogue)
	if err != nil {
		return fmt.Errorf("load stream catalogue: %w", err)
	}
	radioCatalogue := radio.NewRemoteCatalogue(filepath.Join(paths.DataRoot, "radio-catalogue.signed.json"))
	if err := radioCatalogue.Load(ctx); err != nil {
		log.Warn("Saved radio catalogue invalid; using built-in catalogue", "error", err)
	}
	streamStore.ReplaceKind(stream.KindRadio, radioCatalogue.Stations())
	log.Info("Loaded stream catalogue", "streams", len(streamStore.All()), "radio_stations", len(radioCatalogue.Stations()))

	mpv := player.New(cfg.Player.Socket)
	if err := mpv.Start(); err != nil {
		return fmt.Errorf("start MPV: %w", err)
	}
	defer func() {
		log.Info("Stopping MPV")
		_ = mpv.Close()
	}()

	audioDeviceState := storage.NewAudioDeviceState(paths.AudioDeviceState)
	selectFirstRunAudioDevice := false
	if name, ok, err := audioDeviceState.Load(); err != nil {
		log.Warn("Could not load saved audio device", "error", err)
	} else if ok {
		if err := mpv.AudioDevice(name); err != nil {
			log.Warn("Could not restore saved audio device", "audio_device", name, "error", err)
		} else {
			log.Info("Restored audio device", "audio_device", name)
		}
	} else {
		selectFirstRunAudioDevice = true
	}

	playbackConfig, err := newPlaybackConfig(cfg)
	if err != nil {
		return fmt.Errorf("create playback configuration: %w", err)
	}
	playbackConfig.Logger = log
	playbackConfig.OfflineProbe = radio.Probe{}

	playbackManager := playback.New(mpv, playbackConfig)
	playbackManager.SetAudioDeviceProvider(player.NewALSAAudioDevices("/sys/class/sound", mpv))
	if selectFirstRunAudioDevice {
		devices, err := playbackManager.AudioDevices()
		if err != nil {
			log.Warn("Could not discover first-run audio devices", "error", err)
		} else if name, ok := preferredFirstRunAudioDevice(devices); ok {
			if err := playbackManager.AudioDevice(name); err != nil {
				log.Warn("Could not select first-run USB audio device", "audio_device", name, "error", err)
			} else if err := audioDeviceState.Save(name); err != nil {
				log.Warn("Could not save first-run USB audio device", "audio_device", name, "error", err)
			} else {
				log.Info("Selected first-run USB audio device", "audio_device", name)
			}
		}
	}
	volumeState := storage.NewVolume(paths.VolumeState)
	playbackManager.SetVolumePersistence(volumeState)
	if err := playbackManager.InitializeVolume(); err != nil {
		return fmt.Errorf("initialize hardware volume: %w", err)
	}

	mpvVersion, err := mpv.Version()
	if err != nil {
		return fmt.Errorf("get MPV version: %w", err)
	}
	status, err := mpv.Status()
	if err != nil {
		return fmt.Errorf("get MPV status: %w", err)
	}
	log.Info("Player status", "status", status)
	log.Info("Connected to MPV", "version", mpvVersion)

	liveStatus := livestatus.New("livemasjid.com", 1883, log)
	if cfg.Streams.LiveMasjidHTTPFallback {
		liveStatus.EnableHTTPFallback(filepath.Join(paths.DataRoot, "livemasjid-http-fallback-suspended.json"))
	}
	liveStatus.Start(ctx)
	defer liveStatus.Close()
	log.Info("LiveMasjid live-status monitor started")

	playbackManager.Start(ctx)
	listenController := listen.NewWithRadioClock(liveStatus, playback.NewListenOutput(playbackManager), timezoneController.LocalTime)
	preferences := storage.NewPreferences(paths.PreferencesState)
	prefs, err := preferences.Load()
	if err != nil {
		return fmt.Errorf("load Listen preferences: %w", err)
	}
	if err := listenController.SetMasjidVolume(prefs.MasjidVolume); err != nil {
		return fmt.Errorf("restore masjid volume: %w", err)
	}
	if err := listenController.SetRadioVolume(prefs.RadioVolume); err != nil {
		return fmt.Errorf("restore radio volume: %w", err)
	}
	if err := listenController.SetRadioResumeDelayMinutes(prefs.RadioResumeDelayMinutes); err != nil {
		return fmt.Errorf("restore radio resume delay: %w", err)
	}
	if err := listenController.SetRadioSchedule(prefs.RadioScheduleEnabled, prefs.RadioScheduleStart, prefs.RadioScheduleStop); err != nil {
		return fmt.Errorf("restore radio schedule: %w", err)
	}

	if prefs.SelectedMasjidID != "" {
		selected, findErr := streamStore.FindByID(prefs.SelectedMasjidID)
		if findErr != nil {
			log.Warn("Selected masjid is no longer in the catalogue", "stream_id", prefs.SelectedMasjidID)
		} else if selectErr := listenController.SelectMasjid(selected); selectErr != nil {
			log.Warn("Could not restore selected masjid", "stream_id", selected.ID, "error", selectErr)
		} else {
			log.Info("Restored selected masjid", "stream_id", selected.ID, "stream_name", selected.Name)
		}
	}
	if prefs.SelectedRadioID != "" {
		selected, findErr := streamStore.FindByID(prefs.SelectedRadioID)
		if findErr != nil {
			log.Warn("Selected radio station is no longer in the catalogue", "stream_id", prefs.SelectedRadioID)
		} else if selectErr := listenController.SelectRadio(selected); selectErr != nil {
			log.Warn("Could not restore selected radio station", "stream_id", selected.ID, "error", selectErr)
		} else {
			log.Info("Restored selected radio station", "stream_id", selected.ID, "stream_name", selected.Name)
		}
	}

	// Restore the persisted radio operation mode while the controller still has
	// its default powered-on module state. Power states are applied immediately
	// afterwards, so a persisted powered-off Radio can retain its mode without
	// startup treating the valid configuration as an error.
	if err := listenController.SetRadioMode(listen.RadioMode(prefs.RadioMode)); err != nil {
		return fmt.Errorf("restore radio mode: %w", err)
	}
	masjidEnabled := prefs.MasjidEnabledValue()
	radioEnabled := prefs.RadioEnabledValue()
	listenController.SetMasjidEnabled(masjidEnabled)
	if err := listenController.SetRadioEnabled(radioEnabled); err != nil {
		return fmt.Errorf("restore radio power state: %w", err)
	}
	if prefs.ResumeListening {
		listenController.Listen()
		log.Info("Restoring Listen active state")
	}

	go monitorAudioDevice(ctx, playbackManager, mpv, audioDeviceState, log)

	favourites := storage.NewFavourites(paths.FavouritesState)
	dependencies := api.Dependencies{
		Logger:           log,
		WiFi:             masjidnetwork.NewNetworkManager(),
		Playback:         playbackManager,
		Listen:           listenController,
		Streams:          streamStore,
		Favourites:       favourites,
		Preferences:      preferences,
		AudioDeviceState: audioDeviceState,
		DisplaySettings:  displaySettings,
		Timezone:         timezoneController,
		Updates:          applianceUpdateController,
	}
	if installed.Board {
		masjidBoardService, masjidBoardMaintenance := startMasjidBoard(ctx, paths, log)
		if masjidBoardService != nil {
			path := filepath.Join(paths.AppRoot, "adhaan.mp3")
			if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
				listenController.ConfigureAdhaan(path, masjidBoardService.AdhaanDue, prefs.AdhaanEnabled)
			}
		}
		dependencies.MasjidBoardService = masjidBoardService
		dependencies.MasjidBoardMaintenance = masjidBoardMaintenance
		applianceUpdateController.SetSafetyProviders(
			playbackManager,
			masjidBoardService,
		)
	} else {
		applianceUpdateController.SetSafetyProviders(playbackManager, nil)
	}
	listenController.Start(ctx)
	if platform.Supported {
		go monitorUpdateChecks(ctx, applianceUpdateController, log)
	}
	server := newAPIServer(cfg, paths, installed, dependencies)

	catalogueRefreshInterval, err := time.ParseDuration(cfg.Streams.RefreshInterval)
	if err != nil {
		return fmt.Errorf("parse catalogue refresh interval: %w", err)
	}
	if catalogueRefreshInterval <= 0 {
		return fmt.Errorf("catalogue refresh interval must be greater than zero")
	}
	go monitorCatalogueRefresh(ctx, catalogueRefreshInterval, paths.Catalogue, streamStore, log)
	go monitorRadioCatalogue(ctx, radioCatalogue, streamStore, listenController, log)
	return runHTTPServer(ctx, server, log)
}

func newAPIServer(cfg *config.Config, paths config.Paths, installed components.Installed, dependencies api.Dependencies) *api.Server {
	if a, ok := dependencies.Updates.(*applianceUpdates); ok && resetSupported(installed.Board) {
		dependencies.Reset = func() error { return a.requestReset(paths) }
	}
	if applianceUpdatesDisabled() {
		dependencies.Updates = nil
	}
	return api.New(api.Config{
		Address:                  cfg.HTTP.Address,
		Frontend:                 paths.Frontend,
		CatalogueFile:            paths.Catalogue,
		CatalogueDataRoot:        paths.DataRoot,
		PreferencesPath:          paths.PreferencesState,
		Installed:                installed,
		MasjidBoardHierarchyPath: paths.MasjidBoardHierarchy,
		MasjidBoardCataloguePath: paths.MasjidBoardCatalogue,
		MasjidBoardScopePath:     paths.MasjidBoardScope,
	}, dependencies)
}

func runHTTPServer(ctx context.Context, server *api.Server, log interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
}) error {
	go func() {
		<-ctx.Done()
		log.Info("Shutdown requested")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Error("HTTP shutdown failed", "error", err)
		}
	}()
	if err := server.Start(); err != nil {
		return fmt.Errorf("HTTP server stopped: %w", err)
	}
	return nil
}

func monitorCatalogueRefresh(ctx context.Context, interval time.Duration, catalogueFile string, streams *stream.Store, log interface {
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
}) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			updated, err := catalogue.Update(catalogueFile)
			if err != nil {
				log.Warn("Scheduled catalogue update failed", "error", err)
				continue
			}
			streams.ReplaceKind(stream.KindMasjid, updated)
			log.Info("Scheduled catalogue refresh completed", "streams", len(streams.All()))
		}
	}
}

func preferredFirstRunAudioDevice(devices []player.AudioDevice) (string, bool) {
	for _, device := range devices {
		if device.Name != "" && device.Description == "MasjidFrame Built-In Audio" && !device.Unavailable {
			return device.Name, true
		}
	}
	for _, device := range devices {
		if device.Name != "" && device.Description == "USB Audio" && !device.Unavailable {
			return device.Name, true
		}
	}
	return "", false
}

func monitorAudioDevice(ctx context.Context, manager *playback.Manager, mpv *player.MPV, state *storage.AudioDeviceState, log interface {
	Warn(msg string, args ...any)
}) {
	timer := time.NewTimer(audioDeviceMissingCheckInterval)
	defer timer.Stop()
	lastMode := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			nextCheck := audioDeviceErrorCheckInterval
			name, ok, err := state.Load()
			if err != nil || !ok || name == "" {
				timer.Reset(nextCheck)
				continue
			}
			devices, err := manager.AudioDevices()
			if err != nil {
				timer.Reset(nextCheck)
				continue
			}
			available := false
			for _, device := range devices {
				if device.Name == name {
					available = true
					break
				}
			}
			if available {
				nextCheck = audioDeviceHealthyCheckInterval
				current, err := mpv.GetProperty("audio-device")
				if err != nil {
					timer.Reset(audioDeviceErrorCheckInterval)
					continue
				}
				currentName, _ := current.(string)
				if currentName != name {
					if err := manager.AudioDevice(name); err != nil {
						timer.Reset(audioDeviceErrorCheckInterval)
						continue
					}
					if lastMode != "restored" {
						log.Warn("Restored audio device after it became available", "audio_device", name)
						lastMode = "restored"
					}
				}
				timer.Reset(nextCheck)
				continue
			}
			nextCheck = audioDeviceMissingCheckInterval
			current, err := mpv.GetProperty("audio-device")
			if err != nil {
				timer.Reset(audioDeviceErrorCheckInterval)
				continue
			}
			currentName, _ := current.(string)
			if currentName == name {
				if err := manager.AudioDevice("auto"); err != nil {
					timer.Reset(audioDeviceErrorCheckInterval)
					continue
				}
				if lastMode != "fallback" {
					log.Warn("Audio device unavailable, falling back to automatic output", "audio_device", name)
					lastMode = "fallback"
				}
			}
			timer.Reset(nextCheck)
		}
	}
}

func newPlaybackConfig(cfg *config.Config) (playback.Config, error) {
	retryInterval, err := time.ParseDuration(cfg.Playback.RetryInterval)
	if err != nil {
		return playback.Config{}, err
	}
	return playback.Config{RetryInterval: retryInterval}, nil
}
