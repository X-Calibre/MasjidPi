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
