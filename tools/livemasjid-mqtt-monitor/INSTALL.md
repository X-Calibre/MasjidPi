# LiveMasjid MQTT Monitor — Installation Guide

Version 1.0.0 · Debian 13 / Proxmox LXC · AMD64 and ARM64

## 1. Create the LXC

In Proxmox create a **Debian 13 Standard**, unprivileged container:

| Setting | Value |
|---|---|
| CPU | 1 core |
| Memory | 512 MB |
| Swap | 256 MB |
| Root disk | 4 GB |
| Network | Bridge, DHCP or reserved IP |
| Start at boot | Enabled |
| Nesting | Not required |

Use one monitor per distinct public-IP location. A separate container or VLAN behind the same NAT is normally not a different public IP.

The container needs outbound DNS, TCP 1883 for the MQTT broker and HTTPS for the independent IP lookup. Ensure Proxmox and LXC time are accurate. Do not open MQTT ports inbound. The web interface uses TCP 8765; restrict access to trusted LAN or VPN clients, or use the SSH tunnel described below.

In the LXC as root:

```bash
apt update
apt install -y python3 ca-certificates
ip -br addr
```

## 2. Build on a Linux development machine

Use your authenticated checkout of `X-Calibre/MasjidPi` with Go 1.26.12 available (the same toolchain as v1.7.3). Go is not needed in the target container.

```bash
git clone https://github.com/X-Calibre/MasjidPi.git
cd MasjidPi/tools/livemasjid-mqtt-monitor
go version
bash build.sh
go test ./...
python3 -m unittest -v test_storage.py
python3 test_monitor.py
bash package.sh
```

The integration test binds loopback ports and takes roughly 35–40 seconds because it uses the real retry delay; it does **not** connect to LiveMasjid. If you already have the repo cloned, update the checkout first instead of cloning again. Do not run the test with the live endpoint.

Select the produced archive for the LXC's architecture (`uname -m`): AMD64 for x86_64 or ARM64 for aarch64. The package script prints SHA256 digests. Copy the archive to the LXC using SCP, a trusted file transfer or the Proxmox host (replace the address and user):

```bash
scp livemasjid-mqtt-monitor-1.0.0-linux-amd64.tar.gz root@LXC_IP:/root/
```

On the LXC as root, compare the archive checksum with the build output, then install:

```bash
cd /root
sha256sum livemasjid-mqtt-monitor-1.0.0-linux-amd64.tar.gz
mkdir -p /root/livemasjid-mqtt-monitor-install
tar -xzf livemasjid-mqtt-monitor-1.0.0-linux-amd64.tar.gz -C /root/livemasjid-mqtt-monitor-install
cd /root/livemasjid-mqtt-monitor-install
bash install.sh
```

For ARM64 substitute the ARM64 package filename. The installer copies the matching worker, supervisor, dashboard and service. It creates an unprivileged service user and retains existing configuration and database if you reinstall. It starts the monitoring service immediately.

Alternatively, build and install from the repository directly inside the LXC if Go 1.26.12 and authenticated Git access have already been configured.

## 3. Set the site name and access

Open the configuration:

```bash
nano /etc/default/livemasjid-mqtt-monitor
```

Set `MONITOR_SITE="Site B - ISP name"` before the uninterrupted test begins. Defaults:

| Variable | Default |
|---|---|
| MONITOR_SITE | Remote site |
| MONITOR_BIND | 0.0.0.0 (trusted LAN only) |
| MONITOR_WEB_PORT | 8765 |
| MONITOR_RETENTION_DAYS | 90 |
| MONITOR_IP_INTERVAL | 300 seconds |
| MONITOR_IP_URL | https://api64.ipify.org |

The independent HTTPS lookup exposes the LXC's egress IP to that provider, not to a new LiveMasjid endpoint. Set `MONITOR_IP_INTERVAL=0` to disable it; the network's public IP can instead be documented manually. If changing provider, use a trusted service returning one plain IP address. The observation is not broker-side proof of the source IP.

Restart once after configuring:

```bash
systemctl restart livemasjid-mqtt-monitor
systemctl enable livemasjid-mqtt-monitor
```

**Avoid unnecessary restarts during the measurement**: restarting the worker creates a new client ID and resets its backoff.

