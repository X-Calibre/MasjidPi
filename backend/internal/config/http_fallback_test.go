package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLiveMasjidHTTPFallbackRequiresExplicitOptIn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	for _, tc := range []struct {
		body    string
		enabled bool
	}{
		{"streams: {}\n", false},
		{"streams:\n  livemasjid_http_fallback: false\n", false},
		{"streams:\n  livemasjid_http_fallback: true\n", true},
	} {
		if err := os.WriteFile(path, []byte("http:\n  address: \":8080\"\n"+tc.body), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Streams.LiveMasjidHTTPFallback != tc.enabled {
			t.Fatalf("fallback = %v, want %v", cfg.Streams.LiveMasjidHTTPFallback, tc.enabled)
		}
	}
}
