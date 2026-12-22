"use strict";

(() => {
    const boardURL = "/masjidboard.html?profile=appliance-720";
    document.body.classList.add("setup-720-layout");
    const networkStep = document.getElementById("networkStep");
    const passwordStep = document.getElementById("passwordStep");
    const successStep = document.getElementById("successStep");
    const locationStep = document.getElementById("locationStep");
    const masjidStep = document.getElementById("masjidStep");
    const networkList = document.getElementById("networkList");
    const networkStatus = document.getElementById("networkStatus");
    const selectedNetwork = document.getElementById("selectedNetwork");
    const ssid = document.getElementById("wifiSSID");
    const password = document.getElementById("wifiPassword");
    const hiddenNetworkFields = document.getElementById("hiddenNetworkFields");
    const passwordFields = document.getElementById("passwordFields");
    const connectStatus = document.getElementById("connectStatus");
    const keyboard = document.getElementById("keyboard");
    const keyboardRows = document.getElementById("keyboardRows");
    const connectButton = document.getElementById("connectButton");
    const countryButton = document.getElementById("countryButton");
    const regionButton = document.getElementById("regionButton");
    const cityButton = document.getElementById("cityButton");
    const timezoneButton = document.getElementById("timezoneButton");
    const findMasjidsButton = document.getElementById("findMasjidsButton");
	const locationRecovery = document.getElementById("locationRecovery");
	const retryLocationsButton = document.getElementById("retryLocationsButton");
	const deferBoardSetupButton = document.getElementById("deferBoardSetupButton");
    const masjidList = document.getElementById("masjidList");
    const finishSetupButton = document.getElementById("finishSetupButton");
    const pickerSheet = document.getElementById("pickerSheet");
    const pickerOptions = document.getElementById("pickerOptions");
    let currentNetwork = null;
    let hierarchy = null;
    let selectedMasjid = null;
    let selectedCountryName = "";
    let selectedRegionIndex = -1;
    let selectedCityName = "";
    let timezoneOptions = [];
    let selectedTimezone = "";
    let continueAction = () => window.location.replace(boardURL);
    let shifted = false;
    let symbols = false;
    let activeKeyboardInput = password;

    const letterRows = [
        ["1", "2", "3", "4", "5", "6", "7", "8", "9", "0"],
        ["q", "w", "e", "r", "t", "y", "u", "i", "o", "p"],
        ["a", "s", "d", "f", "g", "h", "j", "k", "l"],
        ["shift", "z", "x", "c", "v", "b", "n", "m", "backspace"],
        ["symbols", "-", "_", "space", ".", "@", "done"]
    ];
    const symbolRows = [
        ["~", "`", "!", "@", "#", "$", "%", "^", "&", "*"],
        ["(", ")", "-", "+", "=", "[", "]", "{", "}"],
        ["<", ">", "_", ":", ";", "'", "\"", "?", "backspace"],
        ["letters", "\\", "|", ",", "space", ".", "/", "done"]
    ];

    function keyLabel(key) {
        const labels = {shift: "⇧", backspace: "⌫", symbols: "#+=", letters: "ABC", space: "Space", done: "Done"};
        if (labels[key]) return labels[key];
        return shifted && /^[a-z]$/.test(key) ? key.toUpperCase() : key;
    }

    function renderKeyboard() {
        keyboardRows.replaceChildren();
        (symbols ? symbolRows : letterRows).forEach((row) => {
            const rowElement = document.createElement("div");
            rowElement.className = "keyboard-row";
            row.forEach((key) => {
                const button = document.createElement("button");
                button.type = "button";
                button.className = "key";
                if (["shift", "backspace", "symbols", "letters", "done"].includes(key)) button.classList.add("key-wide");
                if (key === "space") button.classList.add("key-space");
                if ((key === "shift" && shifted) || key === "done") button.classList.add("key-accent");
                button.dataset.key = key;
                button.textContent = keyLabel(key);
                button.setAttribute("aria-label", keyLabel(key));
                rowElement.appendChild(button);
            });
            keyboardRows.appendChild(rowElement);
        });
    }

    function setKeyboardOpen(open) {
        keyboard.hidden = !open;
        document.body.classList.toggle("keyboard-open", open);
        if (open) renderKeyboard();
    }

    function pressKey(key) {
        if (key === "shift") {
            shifted = !shifted;
            renderKeyboard();
            return;
        }
        if (key === "symbols" || key === "letters") {
            symbols = key === "symbols";
            shifted = false;
            renderKeyboard();
            return;
        }
        if (key === "backspace") {
            activeKeyboardInput.value = Array.from(activeKeyboardInput.value).slice(0, -1).join("");
            return;
        }
        if (key === "done") {
            setKeyboardOpen(false);
            return;
        }
        if (activeKeyboardInput.value.length >= activeKeyboardInput.maxLength) return;
        const value = key === "space" ? " " : (shifted ? key.toUpperCase() : key);
        activeKeyboardInput.value += value;
        if (shifted) {
            shifted = false;
            renderKeyboard();
        }
    }

    function signalLabel(value) {
        if (value >= 75) return "Excellent";
        if (value >= 55) return "Good";
        if (value >= 35) return "Fair";
        return "Weak";
    }

    async function jsonRequest(url, options = {}) {
        const response = await fetch(url, {cache: "no-store", ...options});
        let payload = null;
        try {
            payload = await response.json();
        } catch (_) {}
        if (!response.ok) {
            const error = new Error(payload?.error || `Request failed (${response.status})`);
            error.status = response.status;
            throw error;
        }
        return payload;
    }

    const delay = ms => new Promise(resolve => setTimeout(resolve, ms));

    async function boardRequest(url, options) {
        const delays = [2000, 5000, 10000];
        for (let attempt = 0; ; attempt++) {
            try {
                return await jsonRequest(url, options);
            } catch (error) {
                const transient = error instanceof TypeError || [408, 429, 500, 502, 503, 504].includes(error.status);
                if (!transient || attempt >= delays.length) throw error;
                document.getElementById("locationStatus").textContent = "Connecting to MasjidBoard…";
                await delay(delays[attempt]);
            }
        }
    }

    const clockStep = document.getElementById("clockStep");
    const clockRecovery = document.getElementById("clockRecovery");
    let clockChecked = false;

    async function prepareClock() {
        locationStep.hidden = true;
        clockStep.hidden = false;
        clockRecovery.hidden = true;
        const status = document.getElementById("clockStatus");
        status.textContent = "Synchronising date and time…";
        // Monotonic time stays valid even when NTP jumps the system clock.
        const deadline = performance.now() + 30000;
        while (performance.now() < deadline) {
            const start = performance.now();
            const controller = new AbortController();
            const timer = setTimeout(() => controller.abort(), Math.min(1000, deadline - start));
            try {
                const result = await jsonRequest("/api/setup/clock", {signal: controller.signal});
                if (result?.synchronized) return finishClock();
            } catch (_) {
                // An unavailable local status endpoint must not block setup indefinitely.
            } finally {
                clearTimeout(timer);
            }
            await delay(Math.max(0, Math.min(deadline, start + 1000) - performance.now()));
        }
        status.textContent = "The clock hasn’t synchronised yet. MasjidBoard may be unavailable until the time is correct.";
        clockRecovery.hidden = false;
    }

    function finishClock() {
        clockChecked = true;
        clockStep.hidden = true;
        showLocationStep();
    }

    document.getElementById("retryClock").addEventListener("click", prepareClock);
    document.getElementById("skipClock").addEventListener("click", finishClock);

    const supportedBoardThemes = new Set(["emerald", "midnight", "slate", "ruby", "light", "ivory", "sage", "sky", "rose", "black-white"]);

    async function loadBoardTheme() {
        try {
            const layout = await jsonRequest("/api/masjidboard/layout");
            document.body.dataset.boardTheme = supportedBoardThemes.has(layout?.theme) ? layout.theme : "emerald";
        } catch (_) {
            document.body.dataset.boardTheme = "emerald";
        }
    }

    async function scanNetworks() {
        networkStatus.textContent = "Looking for nearby networks…";
        networkList.replaceChildren();
        try {
            const payload = await jsonRequest("/api/setup/wifi/networks");
            if (!payload.networks.length) {
                networkStatus.textContent = "No 2.4 GHz Wi-Fi networks were found. Move MasjidFrame closer to your router and refresh.";
                return;
            }
            networkStatus.textContent = `${payload.networks.length} network${payload.networks.length === 1 ? "" : "s"} found`;
            payload.networks.forEach((network) => {
                const button = document.createElement("button");
                button.type = "button";
                button.className = "network-button";
                button.innerHTML = `<span><span class="network-name"></span><br><span class="network-meta"></span></span><span class="signal"></span>`;
                button.querySelector(".network-name").textContent = network.ssid;
                button.querySelector(".network-meta").textContent = network.security === "Open" ? "Open network" : `Secured · ${network.security}`;
                button.querySelector(".signal").textContent = signalLabel(network.signal);
                button.addEventListener("click", () => chooseNetwork(network));
                networkList.appendChild(button);
            });
        } catch (error) {
            networkStatus.textContent = error.message;
        }
    }

    function chooseNetwork(network) {
        currentNetwork = {...network, hidden: false};
        selectedNetwork.textContent = network.ssid;
        hiddenNetworkFields.hidden = true;
        passwordFields.hidden = network.security === "Open";
        document.getElementById("passwordHeading").textContent = network.security === "Open" ? "Connect to Wi-Fi" : "Enter Wi-Fi password";
        password.value = "";
        connectStatus.textContent = "";
        networkStep.hidden = true;
        passwordStep.hidden = false;
        activeKeyboardInput = password;
        setKeyboardOpen(network.security !== "Open");
    }

    function addHiddenNetwork() {
        currentNetwork = {ssid: "", security: "WPA2", hidden: true};
        ssid.value = "";
        password.value = "";
        selectedNetwork.textContent = "Hidden network";
        document.getElementById("passwordHeading").textContent = "Add hidden Wi-Fi network";
        hiddenNetworkFields.hidden = false;
        passwordFields.hidden = false;
        document.getElementById("hiddenSecurity").textContent = "Password protected";
        document.getElementById("hiddenSecurity").setAttribute("aria-pressed", "true");
        connectStatus.textContent = "";
        networkStep.hidden = true;
        passwordStep.hidden = false;
        activeKeyboardInput = ssid;
        setKeyboardOpen(true);
    }

    async function connect() {
        if (!currentNetwork) return;
        if (currentNetwork.hidden) currentNetwork.ssid = ssid.value.trim();
        if (!currentNetwork.ssid) {
            connectStatus.textContent = "Enter the hidden network name.";
            activeKeyboardInput = ssid;
            setKeyboardOpen(true);
            return;
        }
        setKeyboardOpen(false);
        connectButton.disabled = true;
        connectButton.textContent = "Connecting…";
        connectStatus.textContent = "This can take up to 20 seconds.";
        try {
            await jsonRequest("/api/setup/wifi/connect", {
                method: "POST",
                headers: {"Content-Type": "application/json"},
                body: JSON.stringify({ssid: currentNetwork.ssid, password: passwordFields.hidden ? "" : password.value, hidden: currentNetwork.hidden})
            });
            password.value = "";
            passwordStep.hidden = true;
            await showConnectedStep();
        } catch (error) {
            connectStatus.textContent = error.message;
            setKeyboardOpen(true);
        } finally {
            connectButton.disabled = false;
            connectButton.textContent = "Connect";
        }
    }

    async function showConnectedStep() {
        let configured = false;
        try {
            const selection = await jsonRequest("/api/masjidboard/selection");
            configured = selection?.configured === true;
        } catch (_) {}

        if (!configured) return prepareClock();
        successStep.hidden = false;
        document.getElementById("successHeading").textContent = "MasjidFrame is online";
        document.getElementById("successNetwork").textContent = `Connected to ${currentNetwork.ssid}`;
        document.getElementById("continueButton").textContent = "Start MasjidFrame";
        continueAction = () => window.location.replace(boardURL);
        await loadDeviceAccess();
    }

    async function loadDeviceAccess() {
        const advancedSetup = document.getElementById("advancedSetup");
        const fqdnAccess = document.getElementById("fqdnAccess");
        const ipAccess = document.getElementById("ipAccess");
        fqdnAccess.hidden = true;
        ipAccess.hidden = true;
        try {
            const access = await jsonRequest("/api/setup/device-access");
            const port = window.location.port || "8080";
            if (access?.fqdn) {
                document.getElementById("fqdnURL").textContent = `http://${access.fqdn}:${port}`;
                fqdnAccess.hidden = false;
            }
            if (access?.ip_address) {
                document.getElementById("ipURL").textContent = `http://${access.ip_address}:${port}`;
                ipAccess.hidden = false;
            }
            advancedSetup.hidden = fqdnAccess.hidden && ipAccess.hidden;
        } catch (_) {
            advancedSetup.hidden = true;
        }
    }

    function countries() {
        return Array.isArray(hierarchy?.countries) ? hierarchy.countries : [];
    }

    function selectedCountry() {
        return countries().find((country) => country.name === selectedCountryName) || null;
    }

    function selectedRegion() {
        return selectedRegionIndex >= 0 ? (selectedCountry()?.regions || [])[selectedRegionIndex] || null : null;
    }

    function closePicker() {
        pickerSheet.hidden = true;
        pickerOptions.replaceChildren();
    }

    function openPicker(title, items, selectedValue, choose) {
        document.getElementById("pickerHeading").textContent = title;
        pickerOptions.replaceChildren();
        items.forEach((item) => {
            const button = document.createElement("button");
            button.type = "button";
            button.className = "picker-option";
            button.textContent = item.label;
            button.classList.toggle("selected", item.value === selectedValue);
            button.addEventListener("click", () => {
                choose(item);
                closePicker();
            });
            pickerOptions.append(button);
        });
        pickerSheet.hidden = false;
    }

    function timezoneLabel(zone) {
        return zone.description
            ? `${zone.description} (${zone.name})`
            : zone.name;
    }

    function updateFindMasjidsButton() {
        findMasjidsButton.disabled = !selectedCityName || !selectedTimezone;
    }

    async function loadTimezones() {
        timezoneOptions = [];
        selectedTimezone = "";
        timezoneButton.disabled = true;
        timezoneButton.textContent = "Loading time zones…";
        updateFindMasjidsButton();

        const country = selectedCountryName;
        if (!country) {
            timezoneButton.textContent = "Select country first…";
            return;
        }

        try {
            const payload = await jsonRequest(
                `/api/setup/timezones?country=${encodeURIComponent(country)}`
            );
            if (selectedCountryName !== country) return;
            timezoneOptions = Array.isArray(payload?.zones)
                ? payload.zones
                : [];

            const saved = timezoneOptions.find(
                (zone) => zone.name === payload?.current
            );
            if (saved) {
                selectedTimezone = saved.name;
            } else if (timezoneOptions.length === 1) {
                selectedTimezone = timezoneOptions[0].name;
            }

            timezoneButton.disabled = timezoneOptions.length === 0;
            timezoneButton.textContent = selectedTimezone
                ? timezoneLabel(
                    timezoneOptions.find(
                        (zone) => zone.name === selectedTimezone
                    )
                )
                : "Select time zone…";
            updateFindMasjidsButton();
        } catch (error) {
            if (selectedCountryName !== country) return;
            timezoneButton.textContent = "Time zones unavailable";
            document.getElementById("locationStatus").textContent =
                `Could not load time zones: ${error.message}`;
        }
    }

    function populateCountries() {
        countryButton.disabled = countries().length === 0;
        const southAfrica = countries().find((country) => country.name === "South Africa");
        if (southAfrica) {
            selectedCountryName = southAfrica.name;
            countryButton.textContent = southAfrica.name;
            populateRegions();
            loadTimezones();
        }
    }

    function populateRegions() {
        selectedRegionIndex = -1;
        selectedCityName = "";
        regionButton.textContent = "Select province or region…";
        cityButton.textContent = "Select town or city…";
        cityButton.disabled = true;
        findMasjidsButton.disabled = true;
        const country = selectedCountry();
        regionButton.disabled = !country;
    }

    function populateCities() {
        selectedCityName = "";
        cityButton.textContent = "Select town or city…";
        findMasjidsButton.disabled = true;
        const region = selectedRegion();
        cityButton.disabled = !region;
    }

    async function loadHierarchy() {
        const status = document.getElementById("locationStatus");
        retryLocationsButton.disabled = true;
		locationRecovery.hidden = true;
        status.textContent = "Loading locations…";
        hierarchy = await boardRequest("/api/masjidboard/hierarchy");
        if (!countries().length) {
            if (!clockChecked) return prepareClock();
            status.textContent = "Downloading the location list…";
            await boardRequest("/api/masjidboard/hierarchy/refresh", {method: "POST"});
            hierarchy = await boardRequest("/api/masjidboard/hierarchy");
        }
        if (!selectedCountry()) populateCountries();
		if (!countries().length) throw new Error("no locations available");
		status.textContent = "Select the location nearest to your masjid.";
		retryLocationsButton.disabled = false;
    }

    async function attemptHierarchyLoad() {
		try {
			await loadHierarchy();
		} catch (_) {
			document.getElementById("locationStatus").textContent =
				"MasjidBoard is temporarily unavailable. Try again, or finish setup without Board for now.";
            locationRecovery.hidden = false;
            retryLocationsButton.disabled = false;
		}
	}

	async function setBoardSetupDeferred(deferred) {
		await jsonRequest("/api/setup/board", {
			method: "PUT",
			headers: {"Content-Type": "application/json"},
			body: JSON.stringify({deferred})
		});
	}

    const skipEmptyBoard = document.getElementById("skipEmptyBoard");

    async function deferBoardSetup() {
        deferBoardSetupButton.disabled = skipEmptyBoard.disabled = true;
        try {
            await setBoardSetupDeferred(true);
            selectedMasjid = null;
            await offerAudio();
        } catch (_) {
            document.getElementById(masjidStep.hidden ? "locationStatus" : "masjidStatus").textContent =
                "Could not save this choice. Try again.";
            deferBoardSetupButton.disabled = skipEmptyBoard.disabled = false;
        }
    }

    function showLocationStep() {
        document.body.classList.remove("masjid-step-open");
        networkStep.hidden = true;
        passwordStep.hidden = true;
        successStep.hidden = true;
        masjidStep.hidden = true;
        locationStep.hidden = false;
		void attemptHierarchyLoad();
    }

    function locationValue() {
        return {country: selectedCountryName, region: selectedRegion()?.name || "", city: selectedCityName};
    }

    function renderMasjids(records) {
        masjidList.replaceChildren();
        selectedMasjid = null;
        finishSetupButton.disabled = true;
        finishSetupButton.hidden = !records.length;
        skipEmptyBoard.hidden = Boolean(records.length);
        records.forEach((record) => {
            const label = document.createElement("label");
            label.className = "masjid-option";
            const radio = document.createElement("input");
            radio.type = "radio";
            radio.name = "masjid";
            radio.value = record.id;
            const details = document.createElement("span");
            const name = document.createElement("strong");
            name.textContent = record.name;
            const location = document.createElement("small");
            location.textContent = [record.city, record.region, record.country].filter(Boolean).join(" · ");
            details.append(name, location);
            label.append(radio, details);
            label.addEventListener("click", () => {
                selectedMasjid = record;
                masjidList.querySelectorAll(".masjid-option").forEach((item) => item.classList.toggle("selected", item === label));
                finishSetupButton.disabled = false;
            });
            masjidList.append(label);
        });
    }

    async function findMasjids() {
        const location = locationValue();
        if (!location.country || !location.city || !selectedTimezone) return;
        locationRecovery.hidden = true;
        findMasjidsButton.disabled = true;
        findMasjidsButton.textContent = "Finding masjids…";
        const fields = [countryButton, regionButton, cityButton, timezoneButton];
        fields.forEach(field => { field.disabled = true; });
        document.getElementById("locationStatus").textContent = "Saving your location and retrieving MasjidBoards…";
        try {
            await jsonRequest("/api/setup/timezone", {
                method: "PUT",
                headers: {"Content-Type": "application/json"},
                body: JSON.stringify({name: selectedTimezone})
            });
            await jsonRequest("/api/masjidboard/scope", {
                method: "PUT",
                headers: {"Content-Type": "application/json"},
                body: JSON.stringify({locations: [location]})
            });
            await boardRequest("/api/masjidboard/catalogue/refresh", {method: "POST"});
            const catalogue = await boardRequest("/api/masjidboard/catalogue?status=active");
            const records = Array.isArray(catalogue?.records) ? catalogue.records : [];
            locationStep.hidden = true;
            masjidStep.hidden = false;
            document.body.classList.add("masjid-step-open");
            document.getElementById("masjidLocation").textContent = [location.city, location.region, location.country].filter(Boolean).join(", ");
            document.getElementById("masjidStatus").textContent = records.length
                ? `${records.length} MasjidBoard${records.length === 1 ? "" : "s"} found`
                : "No MasjidBoards found. Change location or set up Board later.";
            renderMasjids(records);
        } catch (error) {
            document.getElementById("locationStatus").textContent =
                "MasjidBoard is temporarily unavailable. Try again, or finish setup without Board for now.";
            locationRecovery.hidden = false;
        } finally {
            updateFindMasjidsButton();
            findMasjidsButton.textContent = "Find masjids";
            fields.forEach(field => { field.disabled = false; });
        }
    }

    const audioStep = document.getElementById("audioStep");
    const audioList = document.getElementById("audioList");
    const audioSearch = document.getElementById("audioSearch");
    const audioStatus = document.getElementById("audioStatus");
    const clearAudio = document.getElementById("clearAudio");
    const retryAudio = document.getElementById("retryAudio");
    const skipAudio = document.getElementById("skipAudio");
    const saveAudio = document.getElementById("saveAudio");
    let audioStreams = [];
    let selectedAudio = null;
    let savedAudio = null;

    function showReady() {
        setKeyboardOpen(false);
        document.body.classList.remove("masjid-step-open");
        audioStep.hidden = true;
        locationStep.hidden = masjidStep.hidden = true;
        successStep.hidden = false;
        document.getElementById("successHeading").textContent = "MasjidFrame is ready";
        document.getElementById("successNetwork").textContent = selectedMasjid
            ? "MasjidBoard: " + selectedMasjid.name : "MasjidBoard setup deferred";
        const summary = document.getElementById("successAudio");
        summary.hidden = !savedAudio;
        if (savedAudio) summary.textContent = "Masjid audio: " + savedAudio.name;
        document.getElementById("continueButton").textContent = "Start MasjidFrame";
        continueAction = () => window.location.replace(boardURL);
        void loadDeviceAccess();
    }

    function normaliseAudio(text) {
        return (text || "").normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase()
            .replace(/['’‘]/g, "").replace(/[^\p{L}\p{N}]+/gu, " ").trim();
    }

    function rankAudioStreams(streams, board) {
        const name = normaliseAudio(board?.name);
        const city = normaliseAudio(board?.city);
        const words = name.split(" ").filter(word => word && !["masjid", "musjid", "mosque", "al"].includes(word));
        return streams.map(stream => {
            const title = normaliseAudio(stream.name);
            const search = title + " " + normaliseAudio(stream.location);
            const titleWords = title.split(" ");
            const match = words.length > 0 && words.every(word => titleWords.includes(word));
            const local = city && (" " + search + " ").includes(" " + city + " ");
            const rank = (match ? 4 : 0) + (local ? 2 : 0) + (name && title === name ? 1 : 0);
            return {stream, search, rank, match};
        }).sort((a, b) => b.rank - a.rank || a.stream.name.localeCompare(b.stream.name));
    }

    function renderAudioStreams() {
        selectedAudio = null;
        saveAudio.disabled = true;
        const terms = normaliseAudio(audioSearch.value).split(" ");
        const matches = audioStreams.filter(item => terms.every(term => item.search.includes(term)));
        audioList.replaceChildren();
        audioList.scrollTop = 0;
        audioStatus.textContent = !matches.length ? "No matches. Try another name or town."
            : !audioSearch.value && matches[0].match ? "Possible matches first. Check the location before selecting."
            : matches.length === 1 ? "1 stream found" : matches.length + " streams found";
        // Limit the number of elements created per keystroke on the Pi.
        let offset = 0;
        function appendPage() {
            for (const {stream} of matches.slice(offset, offset + 20)) {
                const button = document.createElement("button");
                button.type = "button";
                button.className = "masjid-option";
                button.setAttribute("aria-pressed", "false");
                const details = document.createElement("span");
                const title = document.createElement("strong");
                title.textContent = stream.name;
                details.append(title);
                if (stream.location) {
                    const location = document.createElement("small");
                    location.textContent = stream.location;
                    details.append(location);
                }
                button.append(details);
                button.addEventListener("click", () => {
                    if (audioList.inert) return;
                    setKeyboardOpen(false);
                    selectedAudio = stream;
                    for (const option of audioList.querySelectorAll(".masjid-option")) {
                        option.classList.toggle("selected", option === button);
                        option.setAttribute("aria-pressed", String(option === button));
                    }
                    saveAudio.disabled = false;
                    audioStatus.textContent = "Selected: " + stream.name;
                });
                audioList.append(button);
            }
            offset += 20;
            if (offset < matches.length) {
                const more = document.createElement("button");
                more.type = "button";
                more.className = "secondary-button";
                more.textContent = "Show more";
                more.addEventListener("click", () => { more.remove(); appendPage(); });
                audioList.append(more);
            }
        }
        appendPage();
    }

    async function loadAudioStreams() {
        retryAudio.hidden = true;
        audioStatus.textContent = "Loading LiveMasjid streams…";
        audioSearch.disabled = clearAudio.disabled = true;
        try {
            const streams = await jsonRequest("/api/streams?kind=masjid");
            if (!streams?.length) throw new Error("Empty catalogue");
            audioStreams = rankAudioStreams(streams, selectedMasjid);
            audioSearch.disabled = clearAudio.disabled = false;
            renderAudioStreams();
        } catch (_) {
            audioStatus.textContent = "LiveMasjid streams are unavailable. Try again or set up audio later.";
            retryAudio.hidden = false;
        }
    }

    async function offerAudio() {
        try {
            const components = await jsonRequest("/api/components");
            if (!components?.listen) return showReady();
            const current = await jsonRequest("/api/listen/status");
            if (current?.masjid_id) {
                savedAudio = {name:current.masjid_name || current.masjid_id};
                return showReady();
            }
        } catch (_) {
            // Allow retry or skip even if Listen status is temporarily unavailable.
        }
        locationStep.hidden = masjidStep.hidden = true;
        document.body.classList.add("masjid-step-open");
        audioStep.hidden = false;
        await loadAudioStreams();
    }

    async function saveAndListen() {
        if (!selectedAudio || saveAudio.disabled) return;
        setKeyboardOpen(false);
        const choice = selectedAudio;
        saveAudio.disabled = skipAudio.disabled = audioSearch.disabled = clearAudio.disabled = true;
        audioList.inert = true;
        audioStatus.textContent = "Saving masjid audio…";
        const jsonBody = (method, body) => ({method, headers:{"Content-Type":"application/json"}, body:JSON.stringify(body)});
        try {
            const status = await jsonRequest("/api/listen/selection", jsonBody("PUT", {masjid_id:choice.id}));
            savedAudio = choice;
            let favouriteSaved = true;
            try {
                await jsonRequest("/api/favourites", jsonBody("POST", {id:choice.id}));
            } catch (_) {
                favouriteSaved = false;
            }
            if (status.masjid_enabled === false) await jsonRequest("/api/listen/power", jsonBody("PUT", {module:"masjid", enabled:true}));
            if (!status.listening) await jsonRequest("/api/listen/start", {method:"POST"});
            if (!favouriteSaved) {
                audioStatus.textContent = "Stream saved. Could not add to favourites. Retry or continue.";
                skipAudio.textContent = "Continue";
                return;
            }
            showReady();
        } catch (_) {
            audioStatus.textContent = savedAudio === choice
                ? "Stream saved. Could not start Listen. Retry or start it later from the Board."
                : "Could not save this stream. Try again or choose another.";
            if (savedAudio) skipAudio.textContent = "Continue";
        } finally {
            audioList.inert = false;
            saveAudio.disabled = skipAudio.disabled = audioSearch.disabled = clearAudio.disabled = false;
        }
    }

    audioSearch.addEventListener("click", () => {
        activeKeyboardInput = audioSearch;
        shifted = symbols = false;
        setKeyboardOpen(true);
    });
    clearAudio.addEventListener("click", () => {
        audioSearch.value = "";
        renderAudioStreams();
    });
    retryAudio.addEventListener("click", loadAudioStreams);
    skipAudio.addEventListener("click", showReady);
    saveAudio.addEventListener("click", saveAndListen);

    async function finishSetup() {
        if (!selectedMasjid) return;
        finishSetupButton.disabled = true;
        finishSetupButton.textContent = "Setting up MasjidFrame…";
        document.getElementById("masjidStatus").textContent = "Downloading the first timetable…";
        try {
            await jsonRequest("/api/masjidboard/selection", {
                method: "PUT",
                headers: {"Content-Type": "application/json"},
                body: JSON.stringify({catalogue_ids: [selectedMasjid.id]})
            });
			await setBoardSetupDeferred(false);
            await offerAudio();
        } catch (error) {
            document.getElementById("masjidStatus").textContent = `Could not save this masjid: ${error.message}`;
            finishSetupButton.disabled = false;
            finishSetupButton.textContent = "Use selected masjid";
        }
    }

    keyboardRows.addEventListener("click", (event) => {
        const key = event.target.closest("[data-key]");
        if (!key) return;
        const before = activeKeyboardInput.value;
        pressKey(key.dataset.key);
        if (activeKeyboardInput === audioSearch && audioSearch.value !== before) renderAudioStreams();
    });
    ssid.addEventListener("click", () => {
        activeKeyboardInput = ssid;
        setKeyboardOpen(true);
    });
    password.addEventListener("click", () => {
        activeKeyboardInput = password;
        setKeyboardOpen(true);
    });
    connectButton.addEventListener("click", connect);
    document.getElementById("addHiddenNetwork").addEventListener("click", addHiddenNetwork);
    document.getElementById("refreshNetworks").addEventListener("click", scanNetworks);
    document.getElementById("backToNetworks").addEventListener("click", () => {
        password.value = "";
        ssid.value = "";
        setKeyboardOpen(false);
        passwordStep.hidden = true;
        networkStep.hidden = false;
    });
    document.getElementById("hiddenSecurity").addEventListener("click", (event) => {
        const secured = event.currentTarget.getAttribute("aria-pressed") !== "true";
        event.currentTarget.setAttribute("aria-pressed", String(secured));
        event.currentTarget.textContent = secured ? "Password protected" : "Open network";
        passwordFields.hidden = !secured;
        currentNetwork.security = secured ? "WPA2" : "Open";
        activeKeyboardInput = ssid;
    });
    document.getElementById("togglePassword").addEventListener("click", (event) => {
        const showing = password.type === "text";
        password.type = showing ? "password" : "text";
        event.currentTarget.textContent = showing ? "Show" : "Hide";
        event.currentTarget.setAttribute("aria-pressed", String(!showing));
    });
    countryButton.addEventListener("click", () => openPicker(
        "Choose country",
        countries().map((country) => ({label: country.name, value: country.name})),
        selectedCountryName,
        (item) => {
            selectedCountryName = item.value;
            countryButton.textContent = item.label;
            populateRegions();
            loadTimezones();
        }
    ));
    regionButton.addEventListener("click", () => openPicker(
        "Choose province or region",
        (selectedCountry()?.regions || []).map((region, index) => ({label: region.name || "Other areas", value: index})),
        selectedRegionIndex,
        (item) => {
            selectedRegionIndex = item.value;
            regionButton.textContent = item.label;
            populateCities();
        }
    ));
    cityButton.addEventListener("click", () => openPicker(
        "Choose town or city",
        (selectedRegion()?.cities || []).map((city) => ({label: city.name, value: city.name})),
        selectedCityName,
        (item) => {
            selectedCityName = item.value;
            cityButton.textContent = item.label;
            updateFindMasjidsButton();
        }
    ));
    timezoneButton.addEventListener("click", () => openPicker(
        "Choose time zone",
        timezoneOptions.map((zone) => ({
            label: timezoneLabel(zone),
            value: zone.name
        })),
        selectedTimezone,
        (item) => {
            selectedTimezone = item.value;
            timezoneButton.textContent = item.label;
            updateFindMasjidsButton();
        }
    ));
    document.getElementById("closePicker").addEventListener("click", closePicker);
    findMasjidsButton.addEventListener("click", findMasjids);
	retryLocationsButton.addEventListener("click", () => countries().length && selectedCityName ? findMasjids() : attemptHierarchyLoad());
	deferBoardSetupButton.addEventListener("click", () => void deferBoardSetup());
    skipEmptyBoard.addEventListener("click", deferBoardSetup);
    finishSetupButton.addEventListener("click", finishSetup);
    document.getElementById("backToLocation").addEventListener("click", showLocationStep);
    document.getElementById("continueButton").addEventListener("click", () => continueAction());

    void loadBoardTheme();

    const setupParams = new URLSearchParams(window.location.search);
    if (setupParams.get("return") === "board") {
        const returnToBoard = document.getElementById("returnToBoard");
        returnToBoard.href = boardURL;
        returnToBoard.hidden = false;
        document.getElementById("networkHeading").textContent = "Change Wi-Fi network";
    }
    const requestedStep = setupParams.get("step");
	if (requestedStep === "location") {
		if (setupParams.get("resume") === "1") {
			void setBoardSetupDeferred(false).finally(showLocationStep);
		} else showLocationStep();
	}
    else scanNetworks();
})();
