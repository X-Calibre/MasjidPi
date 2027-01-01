package api

import (
	"github.com/X-Calibre/MasjidFrame/backend/internal/catalogue"
	"github.com/X-Calibre/MasjidFrame/backend/internal/stream"
)

func (s *Server) refreshCatalogue() error {
	streams, err := catalogue.Update(s.catalogueFile)
	if err != nil {
		return err
	}

	s.streams.ReplaceKind(stream.KindMasjid, streams)
	return nil
}
