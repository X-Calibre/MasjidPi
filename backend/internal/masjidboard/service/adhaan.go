package service

import (
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/model"
)

// AdhaanDue returns the scheduled minute for the first selected masjid only.
// A cached timetable is usable offline for its own calendar day.
func (s *Service) AdhaanDue(now time.Time) time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.selection.Boards) == 0 || len(s.results) == 0 {
		return time.Time{}
	}
	first := s.results[0]
	if first.Board == nil || first.Selection.CatalogueID != s.selection.Boards[0].CatalogueID {
		return time.Time{}
	}
	return adhaanDue(*first.Board, now)
}

func adhaanDue(board model.Board, now time.Time) time.Time {
	date := board.DateContext.GregorianDate
	if date.IsZero() {
		return time.Time{}
	}
	local := now.In(date.Location())
	if local.YearDay() != date.YearDay() || local.Year() != date.Year() {
		return time.Time{}
	}
	prayers := board.PrayerTimes
	midday := prayers.Dhuhr.Adhan
	if local.Weekday() == time.Friday && len(prayers.Jumuah) > 0 {
		first := prayers.Jumuah[0]
		if first.Adhan != nil {
			midday = first.Adhan
		} else if first.Jamaah != nil {
			midday = first.Jamaah
		}
	}
	for _, prayer := range []*model.ClockTime{
		prayers.Fajr.Adhan, midday, prayers.Asr.Adhan, prayers.Maghrib.Adhan, prayers.Esha.Adhan,
	} {
		if prayer == nil {
			continue
		}
		at := time.Date(date.Year(), date.Month(), date.Day(), prayer.Hour, prayer.Minute, 0, 0, date.Location())
		due := at.Add(time.Minute)
		if !now.Before(due) && now.Before(due.Add(time.Minute)) {
			return due
		}
	}
	return time.Time{}
}
