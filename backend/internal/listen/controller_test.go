package listen

import (
	"fmt"
	"testing"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
)

type fakeAvailability struct{ available map[string]bool }

func (f *fakeAvailability) Status(mount string) (bool, bool, time.Time) {
	available, ok := f.available[mount]
	return available, ok, time.Now()
}
func (f *fakeAvailability) Events() <-chan string { return nil }

type activation struct {
	id     string
	volume int
}
type fakeOutput struct {
	activations []activation
	volumes     []int
	stops       int
}

func (f *fakeOutput) Activate(selected stream.Stream, volume int) error {
	f.activations = append(f.activations, activation{id: selected.ID, volume: volume})
	return nil
}
func (f *fakeOutput) SetSoftwareVolume(volume int) error {
	f.volumes = append(f.volumes, volume)
	return nil
}
func (f *fakeOutput) Stop() error { f.stops++; return nil }

func TestControllerUsesRadioUntilMasjidComesOnline(t *testing.T) {
	availability := &fakeAvailability{available: map[string]bool{"masjid-a": false}}
	output := &fakeOutput{}
	controller := New(availability, output)
	masjid := &stream.Stream{ID: "masjid-a", URL: "https://example.test/masjid"}
	radio := &stream.Stream{ID: "radio-a", Kind: stream.KindRadio, URL: "https://example.test/radio"}
	_ = controller.SelectMasjid(masjid)
	_ = controller.SelectRadio(radio)
	controller.Listen()
	controller.step()
	if controller.Status().ActiveSource != ActiveRadio {
		t.Fatal("radio should be active")
	}
	availability.available[masjid.ID] = true
	controller.step()
	if controller.Status().ActiveSource != ActiveMasjid {
		t.Fatal("masjid should interrupt immediately")
	}
}

func TestStatusIncludesSelectedAndActiveSourceNames(t *testing.T) {
	availability := &fakeAvailability{available: map[string]bool{"masjid-a": false}}
	controller := New(availability, &fakeOutput{})
	masjid := &stream.Stream{ID: "masjid-a", Name: "Masjid us Salaam"}
	radio := &stream.Stream{ID: "radio-a", Kind: stream.KindRadio, Name: "Radio Islam International"}
	_ = controller.SelectMasjid(masjid)
	_ = controller.SelectRadio(radio)
	controller.Listen()
	controller.step()

	status := controller.Status()
	if status.MasjidName != masjid.Name || status.RadioName != radio.Name {
		t.Fatalf("selected names missing from status: %+v", status)
	}
	if status.ActiveSource != ActiveRadio || status.ActiveStreamName != radio.Name {
		t.Fatalf("active source name missing from status: %+v", status)
	}
}

func TestControllerDelaysRadioAfterActiveMasjidGoesOffline(t *testing.T) {
	availability := &fakeAvailability{available: map[string]bool{"masjid-a": true}}
	output := &fakeOutput{}
	controller := New(availability, output)
	controller.radioResumeDelay = 20 * time.Millisecond
	masjid := &stream.Stream{ID: "masjid-a"}
	radio := &stream.Stream{ID: "radio-a", Kind: stream.KindRadio}
	_ = controller.SelectMasjid(masjid)
	_ = controller.SelectRadio(radio)
	controller.Listen()
	controller.step()
	availability.available[masjid.ID] = false
	controller.step()
	if status := controller.Status(); status.ActiveSource != ActiveNone || !status.RadioResumePending {
		t.Fatalf("unexpected hold status: %+v", status)
	}
	time.Sleep(25 * time.Millisecond)
	controller.step()
	if status := controller.Status(); status.ActiveSource != ActiveRadio || status.RadioResumePending {
		t.Fatalf("unexpected post-delay status: %+v", status)
	}
}

