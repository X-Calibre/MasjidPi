(() => {
    "use strict";
    const panel = document.getElementById("boardPanelDisplay");
    const list = document.getElementById("hiddenPosterList");
    const status = document.getElementById("hiddenPosterStatus");
    const all = document.getElementById("restoreAllPosters");
    const endpoint = "/api/masjidboard/hidden-posters";
    let busy = false;

    function tile(poster) {
        const box = document.createElement("article");
        const label = document.createElement("strong");
        label.textContent = [poster.board, poster.community ? "Community" : "Masjid"].filter(Boolean).join(" · ");
        const image = document.createElement("img");
        image.loading = "lazy";
        image.alt = "Poster preview";
        image.onerror = () => image.replaceWith("Preview unavailable");
        image.src = poster.url + "?thumbnail=1";
        const button = document.createElement("button");
        button.type = "button";
        button.className = "secondary";
        button.textContent = "Restore";
        button.onclick = () => update({action: "restore", url: poster.url});
        box.append(image, label, button);
        return box;
    }

    async function update(change) {
        if (panel.hidden || busy) return;
        busy = true;
        const buttons = [all, ...list.querySelectorAll("button")];
        buttons.forEach(button => button.disabled = true);
        status.textContent = change ? "Saving…" : "Checking hidden posters…";
        try {
            if (change) {
                const saved = await fetch(endpoint, {
                    method: "PUT", headers: {"Content-Type": "application/json"},
                    body: JSON.stringify(change)
                });
                if (!saved.ok) throw new Error();
            }
            const response = await fetch(endpoint, {cache: "no-store"});
            if (!response.ok) throw new Error();
            const {posters, count} = await response.json();
            list.replaceChildren(...posters.map(tile));
            all.hidden = count === 0;
            status.textContent = count === 0 ? "No hidden posters." : count + " hidden";
            if (count > posters.length) {
                status.textContent += ". Some posters are no longer available. Restore all also clears those choices.";
            }
        } catch {
            status.textContent = "Could not check hidden posters. Reopen Display to try again.";
        } finally {
            busy = false;
            buttons.forEach(button => button.disabled = false);
        }
    }
    all.onclick = () => update({action: "restore_all"});
    document.querySelector('[data-board-tab="display"]').addEventListener("click", () => update());
    window.addEventListener("focus", () => update());
    update();
})();
