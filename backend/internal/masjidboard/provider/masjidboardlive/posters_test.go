package masjidboardlive

import (
	"encoding/json"
	"fmt"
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

func TestFawknerPosterLayout(t *testing.T) {
	// Synthetic IDs follow the offsets and enabled slots observed on Fawkner.
	rows := make([]json.RawMessage, 29)
	for _, row := range []int{18, 19} {
		fields := []any{"firstPosterID" + fmt.Sprint(row)}
		if row == 18 {
			fields = append(fields, 24, 663, 466)
		}
		fields = append(fields, "Display")
		if row == 19 {
			fields = append(fields, 150000)
		}
		for slot := 1; slot < 10; slot++ {
			flag := "Display"
			if (row == 18 && (slot == 6 || slot == 9)) || (row == 19 && slot >= 5) {
				flag = "Hide"
			}
			fields = append(fields, fmt.Sprintf("posterID_%d_%d", row, slot), flag)
		}
		rows[row], _ = json.Marshal(fields)
	}
	got := parsePosters(rows)
	if len(got) != 13 || got[7].MediaType != "poster" || got[8].MediaType != "large" || got[12].SourceID != "posterID_19_4" {
		t.Fatal(got)
	}
}