func TestPlayNowOverridesQuietTimeAndDelay(t *testing.T) {
	availability := &fakeAvailability{available: map[string]bool{"masjid-a": false}}
	output := &fakeOutput{}
	controller := New(availability, output)
	radio := &stream.Stream{ID: "radio-a", Kind: stream.KindRadio}
	_ = controller.SelectRadio(radio)
	now := time.Now()
	start := now.Add(2 * time.Minute)
	stop := now.Add(3 * time.Minute)
	_ = controller.SetRadioSchedule(true, fmt.Sprintf("%02d:%02d", start.Hour(), start.Minute()), fmt.Sprintf("%02d:%02d", stop.Hour(), stop.Minute()))
	controller.Listen()
	controller.step()
	if controller.Status().ActiveSource != ActiveNone {
		t.Fatal("schedule should initially silence radio")
	}
	if err := controller.SetRadioMode(RadioModePlayNow); err != nil {
		t.Fatal(err)
	}
	controller.step()
	status := controller.Status()
	if status.ActiveSource != ActiveRadio || status.RadioMode != RadioModePlayNow {
		t.Fatalf("play now did not override quiet time: %+v", status)
	}
}

func TestPlayNowEndsWhenMasjidComesOnline(t *testing.T) {
	availability := &fakeAvailability{available: map[string]bool{"masjid-a": false}}
	controller := New(availability, &fakeOutput{})
	masjid := &stream.Stream{ID: "masjid-a"}
	radio := &stream.Stream{ID: "radio-a", Kind: stream.KindRadio}
	_ = controller.SelectMasjid(masjid)
	_ = controller.SelectRadio(radio)
	controller.Listen()
	if err := controller.SetRadioMode(RadioModePlayNow); err != nil {
		t.Fatal(err)
	}
	controller.step()
	availability.available[masjid.ID] = true
	controller.step()
	status := controller.Status()
	if status.ActiveSource != ActiveMasjid || status.RadioMode != RadioModeSchedule {
		t.Fatalf("masjid should cancel play-now override: %+v", status)
	}
}

func TestStoppedRadioRemainsStoppedAcrossMasjidEvents(t *testing.T) {
	availability := &fakeAvailability{available: map[string]bool{"masjid-a": false}}
	controller := New(availability, &fakeOutput{})
	masjid := &stream.Stream{ID: "masjid-a"}
	radio := &stream.Stream{ID: "radio-a", Kind: stream.KindRadio}
	_ = controller.SelectMasjid(masjid)
	_ = controller.SelectRadio(radio)
	controller.Listen()
	if err := controller.SetRadioMode(RadioModeStopped); err != nil {
		t.Fatal(err)
	}
	controller.step()
	if controller.Status().ActiveSource != ActiveNone {
		t.Fatal("stopped mode should silence radio")
	}
	availability.available[masjid.ID] = true
	controller.step()
	if controller.Status().ActiveSource != ActiveMasjid {
		t.Fatal("masjid must still play while radio is stopped")
	}
	availability.available[masjid.ID] = false
	controller.step()
	status := controller.Status()
	if status.ActiveSource != ActiveNone || status.RadioMode != RadioModeStopped {
		t.Fatalf("radio stop should persist after masjid event: %+v", status)
	}
	if err := controller.SetRadioMode(RadioModeSchedule); err != nil {
		t.Fatal(err)
	}
	controller.step()
	if controller.Status().ActiveSource != ActiveRadio {
		t.Fatal("play on schedule should re-enable radio")
	}
}

func TestControllerCancelsRadioDelayWhenMasjidReturns(t *testing.T) {
	availability := &fakeAvailability{available: map[string]bool{"masjid-a": true}}
	controller := New(availability, &fakeOutput{})
	controller.radioResumeDelay = time.Minute
	masjid := &stream.Stream{ID: "masjid-a"}
	radio := &stream.Stream{ID: "radio-a", Kind: stream.KindRadio}
	_ = controller.SelectMasjid(masjid)
	_ = controller.SelectRadio(radio)
	controller.Listen()
	controller.step()
	availability.available[masjid.ID] = false
	controller.step()
	availability.available[masjid.ID] = true
	controller.step()
	status := controller.Status()
	if status.ActiveSource != ActiveMasjid || status.RadioResumePending {
		t.Fatalf("unexpected status: %+v", status)
	}
}

