# LiveMasjid status-feed resilience (#141)

MasjidFrame prioritizes the existing LiveMasjid MQTT push subscription
(`mounts/#`). An optional HTTP status fallback is implemented but **disabled
by default**. Do not activate it until LiveMasjid confirms that third-party
receivers may use its consolidated status endpoint, that the response is a
complete and current snapshot, and that the proposed request rate is
acceptable. No individual stream probes, catalogue scans or speculative
alternative endpoints are introduced.

## Recovery behaviour

- Reconnect after a failed connection, subscription or lost established
  connection using one retry loop. The interval starts at 30–36 seconds,
  doubles with jitter, and is bounded by five minutes. A session must remain
  healthy for at least one minute before its backoff is reset.
- Disconnect invalidates cached MQTT mount states immediately; reconnect
  creates a new session and only fresh or retained MQTT messages from that
  session establish availability. An absent MQTT message is not confirmation
  of an offline broadcast.
- With no confirmed live selected masjid, radio continues subject to the
  existing mode, schedule and delay. An already playing selected masjid
  is retained during loss of status, including an in-progress endpoint
  attempt, but a different or newly selected unconfirmed mount is never
  started. When playback fails and the manager enters retry backoff, the
  normal post-masjid radio resume policy applies. A confirmed stopped event
  ends the broadcast normally; a fresh started event restores priority.
- Manual stop, source selection, radio modes, and adhaan priority retain
  their existing behaviour.

## Approval-gated HTTP fallback

The backend can use the consolidated HTTPS status endpoint used by eBilal:
`https://www.livemasjid.com/api/status-json.xsl`. Only when Listen is active
with a selected masjid, MQTT is not subscribed, and the fallback is explicitly
enabled does it make a request. The first poll waits 30–36 seconds; subsequent
successful polls are spaced 30–36 seconds apart, with jitter. There is one
request worker per device, a 10-second timeout, a 2 MiB response limit and no
redirect following. No browser or display polling is added.

A successful, complete Icecast `icestats.source` snapshot supplies availability
by exact mount ID (including case and any extension). The source can be a list
or a single object. A valid complete list omitting the selected mount confirms
offline; an explicit empty list confirms no active mounts. Missing/null source
lists, malformed responses, transport errors and HTTP errors leave
availability unknown. Snapshots expire after 60 seconds and are immediately
cleared on request failure, Listen stop or MQTT recovery. No stale HTTP
snapshot is used after MQTT is subscribed, even if MQTT has not yet supplied
a retained status for the selected mount.

Ordinary failures use exponential backoff with jitter (60–72 seconds after
the first failure, up to five minutes). HTTP 401, 403, 429, 451 and error
responses carrying Retry-After suspend HTTP fallback indefinitely; MQTT
reconnect continues. The suspension marker is written atomically under the
application data root as `livemasjid-http-fallback-suspended.json` and survives
restarts. If the data root cannot be written, suspension still applies for
the current process and an error is logged. Listen toggles never shorten retry
deadlines. No IP changes, VPN routing, or other bypasses are attempted by the
application.

The runtime configuration key in `/etc/masjidframe/config.yaml` on an appliance:

```yaml
streams:
  livemasjid_http_fallback: false
```

Absent or false means zero HTTP status requests. Change to true only after
provider approval and restart the backend. A hold must be reviewed with
LiveMasjid before an operator removes the marker from
`/var/lib/masjidframe/livemasjid-http-fallback-suspended.json` and restarts the
backend; do not remove it to bypass rate limits or access restrictions.
No normal UI enable switch is provided.

## Diagnostics

`GET /api/listen/status` includes:

| Field | Values |
|---|---|
| `masjid_availability` | `online`, `offline`, `unknown` |
| `masjid_status_feed` | `connected` (MQTT), `unavailable`, `unknown` (connection state not exposed), `http_fallback` (fresh HTTP snapshot), `http_waiting` (awaiting status or backoff), `http_suspended` (operator review required) |
| `masjid_online` | Compatibility boolean; true only for a confirmed online mount |

The interface identifies when HTTP fallback is active, waiting or suspended.
The connection log reports retry delays and successful MQTT subscriptions.
Radio may be playing even when mount availability is unknown. A healthy MQTT
connection alone does not guarantee a mount snapshot if the provider does not
publish a retained status.

## Hardware release gate

Validate on the Raspberry Pi 3 Model B v1.2 using a v1.7.3 test build: cold
start with MQTT available and unavailable, known active Takbeer Audio switching,
loss/recovery while radio and masjid play, and a stopped broadcast with the
configured radio resume delay. Confirm continued audio and normal manual
controls. HTTP tests use only local fixtures, including malformed responses,
backoff, suspension, and recovery to MQTT. Do not automate tests against
provider endpoints or publish network capture data or private addressing.

Until the provider confirms a supported alternative and hardware validation
passes, #141 remains open. This change improves failure handling, not access
to a refused or filtered remote MQTT port.
