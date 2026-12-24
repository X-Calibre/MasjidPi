package display

import (
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/model"
)

// Use the same sunset, location and moon-sighting data as the date header.
func boardCalendar(board model.Board, now time.Time) (time.Time, model.IslamicDate) {
	if !board.DateContext.GregorianDate.IsZero() {
		now = now.In(board.DateContext.GregorianDate.Location())
	}
	var sunset *model.ClockTime
	if board.Astronomical != nil {
		sunset = board.Astronomical.Sunset
	}
	return now, model.CalculateIslamicDate(now, sunset, board.DateContext.IslamicDateAdjustment, board.DateContext.ForceIslamicDate30)
}

func boardReminders(board model.Board, now time.Time) []Reminder {
	if board.DateContext.IslamicDate == "" || board.Astronomical == nil || board.Astronomical.Sunset == nil {
		return nil
	}
	local, h := boardCalendar(board, now)
	return scheduledReminders(h, local, board.PrayerTimes, board.Astronomical.Sunset)
}

func scheduledReminders(h model.IslamicDate, now time.Time, prayers model.PrayerTimes, sunset *model.ClockTime) []Reminder {
	var cards []Reminder
	add := func(key string) { cards = append(cards, reminderCards[key]) }
	at := func(t *model.ClockTime) time.Time {
		return time.Date(now.Year(), now.Month(), now.Day(), t.Hour, t.Minute, 0, 0, now.Location())
	}
	after := func(t *model.ClockTime) bool { return t != nil && !now.Before(at(t)) }
	evening := model.AfterIslamicSunset(now, sunset)
	fajr := prayers.Fajr.Adhan
	night := evening || (fajr != nil && !after(fajr))
	m, d := h.Month, h.Day

	if m == 9 && !evening {
		end := at(sunset)
		if prayers.Maghrib.Adhan != nil {
			end = at(prayers.Maghrib.Adhan)
		}
		if !now.Before(end.Add(-10*time.Minute)) && now.Before(end) {
			add("iftaarPoster")
		}
	}
	if now.Weekday() == time.Thursday && evening || now.Weekday() == time.Friday && !evening {
		add("thursDuroodPoster")
		if now.Weekday() == time.Friday && after(fajr) {
			start := prayers.Dhuhr.Adhan
			for _, j := range prayers.Jumuah {
				if j.Adhan != nil {
					start = j.Adhan
					break
				}
				if j.Jamaah != nil {
					start = j.Jamaah
					break
				}
			}
			if start != nil && !after(start) {
				add("jumuahSunnah/1")
				add("jumuahSunnah/2")
			}
		}
	}
	if d == 1 {
		add("islamicMonthPoster")
	}
	// Don't recommend optional fasting in Ramadan or over the days of Tashreeq.
	if d >= 12 && d <= 15 && m != 9 && m != 12 {
		add("ayaamPoster")
	}
	switch m {
	case 1:
		if d <= 10 {
			add("muharramPoster1")
		}
		if d >= 8 && d <= 10 {
			add("muharramPoster2")
			add("muharramPoster3")
		}
		if d == 10 {
			add("ashuraSpendPoster")
		}
	case 7, 8:
		add("rajabPoster")
		if m == 8 && d >= 23 {
			add("ramadanApproachPoster")
		}
	case 9:
		switch {
		case d <= 10:
			add("ramadanPoster1")
		case d <= 20:
			add("ramadanPoster2")
		default:
			add("ramadanPoster3")
			if night {
				add("laylatulQadrPoster")
			}
		}
	case 12:
		if d <= 9 {
			add("hajjPoster1")
			add("hajjPoster2")
			add("hajjPoster5")
		}
		if d <= 10 {
			add("hajjPoster3")
			add("hajjPoster4")
		}
		if d == 8 || d == 9 {
			add("hajjPoster8")
		}
		if d >= 10 && d <= 12 {
			add("hajjPoster9")
		}
		// Keep the reminder through the Asr prayer on day 13, until sunset.
		if (d == 9 && !evening && after(fajr)) || (d >= 10 && d <= 13) {
			add("tashreeqPoster")
		}
	}
	if (m == 10 && d == 1) || (m == 12 && d == 10) {
		add("eidDuaPoster")
	}
	if night && ((m == 12 && d >= 8 && d <= 10) || (m == 10 && d == 1) || (m == 8 && d == 15)) {
		add("hajjPoster7")
	}
	return cards
}
