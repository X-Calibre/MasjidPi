#!/bin/bash
set -euo pipefail
cd /opt/masjidframe-rc2-test/frontend
systemctl is-active --quiet masjidframe
pid=$(systemctl show -p MainPID --value masjidframe)
[[ . -ef /proc/$pid/root/opt/masjidframe/frontend ]] || exit 1
stage=$(mktemp -d ./.hold.XXXXXXXX)
trap 'rm -rf -- "$stage"' EXIT
case $(sha256sum reset-settings.js | cut -d' ' -f1) in
c4f8b0d6ce4a215e09c8ff19172b1db15c65f083dbbc824ee6ec4eadcb9fd068|71424af1c42b89ccfb8fb12b70be40a2894afa0dbd447e5a544821b8ba0354d4|8d2d70cf9fc38d756cf7bb455295904556c620a48bbf637738e005e2cc42a2a5) ;;
*) echo "Unexpected reset-settings.js"; exit 1;;
esac
cat > "$stage/reset-settings.js" <<'END_HOLD'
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
        <h2 id="resetTitle">TEST ONLY V2 — Reset Settings?</h2>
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
        if (action === "begin") return {token: "simulation"};
        throw new Error("Test complete. No settings erased.");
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

    async function begin(id, origin) {
        if (active || submitting || !dialog.open) return;
        const press = active = {id, origin};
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
        begin(event.pointerId, {x: event.clientX, y: event.clientY});
    });
    function checkPosition(point) {
        const origin = active?.origin;
        if (!origin) return;
        const {clientX: x, clientY: y} = point;
        const box = hold.getBoundingClientRect();
        // A wide button can contain an entire swipe. Require a steady hold.
        if (!(x >= box.left && x < box.right && y >= box.top && y < box.bottom &&
              Math.hypot(x - origin.x, y - origin.y) <= 16)) release();
    }
    function trackPointer(event) {
        if (event.pointerId !== active?.id) return;
        for (const point of event.getCoalescedEvents?.() || []) checkPosition(point);
        checkPosition(event);
    }
    window.addEventListener("pointermove", trackPointer, true);
    // Also watch native touch events if the browser suppresses captured moves.
    window.addEventListener("touchmove", event => {
        if (event.touches.length === 1) checkPosition(event.touches[0]);
        else if (active?.origin) release();
    }, {capture: true, passive: true});
    for (const name of ["touchend", "touchcancel"]) {
        window.addEventListener(name, () => { if (active?.origin) release(); }, true);
    }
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
END_HOLD
chmod --reference=reset-settings.js "$stage/reset-settings.js"
echo "8d2d70cf9fc38d756cf7bb455295904556c620a48bbf637738e005e2cc42a2a5  $stage/reset-settings.js" | sha256sum -c -
case $(sha256sum reset-settings.css | cut -d' ' -f1) in
fc71f22937d0d60afd00ce58b7468be03fb9f0d2480d4009287e42ecd27d5695|fc71f22937d0d60afd00ce58b7468be03fb9f0d2480d4009287e42ecd27d5695|89f7bbbc237dd00ce136325dd596c56d6a1521b469d329fbcefa179582fbce41) ;;
*) echo "Unexpected reset-settings.css"; exit 1;;
esac
cat > "$stage/reset-settings.css" <<'END_HOLD'
.reset-settings[hidden] { display:none; }
.reset-confirm {
    box-sizing:border-box;
    width:min(32em, 92vw);
    max-height:90vh;
    overflow:auto;
    margin:auto;
    border:0;
    border-radius:18px;
    padding:1.5em;
    background:var(--appliance-panel, var(--card));
    color:var(--appliance-text, var(--text));
    font:inherit;
    line-height:1.45;
    text-align:left;
}
.appliance-720-layout .reset-confirm { font-size:25px; }
.reset-confirm::backdrop { background:rgba(0,0,0,.68); }
.reset-confirm h2 { margin:0; font-size:1.4em; }
.reset-confirm p { margin:1em 0; }
.reset-confirm button, .reset-settings button[data-reset-open] {
    display:block;
    width:100%;
    border:1px solid currentColor;
    border-radius:12px;
    padding:1em;
    margin:0;
    color:inherit;
    background:transparent;
    font:inherit;
    font-weight:700;
    cursor:pointer;
}
.appliance-720-layout .reset-settings button[data-reset-open] { font-size:21px; }
.reset-settings button[data-reset-open], .reset-confirm button[data-hold] {
    border:0;
    background:#992331;
    color:white;
}
.reset-confirm button[data-hold] {
    touch-action:none;
    transition:none;
    -webkit-touch-callout:none;
    -webkit-user-select:none;
    user-select:none;
    margin-bottom:.75em;
    position:relative;
    overflow:hidden;
    isolation:isolate;
    background-color:#631827;
}
.reset-confirm button[data-hold]::before {
    content:"";
    position:absolute;
    inset:0;
    z-index:-1;
    pointer-events:none;
    background:#ca303e;
    transform-origin:left center;
    transform:scaleX(0);
}
.reset-confirm button[data-hold].holding::before {
    animation:reset-hold-fill 5s linear forwards;
}
@keyframes reset-hold-fill {
    from { transform:scaleX(0); }
    to { transform:scaleX(1); }
}
.reset-confirm button:disabled { opacity:.65; cursor:wait; }
END_HOLD
chmod --reference=reset-settings.css "$stage/reset-settings.css"
echo "89f7bbbc237dd00ce136325dd596c56d6a1521b469d329fbcefa179582fbce41  $stage/reset-settings.css" | sha256sum -c -
case $(sha256sum masjidboard.html | cut -d' ' -f1) in
1474740fc5b93b61ea7cbb5351dd6d5b8039f23e92a1bea41239b9c50290da65|ed31eab1bb05e96089b7fc07b709dfc60fe67097106adf434d3c437a7c6e69cd|f21d0a81b4cd39d970b19703fe9cfd52ca97f28ec46f6df1ceb25748474e0564) ;;
*) echo "Unexpected masjidboard.html"; exit 1;;
esac
cat > "$stage/masjidboard.html" <<'END_HOLD'
<!DOCTYPE html>
<html lang="en">
<head>
    <link rel="icon" href="favicon.svg?v=20261002" type="image/svg+xml">
    <link rel="icon" href="favicon.ico?v=20261002" sizes="16x16 32x32 48x48 64x64">
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <meta name="color-scheme" content="dark light">
    <title>MasjidBoard Â· MasjidFrame</title>
    <link rel="stylesheet" href="masjidboard-display.css?v=20261002-dua-layout">
    <link rel="stylesheet" href="masjidboard-detailed.css?v=20261011-landscape-4k">
    <link rel="stylesheet" href="masjidboard-date-header.css?v=20260823-new-card-fixtures">
    <link rel="stylesheet" href="masjidboard-appliance.css?v=20261218-audio-output">
    <link rel="stylesheet" href="masjidboard-appliance-720.css?v=20261218-dhuhr-large">
    <link rel="stylesheet" href="masjidboard-themes.css?v=20260906-light-themes">
    <link rel="stylesheet" href="reset-settings.css?v=hold3-test">
