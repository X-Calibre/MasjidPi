package radio

import (
	"bytes"
	"context"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"

	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
)

func fixtureWAV(pcm []int16) []byte {
	var wav bytes.Buffer
	wav.WriteString("RIFF")
	_ = binary.Write(&wav, binary.LittleEndian, uint32(36+len(pcm)*2))
	wav.WriteString("WAVEfmt ")
	_ = binary.Write(&wav, binary.LittleEndian, uint32(16))
	_ = binary.Write(&wav, binary.LittleEndian, uint16(1))
	_ = binary.Write(&wav, binary.LittleEndian, uint16(1))
	_ = binary.Write(&wav, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&wav, binary.LittleEndian, uint32(sampleRate*2))
	_ = binary.Write(&wav, binary.LittleEndian, uint16(2))
	_ = binary.Write(&wav, binary.LittleEndian, uint16(16))
	wav.WriteString("data")
	_ = binary.Write(&wav, binary.LittleEndian, uint32(len(pcm)*2))
	_ = binary.Write(&wav, binary.LittleEndian, pcm)
	return wav.Bytes()
}

func TestProbeHTTPFixtures(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg unavailable")
	}
	clip := fixture(6)
	fp, err := Fingerprint(clip)
	if err != nil {
		t.Fatal(err)
	}
	repeat := func(pcm []int16) []int16 {
		return append(append(append([]int16(nil), pcm...), pcm...), pcm...)
	}
	offline := fixtureWAV(repeat(clip))
	healthy := fixtureWAV(repeat(fixture(99)))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/wav")
		switch r.URL.Path {
		case "/offline":
			_, _ = w.Write(offline)
		case "/healthy":
			_, _ = w.Write(healthy)
		default:
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		}
	}))
	defer server.Close()
	for _, tc := range []struct {
		path    string
		offline bool
		err     bool
	}{
		{"/offline", true, false},
		{"/healthy", false, false},
		{"/failed", false, true},
	} {
		t.Run(tc.path, func(t *testing.T) {
			got, err := (Probe{}).Check(context.Background(), server.URL+tc.path, []stream.OfflineFingerprint{fp})
			if got != tc.offline || (err != nil) != tc.err {
				t.Fatalf("probe: match=%v error=%v", got, err)
			}
		})
	}
}
