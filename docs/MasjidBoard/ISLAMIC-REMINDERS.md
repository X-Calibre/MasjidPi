# Islamic reminders

All 26 reminders, the Dua after Adhaan and the three daily cards passed visual review in light and dark themes on MasjidFrame-3. The temporary preview covered readability, Arabic diacritics, line breaks and centred body text. Calendar eligibility and Dua priority passed local simulations. Physical interruption and recovery still need observation. See the [RC1 validation record](../RELEASE_CANDIDATE_v1.7.1-rc.1.md).

Under **Board → Display**, turn **Show Islamic reminders** on or off. The switch defaults to on and works independently of uploaded posters, daily readings and the Dua after Adhan. The first selected Masjid supplies the calendar for all reminder cards. If its Islamic date or sunset is missing, the device skips these cards.

## Content

The [bundled collection](../../backend/internal/masjidboard/display/reminder_content.go) contains 26 cards from 25 distinct [MasjidBoard Live](https://premium.masjidboardlive.com/v2/?mid=fawkner-masjid) English posters. To locate a source, append the key and `.jpg` to `https://premium.masjidboardlive.com/v2/images/posters/en/`. Both checklist pages use `jumuahSunnah`. Hajj 6 and 10 duplicate Hajj 3. The numbered Jumuah Durood and Sha’baan images were unavailable when checked.

The cards retain the supplied references and attribute MasjidBoard Live. The 12 Hadith cards, the Dhikr in Dhul Hijjah card and the Eid greeting use the English wording from the posters. The cards use (SAW), (RA) and (SWT) for the honorifics shown on the source posters. The Ashura card separates the narration from the poster’s fasting advice. The application uses local text and does not fetch reminder images. It needs a current system clock and board calendar. Changes appear at the next board display refresh.

## Schedule

- Durood runs from the Thursday Islamic date change through Friday’s date change. Friday checklists run from Fajr to the first listed Jumuah service, using Dhuhr Adhan as a fallback.
- The new-month Dua appears on day one. The White Days reminder runs on days 12–15 except during Ramadan and Dhul Hijjah.
- Muharram reminders run on days 1–10, with Ashura reminders on days 8–10. The Rajab Dua continues through Sha’baan. The Ramadan preparation card starts on 23 Sha’baan.
- Ramadan Duas change on days 11 and 21. Laylatul Qadr appears at night from day 21. The Iftaar card joins the rotation in the ten minutes before Maghrib, using sunset if no Adhan is available.
- Dhul Hijjah reminders vary by day, including Arafah on days 8–9, Qurbani on days 10–12 and Takbeer from Fajr on day 9 through the afternoon of day 13. The card remains visible until the Islamic date changes so it can still be read after Asr.
- Eid greetings appear on 1 Shawwal and 10 Dhul Hijjah. The five nights reminder appears on the corresponding Islamic nights.

The existing Dua after Adhaan takes priority over the rotation. The independent reminder preference survived the RC1 reboot test.

## Arabic rendering

The 11 reminders with Arabic passages and the Dua after Adhaan use scalable Naskh word outlines to preserve diacritic placement on the touchscreen. Each passage retains its original Arabic as an accessible label. Unknown words trigger a plain-text fallback for the entire passage. English reminders use (SAW) for the blessing.

After editing Arabic in `reminder_content.go` or the Dua in `masjidboard-community-utils.js`, run `python3 scripts/reminder-outlines.py` with fontTools and libharfbuzz.so.0 installed. Commit the regenerated `frontend/masjidboard-reminder-outlines.js` alongside the wording changes.