Open the dashboard from a trusted LAN computer:

```text
http://LXC_IP:8765
```

The dashboard provides read-only access to network metadata and logs; it does not implement authentication or TLS. **Never expose this port to the public Internet.** If safe LAN access is not available, set `MONITOR_BIND=127.0.0.1`, restart and use an authenticated SSH tunnel from your workstation:

```bash
ssh -N -L 8765:127.0.0.1:8765 root@LXC_IP
```

Then open `http://127.0.0.1:8765`. Use an ordinary authorized SSH user instead of root where applicable.

## 4. Initial check

```bash
systemctl status livemasjid-mqtt-monitor --no-pager
journalctl -u livemasjid-mqtt-monitor -n 40 --no-pager
ls -lh /var/lib/livemasjid-mqtt-monitor/
curl -fsS http://127.0.0.1:8765/api/status | python3 -m json.tool
```

Install `curl` if unavailable. The API test works with the normal wildcard or loopback bind. The expected successful sequence is:

1. `worker_start`: one unique client ID.
2. `attempt`: MQTT CONNECT.
3. `connected`: broker accepted the connection.
4. `registered`: subscription accepted for `mounts/#`.
5. `traffic` and/or `heartbeat`: ongoing transmission or a quiet registered session.

If registration fails, the monitor logs the actual error and `retry` with the randomized waiting period. No manual action is expected during normal failures. The next attempt reuses the process's client ID. The monitor retries indefinitely, with the same v1.7.3 profile. A supervisor relaunch after an unexpected worker exit is separately logged and waits 30 seconds.

## 5. Operate and compare

Run one independent monitor at each site for seven uninterrupted days. Start the test on roughly the same UTC date and time. Record ISP, any VPN/policy-routing arrangement, and whether the network uses CGNAT. Verify that the observed IPs differ. Do not use a VPN merely to evade a provider's access controls.

The UI refreshes every five seconds:

- Current connection/session and retry countdown.
- Registration counts and connection history for the last 24 hours.
- MQTT message and started/stopped status counts for the current attempt.
- Observed public IP and its last verification time.
- Timestamped errors, connection attempts, backoff, registrations and IP changes.
- Date, event type and text filters. Export the filtered history to CSV or raw newline-delimited JSON.

Use the same UTC date range when exporting each site. A successful SUBACK with no messages is a valid registration but does not prove data flow. Repeated failure from one IP while the other remains subscribed suggests a site-specific issue but is not proof of blocking; confirm with the provider where possible.

No extra DNS/TCP probes are sent to LiveMasjid. The Paho errors are used to distinguish reported DNS, TCP and MQTT problems. If needed, ordinary network troubleshooting should be performed separately and recorded in the test notes, not as additional automatic broker attempts.

## 6. Service and retention

```bash
systemctl status livemasjid-mqtt-monitor --no-pager
journalctl -u livemasjid-mqtt-monitor -f
systemctl stop livemasjid-mqtt-monitor
systemctl start livemasjid-mqtt-monitor
```

Stopping interrupts the study. The service is enabled at boot; new starts and failures are recorded. The SQLite database is `/var/lib/livemasjid-mqtt-monitor/events.sqlite3`. Default retention is 90 days, with expired rows removed periodically. Export evidence before expiry. Do not copy a live SQLite database file alone (WAL files may contain recent changes); use the web export, or stop the service first and copy the database together with its WAL files if present.

To remove the application but **retain evidence and configuration**:

```bash
systemctl disable --now livemasjid-mqtt-monitor
rm /etc/systemd/system/livemasjid-mqtt-monitor.service
systemctl daemon-reload
rm -r /opt/livemasjid-mqtt-monitor
```

The service user, `/etc/default/livemasjid-mqtt-monitor` and `/var/lib/livemasjid-mqtt-monitor` remain intact. Reinstalling reuses them.

## Validation status

The Go worker built for AMD64 and ARM64, backoff-bound tests passed and SQLite/IP/retention/state unit tests passed. The developer workspace prohibits loopback sockets, so the simulated MQTT + HTTP integration test could not be executed there. Run `python3 test_monitor.py` on the development VM prior to deployment. Actual LXC and live broker testing are still pending.