func TestControllerRadioScheduleSilencesOutsideWindow(t *testing.T) {
	controller := New(&fakeAvailability{available: map[string]bool{}}, &fakeOutput{})
	radio := &stream.Stream{ID: "radio-a", Kind: stream.KindRadio}
	_ = controller.SelectRadio(radio)
	now := time.Now()
	start := now.Add(2 * time.Minute)
	stop := now.Add(3 * time.Minute)
	if err := controller.SetRadioSchedule(true, fmt.Sprintf("%02d:%02d", start.Hour(), start.Minute()), fmt.Sprintf("%02d:%02d", stop.Hour(), stop.Minute())); err != nil {
		t.Fatal(err)
	}
	controller.Listen()
	controller.step()
	status := controller.Status()
	if status.ActiveSource != ActiveNone || status.RadioScheduleAllowsNow {
		t.Fatalf("unexpected schedule status: %+v", status)
	}
}

func TestRadioWindowAllowsDaytimeAndOvernightRanges(t *testing.T) {
	day := time.Date(2026, 8, 27, 12, 0, 0, 0, time.Local)
	if !radioWindowAllows(day, "06:00", "22:00") {
		t.Fatal("12:00 should be inside daytime range")
	}
	if radioWindowAllows(time.Date(2026, 8, 27, 23, 0, 0, 0, time.Local), "06:00", "22:00") {
		t.Fatal("23:00 should be outside daytime range")
	}
	if !radioWindowAllows(time.Date(2026, 8, 27, 23, 0, 0, 0, time.Local), "22:00", "02:00") {
		t.Fatal("23:00 should be inside overnight range")
	}
}

func TestControllerAppliesIndependentActiveSourceVolumes(t *testing.T) {
	availability := &fakeAvailability{available: map[string]bool{"masjid-a": false}}
	output := &fakeOutput{}
	controller := New(availability, output)
	masjid := &stream.Stream{ID: "masjid-a"}
	radio := &stream.Stream{ID: "radio-a", Kind: stream.KindRadio}
	_ = controller.SelectMasjid(masjid)
	_ = controller.SelectRadio(radio)
	controller.Listen()
	controller.step()
	if err := controller.SetRadioVolume(55); err != nil {
		t.Fatal(err)
	}
	if len(output.volumes) != 1 || output.volumes[0] != 55 {
		t.Fatalf("unexpected volumes: %#v", output.volumes)
	}
	if err := controller.SetMasjidVolume(90); err != nil {
		t.Fatal(err)
	}
	availability.available[masjid.ID] = true
	controller.step()
	last := output.activations[len(output.activations)-1]
	if last.id != masjid.ID || last.volume != 90 {
		t.Fatalf("unexpected masjid activation: %#v", last)
	}
}

func TestControllerStopsAllAudioWhenListeningDisabled(t *testing.T) {
	output := &fakeOutput{}
	controller := New(&fakeAvailability{available: map[string]bool{}}, output)
	radio := &stream.Stream{ID: "radio-a", Kind: stream.KindRadio}
	_ = controller.SelectRadio(radio)
	controller.Listen()
	controller.step()
	controller.Stop()
	controller.step()
	if controller.Status().ActiveSource != ActiveNone {
		t.Fatal("active source should be none")
	}
}

