package livestatus

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const activeSnapshot = `{"icestats":{"source":[{"listenurl":"http://livemasjid.com:8000/activetakbeer"},{"listenurl":"http://livemasjid.com:8000/activetakbeer.mp3"}]}}`

func TestParseHTTPSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		size int
	}{
		{"list", activeSnapshot, 2},
		{"single", `{"icestats":{"source":{"listenurl":"https://example.test/one"}}}`, 1},
		{"empty", `{"icestats":{"source":[]}}`, 0},
		{"missing", `{"icestats":{}}`, -1},
		{"null", `{"icestats":{"source":null}}`, -1},
		{"invalid", `{"icestats":{"source":[{"listenurl":"https://example.test/one"},{}]}}`, -1},
		{"relative", `{"icestats":{"source":{"listenurl":"/one"}}}`, -1},
		{"malformed", `{"icestats":{"source":[`, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mounts, err := parseSnapshot([]byte(tc.body))
			if tc.size < 0 {
				if err == nil {
					t.Fatal("invalid snapshot accepted")
				}
			} else if err != nil || mounts == nil || len(mounts) != tc.size {
				t.Fatalf("mounts=%v err=%v", mounts, err)
			}
		})
	}
}

func testHTTPFallback(t *testing.T, srv *httptest.Server) (*Client, context.CancelFunc) {
	t.Helper()
	c := testClient()
	c.EnableHTTPFallback(filepath.Join(t.TempDir(), "hold.json"))
	f := c.fallback
	f.endpoint = srv.URL
	f.delay = func(failures int) time.Duration {
		return time.Duration(1<<min(failures, 4)) * 100 * time.Millisecond
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.runHTTPFallback(ctx)
	}()
	stop := func() {
		cancel()
		<-done
	}
	t.Cleanup(stop)
	return c, stop
}

func waitForFeed(t *testing.T, c *Client, state string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if c.FeedState() == state {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("feed = %s; want %s", c.FeedState(), state)
}

func TestHTTPFallbackGatingAndMQTTRecovery(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet || r.Header.Get("User-Agent") != "MasjidFrame" {
			t.Error("unexpected fallback request")
		}
		fmt.Fprint(w, activeSnapshot)
	}))
	defer srv.Close()
	c, stop := testHTTPFallback(t, srv)
	defer stop()
	time.Sleep(150 * time.Millisecond)
	if requests.Load() != 0 {
		t.Fatal("polled while Listen inactive")
	}
	c.SetHTTPFallbackActive(true)
	waitForFeed(t, c, "http_fallback")
	assertStatus(t, c, "activetakbeer", true, true)
	assertStatus(t, c, "salaamlaudium", false, true)
	if c.Connected() {
		t.Fatal("HTTP fallback is not an MQTT connection")
	}

	generation := c.beginSession()
	c.onMessage(generation, "mounts/activetakbeer", "stopped")
	if !c.markReady(generation) {
		t.Fatal("could not establish MQTT session")
	}
	assertStatus(t, c, "activetakbeer", false, true)
	assertStatus(t, c, "salaamlaudium", false, false)
	waitForFeed(t, c, "connected")
	// Allow a request already being canceled to reach the test handler.
	time.Sleep(150 * time.Millisecond)
	count := requests.Load()
	time.Sleep(250 * time.Millisecond)
	if requests.Load() != count {
		t.Fatal("polled while MQTT was ready")
	}
	c.invalidate(generation)
	assertStatus(t, c, "activetakbeer", false, false)
	waitForFeed(t, c, "http_fallback")
	assertStatus(t, c, "activetakbeer", true, true)
	c.SetHTTPFallbackActive(false)
	assertStatus(t, c, "activetakbeer", false, false)
	waitForFeed(t, c, "unavailable")
	time.Sleep(150 * time.Millisecond)
	count = requests.Load()
	time.Sleep(250 * time.Millisecond)
	if requests.Load() != count {
		t.Fatal("polled after Listen stopped")
	}
}

