#!/bin/bash
set -euo pipefail
cd /opt/masjidframe-rc2-test/frontend
systemctl is-active --quiet masjidframe
pid=$(systemctl show -p MainPID --value masjidframe)
[[ . -ef /proc/$pid/root/opt/masjidframe/frontend ]] || exit 1
api(){ curl --noproxy '*' -fsS --max-time 5 "http://127.0.0.1:8080/api/$1"; }
api version | jq -e '.version=="v1.7.0-rc.2"' >/dev/null
api system/reset | jq -e '.supported==true' >/dev/null
[[ ! -e /var/lib/masjidframe/reset-pending ]]
ab=$(masjidframe-ab machine-status)
for key in running_slot=a active_slot=a upgrade_available=0; do grep -qxF "$key" <<<"$ab"; done
stage=$(mktemp -d ./.hold.XXXXXXXX)
trap 'rm -rf -- "$stage"' EXIT
sha256sum -c <<'CHECK'
2f9a3f4d37d778c988dd498711b1c6433f10783e9f0f23fa452578a4ab85bc8a  reset-settings.js
89f7bbbc237dd00ce136325dd596c56d6a1521b469d329fbcefa179582fbce41  reset-settings.css
42c4911bcb4e617ee81719735435bbcb68021bd0598bac78bbf48afbe76fec43  masjidboard.html
216f0f407be235b24e5c650319067cf1374440b8bd85fdf8a2e5afef38f72eea  updates.html
CHECK
cat > "$stage/reset-settings-live.js" <<'LIVE'
(() => {
    "use strict";
    const root = document.querySelector("[data-reset]");
    if (!root) return;
    const endpoint = "/api/system/reset";
    const touch = document.body.classList.contains("appliance-720-layout");
    if (!touch && root.closest("#applianceUpdatesPanel")) return;

    const dialog = document.createElement("dialog");
    dialog.className = "reset-confirm";
    dialog.setAttribute("aria-labelledby", "resetTitle");
    dialog.innerHTML = `
        <h2 id="resetTitle">Reset Settings?</h2>
        <p>This permanently removes all saved Wi-Fi networks and passwords, masjids, favourites, audio, radio and display settings, and cached content.</p>
        <p>MasjidFrame will stop playback and restart into setup with the current software version.</p>
        ${touch ? "" : "<p>This browser will lose its connection. Finish setup on the appliance touchscreen.</p>"}
        <strong>This cannot be undone.</strong>
        <p role="status"></p>
        <button type="button" data-hold>Hold for 5 seconds to reset</button>
        <button type="button" data-cancel autofocus>Cancel</button>`;
    document.body.append(dialog);
    const hold = dialog.querySelector("[data-hold]");
    const cancel = dialog.querySelector("[data-cancel]");
    const status = dialog.querySelector("[role=status]");
    let active = null;
    let submitting = false;

    async function request(action) {
        const response = await fetch(endpoint, {
            method: "POST", headers: {"X-MasjidFrame-Reset": action}, cache: "no-store"
        });
        const result = await response.json();
        if (!response.ok) throw new Error(result.error || "Reset unavailable.");
        return result;
    }

    function release() {
        if (!active) return;
        clearTimeout(active.timer);
        active = null;
        hold.classList.remove("holding");
    }

    async function submit(token) {
        release();
        submitting = hold.disabled = cancel.disabled = true;
        status.textContent = "Requesting restart…";
        try {
            await request(token);
            status.textContent = "Restarting. Leave power connected until setup appears.";
        } catch (error) {
            status.textContent = error instanceof TypeError
                ? "Connection lost. Check the appliance before trying again." : error.message;
            submitting = hold.disabled = cancel.disabled = false;
        }
    }

    async function begin(id) {
        if (active || submitting || !dialog.open) return;
        const press = active = {id};
        status.textContent = "";
        try {
            const {token} = await request("begin");
            if (active !== press) return;
            hold.classList.add("holding");
            press.timer = setTimeout(() => {
                if (active === press && dialog.open && !document.hidden) submit(token);
                else release();
            }, 5000);
        } catch (error) {
            if (active !== press) return;
            release();
            status.textContent = error.message;
        }
    }

    hold.addEventListener("pointerdown", event => {
        if (!event.isPrimary || event.button !== 0) return;
        hold.setPointerCapture(event.pointerId);
        begin(event.pointerId);
    });
    hold.addEventListener("pointermove", event => {
        if (event.pointerId !== active?.id) return;
        const box = hold.getBoundingClientRect();
        if (event.clientX < box.left || event.clientX > box.right ||
            event.clientY < box.top || event.clientY > box.bottom) release();
    });
    for (const name of ["pointerup", "pointercancel", "lostpointercapture"]) {
        hold.addEventListener(name, event => { if (event.pointerId === active?.id) release(); });
    }
    hold.addEventListener("contextmenu", event => event.preventDefault());
    hold.addEventListener("keydown", event => {
        if (event.key !== " " && event.key !== "Enter") return;
        event.preventDefault();
        if (!event.repeat) begin(event.key);
    });
    hold.addEventListener("keyup", event => { if (event.key === active?.id) release(); });
    hold.addEventListener("blur", release);
    window.addEventListener("blur", release);
    document.addEventListener("visibilitychange", release);
    dialog.addEventListener("cancel", event => {
        if (submitting) event.preventDefault();
        release();
    });
    cancel.addEventListener("click", () => { release(); dialog.close(); });
    root.querySelector("[data-reset-open]").addEventListener("click", () => {
        status.textContent = "";
        dialog.showModal();
    });
    fetch(endpoint, {cache: "no-store"}).then(response => response.json())
        .then(result => { root.hidden = !result.supported; })
        .catch(() => { root.hidden = true; });
})();
LIVE
for f in masjidboard.html updates.html; do
 sed 's/hold3-test/hold3/g;s/reset-settings.js?v=hold4-test/reset-settings-live.js?v=hold4/g' "$f" > "$stage/$f"
done
echo "c4f8b0d6ce4a215e09c8ff19172b1db15c65f083dbbc824ee6ec4eadcb9fd068  $stage/reset-settings-live.js" | sha256sum -c -
echo "565eb090c2d13a9c75007826798cab4b2e430e6167863e4b7e22096df990b28d  $stage/masjidboard.html" | sha256sum -c -
echo "967b6cadad543eca3c6f53bd0ed8ee59551d9d8d8ffb0372c668a1af0f2a8adb  $stage/updates.html" | sha256sum -c -
for f in reset-settings-live.js masjidboard.html updates.html; do
 chmod 644 "$stage/$f"
 mv "$stage/$f" "$f"
done
sync -f .
systemctl restart masjidframe-display
echo "Live reset controls enabled. No reset requested."