</head>
<body data-board-theme="emerald">
<main class="board-shell" aria-live="polite">
    <header class="board-topbar">
        <div class="board-source-toast hidden" data-board-source-toast role="status" aria-live="polite">
            <span class="board-source-toast-label"></span>
            <strong class="board-source-toast-message"></strong>
        </div>
        <div id="detailedDateBlock" class="detailed-date-block" aria-label="Current date">
            <time id="detailedGregorianDate" class="detailed-gregorian-date"></time>
            <div id="detailedIslamicDate" class="detailed-islamic-date"></div>
        </div>
        <div class="clock-block">
            <time id="currentTime" class="current-time">--:--</time>
            <time id="currentDate" class="current-date">Loading dateâ¦</time>
        </div>
        <div id="connectionState" class="connection-state" role="status">Connectingâ¦</div>
    </header>

    <aside id="detailedCommunityPanel" class="detailed-community-panel hidden" aria-label="Community and daily Islamic information">
        <div id="detailedCommunityCards" class="detailed-community-cards"></div>
        <div id="detailedCommunityEmpty" class="detailed-community-empty hidden">
            <strong>No current notices</strong>
            <span>Announcements and community notices will appear here.</span>
        </div>
    </aside>

    <section id="unconfiguredState" class="empty-state hidden">
        <h1>MasjidBoard is not configured</h1>
		<p>You can use MasjidFrame now and finish Board setup when the service is available.</p>
		<a class="setup-board-link" href="/setup.html?profile=appliance-720&amp;step=location&amp;resume=1&amp;v=20260928-board-step-transition">Set up MasjidBoard</a>
    </section>

    <section id="displayState" class="display-state hidden">
        <div class="landscape-layout-shell">
            <div class="timetable-stage">
                <div id="boardHeaders" class="comparison-grid board-headers"></div>
                <div id="prayerGrid" class="prayer-grid"></div>
            </div>
        </div>
    </section>

    <aside id="additionalTimes" class="additional-times" aria-label="Daily times"></aside>

    <section id="loadErrorState" class="empty-state hidden">
        <h1>Timetable temporarily unavailable</h1>
        <p>MasjidFrame will keep trying automatically.</p>
    </section>

    <section id="applianceState" class="appliance-state hidden" aria-label="Appliance MasjidBoard display">
        <header class="appliance-header">
            <div class="appliance-clock-row">
                <time id="applianceClock" class="appliance-clock">--:--</time>
                <div class="appliance-information">
                    <strong id="appliancePrimaryName"></strong>
                </div>
                <div class="appliance-date-line">
                    <time id="applianceGregorianDate"></time>
                    <div id="applianceIslamicDate" class="hidden"></div>
                </div>
            </div>
            <div class="board-source-toast hidden" data-board-source-toast role="status" aria-live="polite">
                <span class="board-source-toast-label"></span>
                <strong class="board-source-toast-message"></strong>
            </div>
            <div class="appliance-next">
                <strong id="applianceNextName" class="appliance-next-name">-</strong>
                <div id="applianceCountdown" class="appliance-countdown"></div>
                <time id="applianceNextTime">--:--</time>
            </div>
        </header>
        <div id="applianceSlides" class="appliance-slides"></div>
        <footer class="appliance-footer">
            <div id="applianceDots" class="appliance-dots"></div>
            <span class="appliance-listen-hint">↑ Swipe up for controls</span>
        </footer>
        <aside id="applianceQuickPanel" class="appliance-quick-panel hidden" aria-label="Quick settings" aria-modal="true" role="dialog">
            <button class="appliance-quick-backdrop" type="button" data-quick-close aria-label="Close quick settings"></button>
            <section class="appliance-quick-sheet">
                <header class="appliance-quick-heading">
                    <div>
                        <h2>Display &amp; Audio</h2>
                    </div>
                    <button class="appliance-listen-close" type="button" data-quick-close aria-label="Close quick settings"></button>
                </header>
                <div id="applianceQuickConnection" class="appliance-listen-connection hidden" role="status"></div>
                <div class="appliance-quick-controls">
                    <div class="appliance-volume-control">
                        <div class="appliance-control-label"><label for="applianceBrightness">Display Brightness</label><output id="applianceBrightnessValue">--%</output></div>
                        <div class="appliance-volume-row">
                            <button type="button" data-brightness-step="-5" aria-label="Decrease display brightness">−</button>
                            <input id="applianceBrightness" type="range" min="10" max="100" step="5" value="100">
                            <button type="button" data-brightness-step="5" aria-label="Increase display brightness">+</button>
                        </div>
                        <p id="applianceBrightnessUnavailable" class="hidden">Backlight control is unavailable on this display.</p>
                    </div>
                    <div class="appliance-volume-control">
                        <div class="appliance-control-label"><label for="applianceMasterVolume">Master Volume</label><output id="applianceMasterVolumeValue">--%</output></div>
                        <div class="appliance-volume-row">
                            <button type="button" data-volume-step="master:-5" aria-label="Decrease master volume">−</button>
                            <input id="applianceMasterVolume" type="range" min="0" max="100" step="1" value="100">
                            <button type="button" data-volume-step="master:5" aria-label="Increase master volume">+</button>
                        </div>
                    </div>
                    <div class="appliance-volume-control">
                        <div class="appliance-control-label"><label for="applianceMasjidVolume">Masjid Volume</label><output id="applianceMasjidVolumeValue">--%</output></div>
                        <div class="appliance-volume-row">
                            <button type="button" data-volume-step="masjid:-5" aria-label="Decrease Masjid volume">−</button>
                            <input id="applianceMasjidVolume" type="range" min="0" max="150" step="1" value="100">
                            <button type="button" data-volume-step="masjid:5" aria-label="Increase Masjid volume">+</button>
                        </div>
                    </div>
                    <div class="appliance-volume-control">
                        <div class="appliance-control-label"><label for="applianceRadioVolume">Radio Volume</label><output id="applianceRadioVolumeValue">--%</output></div>
                        <div class="appliance-volume-row">
                            <button type="button" data-volume-step="radio:-5" aria-label="Decrease Radio volume">−</button>
                            <input id="applianceRadioVolume" type="range" min="0" max="150" step="1" value="70">
                            <button type="button" data-volume-step="radio:5" aria-label="Increase Radio volume">+</button>
                        </div>
                    </div>
                </div>
                <section id="applianceAudioOutput" class="appliance-quick-action-section hidden">
                    <div class="audio-output-heading">
                        <h3 id="audioOutputTitle">Audio Output</h3>
                        <button id="refreshAudioOutputs" type="button">Refresh</button>
                    </div>
                    <div id="audioOutputChoices" role="group" aria-labelledby="audioOutputTitle"></div>
                    <p id="audioOutputMessage" role="status"></p>
                </section>
                <section class="appliance-quick-action-section">
                    <h3>Masjid</h3>
                    <div class="appliance-listen-actions appliance-quick-masjid-actions" role="group" aria-label="Masjid playback">
                        <button class="primary" type="button" data-masjid-play>▶ Play Masjid</button>
                        <button class="danger" type="button" data-listen-stop>■ Stop Listening</button>
                    </div>
                </section>
                <section class="appliance-quick-action-section">
                    <h3>Radio</h3>
                    <div class="appliance-radio-actions appliance-quick-radio-actions" role="group" aria-label="Radio operation mode">
                        <button type="button" data-radio-mode="schedule">Scheduled Play</button>
                        <button type="button" data-radio-mode="play_now">▶ Play Now</button>
                        <button class="danger" type="button" data-radio-mode="stopped">■ Stop Radio</button>
                    </div>
                </section>
                <div class="appliance-quick-handle" aria-hidden="true"></div>
            </section>
        </aside>
        <aside id="applianceListenPanel" class="appliance-listen-panel hidden" aria-label="Listen controls" aria-modal="true" role="dialog">
            <button class="appliance-listen-backdrop" type="button" data-listen-close aria-label="Close Listen controls"></button>
            <section class="appliance-listen-sheet">
                <div class="appliance-listen-handle" aria-hidden="true"></div>
                <header class="appliance-listen-heading">
                    <div>
                        <h2>Now Playing</h2>
                    </div>
                    <button class="appliance-listen-close" type="button" data-listen-close aria-label="Close Listen controls"></button>
                </header>
                <div id="applianceListenConnection" class="appliance-listen-connection hidden" role="status"></div>
                <div class="appliance-listen-status">
                    <span id="applianceListenState" class="appliance-listen-badge">Loading</span>
                    <div>
                        <strong id="applianceListenNowPlaying">Loading Listen status…</strong>
                        <span id="applianceListenDetail"></span>
                    </div>
                </div>
                <nav class="appliance-listen-tabs" aria-label="Listen source" role="tablist">
                    <button id="applianceMasjidTab" class="active" type="button" role="tab" data-touch-tab="masjid" aria-controls="applianceMasjidPanel" aria-selected="true">Masjid</button>
                    <button id="applianceRadioTab" type="button" role="tab" data-touch-tab="radio" aria-controls="applianceRadioPanel" aria-selected="false">Radio</button>
                    <button id="applianceThemeTab" type="button" role="tab" data-touch-tab="theme" aria-controls="applianceThemePanel" aria-selected="false">Theme</button>
                    <button id="applianceNetworkTab" type="button" role="tab" data-touch-tab="network" aria-controls="applianceNetworkPanel" aria-selected="false">Network</button>
                    <button id="applianceUpdatesTab" type="button" role="tab" data-touch-tab="updates" aria-controls="applianceUpdatesPanel" aria-selected="false">System</button>
                </nav>
                <div class="appliance-listen-content">
                    <section id="applianceMasjidPanel" data-touch-panel="masjid" role="tabpanel" aria-labelledby="applianceMasjidTab">
                        <div class="appliance-source-heading"><strong>Favourite Masjids</strong><span id="applianceMasjidSelection"></span></div>
                        <div id="applianceFavouriteMasjids" class="appliance-source-list" role="listbox" aria-label="Favourite Masjids"></div>
                        <div class="appliance-listen-actions appliance-masjid-actions">
                            <button id="appliancePlayMasjid" class="primary" data-masjid-play type="button">▶ Play Masjid</button>
                            <button id="applianceStopListening" class="danger" data-listen-stop type="button">■ Stop Listening</button>
                        </div>
                    </section>
                    <section id="applianceRadioPanel" class="hidden" data-touch-panel="radio" role="tabpanel" aria-labelledby="applianceRadioTab">
                        <div class="appliance-source-heading"><strong>Radio Station</strong><span id="applianceRadioSelection"></span></div>
                        <div id="applianceRadioStations" class="appliance-source-list appliance-radio-list" role="listbox" aria-label="Radio stations"></div>
                        <div id="applianceRadioModeDetail" class="appliance-radio-mode-detail"></div>
                        <div class="appliance-radio-actions" role="group" aria-label="Radio operation mode">
                            <button id="applianceRadioSchedule" data-radio-mode="schedule" type="button">Scheduled Play</button>
                            <button id="applianceRadioPlayNow" data-radio-mode="play_now" type="button">▶ Play Now</button>
                            <button id="applianceRadioStop" class="danger" data-radio-mode="stopped" type="button">■ Stop Radio</button>
                        </div>
                    </section>
                    <section id="applianceThemePanel" class="hidden" data-touch-panel="theme" role="tabpanel" aria-labelledby="applianceThemeTab">
                        <div class="appliance-theme-intro">
                            <strong>Display Theme</strong>
                            <span>Choose the colour theme used throughout the 7-inch Appliance Display.</span>
                        </div>
                        <div id="applianceThemeChoices" class="appliance-theme-grid" role="radiogroup" aria-label="Display theme"></div>
                    </section>
                    <section id="applianceNetworkPanel" class="hidden" data-touch-panel="network" role="tabpanel" aria-labelledby="applianceNetworkTab">
                        <div class="appliance-network-settings">
                            <div class="appliance-network-access">
                                <strong>Advanced configuration</strong>
                                <span>On another device connected to this network, open either address:</span>
                                <div id="applianceNetworkFQDNRow" class="appliance-network-address hidden">
                                    <small>Network address</small>
                                    <b id="applianceNetworkFQDN"></b>
                                </div>
                                <div id="applianceNetworkIPRow" class="appliance-network-address hidden">
                                    <small>IP address</small>
                                    <b id="applianceNetworkIP"></b>
                                </div>
                                <span id="applianceNetworkUnavailable" class="appliance-network-unavailable hidden">Network addresses are unavailable.</span>
                            </div>
                            <div class="appliance-network-change">
                                <strong>Change Wi-Fi network</strong>
                                <span>Scan for a visible network or enter a hidden network name. Your current connection is not changed until another connection succeeds.</span>
                            </div>
                            <a id="applianceChangeWiFi" href="/setup.html?return=board">Change Wi-Fi network</a>
                        </div>
                    </section>
                    <section id="applianceUpdatesPanel" class="hidden" data-touch-panel="updates" role="tabpanel" aria-labelledby="applianceUpdatesTab">
                        <div class="appliance-update-settings" data-update-widget>
                            <dl class="update-details">
                                <div><dt>Installed version</dt><dd data-update-installed-version>Loading…</dd></div>
                                <div><dt>Available version</dt><dd data-update-available>Checking…</dd></div>
                                <div><dt>Installation date</dt><dd data-update-install-date>Checking…</dd></div>
                            </dl>
                            <div class="update-actions hidden" data-update-actions>
                                <button type="button" data-update-approve>Approve update</button>
                                <button type="button" class="secondary" data-update-postpone>Remind me in 7 days</button>
                                <button type="button" class="hidden" data-update-install>Install now</button>
                            </div>
                            <button type="button" data-update-check>Check now</button>
                        </div>
                        <div class="appliance-update-settings reset-settings" data-reset hidden>
                            <button type="button" data-reset-open>Reset Settings</button>
                        </div>
                    </section>
                </div>
            </section>
        </aside>
    </section>
