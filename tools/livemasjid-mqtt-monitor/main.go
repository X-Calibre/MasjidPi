// LiveMasjid MQTT diagnostic worker. Mirrors the v1.7.3 connection/retry loop
// (enhancement/v1.7.3, status.go blob d0dc1708c670facbe1e8933fb37de3e205940796).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const (
	minReconnectDelay = 30 * time.Second
	maxReconnectDelay = 5 * time.Minute
	stableConnection  = time.Minute
	requestTimeout    = 15 * time.Second
)

type event struct {
	Time           string `json:"time"`
	Type           string `json:"type"`
	Detail         string `json:"detail"`
	ClientID       string `json:"client_id"`
	Attempt        int    `json:"attempt"`
	ElapsedMS      int64  `json:"elapsed_ms"`
	SessionMS      int64  `json:"session_ms"`
	RetryMS        int64  `json:"retry_ms"`
	Failures       int    `json:"failures"`
	Messages       uint64 `json:"messages"`
	StatusMessages uint64 `json:"status_messages"`
	LastMessage    string `json:"last_message"`
	LastStatus     string `json:"last_status"`
}

var outMu sync.Mutex

func emit(e event) {
	e.Time = time.Now().UTC().Format(time.RFC3339Nano)
	outMu.Lock()
	defer outMu.Unlock()
	_ = json.NewEncoder(os.Stdout).Encode(e)
}

func reconnectDelay(failures int) time.Duration {
	base := minReconnectDelay
	for i := 0; i < failures && base < maxReconnectDelay; i++ {
		base *= 2
	}
	base = min(base, maxReconnectDelay-maxReconnectDelay/5)
	return base + time.Duration(rand.Int64N(int64(base/5)+1))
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

type session struct {
	mu               sync.Mutex
	active           bool
	messages, status uint64
	last, lastStatus string
}

func (s *session) data(e event) event {
	s.mu.Lock()
	defer s.mu.Unlock()
	e.Messages = s.messages
	e.StatusMessages = s.status
	e.LastMessage = s.last
	e.LastStatus = s.lastStatus
	return e
}

func connect(ctx context.Context, address, clientID string, attempt int, verbose bool) (time.Duration, error) {
	s := &session{active: true}
	lost := make(chan error, 1)
	e := event{ClientID: clientID, Attempt: attempt}
	send := func(kind, detail string) { v := e; v.Type = kind; v.Detail = detail; emit(v) }
	opts := mqtt.NewClientOptions()
	opts.AddBroker("tcp://" + address)
	opts.SetClientID(clientID)
	opts.SetCleanSession(true)
	opts.SetAutoReconnect(false)
	opts.SetConnectRetry(false)
	opts.SetConnectTimeout(10 * time.Second)
	opts.SetKeepAlive(60 * time.Second)
	opts.SetConnectionLostHandler(func(_ mqtt.Client, err error) {
		s.mu.Lock()
		s.active = false
		s.mu.Unlock()
		select {
		case lost <- err:
		default:
		}
	})
	client := mqtt.NewClient(opts)
	defer func() { s.mu.Lock(); s.active = false; s.mu.Unlock(); client.Disconnect(250) }()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	send("attempt", "MQTT CONNECT to "+address)
	start := time.Now()
	if err := waitToken(ctx, client.Connect()); err != nil {
		send("connect_error", err.Error())
		return 0, fmt.Errorf("MQTT connection: %w", err)
	}
	v := e
	v.Type = "connected"
	v.Detail = "Broker accepted CONNECT (CONNACK)"
	v.ElapsedMS = time.Since(start).Milliseconds()
	emit(v)
	start = time.Now()
	token := client.Subscribe("mounts/#", 0, func(_ mqtt.Client, msg mqtt.Message) {
		s.mu.Lock()
		if !s.active {
			s.mu.Unlock()
			return
		}
		s.messages++
		s.last = time.Now().UTC().Format(time.RFC3339Nano)
		parts := strings.Split(msg.Topic(), "/")
		lower := strings.ToLower(string(msg.Payload()))
		recognized := len(parts) >= 2 && parts[0] == "mounts" && parts[1] != "" && (strings.Contains(lower, "started") || strings.Contains(lower, "stopped"))
		if recognized {
			s.status++
			s.lastStatus = s.last
		}
		first := s.messages == 1 || (recognized && s.status == 1)
		s.mu.Unlock()
		if first || verbose {
			v := e
			v.Type = "traffic"
			v.Detail = "MQTT message received"
			if verbose {
				v.Detail = fmt.Sprintf("topic=%q payload=%q retained=%t", msg.Topic(), string(msg.Payload()), msg.Retained())
			}
			emit(s.data(v))
		}
	})
	if err := waitToken(ctx, token); err != nil {
		send("subscribe_error", err.Error())
		return 0, fmt.Errorf("MQTT subscription: %w", err)
	}
	if sub, ok := token.(*mqtt.SubscribeToken); ok {
		if qos, ok := sub.Result()["mounts/#"]; !ok || qos == 0x80 {
			send("subscribe_error", "MQTT subscription rejected")
			return 0, fmt.Errorf("MQTT subscription rejected")
		}
	}
	s.mu.Lock()
	ready := s.active
	s.mu.Unlock()
	if !ready {
		send("subscribe_error", "MQTT connection lost before subscription completed")
		return 0, fmt.Errorf("MQTT connection lost before subscription completed")
	}
	v = e
	v.Type = "registered"
	v.Detail = "SUBACK accepted for mounts/# (QoS 0 requested)"
	v.ElapsedMS = time.Since(start).Milliseconds()
	emit(s.data(v))
	started := time.Now()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	snapshot := func(kind, detail string) {
		v := e
		v.Type = kind
		v.Detail = detail
		v.SessionMS = time.Since(started).Milliseconds()
		emit(s.data(v))
	}
	for {
		select {
		case <-ctx.Done():
			snapshot("stopped", "Shutdown requested")
			return time.Since(started), ctx.Err()
		case err := <-lost:
			snapshot("disconnected", err.Error())
			return time.Since(started), err
		case <-ticker.C:
			snapshot("heartbeat", "Subscribed; observing status traffic")
		}
	}
}
func main() {
	host := flag.String("host", "livemasjid.com", "MQTT broker")
	port := flag.Int("port", 1883, "MQTT port")
	verbose := flag.Bool("events", false, "Log individual MQTT payloads")
	flag.Parse()
	if *host == "" || *port < 1 || *port > 65535 {
		flag.Usage()
		os.Exit(2)
	}
	address := net.JoinHostPort(*host, strconv.Itoa(*port))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	clientID := fmt.Sprintf("masjidframe-%d", time.Now().UnixNano())
	emit(event{Type: "worker_start", ClientID: clientID, Detail: "v1.7.3 profile; Paho 1.5.2; " + address})
	failures, attempt := 0, 0
	for ctx.Err() == nil {
		attempt++
		duration, err := connect(ctx, address, clientID, attempt, *verbose)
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
		emit(event{Type: "retry", ClientID: clientID, Attempt: attempt, Detail: fmt.Sprint(err), SessionMS: duration.Milliseconds(), RetryMS: delay.Milliseconds(), Failures: failures})
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
