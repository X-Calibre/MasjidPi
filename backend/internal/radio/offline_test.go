package radio

import (
	"math/rand"
	"testing"
)

// Synthetic varied envelopes and filtered noise, not real broadcast audio.
func fixture(seed int64) []int16 {
	rng := rand.New(rand.NewSource(seed))
	pcm := make([]int16, 6*sampleRate)
	for frame := 0; frame < 35; frame++ {
		amplitude := 2000 + rng.Intn(18000)
		filter := rng.Intn(8)
		last := 0
		for i := 0; i < frameSamples; i++ {
			x := rng.Intn(2*amplitude) - amplitude
			last = (last*filter + x*(8-filter)) / 8
			pcm[frame*frameSamples+i] = int16(last)
		}
	}
	return pcm
}

func TestOfflineFingerprint(t *testing.T) {
	clip := fixture(6)
	fp, err := Fingerprint(clip)
	if err != nil {
		t.Fatal(err)
	}
	other := fixture(99)
	repeated := append(append(make([]int16, frameSamples/5), clip...), clip...)
	for i := range repeated {
		repeated[i] /= 2
	}
	for _, test := range []struct {
		name string
		pcm  []int16
		want bool
	}{
		{"two matches with gain and alignment", repeated, true},
		{"single match", append(append([]int16(nil), clip...), other...), false},
		{"different repeat", append(append([]int16(nil), other...), other...), false},
		{"silence", make([]int16, 30*sampleRate), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := RepeatedMatch(test.pcm, fp); got != test.want {
				t.Fatalf("match = %v, want %v", got, test.want)
			}
		})
	}
	if _, err := Fingerprint(make([]int16, 6*sampleRate)); err == nil {
		t.Fatal("silence must not be enrolled")
	}
}
