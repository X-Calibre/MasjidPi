package masjidboardlive

import (
	"encoding/json"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/model"
)

// Offsets are zero-based. Missing flags (including the ambiguous final
// community large slot) never imply permission to display an image.
func parsePosters(rows []json.RawMessage) []model.Media {
	var media []model.Media
	for _, spec := range []struct {
		row, offset int
		kind        string
	}{
		{18, 3, "poster"}, {19, 1, "large"}, {16, 0, "community"}, {25, 0, "community-large"},
	} {
		if len(rows) <= spec.row {
			continue
		}
		var fields []any
		if json.Unmarshal(rows[spec.row], &fields) != nil {
			continue
		}
		for slot := 0; slot < 10; slot++ {
			flag := 2*slot + 1 + spec.offset
			if spec.row == 19 && slot == 0 {
				flag = 1
			}
			if flag >= len(fields) || fields[flag] != "Display" || (spec.row == 25 && slot == 9) {
				continue
			}
			index := flag - 1
			if slot == 0 {
				index = 0
			}
			id, _ := fields[index].(string)
			if model.ValidPosterID(id) {
				media = append(media, model.Media{SourceID: id, MediaType: spec.kind})
			}
		}
	}
	return media
}
