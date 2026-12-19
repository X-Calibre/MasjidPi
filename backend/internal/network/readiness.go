package network

import (
	"context"
	"net"
	"os"
	"time"
)

// The appliance runs systemd-timesyncd. This marker lives in /run and
// indicates a successful sync during this boot, not merely an active daemon.
func ClockSynchronized() bool {
	_, err := os.Stat("/run/systemd/timesync/synchronized")
	return err == nil
}

// Wait for a route and a usable DNS result before starting external jobs.
// Start the clock grace period only after networking is available so slow
// Wi-Fi setup cannot consume it. An offline appliance waits until cancelled.
func WaitForStartup(ctx context.Context, host string) bool {
	return waitReady(ctx, func(ctx context.Context) bool {
		probe, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		ips, err := net.DefaultResolver.LookupIPAddr(probe, host)
		if err != nil {
			return false
		}
		for _, ip := range ips {
			// UDP connect asks the kernel for a route without sending a packet.
			conn, err := net.DialUDP("udp", nil, &net.UDPAddr{IP: ip.IP, Port: 443})
			if err == nil {
				conn.Close()
				return true
			}
		}
		return false
	}, ClockSynchronized, 5*time.Second, 30*time.Second)
}

func waitReady(ctx context.Context, online func(context.Context) bool, synced func() bool, poll, grace time.Duration) bool {
	var since time.Time
	for ctx.Err() == nil {
		if online(ctx) {
			if since.IsZero() {
				since = time.Now()
			}
			if synced() || time.Since(since) >= grace {
				return ctx.Err() == nil
			}
		} else {
			since = time.Time{}
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(poll):
		}
	}
	return false
}
