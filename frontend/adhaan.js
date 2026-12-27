(() => {
    const settings = document.getElementById("adhaanSettings");
    const toggle = document.getElementById("adhaanEnabled");
    const message = document.getElementById("adhaanStatus");

    window.addEventListener("masjidframe:listen-status", ({detail}) => {
        settings.hidden = !detail.adhaan_available;
        if (!toggle.disabled) toggle.checked = detail.adhaan_enabled;
    });

    toggle.addEventListener("change", async () => {
        const enabled = toggle.checked;
        toggle.disabled = true;
        message.textContent = "";
        try {
            const response = await fetch("/api/listen/adhaan", {
                method: "PUT",
                headers: {"Content-Type": "application/json"},
                body: JSON.stringify({enabled})
            });
            if (!response.ok) throw new Error("Save failed");
            toggle.checked = (await response.json()).adhaan_enabled;
        } catch {
            toggle.checked = !enabled;
            message.textContent = "Could not save the Adhaan setting. Please try again.";
        } finally {
            toggle.disabled = false;
        }
    });
})();