func TestMasjidPowerOffStopsControllerAndForcesRadioOff(t *testing.T) {
	availability := &fakeAvailability{available: map[string]bool{"masjid-a": false}}
	output := &fakeOutput{}
	controller := New(availability, output)
	masjid := &stream.Stream{ID: "masjid-a"}
	radio := &stream.Stream{ID: "radio-a", Kind: stream.KindRadio}
	_ = controller.SelectMasjid(masjid)
	_ = controller.SelectRadio(radio)
	controller.Listen()
	controller.step()
	if controller.Status().ActiveSource != ActiveRadio {
		t.Fatal("radio should be active before power off")
	}
	controller.SetMasjidEnabled(false)
	controller.step()
	status := controller.Status()
	if status.Listening {
		t.Fatalf("controller should be stopped: %+v", status)
	}
	if status.MasjidEnabled || status.RadioEnabled {
		t.Fatalf("both modules should be off: %+v", status)
	}
	if status.ActiveSource != ActiveNone {
		t.Fatalf("active source should be none: %+v", status)
	}
}

func TestListenCannotStartWhileMasjidPowerIsOff(t *testing.T) {
	controller := New(&fakeAvailability{available: map[string]bool{}}, &fakeOutput{})
	controller.SetMasjidEnabled(false)
	controller.Listen()
	if status := controller.Status(); status.Listening {
		t.Fatalf("controller must remain stopped while masjid is off: %+v", status)
	}
}

func TestControllerRejectsWrongSourceKinds(t *testing.T) {
	controller := New(nil, &fakeOutput{})
	radio := &stream.Stream{ID: "radio", Kind: stream.KindRadio}
	masjid := &stream.Stream{ID: "masjid"}
	if err := controller.SelectMasjid(radio); err == nil {
		t.Fatal("expected radio rejection")
	}
	if err := controller.SelectRadio(masjid); err == nil {
		t.Fatal("expected masjid rejection")
	}
}

func TestRadioScheduleUsesDeviceClock(t *testing.T) {
	local := time.Date(2026, 12, 24, 8, 0, 0, 0, time.FixedZone("SAST", 7200))
	controller := NewWithRadioClock(nil, &fakeOutput{}, func(time.Time) time.Time { return local })
	if err := controller.SelectRadio(&stream.Stream{ID: "radio-a", Kind: stream.KindRadio}); err != nil {
		t.Fatal(err)
	}
	if err := controller.SetRadioSchedule(true, "08:00", "09:00"); err != nil {
		t.Fatal(err)
	}
	controller.Listen()
	controller.step()
	if status := controller.Status(); !status.RadioScheduleAllowsNow || status.ActiveSource != ActiveRadio {
		t.Fatalf("expected playback at local start: %+v", status)
	}
	if err := controller.SetRadioMode(RadioModePlayNow); err != nil {
		t.Fatal(err)
	}
	local = local.Add(time.Hour)
	controller.step()
	if status := controller.Status(); status.RadioScheduleAllowsNow || status.ActiveSource != ActiveNone {
		t.Fatalf("expected silence at local stop: %+v", status)
	}
}

type adhaanOutput struct {
	fakeOutput
	playing bool
}

func (o *adhaanOutput) AdhaanPlaying() bool { return o.playing }

func TestAdhaanInterruptsRadioOnceAndYieldsToMasjid(t *testing.T) {
	availability := &fakeAvailability{available: map[string]bool{"masjid": false}}
	output := &adhaanOutput{playing: true}
	c := New(availability, output)
	due := time.Now()
	c.ConfigureAdhaan("adhaan.mp3", func(time.Time) time.Time { return due }, false)
	_ = c.SelectMasjid(&stream.Stream{ID: "masjid", Kind: stream.KindMasjid})
	_ = c.SelectRadio(&stream.Stream{ID: "radio", Kind: stream.KindRadio})
	c.Listen()
	c.step()
	if c.Status().ActiveSource != ActiveRadio {
		t.Fatal("expected radio by default")
	}
	c.SetAdhaanEnabled(true)
	c.step()
	c.step()
	if c.Status().ActiveSource != ActiveAdhaan || len(output.activations) != 2 {
		t.Fatal("expected one Adhaan")
	}
	output.playing = false
	c.step()
	if c.Status().ActiveSource != ActiveRadio {
		t.Fatal("expected radio to resume")
	}
	due = due.Add(time.Hour)
	output.playing = true
	c.step()
	availability.available["masjid"] = true
	c.step()
	if c.Status().ActiveSource != ActiveMasjid {
		t.Fatal("expected live priority")
	}
	availability.available["masjid"] = false
	c.step()
	if c.Status().ActiveSource == ActiveAdhaan {
		t.Fatal("interrupted recording replayed")
	}
}

