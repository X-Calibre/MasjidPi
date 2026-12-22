(() => {
    "use strict";

    const endpoint = "/api/masjidboard/layout";
    const themeInputs = Array.from(document.querySelectorAll('input[name="boardTheme"]'));
    const saveStatus = document.getElementById("displaySaveStatus");
    const displayPreviewLink = document.getElementById("displayPreviewLink");
    const slideDuration = document.getElementById("slideDuration");
    const slideDurationValue = document.getElementById("slideDurationValue");
    const showEconomicIndicators = document.getElementById("showEconomicIndicators");
    const showDuaAfterAdhan = document.getElementById("showDuaAfterAdhan");
    const dailyContentInputs = {
        show_daily_ayah: document.getElementById("showDailyAyah"),
        show_daily_hadith: document.getElementById("showDailyHadith"),
        show_daily_sunnah: document.getElementById("showDailySunnah"),
        show_masjid_posters: document.getElementById("showMasjidPosters"),
        show_islamic_reminders: document.getElementById("showIslamicReminders"),
        show_community_posters: document.getElementById("showCommunityPosters"),
    };

    if (!saveStatus || !slideDuration || !slideDurationValue || !showEconomicIndicators || !showDuaAfterAdhan ||
        Object.values(dailyContentInputs).some((input) => !input) || themeInputs.length === 0) return;

    let lastSavedState = null;
    let savePending = false;
    let saving = false;

    const supportedThemes = new Set(["emerald", "midnight", "slate", "ruby", "light", "ivory", "sage", "sky", "rose", "black-white"]);

    function showBanner(message, kind = "success") {
        window.MasjidFrameUI.notify(message, kind);
    }

    async function request(options = {}) {
        const response = await fetch(endpoint, {cache: "no-store", ...options});
        if (!response.ok) {
            let message = `HTTP ${response.status}`;
            try { const body = await response.json(); if (body && body.error) message = body.error; } catch (_) {}
            throw new Error(message);
        }
        return response.json();
    }

    function selectedTheme() {
        return themeInputs.find((input) => input.checked)?.value || "emerald";
    }

    function setTheme(theme) {
        const value = supportedThemes.has(theme) ? theme : "emerald";
        for (const input of themeInputs) input.checked = input.value === value;
    }

    function updateDurationLabel() { slideDurationValue.textContent = `${slideDuration.value} seconds`; }

    function normaliseState(state) {
        return {
            theme: state && supportedThemes.has(state.theme) ? state.theme : "emerald",
            slide_duration_seconds: Number(state && state.slide_duration_seconds) || 15,
            show_economic_indicators: Boolean(state && state.show_economic_indicators),
            show_daily_ayah: !state || state.show_daily_ayah !== false,
            show_daily_hadith: !state || state.show_daily_hadith !== false,
            show_daily_sunnah: !state || state.show_daily_sunnah !== false,
            show_masjid_posters: !state || state.show_masjid_posters !== false,
            show_islamic_reminders: !state || state.show_islamic_reminders !== false,
            show_community_posters: !state || state.show_community_posters !== false,
            show_dua_after_adhan: Boolean(state && state.show_dua_after_adhan),
        };
    }

    function currentState() {
        return normaliseState({
            theme: selectedTheme(),
            slide_duration_seconds: Number(slideDuration.value),
            show_economic_indicators: showEconomicIndicators.checked,
            show_daily_ayah: dailyContentInputs.show_daily_ayah.checked,
            show_daily_hadith: dailyContentInputs.show_daily_hadith.checked,
            show_daily_sunnah: dailyContentInputs.show_daily_sunnah.checked,
            show_masjid_posters: dailyContentInputs.show_masjid_posters.checked,
            show_islamic_reminders: dailyContentInputs.show_islamic_reminders.checked,
            show_community_posters: dailyContentInputs.show_community_posters.checked,
            show_dua_after_adhan: showDuaAfterAdhan.checked,
        });
    }

    function applyState(state) {
        setTheme(state.theme);
        slideDuration.value = String(state.slide_duration_seconds);
        showEconomicIndicators.checked = state.show_economic_indicators;
        showDuaAfterAdhan.checked = state.show_dua_after_adhan;
        for (const [key, input] of Object.entries(dailyContentInputs)) input.checked = state[key];
        updateDurationLabel();
    }

    function setSaveStatus(message, className = "") {
        saveStatus.textContent = message;
        saveStatus.className = `config-save-status${className ? ` ${className}` : ""}`;
    }

    async function load() {
        slideDuration.disabled = true;
        showEconomicIndicators.disabled = true;
        showDuaAfterAdhan.disabled = true;
        for (const input of Object.values(dailyContentInputs)) input.disabled = true;
        for (const input of themeInputs) input.disabled = true;
        try {
            lastSavedState = normaliseState(await request());
            applyState(lastSavedState);
            setSaveStatus("Changes are saved automatically.");
        } catch (error) {
            setSaveStatus("Settings could not be loaded.", "error");
            showBanner(`Could not load display settings: ${error.message}`, "error");
        } finally {
            slideDuration.disabled = false;
            showEconomicIndicators.disabled = false;
            showDuaAfterAdhan.disabled = false;
            for (const input of Object.values(dailyContentInputs)) input.disabled = false;
            for (const input of themeInputs) input.disabled = false;
        }
    }

    async function drainSaves() {
        if (saving) return;
        saving = true;
        while (savePending) {
            savePending = false;
            const candidate = currentState();
            setSaveStatus("Saving…", "saving");
            try {
                lastSavedState = normaliseState(await request({
                    method: "PUT",
                    headers: {"Content-Type": "application/json"},
                    body: JSON.stringify(candidate),
                }));
                if (!savePending) applyState(lastSavedState);
                setSaveStatus(savePending ? "Saving…" : "Saved", savePending ? "saving" : "saved");
            } catch (error) {
                savePending = false;
                if (lastSavedState) applyState(lastSavedState);
                setSaveStatus("Could not save changes.", "error");
                showBanner(`Could not save display settings: ${error.message}`, "error");
            }
        }
        saving = false;
    }

    function saveAutomatically() {
        savePending = true;
        void drainSaves();
    }

    slideDuration.addEventListener("input", updateDurationLabel);
    slideDuration.addEventListener("change", saveAutomatically);
    showEconomicIndicators.addEventListener("change", saveAutomatically);
    showDuaAfterAdhan.addEventListener("change", saveAutomatically);
    for (const input of Object.values(dailyContentInputs)) input.addEventListener("change", saveAutomatically);
    for (const input of themeInputs) input.addEventListener("change", saveAutomatically);
    if (displayPreviewLink) {
        fetch("/api/display/profile", {cache: "no-store"})
            .then((response) => { if (!response.ok) throw new Error(`HTTP ${response.status}`); return response.json(); })
            .then((data) => { displayPreviewLink.classList.toggle("hidden", data.profile === "appliance-720"); })
            .catch(() => {});
    }
    load();
})();
