package main

import (
	"testing"
	"time"
)

func TestBackoff(t *testing.T) {
	for i, base := range []time.Duration{30, 60, 120, 240, 240, 240, 240, 240, 240, 240, 240} {
		base *= time.Second
		for j := 0; j < 100; j++ {
			d := reconnectDelay(i)
			if d < base || d > base+base/5 {
				t.Fatalf("failure %d: %s outside %s..%s", i, d, base, base+base/5)
			}
		}
	}
}
