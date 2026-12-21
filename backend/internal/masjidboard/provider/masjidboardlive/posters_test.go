package masjidboardlive

import (
	"encoding/json"
	"os"
	"testing"
)

func TestPosterRows(t *testing.T) {
	rows := make([]json.RawMessage, 29)
	rows[18] = json.RawMessage(`["active_square1",24,663,466,"Display","hidden_square2","Hide","https://example.com","Display","1QaSgTt3yp_ZQ_cSe4UAMQXxWLEoA3Jkm","Display"]`)
	rows[16] = json.RawMessage(`["community_one","Display"]`)
	rows[19] = json.RawMessage(`["hidden_slot0","Hide",30,"large_slot1","Display"]`)
	rows[25] = json.RawMessage(`["community_big","Display","truncated_row"]`)
	got := parsePosters(rows)
	want := []string{"active_square1", "large_slot1", "community_one", "community_big"}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i, id := range want {
		if got[i].SourceID != id {
			t.Fatal(got)
		}
	}
}

func TestPosterFawknerCapture(t *testing.T) {
	raw, err := os.ReadFile("../../../../../docs/MasjidBoard/fawkner-masjid.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []json.RawMessage
	if err = json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	var meta []any
	if json.Unmarshal(rows[2], &meta) != nil || meta[12] != "fawkner-masjid" {
		t.Fatal("wrong capture")
	}
	// Older capture. The live board can change independently.
	got := parsePosters(rows)
	if len(got) != 12 || got[6].MediaType != "poster" || got[7].MediaType != "large" {
		t.Fatal(got)
	}
}
