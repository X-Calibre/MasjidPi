package network

import (
	"context"
	"testing"
	"time"
)

func TestStartupReadiness(t *testing.T) {
	for _, tc := range []struct {
		name      string
		syncAfter int
		grace     time.Duration
		want      int
	}{
		{"online then synced", 3, time.Minute, 3}, {"no NTP", 100, 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			probes, checks := 0, 0
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			if !waitReady(ctx, func(context.Context) bool { probes++; return probes > 2 }, func() bool { checks++; return checks >= tc.syncAfter }, time.Millisecond, tc.grace) || checks != tc.want || probes != 2+tc.want {
				t.Fatalf("probes %d checks %d", probes, checks)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	if waitReady(ctx, func(context.Context) bool { cancel(); return false }, func() bool { t.Fatal("offline"); return false }, time.Hour, 0) {
		t.Fatal("ran after cancellation")
	}
}
