# LiveMasjid MQTT Monitor — One-step installation

Version 1.0.0 · Debian 13 / Proxmox LXC · AMD64 and ARM64

The monitor is distributed as prebuilt packages. You do not need to clone a Git repository, compile the application, transfer files from another machine, or install Git, Go or Docker on the LXC.

## 1. Create a fresh Debian 13 LXC

| Proxmox setting | Recommended value |
|---|---|
| Template | Debian 13 Standard |
| Container type | Unprivileged |
| CPU | 1 core |
| RAM | 512 MB |
| Swap | 256 MB |
| Root disk | 4 GB |
| Network | Bridged, DHCP or reserved IP |
| Start at boot | Enabled |
| Nesting | Not required |

Ensure the LXC has outbound DNS, HTTPS and TCP 1883 access; it needs no inbound MQTT port. Port 8765 is for the web dashboard. Restrict it to a trusted LAN or VPN. Ensure host time is accurate. Use one test monitor per distinct public-IP location; two containers behind the same NAT typically share an IP.

## 2. Install from the LXC console

Log in as **root** and paste this entire block once:

```bash
(
set -e
apt-get update
apt-get install -y --no-install-recommends ca-certificates curl
curl --fail --show-error --silent --location \
  https://raw.githubusercontent.com/X-Calibre/MasjidPi/main/tools/livemasjid-mqtt-monitor/install.sh \
  -o /root/install-mqtt-monitor.sh
bash /root/install-mqtt-monitor.sh
)
```

The initial commands bootstrap curl on a minimal template. The single downloaded installer then:

1. Validates Debian 13, root privileges, systemd and CPU architecture.
2. Runs `apt-get update` and a noninteractive `apt-get dist-upgrade` to install all available upgrades and new dependencies (aborts rather than automatically removing an installed package; retains existing config edits).
3. Installs Python 3, SQLite support through Python, curl, CA certificates and service-account tools.
4. Automatically downloads the correct **prebuilt AMD64 or ARM64 monitor package** from GitHub and verifies its hardcoded SHA256 checksum.
5. Installs the monitor, creates its dedicated unprivileged account, and creates its persistent SQLite data directory.
6. Enables and starts its systemd service, checks its enabled/active state, and displays recent logs and the dashboard URL.

The installer aborts on failure; it never continues to install an unchecked package. It does not reboot the container automatically. If a Debian reboot is indicated, do it before starting the uninterrupted study.

For an existing installation, this procedure preserves the configuration and the SQLite database, but it restarts the monitor. Avoid reinstalling or restarting during a test because a new worker ID resets backoff.

## 3. Access the dashboard

Find the LXC IP address:

```bash
hostname -I
```

Open `http://LXC_IP:8765` from a trusted LAN computer.

The default site name is the container hostname. For a more descriptive site name, edit the configuration **before** starting the uninterrupted study:

```bash
nano /etc/default/livemasjid-mqtt-monitor
```

| Variable | Default |
|---|---|
| MONITOR_SITE | Container hostname |
| MONITOR_BIND | 0.0.0.0 (trusted LAN only) |
| MONITOR_WEB_PORT | 8765 |
| MONITOR_RETENTION_DAYS | 90 |
| MONITOR_IP_INTERVAL | 300 seconds |
| MONITOR_IP_URL | https://api64.ipify.org |

For example, uncomment `MONITOR_SITE="Remote site"` and change it to a location and ISP label. After editing, restart the service once:

```bash
systemctl restart livemasjid-mqtt-monitor
```

The independent HTTPS lookup exposes the LXC's egress IP to the IP lookup provider. Set `MONITOR_IP_INTERVAL=0` to disable it; document the network's public IP manually instead. If changing provider, use a trusted service returning one plain IP address. The observation is not proof of the broker-visible source IP.

### Secure remote access

The read-only dashboard is unauthenticated HTTP. **Do not expose port 8765 to the public Internet.** If necessary, set `MONITOR_BIND=127.0.0.1`, restart, then use an authenticated SSH tunnel from an authorized workstation:

```bash
ssh -N -L 8765:127.0.0.1:8765 USER@LXC_IP
```

Open `http://127.0.0.1:8765` locally. SSH access must already be configured.

## 4. Verify operation

```bash
systemctl status livemasjid-mqtt-monitor --no-pager
journalctl -u livemasjid-mqtt-monitor -n 40 --no-pager
ls -lh /var/lib/livemasjid-mqtt-monitor/
curl -fsS http://127.0.0.1:8765/api/status | python3 -m json.tool
```

The API check assumes the default wildcard or loopback bind and port.

Expected successful registration events:

1. `worker_start`: one unique client ID.
2. `attempt`: MQTT CONNECT.
3. `connected`: broker accepted the connection.
4. `registered`: subscription accepted for `mounts/#`.
5. `traffic` and/or `heartbeat`: ongoing messages or a quiet registered session.

If registration fails, the monitor records the actual error and `retry` with the randomized wait. It retries indefinitely using the same v1.7.3 backoff profile and reuses the same client ID during the process lifetime. It may show Backoff after installation; this is a valid diagnostic outcome, not an installation failure.

## 5. Monitor and compare

Run one monitor at each distinct public-IP location for seven uninterrupted days. Record ISP, VPN/policy-routing arrangement and whether the network uses CGNAT. Verify that the observed IPs differ. Do not use a VPN to evade provider access restrictions.

The UI auto-refreshes every five seconds and provides connection uptime, registration counts, connection history, current-attempt message counts, independent public IP observations, latest failures, and retry countdown. Filter and export logs as CSV or raw NDJSON. Compare the same UTC time window across locations.

A successful SUBACK with no traffic is a valid registration but does not prove message flow. Repeated failures from one IP while another remains subscribed suggest a site-specific issue, but do not establish blocking without provider-side confirmation. No additional automatic DNS/TCP probes to LiveMasjid are made.

## 6. Service and retention

```bash
systemctl status livemasjid-mqtt-monitor --no-pager
journalctl -u livemasjid-mqtt-monitor -f
systemctl stop livemasjid-mqtt-monitor
systemctl start livemasjid-mqtt-monitor
```

Stopping interrupts the study. The service is enabled at boot. The SQLite database is `/var/lib/livemasjid-mqtt-monitor/events.sqlite3`. Default retention is 90 days. Export evidence before expiry. Do not copy a live SQLite database file alone (WAL files may contain recent changes); use the web export, or stop the service first and copy the database along with any WAL files.

To remove the application but retain evidence and configuration:

```bash
systemctl disable --now livemasjid-mqtt-monitor
rm /etc/systemd/system/livemasjid-mqtt-monitor.service
systemctl daemon-reload
rm -r /opt/livemasjid-mqtt-monitor
```

The service user, `/etc/default/livemasjid-mqtt-monitor` and `/var/lib/livemasjid-mqtt-monitor` remain. Reinstalling reuses them.

## 7. Validation status

Both Go binaries were built and backoff bounds tested; SQLite/IP/retention/state unit tests passed. The prebuilt package files and SHA256 checksums were verified, and installer syntax checked. The developer workspace prohibits loopback sockets, so the full simulated MQTT + HTTP integration test and real LXC installation have not yet been run. Live-broker validation remains pending on your LXC.

For maintainers only, source, build and loopback tests are retained in the [README](README.md). None is required for installation.
