# MasjidBoard documentation

## Maintained references

- [Uploaded posters](POSTERS.md) covers image retrieval, rotation, caching and touch controls.
- [Islamic reminders](ISLAMIC-REMINDERS.md) covers the calendar, bundled texts and Arabic rendering.

- `MASJIDBOARD-ARCHITECTURE.md` — subsystem boundaries and dependencies
- `MASJIDBOARD-IMPLEMENTATION-STATUS.md` — implemented capability status
- `MASJIDBOARD-MODEL.md` — normalized domain and presentation models
- `MASJIDBOARD-DISPLAY-BOUNDARY.md` — display/API ownership boundary
- `MASJIDBOARD-DISPLAY-RUNTIME.md` — HDMI appliance runtime
- `MASJIDBOARD-DISPLAY-PROFILES.md` — automatic standard/appliance profile selection and hardware contract
- `MASJIDBOARD-DISPLAY-LAYOUT.md` — detailed presentation content and layout semantics
- `MASJIDBOARD-LAST-KNOWN-GOOD-CACHE.md` — outage and cache behaviour
- `MASJIDBOARD-LIVE.md` — Core timetable and optional Premium enrichment contract

## Historical research and design records

The discovery, capability, Core-validation, catalogue-design and original application-design documents record how the current implementation was reached. Their dated observations remain useful for provider constraints, but proposed package layouts or “next steps” are not authoritative.

Captured `.html` and `.json` responses are provider research fixtures. They are not shipped in release packages or used as application runtime data.

When behaviour changes, update the maintained documents above first. Retain a research document only when it explains a provider-specific constraint or decision that is not evident from the current implementation.