</main>

<script src="masjidboard-theme.js?v=20260906-light-themes"></script>
<script src="masjidboard-date-utils.js?v=20260905-day-first-date"></script>
<script src="masjidboard-warning-utils.js?v=20260905-zawaal-fallbacks"></script>
<script src="masjidboard-display.js?v=20260905-zawaal-warning"></script>
<script src="masjidboard-community-utils.js?v=20261011-notice-labels"></script>
<script src="masjidboard-detailed.js?v=20261011-landscape-4k"></script>
<script src="masjidboard-appliance.js?v=20261218-dhuhr-spacing"></script>
<script src="masjidboard-listen-toast.js?v=20260829-source-transition-toast"></script>
<script src="masjidboard-touch-controls.js?v=20261218-audio-output"></script>
<script src="update-status.js?v=20260917-touch-summary"></script>
<script src="reset-settings.js?v=hold3-test"></script>
</body>
</html>
END_HOLD
chmod --reference=masjidboard.html "$stage/masjidboard.html"
echo "f21d0a81b4cd39d970b19703fe9cfd52ca97f28ec46f6df1ceb25748474e0564  $stage/masjidboard.html" | sha256sum -c -
case $(sha256sum updates.html | cut -d' ' -f1) in
62f01f2d666a09038df203fc723bc2b3f99dd8486477c75aff14e9b3a411b7f9|4fbbb395f2a947ef8df4d63afa5bd6771e376588b83876e3f0ef50b23a459584|043bb1654df3710ecb32f0a848f1961ca22c6d092a9a3b8e22b5801cc406d9a8) ;;
*) echo "Unexpected updates.html"; exit 1;;
esac
cat > "$stage/updates.html" <<'END_HOLD'
<!DOCTYPE html>
<html lang="en">
<head>
    <link rel="icon" href="favicon.svg?v=20261002" type="image/svg+xml">
    <link rel="icon" href="favicon.ico?v=20261002" sizes="16x16 32x32 48x48 64x64">
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>System - MasjidFrame</title>
    <link rel="stylesheet" href="style.css?v=20260926-brand-logo">
    <link rel="stylesheet" href="reset-settings.css?v=hold3-test">
