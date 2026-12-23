# Uploaded posters · issue 126

Fawkner poster rotation, tap, pinch, double-tap, pan and closing passed on MasjidFrame-3. The preview also confirmed that tapping leaves no selection highlight. Local offline cache and withdrawal simulations passed. Physical offline testing remains separate. See the [RC1 validation record](../RELEASE_CANDIDATE_v1.7.1-rc.1.md).

In Board → Display, masjid and community posters are independently enabled by default. The slide duration applies on both screens. Each distinct enabled image ID belongs to its first eligible board. The portrait rotation inserts one poster after each pair of regular slides while artwork is available. Further posters appear in subsequent rotations. On landscape displays Masjid artwork follows general notices and community artwork follows programmes. The normal Dua override takes precedence. [Islamic reminders](ISLAMIC-REMINDERS.md) have a separate display switch.

The portrait display keeps the clock, countdown and footer. The TV keeps the timetable alongside square and portrait posters. A wider-than-tall image temporarily occupies the timetable area while the clock and daily strip remain. Images fit without cropping or rotation. Tap for full screen. Pinch or double tap to zoom up to 4× and drag to pan. Rotation pauses until you select Close, press Escape or leave the viewer idle for 60 seconds.

## Individual poster choices (after RC1)

Hide removes a poster across all selected boards on this device. Board → Display lists hidden posters with small previews, even when their category is off. Restore all clears saved choices including unavailable posters. Restoration respects category switches and source withdrawal. A new upload ID appears normally.

The device saves opaque poster paths in Board settings. GET /api/masjidboard/hidden-posters returns the saved count and currently available previews. PUT accepts hide or restore with a poster URL, or restore_all without a URL. Only currently shared hidden images are available with ?thumbnail=1.

## Data handling

Premium rows 18 and 19 supply masjid images. Rows 16 and 25 supply community images. Require an exact Display flag, skip missing pairs and ignore the ambiguous last row-25 slot. Only image proxy identifiers are accepted. The known Laudium promotion is excluded by identifier. No general advertisement classifier is available. Structured Nikaah notices remain independent.

The display API exposes local URLs under /api/masjidboard/posters/. The server checks selection, visibility, preferences and a 24-hour board freshness limit before each read. The active slide loads one image at a time. A failed load skips the poster for a minute. Cache files live in poster-cache beside the catalogue and are pruned on writes. Withdrawn artwork becomes inaccessible even before physical eviction. A successful Core refresh without Premium enrichment removes the poster list.

JPEG and PNG inputs are limited to 15 MiB, 40 million pixels and 16,384 pixels per side. 16-bit PNGs have a 16-million-pixel limit. The server serializes processing and decodes the source before reducing its longest edge to at most 1920 pixels. The 100 MiB disk cache refreshes after 24 hours. This does not bound peak RAM to 100 MiB.

## Hardware checks before release

1. Select Laudium and Fawkner. Check currently enabled slots against the live boards. The synthetic test covers eight regular and five large uploads observed at Fawkner.
2. Check square, portrait and wide artwork at 720 × 1280 and 1920 × 1080. Confirm that leaving wide artwork restores the timetable.
3. Change the duration to 5 and 30 seconds. Verify both switches independently, then reboot and change board order. Check swipe, pinch, pan, timeout and the Dua interruption.
4. Monitor Pi 3B memory and Listen audio during a cold cache rotation with large images. Repeat offline, then withdraw a poster and verify that the old URL returns 404 after refresh.
5. Confirm artwork permissions before commercial rollout. Do not include personal event artwork in the release image.
