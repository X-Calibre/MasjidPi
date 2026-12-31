# LiveMasjid MQTT Monitor

A separate diagnostic tool for comparing public-Internet locations using the same LiveMasjid connection and retry profile as MasjidFrame v1.7.3. It is not part of the appliance image or Listen/Board service.

**[One-step installation and operation guide](INSTALL.md)** — use the prebuilt package installer directly in a new Debian 13 LXC. No manual build is required.

The Go worker uses Paho MQTT 1.5.2, a unique MasjidFrame-format client ID per process, CONNECT to `livemasjid.com:1883`, clean session, a 60-second keepalive, a 10-second connection timeout, 15-second request timeout and QoS 0 subscription to `mounts/#`. It retains the same ID during retries. It does not publish, play streams, call LiveMasjid HTTP endpoints or perform extra TCP probes. The v1.7.3 profile is taken from `enhancement/v1.7.3`, [status.go](https://github.com/X-Calibre/MasjidPi/blob/enhancement/v1.7.3/backend/internal/livestatus/status.go) (blob `d0dc1708c670facbe1e8933fb37de3e205940796` when checked).

A standard-library Python supervisor persists structured events in SQLite, monitors the independently observed public HTTPS egress IP, and serves a read-only dashboard. The installer runs it as a dedicated unprivileged system user. No Docker, desktop, Git, Go runtime, compiler or third-party Python packages are required on the test host. The installer performs Debian package upgrades, verifies the architecture-specific package checksum and enables the service.

## Retry profile

| Failure index | Actual jittered delay |
|---|---:|
| 1 | 30–36 seconds |
| 2 | 60–72 seconds |
| 3 | 120–144 seconds |
| 4 onwards | 240–288 seconds |

Consecutive failure backoff resets only after a successfully subscribed session lasts at least 60 seconds. The source algorithm's nominal cap is 5 minutes; the actual jittered plateau is 240–288 seconds. Backoff uses the same random jitter algorithm, not identical random values across machines.

## Evidence and limitations

- Successful registration means accepted CONNECT **and** SUBACK. A quiet feed does not imply failure.
- Failure details are retained and common DNS/TCP/MQTT errors classified where reported. There are no separate active DNS and TCP probes to influence the connection profile.
- The independently observed public IP can differ from broker-visible IP due to IPv4/IPv6, policy routing, VPN, proxy or NAT. The observation timestamp is recorded. On lookup failure the prior IP is retained, not represented as a new confirmation.
- A connection failure (even repeated) is not proof of an IP-specific block. Compare simultaneous locations, public-IP observations and other network evidence; broker-side confirmation is definitive.
- The application intentionally does not bypass or evade any provider restrictions. Do not run multiple monitors from one public IP or repeatedly restart to defeat retry delays.
- Non-verbose logs count status messages and preserve connection events rather than storing every payload. Individual message content is not needed for this test. A separate console-only diagnostic can enable `--events`.
- Dashboard metrics and state reflect the current worker, with persistent historical events available across restarts. The 24-hour chart is based on recorded transitions, not an independent uptime guarantee.

## Maintainer builds and validation

`go test ./...` verifies jitter ranges; `python3 -m unittest -v test_storage.py` verifies SQLite, IP updates, retention and state. The loopback-only `python3 test_monitor.py` verifies wire-level CONNECT/SUBSCRIBE, accepted/rejected SUBACK, actual retry timing, reused client ID, message recognition, web/API and exports. It needs a local environment that permits loopback sockets, and requires a built worker (`bash build.sh`). The application has not yet been tested against a real remote LiveMasjid source or inside an LXC; use the guide for initial validation.


Maintainers can use `bash build.sh` and `bash package.sh` to regenerate the architecture-specific archives under `dist/` and their SHA256 checksums. When updating packages, update the pinned checksums in `install.sh` in the same commit. The normal user installation never runs either build script.
