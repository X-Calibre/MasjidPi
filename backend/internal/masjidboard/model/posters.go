package model

import "regexp"

var posterID = regexp.MustCompile("^[a-zA-Z0-9_-]{10,128}$")

// Exclude only positively identified promotional artwork, never an entire slot.
func ValidPosterID(id string) bool {
	return posterID.MatchString(id) && id != "1QaSgTt3yp_ZQ_cSe4UAMQXxWLEoA3Jkm"
}
