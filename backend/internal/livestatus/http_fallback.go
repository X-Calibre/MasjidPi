package livestatus

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/atomicfile"
)

const (
	httpStatusEndpoint = "https://www.livemasjid.com/api/status-json.xsl"
	httpSnapshotTTL    = 60 * time.Second
	maxSnapshotBytes   = 2 << 20
)

// All mutable fallback state is protected by Client.mu. Only one worker
// issues requests, and an epoch prevents canceled requests from restoring
// state after a selection/power change or MQTT recovery.
type httpFallback struct {
	endpoint    string
	client      *http.Client
	holdPath    string
	wake        chan struct{}
	delay       func(int) time.Duration
	active      bool
	suspended   bool
	snapshot    map[string]struct{}
	updatedAt   time.Time
	nextAttempt time.Time
	failures    int
	epoch       uint64
	cancel      context.CancelFunc
}

// EnableHTTPFallback must be called before Start. It is deliberately opt-in:
// provider approval of the endpoint, snapshot semantics and request rate is
// required before enabling it on a deployment.
func (c *Client) EnableHTTPFallback(holdPath string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f := &httpFallback{
		endpoint: httpStatusEndpoint,
		client: &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		holdPath: holdPath,
		wake:     make(chan struct{}, 1),
		delay:    reconnectDelay,
	}
	// Fail closed if the suspension marker cannot be checked.
	if _, err := os.Lstat(holdPath); !os.IsNotExist(err) || holdPath == "" {
		f.suspended = true
		c.log.Warn("LiveMasjid HTTP fallback suspended; operator review required")
	}
	c.fallback = f
}

func (c *Client) SetHTTPFallbackActive(active bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	f := c.fallback
	if f == nil || f.active == active {
		return
	}
	f.active = active
	c.resetHTTPLocked()
	c.notify("")
}

// resetHTTPLocked discards the fallback snapshot and cancels any in-flight
// request. Existing rate/backoff deadlines are never shortened on toggles.
func (c *Client) resetHTTPLocked() {
	f := c.fallback
	if f == nil {
		return
	}
	f.epoch++
	if f.cancel != nil {
		f.cancel()
		f.cancel = nil
	}
	f.snapshot = nil
	f.updatedAt = time.Time{}
	if f.active && !c.ready {
		deadline := time.Now().Add(f.delay(0))
		if deadline.After(f.nextAttempt) {
			f.nextAttempt = deadline
		}
	}
	select {
	case f.wake <- struct{}{}:
	default:
	}
}

func (f *httpFallback) fresh(now time.Time) bool {
	return f.active && !f.suspended && f.snapshot != nil &&
		now.Sub(f.updatedAt) < httpSnapshotTTL
}

// FeedState describes the authoritative source separately from the selected
// mount's availability. Connected continues to mean an MQTT subscription.
func (c *Client) FeedState() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.ready {
		return "connected"
	}
	if f := c.fallback; f != nil && f.active {
		switch {
		case f.suspended:
			return "http_suspended"
		case f.fresh(time.Now()):
			return "http_fallback"
		default:
			return "http_waiting"
		}
	}
	return "unavailable"
}

func (c *Client) runHTTPFallback(ctx context.Context) {
	f := c.fallback
	for ctx.Err() == nil {
		c.mu.Lock()
		if !f.active || c.ready || f.suspended {
			c.mu.Unlock()
			select {
			case <-ctx.Done():
				return
			case <-f.wake:
				continue
			}
		}
		if wait := time.Until(f.nextAttempt); wait > 0 {
			c.mu.Unlock()
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-f.wake:
				timer.Stop()
			case <-timer.C:
			}
			continue
		}
		requestCtx, cancel := context.WithCancel(ctx)
		f.cancel = cancel
		epoch := f.epoch
		f.nextAttempt = time.Now().Add(f.delay(0))
		c.mu.Unlock()

		snapshot, refusal, err := f.fetch(requestCtx)
		cancel()

		c.mu.Lock()
		// Even a refusal racing with cancellation is honored. It is not
		// safe to retry until the provider/operator has cleared the hold.
		if refusal != 0 {
			f.suspended = true
			c.resetHTTPLocked()
			marker := struct {
				Status int       `json:"http_status"`
				At     time.Time `json:"at"`
			}{refusal, time.Now().UTC()}
			if writeErr := atomicfile.WriteJSON(f.holdPath, marker, 0600); writeErr != nil {
				c.log.Error("Unable to persist LiveMasjid HTTP suspension", "error", writeErr)
			}
			c.log.Warn("LiveMasjid HTTP fallback suspended; operator review required", "http_status", refusal)
			c.notify("")
			c.mu.Unlock()
			continue
		}
		if ctx.Err() != nil || f.epoch != epoch || !f.active || c.ready {
			c.mu.Unlock()
			continue
		}
		f.cancel = nil
		if err != nil {
			f.snapshot = nil
			f.updatedAt = time.Time{}
			f.failures = min(f.failures+1, 10)
			delay := f.delay(f.failures)
			f.nextAttempt = time.Now().Add(delay)
			c.log.Warn("LiveMasjid HTTP status unavailable", "error", err, "retry_in", delay)
		} else {
			f.snapshot = snapshot
			f.updatedAt = time.Now()
			f.failures = 0
		}
		c.notify("")
		c.mu.Unlock()
	}
}

// fetch obtains one consolidated snapshot, not individual stream probes.
// A malformed/incomplete response is unknown, not evidence of offline mounts.
func (f *httpFallback) fetch(ctx context.Context) (map[string]struct{}, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.endpoint, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "MasjidFrame")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests, http.StatusUnavailableForLegalReasons:
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if resp.StatusCode >= 400 && resp.Header.Get("Retry-After") != "" {
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d with Retry-After", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSnapshotBytes+1))
	if err != nil {
		return nil, 0, err
	}
	if len(body) > maxSnapshotBytes {
		return nil, 0, fmt.Errorf("status snapshot exceeds size limit")
	}
	snapshot, err := parseSnapshot(body)
	return snapshot, 0, err
}

func parseSnapshot(body []byte) (map[string]struct{}, error) {
	var payload struct {
		IceStats struct {
			Source json.RawMessage `json:"source"`
		} `json:"icestats"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	raw := strings.TrimSpace(string(payload.IceStats.Source))
	type source struct {
		ListenURL string `json:"listenurl"`
	}
	var sources []source
	switch {
	case strings.HasPrefix(raw, "["):
		if err := json.Unmarshal([]byte(raw), &sources); err != nil {
			return nil, err
		}
	case strings.HasPrefix(raw, "{"):
		var single source
		if err := json.Unmarshal([]byte(raw), &single); err != nil {
			return nil, err
		}
		sources = []source{single}
	default:
		return nil, fmt.Errorf("status snapshot has no explicit source list")
	}
	mounts := make(map[string]struct{}, len(sources))
	for _, src := range sources {
		u, err := url.Parse(src.ListenURL)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return nil, fmt.Errorf("status snapshot contains invalid listen URL")
		}
		mount := strings.TrimPrefix(u.Path, "/")
		if mount == "" || strings.Contains(mount, "/") {
			return nil, fmt.Errorf("status snapshot contains invalid mount")
		}
		mounts[mount] = struct{}{}
	}
	return mounts, nil
}