</head>
<body>
<div class="container">
    <header class="app-header">
        <div class="header-row">
            <div><h1 class="brand-title"><img class="brand-logo" src="masjidframe-logo-horizontal.svg?v=20261002" alt="MasjidFrame"></h1><p>Home appliance control</p></div>
            <button id="themeToggle" class="theme-toggle" type="button" aria-label="Change colour theme">Theme: System</button>
        </div>
        <nav class="app-tabs" aria-label="MasjidFrame sections">
            <a class="app-tab" data-component="listen" href="index.html">Listen</a>
            <a class="app-tab" data-component="board" href="masjidboard-config.html">Board</a>
            <a class="app-tab active" href="updates.html" aria-current="page">System</a>
        </nav>
    </header>

    <main>
        <section class="card update-card" data-update-widget>
            <div class="section-heading-row">
                <div>
                    <h2>Software Updates</h2>
                    <p class="section-intro">MasjidFrame checks weekly for complete, signed stable appliance releases.</p>
                </div>
                <button class="secondary compact-action" type="button" data-update-check>Check now</button>
            </div>
            <strong class="update-state" data-update-state>Loading update status…</strong>
            <dl class="update-details">
                <div><dt>Installed</dt><dd data-update-current>Loading…</dd></div>
                <div><dt>Last checked</dt><dd data-update-last-checked>Loading…</dd></div>
                <div><dt>Published</dt><dd data-update-published>Loading…</dd></div>
                <div><dt>Approval deadline</dt><dd data-update-deadline>Loading…</dd></div>
                <div><dt>Download</dt><dd data-update-download>Loading…</dd></div>
                <div><dt>Installation</dt><dd data-update-installation>Not started</dd></div>
            </dl>
            <p class="update-error hidden" data-update-error-summary role="alert"></p>
            <details class="update-error-details hidden" data-update-error-details>
                <summary>Technical details</summary>
                <pre data-update-error></pre>
            </details>
            <a class="update-release-link hidden" data-update-link target="_blank" rel="noopener">View release notes</a>
            <div class="update-actions hidden" data-update-actions>
                <button class="primary compact-action" type="button" data-update-approve>Approve update</button>
                <button class="secondary compact-action" type="button" data-update-postpone>Remind me in 7 days</button>
                <button class="primary compact-action hidden" type="button" data-update-install>Install now</button>
            </div>
        </section>
        <div class="card reset-settings" data-reset hidden>
            <button type="button" data-reset-open>Reset Settings</button>
        </div>
    </main>

    <footer class="footer"><span id="version">MasjidFrame</span></footer>
