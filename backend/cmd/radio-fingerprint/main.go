// Generate an enrollment candidate from locally supplied mono 8 kHz s16le PCM.
package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/X-Calibre/MasjidFrame/backend/internal/radio"
)

func main() {
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, 15*8000*2+1))
	if err != nil || len(raw)%2 != 0 || len(raw) > 15*8000*2 {
		fmt.Fprintln(os.Stderr, "expected at most 15 seconds of mono 8 kHz s16le PCM")
		os.Exit(1)
	}
	pcm := make([]int16, len(raw)/2)
	for i := range pcm {
		pcm[i] = int16(binary.LittleEndian.Uint16(raw[2*i:]))
	}
	fp, err := radio.Fingerprint(pcm)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(fp); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
