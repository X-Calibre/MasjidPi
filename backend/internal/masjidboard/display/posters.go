package display

import (
	"crypto/sha256"
	"fmt"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/model"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/selection"
)

func PosterURL(id string) string {
	return fmt.Sprintf("/api/masjidboard/posters/%x", sha256.Sum256([]byte(id)))
}

func visiblePosters(media []model.Media, state selection.State) []Poster {
	var out []Poster
	seen := map[string]bool{}
	for _, m := range media {
		if !model.ValidPosterID(m.SourceID) || seen[m.SourceID] {
			continue
		}
		community := m.MediaType == "community" || m.MediaType == "community-large"
		if community {
			if !state.ShowCommunityPostersValue() {
				continue
			}
		} else if !state.ShowMasjidPostersValue() || (m.MediaType != "poster" && m.MediaType != "large") {
			continue
		}
		seen[m.SourceID] = true
		out = append(out, Poster{URL: PosterURL(m.SourceID), Community: community, Large: m.MediaType == "large" || m.MediaType == "community-large"})
	}
	return out
}
