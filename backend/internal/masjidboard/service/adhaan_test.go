package service

import (
	"testing"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/model"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/runtime"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/selection"
)

func TestAdhaanUsesFirstBoardAndFirstFridayJumuah(t *testing.T) {
	zone := time.FixedZone("SAST", 7200)
	friday := time.Date(2026, 12, 25, 0, 0, 0, 0, zone)
	first := serviceBoard("first", "First")
	second := serviceBoard("second", "Second")
	board := model.Board{DateContext: model.DateContext{GregorianDate: friday}}
	board.PrayerTimes.Fajr.Adhan = &model.ClockTime{Hour: 5}
	board.PrayerTimes.Dhuhr.Adhan = &model.ClockTime{Hour: 12}
	board.PrayerTimes.Jumuah = []model.JumuahService{
		{Adhan: &model.ClockTime{Hour: 13}},
		{Adhan: &model.ClockTime{Hour: 14}},
	}
	other := board
	other.PrayerTimes.Fajr.Adhan = &model.ClockTime{Hour: 6}
	s := &Service{
		selection: selection.State{Boards: []selection.Board{first, second}},
		results:   []runtime.Result{{Selection: first, Board: &board, Status: runtime.StatusStale}, {Selection: second, Board: &other}},
	}
	for _, tc := range []struct {
		minute int
		due    bool
	}{
		{300, false}, {301, true}, {302, false}, {361, false}, {721, false}, {780, false}, {781, true}, {782, false}, {841, false}, {1440 + 301, false},
	} {
		now := friday.Add(time.Duration(tc.minute) * time.Minute).UTC()
		if got := s.AdhaanDue(now); !got.IsZero() != tc.due {
			t.Errorf("at %s got %v, want due=%v", now.In(zone), got, tc.due)
		}
	}
	s.results[0].Board = nil
	if !s.AdhaanDue(friday.Add(361 * time.Minute)).IsZero() {
		t.Fatal("second masjid must not replace the first")
	}
}
