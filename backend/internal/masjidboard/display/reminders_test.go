package display

import (
	"slices"
	"testing"
	"time"

	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/model"
	boardruntime "github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/runtime"
	"github.com/X-Calibre/MasjidFrame/backend/internal/masjidboard/selection"
)

func TestReminderWindows(t *testing.T) {
	p := model.PrayerTimes{}
	p.Fajr.Adhan = &model.ClockTime{Hour: 5}
	p.Maghrib.Adhan = &model.ClockTime{Hour: 18}
	p.Jumuah = []model.JumuahService{{Adhan: &model.ClockTime{Hour: 13}}}
	for _, tc := range []struct {
		key                string
		month, day, hh, mm int
		want               bool
	}{
		{"jumuahSunnah/1", 7, 9, 12, 59, true}, {"jumuahSunnah/2", 7, 9, 13, 0, false},
		{"ayaamPoster", 8, 13, 8, 0, true}, {"ayaamPoster", 12, 13, 8, 0, false}, {"ayaamPoster", 9, 14, 8, 0, false},
		{"iftaarPoster", 9, 15, 17, 49, false}, {"iftaarPoster", 9, 15, 17, 50, true}, {"iftaarPoster", 9, 15, 18, 0, false},
		{"laylatulQadrPoster", 9, 21, 21, 0, true}, {"laylatulQadrPoster", 9, 21, 5, 0, false},
		{"tashreeqPoster", 12, 9, 4, 59, false}, {"tashreeqPoster", 12, 9, 5, 0, true}, {"tashreeqPoster", 12, 14, 8, 0, false},
		{"hajjPoster5", 12, 10, 8, 0, false}, {"eidDuaPoster", 10, 1, 8, 0, true},
	} {
		now := time.Date(2026, 12, 18, tc.hh, tc.mm, 0, 0, time.UTC)
		cards := scheduledReminders(model.IslamicDate{Day: tc.day, Month: tc.month, Year: 1448}, now, p, p.Maghrib.Adhan)
		if slices.Contains(cards, reminderCards[tc.key]) != tc.want {
			t.Errorf("%+v: %v", tc, cards)
		}
	}
}

func TestReminderCalendarAndPreferences(t *testing.T) {
	local := time.FixedZone("board", 2*3600)
	now := time.Date(2026, 12, 17, 16, 3, 5, 0, time.UTC)
	board := model.Board{DateContext: model.DateContext{GregorianDate: now.In(local), IslamicDate: "cached", IslamicDateAdjustment: 1}, Astronomical: &model.AstronomicalTimes{Sunset: &model.ClockTime{Hour: 18}}}
	a, b := selection.Board{CatalogueID: "one"}, selection.Board{CatalogueID: "two"}
	state := selection.State{Boards: []selection.Board{a, b}}
	results := []boardruntime.Result{{Selection: a, Board: &board}, {Selection: b, Board: &board}}
	check := func(at time.Time, want bool) {
		t.Helper()
		v := BuildAt(true, state, results, at)
		if slices.Contains(v.Boards[0].Reminders, reminderCards["thursDuroodPoster"]) != want || len(v.Boards[1].Reminders) != 0 {
			t.Fatal(v.Boards[0].Reminders, v.Boards[1].Reminders)
		}
		if v.Boards[0].Date.Islamic != model.CalculateIslamicDate(at.In(local), board.Astronomical.Sunset, 1, board.DateContext.ForceIslamicDate30).String() {
			t.Fatal("date mismatch")
		}
	}
	check(now, false)
	now = now.Add(time.Second)
	check(now, true)
	board.DateContext.ForceIslamicDate30 = true
	check(now, true)
	off := false
	state.ShowIslamicReminders = &off
	check(now, false)
}

func TestEveryReminderReachableOnce(t *testing.T) {
	seen := map[Reminder]bool{}
	p := model.PrayerTimes{}
	p.Fajr.Adhan = &model.ClockTime{Hour: 5}
	p.Dhuhr.Adhan = &model.ClockTime{Hour: 12}
	for m := 1; m <= 12; m++ {
		for d := 1; d <= 30; d++ {
			for _, hour := range []int{8, 17, 20} {
				now := time.Date(2026, 12, 18, hour, 55, 0, 0, time.UTC)
				active := map[Reminder]bool{}
				for _, card := range scheduledReminders(model.IslamicDate{Day: d, Month: m, Year: 1448}, now, p, &model.ClockTime{Hour: 18}) {
					if card.Title == "" || card.Body == "" || active[card] {
						t.Fatalf("empty or duplicate card %+v", card)
					}
					active[card] = true
					seen[card] = true
				}
			}
		}
	}
	if len(seen) != 26 || len(seen) != len(reminderCards) {
		t.Fatal("unexpected number of unique cards", len(seen))
	}
}