type statusFeed struct {
	fakeAvailability
	connected bool
}

func (f *statusFeed) Connected() bool { return f.connected }

type viableOutput struct {
	fakeOutput
	viable bool
}

func (o *viableOutput) MasjidPlaybackViable(string) bool { return o.viable }

func TestUnknownMasjidStatusPreservesRadioAndExistingBroadcast(t *testing.T) {
	feed := &statusFeed{fakeAvailability: fakeAvailability{available: map[string]bool{}}}
	output := &viableOutput{viable: true}
	controller := New(feed, output)
	_ = controller.SelectMasjid(&stream.Stream{ID: "one"})
	_ = controller.SelectRadio(&stream.Stream{ID: "radio", Kind: stream.KindRadio})
	controller.Listen()
	controller.step()
	if s := controller.Status(); s.ActiveSource != ActiveRadio || s.MasjidAvailability != MasjidUnknown || s.MasjidStatusFeed != "unavailable" || s.MasjidOnline {
		t.Fatalf("cold boot without MQTT: %+v", s)
	}

	feed.connected = true
	controller.step()
	if s := controller.Status(); s.ActiveSource != ActiveRadio || s.MasjidAvailability != MasjidUnknown || s.MasjidStatusFeed != "connected" {
		t.Fatalf("connected, awaiting event: %+v", s)
	}
	feed.available["one"] = true
	controller.step()
	if s := controller.Status(); s.ActiveSource != ActiveMasjid || s.MasjidAvailability != MasjidOnline || !s.MasjidOnline {
		t.Fatalf("fresh started event: %+v", s)
	}
	feed.connected = false
	delete(feed.available, "one")
	controller.step()
	if s := controller.Status(); s.ActiveSource != ActiveMasjid || s.MasjidAvailability != MasjidUnknown || s.RadioResumePending || s.MasjidOnline {
		t.Fatalf("healthy broadcast interrupted or stale availability: %+v", s)
	}
	if len(output.activations) != 2 || output.stops != 0 {
		t.Fatalf("feed outage restarted audio: %+v", output)
	}
	if err := controller.SetRadioMode(RadioModePlayNow); err == nil {
		t.Fatal("play now must not interrupt retained masjid")
	}
	feed.connected = true
	controller.step()
	feed.available["one"] = false
	controller.step()
	if s := controller.Status(); s.ActiveSource != ActiveNone || s.MasjidAvailability != MasjidOffline || !s.RadioResumePending {
		t.Fatalf("confirmed stopped event did not apply resume delay: %+v", s)
	}
}

func TestUnknownMasjidStatusAfterPlaybackFailureUsesRadioResumePolicy(t *testing.T) {
	feed := &fakeAvailability{available: map[string]bool{"one": true}}
	output := &viableOutput{viable: true}
	controller := New(feed, output)
	_ = controller.SelectMasjid(&stream.Stream{ID: "one"})
	_ = controller.SelectRadio(&stream.Stream{ID: "radio", Kind: stream.KindRadio})
	controller.Listen()
	controller.step()
	delete(feed.available, "one")
	output.viable = false
	controller.step()
	if s := controller.Status(); s.ActiveSource != ActiveNone || !s.RadioResumePending || s.MasjidAvailability != MasjidUnknown {
		t.Fatalf("failed playback did not start resume delay: %+v", s)
	}
	controller.radioResumeAt = time.Now().Add(-time.Second)
	controller.step()
	if s := controller.Status(); s.ActiveSource != ActiveRadio || s.RadioResumePending {
		t.Fatalf("radio failed to resume: %+v", s)
	}
	if len(output.activations) != 2 {
		t.Fatalf("unconfirmed masjid restarted: %+v", output.activations)
	}
	feed.available["one"] = true
	controller.step()
	if s := controller.Status(); s.ActiveSource != ActiveMasjid {
		t.Fatalf("fresh started event failed to restore masjid priority: %+v", s)
	}
}

