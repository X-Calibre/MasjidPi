(() => {
    "use strict";
    // Only the visible poster owns a decoded image. Inactive slides retain metadata.
    const failed = new Map();
    let active = null;
    function create(item, portrait) {
        const card = document.createElement("article");
        card.className = portrait ? "appliance-slide poster-card" : "poster-card";
        card.dataset.poster = item.url;
        if (!portrait || item.secondary) {
            const label = document.createElement("strong");
            label.textContent = item.source;
            card.append(label);
        }
        const frame = document.createElement("div");
        frame.className = "poster-frame";
        card.append(frame);
        return card;
    }

    function activate(card, skip, ready) {
        if (active && active.card === card && !active.failed) return;
        active?.close();
        active = null;
        document.body.classList.remove("wide-poster");
        if (!card?.dataset.poster) return;
        const frame = card.querySelector(".poster-frame");
        const img = new Image();
        img.alt = "Masjid poster";
        img.decoding = "async";
        const points = new Map();
        let loading = true, multi = false;
        let zoom = 1, x = 0, y = 0, timer, lastTap = 0, moved = false;
        function reset() {
            zoom = 1;
            x = y = 0;
            clearTimeout(timer);
            img.style.transform = "";
        }
        function draw() {
            clearTimeout(timer);
            if (zoom <= 1) return reset();
            const rect = frame.getBoundingClientRect();
            const fit = Math.min(rect.width / img.naturalWidth, rect.height / img.naturalHeight);
            const bound = (value, extra) => Math.sign(value) * Math.min(Math.abs(value), Math.max(0, extra / 2));
            x = bound(x, img.naturalWidth * fit * zoom - rect.width);
            y = bound(y, img.naturalHeight * fit * zoom - rect.height);
            img.style.transform = `translate(${x * frame.clientWidth / rect.width}px,${y * frame.clientHeight / rect.height}px) scale(${zoom})`;
            timer = setTimeout(reset, 60000);
        }
        const controller = new AbortController();
        function on(type, fn) {
            frame.addEventListener(type, fn, {signal: controller.signal});
        }
        on("pointerdown", e => {
            if (!img.naturalWidth) return;
            if (points.size === 0) moved = false;
            if (points.size || zoom > 1) e.stopPropagation();
            if (points.size) multi = moved = true;
            points.set(e.pointerId, e);
            frame.setPointerCapture(e.pointerId);
        });
        on("pointermove", e => {
            const prev = points.get(e.pointerId);
            if (!prev) return;
            const dx = e.clientX - prev.clientX, dy = e.clientY - prev.clientY;
            if (Math.hypot(dx, dy) > 2) moved = true;
            points.set(e.pointerId, e);
            if (points.size === 2) {
                const other = [...points.values()].find(p => p.pointerId !== e.pointerId);
                const distance = p => Math.hypot(other.clientX - p.clientX, other.clientY - p.clientY);
                const next = Math.min(4, Math.max(1, zoom * distance(e) / Math.max(1, distance(prev))));
                const rect = frame.getBoundingClientRect();
                const cx = other.clientX - rect.left - rect.width / 2;
                const cy = other.clientY - rect.top - rect.height / 2;
                x = cx + (x - cx) * next / zoom;
                y = cy + (y - cy) * next / zoom;
                zoom = next;
            } else if (zoom > 1) {
                x += dx; y += dy;
            }
            draw();
        });
        function release(e) {
            if (!points.delete(e.pointerId)) return;
            if (zoom > 1 || points.size || multi) e.stopPropagation();
            if (!moved && e.type === "pointerup") {
                if (Date.now() - lastTap < 320) {
                    zoom = zoom > 1 ? 1 : 2;
                    draw();
                    lastTap = 0;
                } else lastTap = Date.now();
            }
            if (!points.size) multi = false;
        }
        on("pointerup", release);
        on("pointercancel", release);
        active = {
            card, paused: () => loading || zoom > 1 || points.size > 0,
            close() {
                controller.abort();
                reset();
                img.onload = img.onerror = null;
                img.removeAttribute("src");
                frame.replaceChildren();
            }
        };
        img.onload = () => {
            loading = false;
            failed.delete(card.dataset.poster);
            ready?.();
            if (img.naturalWidth > img.naturalHeight && !card.classList.contains("appliance-slide")) {
                document.body.classList.add("wide-poster");
            }
        };
        img.onerror = () => {
            loading = false;
            active.failed = true;
            if (failed.size >= 128) failed.delete(failed.keys().next().value);
            failed.set(card.dataset.poster, Date.now() + 60000);
            frame.textContent = "Poster unavailable";
            skip();
        };
        const hint = document.createElement("span");
        hint.textContent = "Loading poster…";
        frame.replaceChildren(hint, img);
        img.addEventListener("load", () => hint.remove(), {once:true});
        img.src = card.dataset.poster;
    }
    window.MasjidPosters = {
        create, activate, paused: () => Boolean(active?.paused()),
        available: card => !card?.dataset.poster || !(failed.get(card.dataset.poster) > Date.now())
    };
})();
