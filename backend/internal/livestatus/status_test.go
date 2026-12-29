package livestatus

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"
)

func testClient() *Client {
	return New("localhost", 1883, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func assertStatus(t *testing.T, c *Client, mount string, available, known bool) {
	t.Helper()
	gotAvailable, gotKnown, updatedAt := c.Status(mount)
	if gotAvailable != available || gotKnown != known || updatedAt.IsZero() == known {
		t.Fatalf("status %s = %v, %v, %v; want %v, %v", mount, gotAvailable, gotKnown, updatedAt, available, known)
	}
}

func TestStatusIsUnknownUntilFreshSubscriptionAndEvent(t *testing.T) {
	c := testClient()
	assertStatus(t, c, "one", false, false)
	first := c.beginSession()
	c.onMessage(first, "mounts/one", "started")
	assertStatus(t, c, "one", false, false)
	if c.Connected() || !c.markReady(first) {
		t.Fatal("unexpected subscription state")
	}
	assertStatus(t, c, "one", true, true)
	assertStatus(t, c, "two", false, false)
	c.onMessage(first, "mounts/two", "stopped")
	assertStatus(t, c, "two", false, true)

	c.invalidate(first)
	if c.Connected() {
		t.Fatal("disconnected feed still reported connected")
	}
	assertStatus(t, c, "one", false, false)
	assertStatus(t, c, "two", false, false)
	c.onMessage(first, "mounts/one", "started")
	if c.markReady(first) {
		t.Fatal("disconnected session accepted late SUBACK")
	}

	second := c.beginSession()
	c.onMessage(first, "mounts/one", "started")
	c.invalidate(first)
	if !c.markReady(second) {
		t.Fatal("old connection invalidated replacement session")
	}
	assertStatus(t, c, "one", false, false)
	c.onMessage(second, "mounts/one", "unrecognized")
	assertStatus(t, c, "one", false, false)
	c.onMessage(second, "mounts/one", "stopped")
	assertStatus(t, c, "one", false, true)
	c.onMessage(second, "mounts/one", "started")
	assertStatus(t, c, "one", true, true)
}

func TestReconnectDelayBounds(t *testing.T) {
	for i := 0; i < 100; i++ {
		previous := time.Duration(0)
		for failures := 0; failures < 12; failures++ {
			delay := reconnectDelay(failures)
			if delay < minReconnectDelay || delay > maxReconnectDelay {
				t.Fatalf("failure %d: retry delay %v outside bounds", failures, delay)
			}
			if failures < 4 && delay < previous {
				t.Fatalf("backoff decreased before reaching cap: %v -> %v", previous, delay)
			}
			if failures >= 4 && delay < 4*time.Minute {
				t.Fatalf("backoff cap too short: %v", delay)
			}
			previous = delay
		}
	}
}

// Minimal loopback MQTT peer. It deliberately makes retained status available
// before SUBACK, then drops the connection. No provider traffic is generated.
func TestConnectReceivesStatusAndInvalidatesOnTransportLoss(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	c := testClient()
	c.broker = "127.0.0.1"
	c.port = listener.Addr().(*net.TCPAddr).Port
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	drop := make(chan struct{})
	brokerDone := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			brokerDone <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(4 * time.Second))
		brokerDone <- func() error {
			if kind, _, err := readPacket(conn); err != nil || kind != 0x10 {
				return fmt.Errorf("CONNECT: kind=%x err=%v", kind, err)
			}
			if _, err := conn.Write([]byte{0x20, 2, 0, 0}); err != nil {
				return err
			}
			kind, payload, err := readPacket(conn)
			if err != nil || kind != 0x82 || len(payload) < 2 {
				return fmt.Errorf("SUBSCRIBE: kind=%x err=%v", kind, err)
			}
			topic := "mounts/one"
			publish := []byte{0x31, byte(2 + len(topic) + len("started")), 0, byte(len(topic))}
			publish = append(publish, []byte(topic+"started")...)
			if _, err := conn.Write(publish); err != nil {
				return err
			}
			if _, err := conn.Write([]byte{0x90, 3, payload[0], payload[1], 0}); err != nil {
				return err
			}
			select {
			case <-drop:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}()
	}()
	connectDone := make(chan error, 1)
	go func() {
		_, err := c.connect(ctx, "test-client")
		connectDone <- err
	}()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		available, known, _ := c.Status("one")
		if known && available {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	assertStatus(t, c, "one", true, true)
	close(drop)
	if err := <-brokerDone; err != nil {
		t.Fatal(err)
	}
	select {
	case <-connectDone:
	case <-ctx.Done():
		t.Fatal("connection loss not acknowledged")
	}
	assertStatus(t, c, "one", false, false)
	if c.Connected() {
		t.Fatal("transport loss left status feed connected")
	}
}

func readPacket(r io.Reader) (byte, []byte, error) {
	var b [1]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return 0, nil, err
	}
	kind := b[0]
	length, err := binary.ReadUvarint(byteReader{r})
	if err != nil || length > 4096 {
		return kind, nil, fmt.Errorf("invalid packet length %d: %v", length, err)
	}
	payload := make([]byte, int(length))
	_, err = io.ReadFull(r, payload)
	return kind, payload, err
}

type byteReader struct{ io.Reader }

func (b byteReader) ReadByte() (byte, error) {
	var value [1]byte
	_, err := io.ReadFull(b.Reader, value[:])
	return value[0], err
}
