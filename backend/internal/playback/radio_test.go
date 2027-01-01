package playback

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
)

type scriptedRadioProbe struct {
	offline bool
}

func (p scriptedRadioProbe) Check(_ context.Context, _ string, _ []stream.OfflineFingerprint) (bool, error) {
	return p.offline, nil
}

func TestRadioAllEndpointsOfflineRetries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mpv := &fakePlayer{playErrors: []error{errors.New("primary failed"), errors.New("fallback failed")}}
	m := New(mpv, Config{RetryInterval: 300 * time.Millisecond, StatusCheckInterval: 5 * time.Millisecond})
	m.Start(ctx)
	m.Play(stream.Stream{ID: "radio-test", Kind: stream.KindRadio, URL: "primary", FallbackURLs: []string{"fallback"}})
	waitFor(t, time.Second, func() bool { return m.Status().State == string(StateOffline) })
	if urls := mpv.playedURLs(); len(urls) != 2 || urls[0] != "primary" || urls[1] != "fallback" {
		t.Fatalf("wrong endpoint order: %v", urls)
	}
	if m.Status().Message != "Station temporarily offline" || !m.Status().Listening {
		t.Fatal("offline status must preserve listening intent")
	}
	waitFor(t, time.Second, func() bool { return m.Status().State == string(StatePlaying) })
}

func TestRadioKnownAnnouncementNeverOpensAudio(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mpv := &fakePlayer{}
	m := New(mpv, Config{OfflineProbe: scriptedRadioProbe{offline: true}, RetryInterval: 30 * time.Millisecond})
	m.Start(ctx)
	m.Play(stream.Stream{ID: "radio-test", Kind: stream.KindRadio, URL: "primary", FallbackURLs: []string{"fallback"}, OfflineFingerprints: []stream.OfflineFingerprint{{}}})
	waitFor(t, time.Second, func() bool { return m.Status().State == string(StateOffline) })
	m.Stop()
	waitFor(t, time.Second, func() bool { return m.Status().State == string(StateIdle) })
	time.Sleep(100 * time.Millisecond)
	if mpv.playCount() != 0 {
		t.Fatal("known offline announcement must not be sent to audio output")
	}
}

type fallbackRadioProbe struct{}

func (fallbackRadioProbe) Check(_ context.Context, endpoint string, _ []stream.OfflineFingerprint) (bool, error) {
	return endpoint == "primary", nil
}

func TestRadioKnownAnnouncementTriesHealthyAlternate(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mpv := &fakePlayer{}
	m := New(mpv, Config{OfflineProbe: fallbackRadioProbe{}, StatusCheckInterval: 5 * time.Millisecond})
	m.Start(ctx)
	m.Play(stream.Stream{ID: "radio-test", Kind: stream.KindRadio, URL: "primary", FallbackURLs: []string{"fallback"}, OfflineFingerprints: []stream.OfflineFingerprint{{}}})
	waitFor(t, time.Second, func() bool { return m.Status().State == string(StatePlaying) })
	if urls := mpv.playedURLs(); len(urls) != 1 || urls[0] != "fallback" {
		t.Fatalf("expected only healthy alternate: %v", urls)
	}
	if !m.Status().FallbackUsed || m.Status().Endpoint != "fallback" {
		t.Fatal("fallback must be reported in diagnostics")
	}
}

type blockingRadioProbe struct {
	started   chan struct{}
	cancelled chan struct{}
}

func (p blockingRadioProbe) Check(ctx context.Context, _ string, _ []stream.OfflineFingerprint) (bool, error) {
	close(p.started)
	<-ctx.Done()
	close(p.cancelled)
	return false, ctx.Err()
}

func TestRadioProbeCancelledWhenMasjidTakesPriority(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	probe := blockingRadioProbe{started: make(chan struct{}), cancelled: make(chan struct{})}
	mpv := &fakePlayer{}
	m := New(mpv, Config{OfflineProbe: probe, StatusCheckInterval: 5 * time.Millisecond})
	m.Start(ctx)
	m.Play(stream.Stream{ID: "radio-test", Kind: stream.KindRadio, URL: "primary", OfflineFingerprints: []stream.OfflineFingerprint{{}}})
	select {
	case <-probe.started:
	case <-time.After(time.Second):
		t.Fatal("probe did not start")
	}
	m.Play(stream.Stream{ID: "masjid-test", Kind: stream.KindMasjid, URL: "masjid"})
	select {
	case <-probe.cancelled:
	case <-time.After(time.Second):
		t.Fatal("probe not cancelled")
	}
	waitFor(t, time.Second, func() bool { return m.Status().State == string(StatePlaying) })
	if urls := mpv.playedURLs(); len(urls) != 1 || urls[0] != "masjid" {
		t.Fatalf("masjid should take priority: %v", urls)
	}
}