func TestHTTPFallbackFailureInvalidatesAndBacksOff(t *testing.T) {
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) == 1 {
			fmt.Fprint(w, activeSnapshot)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	c, stop := testHTTPFallback(t, srv)
	defer stop()
	c.SetHTTPFallbackActive(true)
	waitForFeed(t, c, "http_fallback")
	waitForFeed(t, c, "http_waiting")
	assertStatus(t, c, "activetakbeer", false, false)
	c.mu.RLock()
	failures := c.fallback.failures
	deadline := c.fallback.nextAttempt
	c.mu.RUnlock()
	if failures < 1 || time.Until(deadline) < 100*time.Millisecond {
		t.Fatal("failed request did not back off")
	}
	c.SetHTTPFallbackActive(false)
	c.SetHTTPFallbackActive(true)
	c.mu.RLock()
	afterToggle := c.fallback.nextAttempt
	c.mu.RUnlock()
	if afterToggle.Before(deadline) {
		t.Fatal("Listen toggle shortened the retry deadline")
	}
}

func TestHTTPFallbackPersistentSuspension(t *testing.T) {
	for _, status := range []int{401, 403, 429, 451, 503} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var requests atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				if status == 503 {
					w.Header().Set("Retry-After", "120")
				}
				w.WriteHeader(status)
			}))
			defer srv.Close()
			c, stop := testHTTPFallback(t, srv)
			defer stop()
			c.SetHTTPFallbackActive(true)
			waitForFeed(t, c, "http_suspended")
			assertStatus(t, c, "activetakbeer", false, false)
			if _, err := os.Stat(c.fallback.holdPath); err != nil {
				t.Fatalf("hold marker missing: %v", err)
			}
			stop()
			restarted := testClient()
			restarted.EnableHTTPFallback(c.fallback.holdPath)
			restarted.SetHTTPFallbackActive(true)
			waitForFeed(t, restarted, "http_suspended")
			if requests.Load() != 1 {
				t.Fatal("retried a provider refusal")
			}
			generation := restarted.beginSession()
			restarted.onMessage(generation, "mounts/activetakbeer", "started")
			restarted.markReady(generation)
			assertStatus(t, restarted, "activetakbeer", true, true)
			restarted.invalidate(generation)
			waitForFeed(t, restarted, "http_suspended")
		})
	}
}

func TestHTTPFallbackCancelsInflightOnMQTTRecovery(t *testing.T) {
	started := make(chan struct{})
	canceled := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
		close(canceled)
	}))
	defer srv.Close()
	c, stop := testHTTPFallback(t, srv)
	defer stop()
	c.SetHTTPFallbackActive(true)
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("HTTP request did not start")
	}
	generation := c.beginSession()
	c.markReady(generation)
	select {
	case <-canceled:
	case <-time.After(3 * time.Second):
		t.Fatal("HTTP request not canceled")
	}
	assertStatus(t, c, "activetakbeer", false, false)
	waitForFeed(t, c, "connected")
}

func TestHTTPFallbackRejectsOversizeAndRedirect(t *testing.T) {
	var redirected atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/target", http.StatusFound)
		case "/target":
			redirected.Store(true)
		default:
			fmt.Fprint(w, strings.Repeat(" ", maxSnapshotBytes+1))
		}
	}))
	defer srv.Close()
	c := testClient()
	c.EnableHTTPFallback(filepath.Join(t.TempDir(), "hold.json"))
	for _, path := range []string{"/large", "/redirect"} {
		c.fallback.endpoint = srv.URL + path
		if _, _, err := c.fallback.fetch(context.Background()); err == nil {
			t.Fatalf("accepted %s", path)
		}
	}
	if redirected.Load() {
		t.Fatal("followed redirect to another endpoint")
	}
}

func TestHTTPFallbackDisabledByDefaultAndSnapshotExpiry(t *testing.T) {
	c := testClient()
	c.SetHTTPFallbackActive(true)
	if c.fallback != nil || c.FeedState() != "unavailable" {
		t.Fatal("HTTP fallback enabled by default")
	}
	c.EnableHTTPFallback(filepath.Join(t.TempDir(), "hold.json"))
	c.SetHTTPFallbackActive(true)
	c.fallback.snapshot = map[string]struct{}{"one": {}}
	c.fallback.updatedAt = time.Now().Add(-httpSnapshotTTL)
	assertStatus(t, c, "one", false, false)
	waitForFeed(t, c, "http_waiting")
}
