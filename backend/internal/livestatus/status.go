package livestatus

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const (
	minReconnectDelay = 30 * time.Second
	maxReconnectDelay = 5 * time.Minute
	stableConnection  = time.Minute
	requestTimeout    = 15 * time.Second
)

// Status represents the last availability state received for a LiveMasjid mount.
type Status struct {
	Mount     string
	Available bool
	Payload   string
	UpdatedAt time.Time
}

// Client prioritizes the MQTT push feed. Each connection has its
// own generation: cached statuses and callbacks cannot survive a disconnect.
type Client struct {
	broker string
	port   int
	log    *slog.Logger

	mu         sync.RWMutex
	mounts     map[string]Status
	wake       chan string
	generation uint64
	session    bool
	ready      bool
	startOnce  sync.Once
	cancel     context.CancelFunc
	fallback   *httpFallback
}

func New(broker string, port int, log *slog.Logger) *Client {
	return &Client{
		broker: broker,
		port:   port,
		log:    log,
		mounts: make(map[string]Status),
		wake:   make(chan string, 16),
	}
}

func (c *Client) Start(ctx context.Context) {
	c.startOnce.Do(func() {
		ctx, cancel := context.WithCancel(ctx)
		c.mu.Lock()
		c.cancel = cancel
		configured := c.fallback != nil
		c.mu.Unlock()
		go c.run(ctx)
		if configured {
			go c.runHTTPFallback(ctx)
		}
	})
}

// There is one retry loop for both initial connection failure and later
// disconnections. Backoff is reset only after a sustained healthy session.
func (c *Client) run(ctx context.Context) {
	clientID := fmt.Sprintf("masjidframe-%d", time.Now().UnixNano())
	failures := 0
	for ctx.Err() == nil {
		duration, err := c.connect(ctx, clientID)
		if ctx.Err() != nil {
			return
		}
		if duration >= stableConnection {
			failures = 0
		}
		delay := reconnectDelay(failures)
		if failures < 10 {
			failures++
		}
		c.log.Warn("LiveMasjid status feed unavailable; retry scheduled", "error", err, "retry_in", delay)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func reconnectDelay(failures int) time.Duration {
	base := minReconnectDelay
	for i := 0; i < failures && base < maxReconnectDelay; i++ {
		base *= 2
	}
	// Jitter even at the cap, without exceeding it or retrying sooner than
	// the minimum. This avoids synchronized retry bursts across appliances.
	base = min(base, maxReconnectDelay-maxReconnectDelay/5)
	return base + time.Duration(rand.Int64N(int64(base/5)+1))
}

func (c *Client) connect(ctx context.Context, clientID string) (time.Duration, error) {
	generation := c.beginSession()
	lost := make(chan error, 1)
	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s:%d", c.broker, c.port))
	opts.SetClientID(clientID)
	opts.SetCleanSession(true)
	opts.SetAutoReconnect(false)
	opts.SetConnectRetry(false)
	opts.SetConnectTimeout(10 * time.Second)
	opts.SetKeepAlive(60 * time.Second)
	opts.SetConnectionLostHandler(func(_ mqtt.Client, err error) {
		c.invalidate(generation)
		select {
		case lost <- err:
		default:
		}
	})

	client := mqtt.NewClient(opts)
	defer func() {
		c.invalidate(generation)
		client.Disconnect(250)
	}()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if err := waitToken(ctx, client.Connect()); err != nil {
		return 0, fmt.Errorf("MQTT connection: %w", err)
	}
	// Retained publishes may arrive before SUBACK. Cache them for this
	// generation, but do not expose them until subscription succeeds.
	token := client.Subscribe("mounts/#", 0, func(_ mqtt.Client, msg mqtt.Message) {
		c.onMessage(generation, msg.Topic(), string(msg.Payload()))
	})
	if err := waitToken(ctx, token); err != nil {
		return 0, fmt.Errorf("MQTT subscription: %w", err)
	}
	// A successful SUBACK can still explicitly reject the requested topic.
	if sub, ok := token.(*mqtt.SubscribeToken); ok {
		if qos, ok := sub.Result()["mounts/#"]; !ok || qos == 0x80 {
			return 0, fmt.Errorf("MQTT subscription rejected")
		}
	}
	if !c.markReady(generation) {
		return 0, fmt.Errorf("MQTT connection lost before subscription completed")
	}
	c.log.Info("Connected to LiveMasjid status feed")
	started := time.Now()
	select {
	case <-ctx.Done():
		return time.Since(started), ctx.Err()
	case err := <-lost:
		return time.Since(started), err
	}
}

func waitToken(ctx context.Context, token mqtt.Token) error {
	timer := time.NewTimer(requestTimeout)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return fmt.Errorf("MQTT request timed out")
	case <-token.Done():
		return token.Error()
	}
}

func (c *Client) beginSession() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.generation++
	c.session = true
	c.ready = false
	clear(c.mounts)
	return c.generation
}

func (c *Client) markReady(generation uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.session || c.generation != generation {
		return false
	}
	c.ready = true
	c.resetHTTPLocked()
	c.notify("")
	return true
}

func (c *Client) invalidate(generation uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.session || c.generation != generation {
		return
	}
	wasReady := c.ready
	c.session = false
	c.ready = false
	clear(c.mounts)
	if wasReady {
		c.resetHTTPLocked()
	}
	c.notify("")
}

func (c *Client) onMessage(generation uint64, topic, payload string) {
	parts := strings.Split(topic, "/")
	if len(parts) < 2 || parts[0] != "mounts" || parts[1] == "" {
		return
	}

	mount := parts[1]
	lower := strings.ToLower(payload)
	available := strings.Contains(lower, "started")
	if !available && !strings.Contains(lower, "stopped") {
		return
	}
	c.log.Debug("LiveMasjid MQTT event received", "topic", topic, "mount", mount, "payload", payload)

	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.session || c.generation != generation {
		return
	}
	c.mounts[mount] = Status{
		Mount:     mount,
		Available: available,
		Payload:   payload,
		UpdatedAt: time.Now(),
	}
	if c.ready {
		c.notify(mount)
	}
}

func (c *Client) notify(mount string) {
	select {
	case c.wake <- mount:
	default:
	}
}

func (c *Client) Status(mount string) (bool, bool, time.Time) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.ready {
		if f := c.fallback; f != nil && f.fresh(time.Now()) {
			_, available := f.snapshot[mount]
			return available, true, f.updatedAt
		}
		return false, false, time.Time{}
	}
	status, ok := c.mounts[mount]
	if !ok {
		return false, false, time.Time{}
	}

	return status.Available, true, status.UpdatedAt
}

func (c *Client) Connected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ready
}

func (c *Client) Events() <-chan string { return c.wake }

func (c *Client) Close() {
	c.mu.Lock()
	cancel := c.cancel
	generation := c.generation
	if c.fallback != nil {
		c.fallback.active = false
		c.resetHTTPLocked()
	}
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	c.invalidate(generation)
}
