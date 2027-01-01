package radio

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os/exec"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
)

const (
	sampleRate   = 8000
	frameSamples = sampleRate / 10
	probeSeconds = 45
	quietLevel   = -45
)

// Fingerprint builds a reference from a locally supplied, known offline clip.
// Reject short, silent or essentially featureless references.
func Fingerprint(pcm []int16) (stream.OfflineFingerprint, error) {
	fp := stream.OfflineFingerprint{Frames: describe(pcm)}
	return fp, ValidateFingerprint(fp)
}

func ValidateFingerprint(fp stream.OfflineFingerprint) error {
	if len(fp.Frames) < 40 || len(fp.Frames) > 150 {
		return errors.New("fingerprint must cover 4–15 seconds")
	}
	active, varied := 0, 0
	var previous *stream.OfflineFrame
	for i := range fp.Frames {
		f := &fp.Frames[i]
		if f.Level < -100 || f.Level > 0 {
			return errors.New("invalid fingerprint level")
		}
		for _, c := range f.Correlation {
			if c < -100 || c > 100 {
				return errors.New("invalid fingerprint correlation")
			}
		}
		if f.Level > quietLevel {
			active++
			if previous != nil && (abs(f.Level-previous.Level) >= 5 || abs(f.Correlation[0]-previous.Correlation[0]) >= 15 || abs(f.Correlation[2]-previous.Correlation[2]) >= 15) {
				varied++
			}
			previous = f
		}
	}
	if active < 20 || varied < 5 {
		return errors.New("fingerprint has insufficient varied audible content")
	}
	return nil
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func describe(pcm []int16) []stream.OfflineFrame {
	frames := make([]stream.OfflineFrame, 0, len(pcm)/frameSamples)
	for len(pcm) >= frameSamples {
		x := pcm[:frameSamples]
		pcm = pcm[frameSamples:]
		var energy float64
		for _, v := range x {
			energy += float64(v) * float64(v)
		}
		f := stream.OfflineFrame{Level: -100}
		if energy > 0 {
			f.Level = max(-100, int(math.Round(10*math.Log10(energy/float64(frameSamples)/(32768*32768)))))
			for i, lag := range []int{1, 2, 4, 8} {
				var cross float64
				for j := lag; j < len(x); j++ {
					cross += float64(x[j]) * float64(x[j-lag])
				}
				f.Correlation[i] = int(math.Round(100 * cross / energy))
			}
		}
		frames = append(frames, f)
	}
	return frames
}

func matches(ref, observed []stream.OfflineFrame) bool {
	// Allow uniform gain differences but require matching envelope and shape
	// of the audible portion. Silence cannot vote for an audible match.
	active, silent, activeMatches, silentMatches, offset := 0, 0, 0, 0, 0
	for i, f := range ref {
		if f.Level > quietLevel {
			active++
			offset += observed[i].Level - f.Level
		}
	}
	if active < 20 {
		return false
	}
	offset /= active
	if abs(offset) > 12 {
		return false
	}
	for i, f := range ref {
		o := observed[i]
		if f.Level <= quietLevel {
			silent++
			if o.Level <= quietLevel+max(0, offset) {
				silentMatches++
			}
			continue
		}
		if abs(o.Level-f.Level-offset) > 6 {
			continue
		}
		distance := 0
		for j := range f.Correlation {
			distance += abs(f.Correlation[j] - o.Correlation[j])
		}
		if distance <= 45 {
			activeMatches++
		}
	}
	return activeMatches*100 >= active*95 && silentMatches*100 >= silent*90
}

// RepeatedMatch requires two distinct, non-overlapping matches to the same
// enrolled reference. Search five frame alignments to tolerate stream joins.
// A repeated sound without an enrolled reference is never sufficient.
func RepeatedMatch(pcm []int16, fp stream.OfflineFingerprint) bool {
	if ValidateFingerprint(fp) != nil {
		return false
	}
	const phaseStep = frameSamples / 5
	length := len(fp.Frames) * frameSamples
	first := -1
	for phase := 0; phase < frameSamples && phase < len(pcm); phase += phaseStep {
		frames := describe(pcm[phase:])
		for i := 0; i+len(fp.Frames) <= len(frames); i++ {
			if !matches(fp.Frames, frames[i:i+len(fp.Frames)]) {
				continue
			}
			pos := phase + i*frameSamples
			if first >= 0 && abs(pos-first) >= length {
				return true
			}
			if first < 0 || pos < first {
				first = pos
			}
		}
	}
	return false
}

// Probe runs only for stations with an enrolled fingerprint. Decode a bounded
// sample with no audio output, without blocking the playback manager.
type Probe struct{}

func (Probe) Check(ctx context.Context, endpoint string, fingerprints []stream.OfflineFingerprint) (bool, error) {
	if len(fingerprints) == 0 {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 55*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error",
		"-protocol_whitelist", "http,https,tcp,tls,crypto", "-rw_timeout", "5000000",
		"-i", endpoint, "-vn", "-sn", "-dn", "-ac", "1", "-ar", "8000",
		"-t", "45", "-f", "s16le", "pipe:1")
	// The decoder's duration limit is backed by a hard byte cap on stdout.
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return false, err
	}
	if err := cmd.Start(); err != nil {
		return false, fmt.Errorf("start radio sample decoder: %w", err)
	}
	const maxBytes = probeSeconds*sampleRate*2 + frameSamples*2
	raw, err := io.ReadAll(io.LimitReader(stdout, maxBytes+1))
	if err != nil || len(raw) > maxBytes {
		cancel()
		_ = cmd.Wait()
		return false, errors.New("radio decoded sample exceeded the read limit")
	}
	if err := cmd.Wait(); err != nil {
		return false, fmt.Errorf("radio sample decode: %w", err)
	}
	if len(raw)%2 != 0 {
		return false, errors.New("invalid decoded sample size")
	}
	pcm := make([]int16, len(raw)/2)
	for i := range pcm {
		pcm[i] = int16(binary.LittleEndian.Uint16(raw[2*i:]))
	}
	minimum := 0
	for _, fp := range fingerprints {
		if RepeatedMatch(pcm, fp) {
			return true, nil
		}
		minimum = max(minimum, 3*len(fp.Frames)*frameSamples)
	}
	if len(pcm) < minimum {
		return false, errors.New("radio sample too short to check")
	}
	audible := 0
	for _, f := range describe(pcm) {
		if f.Level > quietLevel {
			audible++
		}
	}
	if audible < 20 {
		return false, errors.New("radio sample inconclusive: insufficient audible content")
	}
	return false, nil
}