func TestUnknownAvailabilityRespectsSelectionAndManualStop(t *testing.T) {
	for _, action := range []string{"select", "stop", "disable"} {
		t.Run(action, func(t *testing.T) {
			feed := &fakeAvailability{available: map[string]bool{"one": true}}
			output := &viableOutput{viable: true}
			controller := New(feed, output)
			_ = controller.SelectMasjid(&stream.Stream{ID: "one"})
			controller.Listen()
			controller.step()
			delete(feed.available, "one")
			switch action {
			case "select":
				_ = controller.SelectMasjid(&stream.Stream{ID: "two"})
			case "stop":
				controller.Stop()
			case "disable":
				controller.SetMasjidEnabled(false)
			}
			controller.step()
			if s := controller.Status(); s.ActiveSource != ActiveNone || s.MasjidAvailability != MasjidUnknown {
				t.Fatalf("old broadcast retained against user action: %+v", s)
			}
			if output.stops != 1 || len(output.activations) != 1 {
				t.Fatalf("unexpected output actions: %+v", output)
			}
		})
	}
}

type hybridStatusFeed struct {
	statusFeed
	state  string
	active bool
}

func (f *hybridStatusFeed) FeedState() string { return f.state }
func (f *hybridStatusFeed) SetHTTPFallbackActive(active bool) {
	f.active = active
}

func TestHybridFallbackFollowsListenAndPreservesPlaybackPolicy(t *testing.T) {
	feed := &hybridStatusFeed{statusFeed: statusFeed{fakeAvailability: fakeAvailability{available: map[string]bool{}}}, state: "http_waiting"}
	controller := New(feed, &viableOutput{viable: true})
	_ = controller.SelectMasjid(&stream.Stream{ID: "one"})
	_ = controller.SelectRadio(&stream.Stream{ID: "radio", Kind: stream.KindRadio})
	if feed.active {
		t.Fatal("fallback active before Listen")
	}
	controller.Listen()
	controller.step()
	if s := controller.Status(); !feed.active || s.ActiveSource != ActiveRadio || s.MasjidAvailability != MasjidUnknown || s.MasjidStatusFeed != "http_waiting" {
		t.Fatalf("awaiting fallback: %+v", s)
	}
	feed.state = "http_fallback"
	feed.available["one"] = true
	controller.step()
	if s := controller.Status(); s.ActiveSource != ActiveMasjid || !s.MasjidOnline || s.MasjidStatusFeed != "http_fallback" {
		t.Fatalf("fresh HTTP live status: %+v", s)
	}
	feed.state = "http_suspended"
	delete(feed.available, "one")
	controller.step()
	if s := controller.Status(); s.ActiveSource != ActiveMasjid || s.MasjidAvailability != MasjidUnknown {
		t.Fatalf("fallback failure interrupted healthy broadcast: %+v", s)
	}
	feed.state = "http_fallback"
	feed.available["one"] = false
	controller.step()
	if s := controller.Status(); s.ActiveSource != ActiveNone || !s.RadioResumePending || s.MasjidAvailability != MasjidOffline {
		t.Fatalf("confirmed offline did not honor delay: %+v", s)
	}
	controller.Stop()
	if feed.active {
		t.Fatal("fallback active after stop")
	}
	controller.Listen()
	_ = controller.SelectMasjid(nil)
	if feed.active {
		t.Fatal("fallback active without selected masjid")
	}
}