func TestReminderPrimaryCalendarRecovery(t *testing.T) {
	now := time.Date(2026, 12, 17, 18, 3, 6, 0, time.UTC)
	a, b := selection.Board{CatalogueID: "a"}, selection.Board{CatalogueID: "b"}
	early := model.Board{DateContext: model.DateContext{GregorianDate: now, IslamicDate: "cached"}, Astronomical: &model.AstronomicalTimes{Sunset: &model.ClockTime{Hour: 18}}}
	late := early
	late.Astronomical = &model.AstronomicalTimes{Sunset: &model.ClockTime{Hour: 19}}
	check := func(first, second model.Board, want, missing bool) {
		t.Helper()
		v := BuildAt(true, selection.State{Boards: []selection.Board{a, b}}, []boardruntime.Result{{Selection: a, Board: &first}, {Selection: b, Board: &second}}, now)
		cards := v.Boards[0].Reminders
		if slices.Contains(cards, reminderCards["thursDuroodPoster"]) != want || len(v.Boards[1].Reminders) != 0 || missing && len(cards) > 0 {
			t.Fatal(cards)
		}
	}
	check(early, late, true, false)
	check(late, early, false, false)
	incomplete := early
	incomplete.DateContext.IslamicDate = ""
	check(incomplete, early, false, true)
	incomplete = early
	incomplete.Astronomical = &model.AstronomicalTimes{}
	check(incomplete, early, false, true)
	incomplete.Astronomical = nil
	check(incomplete, early, false, true)
	check(early, late, true, false)
}

func TestReminderCutovers(t *testing.T) {
	p := model.PrayerTimes{}
	p.Fajr.Adhan = &model.ClockTime{Hour: 5}
	p.Dhuhr.Adhan = &model.ClockTime{Hour: 12}
	for _, c := range []struct {
		key               string
		m, d, h, min, sec int
		want              bool
	}{
		{"thursDuroodPoster", 7, 9, 18, 3, 5, true}, {"thursDuroodPoster", 7, 9, 18, 3, 6, false},
		{"jumuahSunnah/1", 7, 9, 4, 59, 59, false}, {"jumuahSunnah/1", 7, 9, 5, 0, 0, true},
		{"jumuahSunnah/2", 7, 9, 11, 59, 59, true}, {"jumuahSunnah/2", 7, 9, 12, 0, 0, false},
		{"ramadanApproachPoster", 8, 22, 9, 0, 0, false}, {"ramadanApproachPoster", 8, 23, 9, 0, 0, true},
		{"ramadanPoster1", 9, 10, 9, 0, 0, true}, {"ramadanPoster1", 9, 11, 9, 0, 0, false},
		{"ramadanPoster2", 9, 11, 9, 0, 0, true}, {"ramadanPoster2", 9, 20, 9, 0, 0, true},
		{"ramadanPoster2", 9, 21, 9, 0, 0, false}, {"ramadanPoster3", 9, 21, 9, 0, 0, true},
		{"iftaarPoster", 9, 20, 17, 50, 0, true}, {"iftaarPoster", 9, 20, 18, 0, 0, false},
		{"hajjPoster8", 12, 8, 9, 0, 0, true}, {"hajjPoster8", 12, 10, 9, 0, 0, false},
		{"hajjPoster9", 12, 12, 9, 0, 0, true}, {"hajjPoster9", 12, 13, 9, 0, 0, false},
		{"tashreeqPoster", 12, 13, 17, 59, 59, true}, {"eidDuaPoster", 12, 10, 9, 0, 0, true},
	} {
		now := time.Date(2026, 12, 18, c.h, c.min, c.sec, 0, time.UTC)
		cards := scheduledReminders(model.IslamicDate{Month: c.m, Day: c.d, Year: 1448}, now, p, &model.ClockTime{Hour: 18})
		if slices.Contains(cards, reminderCards[c.key]) != c.want {
			t.Errorf("unexpected eligibility %+v", c)
		}
	}
}
