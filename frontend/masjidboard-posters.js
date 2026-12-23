(() => {
    "use strict";
    // Only the visible poster owns a decoded image. Inactive slides retain metadata.
    const failed = new Map();
    let active = null;
    // Only allocate slots for this cycle. Advance the queue on wrap so
    // many uploads cannot delay the next timetable or starve later posters.
    function rotation(normal, posters, offset = 0) {
        const slots = Math.min(posters.length, Math.max(1, Math.floor(normal.length / 2)));
        return () => {
            const pages = normal.slice();
            for (let i = 0; i < slots; i++) {
                pages.splice(i * 3 + 2, 0, posters[offset]);
                offset = (offset + 1) % posters.length;
            }
            return pages;
        };
    }

    function create(item, portrait) {
        const card = document.createElement("article");
        card.className = portrait ? "appliance-slide poster-card" : "poster-card";
        card.dataset.poster = item.url;
        const label = document.createElement("strong");
        label.textContent = [item.community ? "Community poster" : "Masjid poster", item.source].filter(Boolean).join(" · ");
        card.append(label);
        const frame = document.createElement("div");
        frame.className = "poster-frame";
        frame.tabIndex = 0;
        frame.setAttribute("role", "button");
        frame.setAttribute("aria-label", "Enlarge " + label.textContent);
        frame.dataset.label = label.textContent;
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
        img.alt = frame.dataset.label;
        img.draggable = false;
        img.decoding = "async";
        const points = new Map();
        let loading = true, multi = false;
        let zoom = 1, x = 0, y = 0, timer, lastTap = 0, moved = false;
        let viewer, origin;
        function refreshTimeout() {
            clearTimeout(timer);
            if (viewer || zoom > 1) timer = setTimeout(dismiss, 60000);
        }
        function dismiss() {
            points.clear();
            multi = false;
            lastTap = 0;
            reset();
            if (!viewer) return;
            viewer.close();
            card.append(frame);
            viewer.remove();
            viewer = null;
        }
        function enlarge() {
            if (loading || !img.naturalWidth || viewer) return;
            viewer = document.createElement("dialog");
            viewer.className = "poster-viewer";
            viewer.setAttribute("aria-label", img.alt);
            const close = document.createElement("button");
            close.type = "button";
            close.autofocus = true;
            close.textContent = "Close";
            close.addEventListener("click", dismiss);
            viewer.addEventListener("cancel", event => {
                event.preventDefault();
                dismiss();
            });
            document.body.append(viewer);
            const hide = document.createElement("button");
            hide.type = "button";
            hide.className = "poster-hide";
            hide.textContent = "Hide";
            hide.setAttribute("aria-label", "Hide this poster from the slideshow");
            const notice = document.createElement("div");
            notice.setAttribute("role", "status");
            notice.className = "poster-hide-status";
            const dialog = viewer;
            hide.addEventListener("click", async () => {
                if (hide.disabled) return;
                hide.disabled = true;
                hide.textContent = "Saving…";
                try {
                    const result = await fetch("/api/masjidboard/hidden-posters", {
                        method: "PUT", headers: {"Content-Type": "application/json"},
                        body: JSON.stringify({action: "hide", url: card.dataset.poster})
                    });
                    if (!result.ok) throw new Error();
                } catch {
                    notice.textContent = "Could not hide this poster. Please try again.";
                    hide.textContent = "Hide";
                    hide.disabled = false;
                    return;
                }
                if (viewer === dialog) {
                    dismiss();
                    skip();
                }
                window.MasjidBoardDisplayUtils.refresh();
            });
            viewer.append(frame, notice, hide, close);
            viewer.showModal();
            refreshTimeout();
        }
        function reset() {
            zoom = 1;
            x = y = 0;
            clearTimeout(timer);
            img.style.transform = "";
        }
        function draw() {
            clearTimeout(timer);
            if (zoom <= 1) { reset(); refreshTimeout(); return; }
            const rect = frame.getBoundingClientRect();
            const fit = Math.min(rect.width / img.naturalWidth, rect.height / img.naturalHeight);
            const bound = (value, extra) => Math.sign(value) * Math.min(Math.abs(value), Math.max(0, extra / 2));
            x = bound(x, img.naturalWidth * fit * zoom - rect.width);
            y = bound(y, img.naturalHeight * fit * zoom - rect.height);
            img.style.transform = `translate(${x * frame.clientWidth / rect.width}px,${y * frame.clientHeight / rect.height}px) scale(${zoom})`;
            refreshTimeout();
        }
        const controller = new AbortController();
        function on(type, fn) {
            frame.addEventListener(type, fn, {signal: controller.signal});
        }
        on("keydown", e => {
            if (e.key === "Enter" || e.key === " ") {
                e.preventDefault();
                enlarge();
            }
        });
        on("pointerdown", e => {
            if (!img.naturalWidth) return;
            if (points.size === 0) {
                moved = false;
                origin = e;
            }
            refreshTimeout();
            if (points.size || zoom > 1) e.stopPropagation();
            if (points.size) multi = moved = true;
            points.set(e.pointerId, e);
            frame.setPointerCapture(e.pointerId);
        });
        on("pointermove", e => {
            const prev = points.get(e.pointerId);
            if (!prev) return;
            const dx = e.clientX - prev.clientX, dy = e.clientY - prev.clientY;
            if (Math.hypot(e.clientX - origin.clientX, e.clientY - origin.clientY) > 8) moved = true;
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
                if (!viewer) {
                    enlarge();
                    lastTap = Date.now();
                } else if (Date.now() - lastTap < 320) {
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
            card, paused: () => Boolean(viewer) || loading || zoom > 1 || points.size > 0,
            close() {
                controller.abort();
                dismiss();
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
        rotation, create, activate, paused: () => Boolean(active?.paused()),
        available: card => !card?.dataset.poster || !(failed.get(card.dataset.poster) > Date.now())
    };
})();
