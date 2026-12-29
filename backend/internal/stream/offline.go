package stream

// OfflineFingerprint is an enrolled reference announcement, including the
// silent tail if present. Each frame describes 100 ms of mono 8 kHz PCM.
// No station has a fingerprint until a known recording has been verified.
type OfflineFingerprint struct {
	Frames []OfflineFrame `json:"frames"`
}

type OfflineFrame struct {
	Level       int    `json:"level_dbfs"`
	Correlation [4]int `json:"correlation"`
}