</div>
<div id="toastContainer" class="toast-container" aria-live="polite" aria-atomic="false"></div>
<script src="components-ui.js"></script>
<script src="update-status.js?v=20260926-install-lifecycle"></script>
<script>
(() => {
    const toggle = document.getElementById("themeToggle");
    const key = "masjidframe-theme";
    const validThemes = ["system", "light", "dark"];
    function storedTheme() { const value = localStorage.getItem(key); return validThemes.includes(value) ? value : "system"; }
    function applyTheme(theme) {
        if (theme === "system") document.documentElement.removeAttribute("data-theme");
        else document.documentElement.dataset.theme = theme;
        toggle.textContent = "Theme: " + theme.charAt(0).toUpperCase() + theme.slice(1);
        toggle.setAttribute("aria-label", "Colour theme: " + theme + ". Click to change.");
    }
    function nextTheme(theme) { return validThemes[(validThemes.indexOf(theme) + 1) % validThemes.length]; }
    let theme = storedTheme(); applyTheme(theme);
    toggle.addEventListener("click", () => { theme = nextTheme(theme); localStorage.setItem(key, theme); applyTheme(theme); });
})();
</script>
<script src="reset-settings.js?v=hold3-test"></script>
</body>
</html>
END_HOLD
chmod --reference=updates.html "$stage/updates.html"
echo "043bb1654df3710ecb32f0a848f1961ca22c6d092a9a3b8e22b5801cc406d9a8  $stage/updates.html" | sha256sum -c -
for f in reset-settings.js reset-settings.css masjidboard.html updates.html; do mv "$stage/$f" "$f"; done
systemctl restart masjidframe-display
echo "Test UI installed. Verify TEST ONLY before holding."
