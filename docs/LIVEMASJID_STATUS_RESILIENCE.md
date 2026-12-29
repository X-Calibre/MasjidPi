# LiveMasjid status-feed resilience (#141)

MasjidFrame continues to use the existing LiveMasjid MQTT push subscription
(`mounts/#`). No automatic HTTP status polling, catalogue scanning, alternate
status service, or new endpoint probing is introduced. The provider's
website may use different status mechanisms; their suitability and permission
for use by third-party receivers must be confirmed with LiveMasjid first.

## Recovery behaviour

- Reconnect after a failed connection, subscription or lost established
  connection using one retry loop. The interval starts at 30–36 seconds,
  doubles with jitter, and is bounded by five minutes. A session must remain
  healthy for at least one minute before its backoff is reset.
- Disconnect invalidates cached mount states immediately; reconnect creates a
  new session and only fresh or retained MQTT messages from that session
  establish availability. An absent message is not confirmation of an
  offline broadcast.
- With no confirmed live selected masjid, radio continues subject to the
  existing mode, schedule and delay. An already playing selected masjid
  is retained during loss of status, including an in-progress endpoint
  attempt, but a different or newly selected unconfirmed mount is never
  started. When playback fails and the manager enters retry backoff, the
  normal post-masjid radio resume policy applies. A confirmed stopped event
  ends the broadcast normally; a fresh started event restores priority.
- Manual stop, source selection, radio modes, and adhaan priority retain
  their existing behaviour.

## Diagnostics

`GET /api/listen/status` includes:

| Field | Values |
|---|---|
| `masjid_availability` | `online`, `offline`, `unknown` |
| `masjid_status_feed` | `connected`, `unavailable`, `unknown` (connection state not exposed by provider) |
| `masjid_online` | Compatibility boolean; true only for a confirmed online mount |

The interface explicitly reports an unavailable feed or a selected mount
awaiting a fresh status. The connection log reports retry delays and
successful subscriptions. Radio may be playing even when mount availability
is unknown. A healthy connection alone does not guarantee a mount snapshot
if the provider does not publish a retained status.

## Hardware release gate

After confirming access to the MQTT feed with LiveMasjid, validate on the
Raspberry Pi 3 Model B v1.2 using a v1.7.3 test build: cold start while the
feed is available and unavailable, known active Takbeer Audio switching,
loss/recovery while radio and masjid play, and a stopped broadcast with the
configured radio resume delay. Confirm continued audio and normal manual
controls. Do not automate probes against provider endpoints. Run controlled
disconnect/reconnect tests against a local MQTT fixture; do not publish
network capture data or private addressing.

Until the provider confirms a supported alternative and hardware validation
passes, #141 remains open. This change improves failure handling, not access
to a refused or filtered remote MQTT port.
