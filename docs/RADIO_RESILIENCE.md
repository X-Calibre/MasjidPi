# Radio resilience — issue #131

Target: v1.7.3, Raspberry Pi 3B v1.2 appliance. The existing playback manager
already supported ordered endpoint candidates and bounded retry for LiveMasjid
in v1.7.2; the radio work extends that manager, not a separate player.

## Playback behaviour

- Each radio station can specify up to four same-station fallback URLs after its
  primary URL. Candidates are tried in order. Never substitute another station.
- A connection failure advances to the next candidate. When all fail, Listen
  retains the selected station and reports **Station temporarily offline**;
  retry delay doubles from the configured base to a maximum of five minutes.
- An enrolled known offline announcement is checked against two non-overlapping
  reference matches, using an audible envelope and correlation features. Generic
  silence, repeated speech, programme cadence and codec choice alone are not
  sufficient evidence. No reference is currently enrolled for Cii.
- Only stations with enrolled references incur a silent preflight sample (up to
  45 seconds of decoded audio, 55 seconds wall time) before a candidate is opened,
  and a periodic sample at five-minute intervals while playing. This trades
  start-up delay and a brief additional stream connection for conservative
  detection; measure the cost on the Pi 3B before enabling a reference.
- A confirmed repeat is treated as endpoint failure; the next candidate is
  preflighted. Samples on retry are silent. A negative match needs coverage of three reference durations and audible content. A failed or inconclusive preflight
  cannot establish a healthy endpoint. An inconclusive background check warns
  in diagnostics but does not itself interrupt playback.
- Stop, station changes, schedule changes and masjid/Adhaan priority remain
  owned by the Listen controller. Probes are cancelled when playback intent
  changes. There is no change to Bluetooth or Wi-Fi.

## Signed radio catalogue

At startup the application loads a locally cached verified document if present.
After two minutes, and every 24 hours thereafter, Listen fetches the JSON and
its detached minisign signature from the repository's `radio-catalogue` branch:

- `radio-catalogue.json`
- `radio-catalogue.json.minisig`

This branch is a deliberately separate publication channel; no unsigned feed
is trusted and no new image is needed to change station URLs or enroll a
fingerprint. Until the branch is published with a valid signature, fetch
failures retain the built-in or last-known-good catalogue. The built-in
catalogue remains unchanged. The payload uses this schema:

    {
      "schema_version": 1,
      "revision": 1,
      "stations": [
        {"id":"radio-cii","kind":"radio","name":"Channel Islam International",
         "location":"Gauteng","url":"https://edge.iono.fm/xice/109_medium.aac"}
      ]
    }

The example is abbreviated; publish all existing station IDs. Generate the
complete unsigned revision-one template from the backend directory with:

    go run ./cmd/radio-catalogue > radio-catalogue.json

Inspect the JSON, then sign and publish it using the release signing machine. Each station may
also contain `fallback_urls` and `offline_fingerprints`. Preserve all formerly
published IDs; increase the revision for each update. The maximum payload is
128 KiB. Sign the exact JSON with the existing appliance-update signing key
on the release signing machine (never commit the private key):

    minisign -Sm radio-catalogue.json -s /path/to/existing/private.key
    minisign -Vm radio-catalogue.json -p appliance-image/update/masjidframe-update.pub

The appliance verifies against the pinned existing public key before parsing,
validates schema/IDs/URLs/fingerprints, rejects lower or conflicting revisions,
and atomically stores the signed payload and signature together as
`radio-catalogue.signed.json` in the existing data directory. The cache is
verified again on startup. Masjid catalogue refreshes do not overwrite radios.

## Enrolling a verified offline recording (deferred for Cii)

Use a locally supplied clean recording of one full announcement cycle (4–15
seconds, inclusive of any silent tail). From the backend directory:

    ffmpeg -i /path/to/local/known-offline.wav -ac 1 -ar 8000 -f s16le - | go run ./cmd/radio-fingerprint

Use the resulting JSON object in the selected station's
`offline_fingerprints` array only after testing real codec/level variations and
unrelated speech, jingles, silence and repeated programming. Do not infer a
fingerprint from the reported 3.26 s/10.66 s cadence. The previously tested Cii
variants share the same iono.fm source; they are not independent alternates.
Confirm a genuinely independent Cii endpoint with the broadcaster before adding
it. No unverified Cii fallback is included.

## Release validation

- Automated tests: repeated/non-repeated/silent/different signals, catalogue
  validation and last-known-good retention, ordered endpoint exhaustion and
  automatic recovery, known offline preflight not routed to audio.
- Pi 3B: use controlled HTTP test streams (one looping known fixture, one
  failing endpoint, one healthy alternate), verify automatic recovery, schedule,
  manual stop, station changes, masjid priority, touchscreen/Web UI and API.
- Establish CPU/RAM/network use and audible playback quality with the test
  signature enabled. Remove the test signature afterwards.
- Publish a signed catalogue only after maintainer review; no Cii fingerprint,
  independent feed or hardware validation is claimed.
