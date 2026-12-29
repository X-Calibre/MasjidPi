(() => {
    "use strict";

    const widgets = [...document.querySelectorAll("[data-update-widget]")];
    if (widgets.length === 0) return;

    const formatDate = value => {
        if (!value) return "Not yet";
        const date = new Date(value);
        if (Number.isNaN(date.getTime())) return value;
        return new Intl.DateTimeFormat("en-ZA", {
            day: "numeric",
            month: "long",
            year: "numeric",
            hour: "2-digit",
            minute: "2-digit"
        }).format(date);
    };

    const formatDateOnly = value => {
        if (!value) return "Not scheduled";
        const date = new Date(value);
        if (Number.isNaN(date.getTime())) return value;
        return new Intl.DateTimeFormat("en-ZA", {
            day: "numeric",
            month: "long",
            year: "numeric"
        }).format(date);
    };

    function setText(widget, selector, value) {
        const element = widget.querySelector(selector);
        if (element) element.textContent = value;
    }

    function showError(widget, summary, technical = "") {
        const message = widget.querySelector("[data-update-error-summary]");
        const details = widget.querySelector("[data-update-error-details]");
        const output = widget.querySelector("[data-update-error]");
        if (message) {
            message.textContent = summary;
            message.classList.toggle("hidden", !summary);
        }
        if (output) output.textContent = technical;
        details?.classList.toggle("hidden", !technical);
        if (!technical && details) details.open = false;
    }

    function stateError(state) {
        if (state?.platform?.supported === false) {
            return {
                summary: state.platform.reason || "Updates are unavailable on this installation.",
                technical: ""
            };
        }
        const request = state?.immediate_install;
        if (request?.status === "preparing") return {summary: "", technical: ""};
        if (request?.status === "blocked") {
            return {
                summary: `Installation did not start: ${request.last_error || "safety checks did not pass"}. Try Install Now again when safe.`,
                technical: ""
            };
        }
        if (request?.status === "failed") {
            return {
                summary: "The immediate update download or verification failed. Try Install Now again, or wait for the scheduled retry.",
                technical: request.last_error || ""
            };
        }
        const installation = state?.installation;
        const download = state?.download;
        if (installation?.reboot_error) {
            return {
                summary: "The restart could not be requested. Try Restart now again when safe.",
                technical: installation.reboot_error
            };
        }
        if (installation?.last_error) {
            const standalone = state?.platform?.kind === "standalone";
            return {
                summary: standalone
                    ? "The standalone update did not complete. OS packages may have changed; review the diagnostics before retrying."
                    : "The update could not be installed. The current system remains safe; try again when convenient.",
                technical: installation.last_error
            };
        }
        if (download?.last_error) {
            return {
                summary: "The update could not be downloaded or verified. It will be retried.",
                technical: download.last_error
            };
        }
        if (state?.last_check_error) {
            return {
                summary: "MasjidFrame could not check for updates. It will try again automatically.",
                technical: state.last_check_error
            };
        }
        return {summary: "", technical: ""};
    }

    function touchSummary(state, release, installation) {
        const runningTarget = installation?.version &&
            ["probation", "installed"].includes(installation.status);
        const releaseInstalled = installation?.status === "installed" &&
            installation.version === release?.version;
        const availableVersion = release && !releaseInstalled
            ? release.version
            : "None";
        const installationDate = release && !releaseInstalled
            ? installation?.staged_at || installation?.started_at ||
                state?.approved_at || state?.approval_deadline
            : null;

        return {
            installedVersion: runningTarget
                ? installation.version
                : state?.current_version || "Unknown",
            availableVersion,
            installationDate: formatDateOnly(installationDate)
        };
    }

    function approved(state) {
        const deadline = new Date(state?.approval_deadline || "").getTime();
        return Boolean(state?.approved_at) || (Number.isFinite(deadline) && Date.now() >= deadline);
    }

    function installing(state) {
        return ["installing", "reboot_pending", "probation"].includes(state?.installation?.status);
    }

    function standaloneRestartReady(state) {
        return state?.platform?.kind === "standalone" && state?.platform?.supported === true &&
            state?.installation?.status === "reboot_pending" &&
            state?.installation?.standalone?.reboot_required === true;
    }

    function restartRequested(state) {
        const requestedAt = new Date(state?.installation?.reboot_requested_at || "").getTime();
        const elapsed = Date.now() - requestedAt;
        return Number.isFinite(requestedAt) && elapsed >= 0 && elapsed < 120000;
    }

    function preparingImmediate(state) {
        return state?.immediate_install?.status === "preparing";
    }

    function shouldPoll(state) {
        return state?.platform?.supported !== false &&
            (preparingImmediate(state) || installing(state) || state?.download?.status === "downloading");
    }

    function render(widget, state) {
        widget.updateState = state;
        const unsupported = state?.platform?.supported === false;
        const release = unsupported ? null : state?.available_release || null;
        const download = unsupported ? null : state?.download || null;
        const installation = unsupported ? null : state?.installation || null;
        const preparing = !unsupported && preparingImmediate(state);
        const activeInstall = !unsupported && installing(state);
        const status = widget.querySelector("[data-update-state]");
        const link = widget.querySelector("[data-update-link]");
        const actions = widget.querySelector("[data-update-actions]");
        const summary = touchSummary(state, release, installation);

        setText(widget, "[data-update-current]", state?.current_version || "Unknown");
        setText(widget, "[data-update-installed-version]", summary.installedVersion);
        setText(widget, "[data-update-available]", unsupported ? "Not supported" : summary.availableVersion);
        setText(widget, "[data-update-install-date]", summary.installationDate);
        setText(widget, "[data-update-last-checked]", formatDate(state?.last_checked_at));
        setText(widget, "[data-update-deadline]", release ? formatDate(state?.approval_deadline) : "Not applicable");
        let downloadText = "Not started";
        if (download?.status === "downloading") downloadText = "Downloading…";
        if (download?.status === "failed") downloadText = "Download failed; retry pending";
        if (download?.status === "verified") downloadText = "Downloaded and verified";
        setText(widget, "[data-update-download]", release ? downloadText : "Not applicable");
        let installationText = "Not started";
        if (installation?.status === "installing") {
            installationText = ({
                verifying: "Re-verifying application package…",
                updating_os: "Updating operating-system packages…",
                updating_application: "Updating and validating MasjidFrame…"
            })[installation?.standalone?.phase] || "Installing…";
        }
        if (installation?.status === "reboot_pending") installationText = state?.platform?.kind === "standalone"
            ? restartRequested(state) ? "Restart requested…" : "Restart required to finish OS updates"
            : "Restart pending";
        if (installation?.status === "probation") installationText = state?.platform?.kind === "standalone"
            ? "Checking services after restart…"
            : "Health probation in progress";
        if (installation?.status === "installed") installationText = "Installed and confirmed";
        if (installation?.status === "rolled_back") installationText = "Rolled back safely";
        if (installation?.status === "failed") installationText = "Installation failed";
        if (preparing && !activeInstall) installationText = "Waiting for verification";
        setText(widget, "[data-update-installation]", release ? installationText : "Not applicable");
        const progress = widget.querySelector("[data-update-progress]");
        if (progress) {
            progress.textContent = activeInstall ? installationText : preparing
                ? "Downloading and verifying update… Audio continues until installation begins."
                : download?.status === "downloading" ? "Downloading update…" : "";
            progress.classList.toggle("hidden", !progress.textContent);
        }

        if (release) {
            if (status) {
                if (activeInstall) {
                    status.textContent = installationText;
                } else if (preparing) {
                    status.textContent = "Preparing approved update for immediate installation…";
                } else if (approved(state)) {
                    status.textContent = `${release.version} is approved`;
                } else if (state.postponed_until) {
                    status.textContent = `${release.version} postponed until ${formatDate(state.postponed_until)}`;
                } else {
                    status.textContent = `${release.version} is available`;
                }
                status.className = "update-state update-state-available";
            }
            setText(widget, "[data-update-published]", formatDate(release.published_at));
            if (link) {
                link.href = release.page_url;
                link.classList.remove("hidden");
            }
            actions?.classList.remove("hidden");
            const approve = widget.querySelector("[data-update-approve]");
            const complete = installation?.status === "installed";
            if (approve) approve.disabled = approved(state) || preparing || activeInstall || complete || Boolean(widget.updateActionPending);
            const postpone = widget.querySelector("[data-update-postpone]");
            if (postpone) postpone.disabled = activeInstall || complete || Boolean(widget.updateActionPending);
            const install = widget.querySelector("[data-update-install]");
            if (install) {
                const restart = standaloneRestartReady(state);
                const alreadyRunning = state?.platform?.kind === "standalone" && state?.current_version === release.version;
                const available = approved(state) && !activeInstall && !complete && !alreadyRunning;
                install.classList.toggle("hidden", !available && !restart);
                install.disabled = (restart ? restartRequested(state) : preparing || activeInstall || !available) ||
                    Boolean(widget.updateActionPending);
                install.textContent = restart ? restartRequested(state) ? "Restarting…" : "Restart now"
                    : preparing ? "Preparing…" : "Install now";
            }
        } else {
            if (status) {
                status.textContent = unsupported ? "In-app updates unavailable" : "No stable update available";
                status.className = unsupported ? "update-state update-state-error" : "update-state update-state-current";
            }
            setText(widget, "[data-update-published]", "Not applicable");
            if (link) {
                link.removeAttribute("href");
                link.classList.add("hidden");
            }
            actions?.classList.add("hidden");
            widget.querySelector("[data-update-install]")?.classList.add("hidden");
        }

        const check = widget.querySelector("[data-update-check]");
        if (check) check.disabled = unsupported || preparing || activeInstall || Boolean(widget.updateActionPending);
        const failure = stateError(state);
        showError(widget, failure.summary, failure.technical);
    }

    function renderFailure(widget, message) {
        const status = widget.querySelector("[data-update-state]");
        if (status) {
            status.textContent = "Update status unavailable";
            status.className = "update-state update-state-error";
        }
        setText(widget, "[data-update-available]", "Unavailable");
        setText(widget, "[data-update-install-date]", "Unavailable");
        showError(
            widget,
            "Update status could not be loaded. Please try again.",
            message
        );
    }

    async function requestState(method) {
        const response = await fetch(
            method === "POST" ? "/api/update/check" : "/api/update/status",
            {method}
        );
        let state = null;
        try { state = await response.json(); } catch (_) {}
        if (!response.ok && !state?.schema_version) {
            throw new Error(state?.error || `Request failed (${response.status})`);
        }
        return {state, ok: response.ok};
    }

    async function requestDecision(path, body) {
        const response = await fetch(path, {
            method: "POST",
            headers: body ? {"Content-Type": "application/json"} : undefined,
            body: body ? JSON.stringify(body) : undefined
        });
        const payload = await response.json();
        if (!response.ok) throw new Error(payload?.error || `Request failed (${response.status})`);
        return payload;
    }

    async function decide(widget, action) {
        if (widget.updateActionPending) return;
        widget.updateActionPending = true;
        stopPolling(widget);
        render(widget, widget.updateState);
        try {
            const sevenDays = Date.now() + 7 * 24 * 60 * 60 * 1000;
            const deadline = new Date(widget.updateState?.approval_deadline || sevenDays).getTime();
            const state = action === "approve"
                ? await requestDecision("/api/update/approve")
                : await requestDecision("/api/update/postpone", {
                    until: new Date(Math.min(sevenDays, deadline)).toISOString()
                });
            widget.updateActionPending = false;
            render(widget, state);
            pollInstallation(widget);
        } catch (error) {
            widget.updateActionPending = false;
            render(widget, widget.updateState);
            showError(widget, error.message);
            pollInstallation(widget);
        }
    }

    function stopPolling(widget) {
        clearTimeout(widget.updatePollTimer);
        widget.updatePollGeneration = (widget.updatePollGeneration || 0) + 1;
    }

    function pollInstallation(widget) {
        stopPolling(widget);
        if (!shouldPoll(widget.updateState)) return;
        const generation = widget.updatePollGeneration;
        const poll = async () => {
            try {
                const result = await requestState("GET");
                if (generation !== widget.updatePollGeneration) return;
                render(widget, result.state);
                if (shouldPoll(result.state)) {
                    widget.updatePollTimer = setTimeout(poll, 2000);
                }
            } catch (_) {
                if (generation !== widget.updatePollGeneration) return;
                // The appliance can be temporarily unreachable while rebooting.
                widget.updatePollTimer = setTimeout(poll, 3000);
            }
        };
        widget.updatePollTimer = setTimeout(poll, 1000);
    }

    async function installNow(widget) {
        const button = widget.querySelector("[data-update-install]");
        if (button?.disabled || widget.updateActionPending) return;
        const restart = standaloneRestartReady(widget.updateState);
        const verified = widget.updateState?.download?.status === "verified";
        const standalone = widget.updateState?.platform?.kind === "standalone";
        const confirmed = window.confirm(restart
            ? "Restart now to finish the operating-system update? Active audio will stop; the device will reconnect after restarting."
            : standalone
            ? "Install this approved update now? Operating-system packages and MasjidFrame will be updated. Audio and network access may be interrupted. A restart may be required."
            : verified
            ? "Install this verified update now? MasjidFrame may stop active audio and will restart automatically."
            : "Download and verify this approved update, then install as soon as it is safe? Audio continues during the download. When installation begins, audio may stop and MasjidFrame will restart automatically.");
        if (!confirmed) return;
        widget.updateActionPending = true;
        stopPolling(widget);
        button.disabled = true;
        button.textContent = restart ? "Restarting…" : "Preparing…";
        try {
            const state = await requestDecision(restart ? "/api/update/restart" : "/api/update/install", {
                interrupt_playback: true
            });
            widget.updateActionPending = false;
            render(widget, state);
            pollInstallation(widget);
        } catch (error) {
            widget.updateActionPending = false;
            render(widget, widget.updateState);
            showError(widget, error.message);
            pollInstallation(widget);
        }
    }

    async function refresh(widget, checkNow = false) {
        if (widget.updateActionPending) return;
        stopPolling(widget);
        const button = widget.querySelector("[data-update-check]");
        if (button) {
            button.disabled = true;
            button.textContent = checkNow ? "Checking…" : "Loading…";
        }
        try {
            const result = await requestState(checkNow ? "POST" : "GET");
            render(widget, result.state);
            pollInstallation(widget);
        } catch (error) {
            renderFailure(widget, error.message);
        } finally {
            if (button) {
                button.disabled = widget.updateState?.platform?.supported === false ||
                    preparingImmediate(widget.updateState) || installing(widget.updateState);
                button.textContent = "Check now";
            }
        }
    }

    for (const widget of widgets) {
        widget.querySelector("[data-update-check]")?.addEventListener("click", () => refresh(widget, true));
        widget.querySelector("[data-update-approve]")?.addEventListener("click", () => decide(widget, "approve"));
        widget.querySelector("[data-update-postpone]")?.addEventListener("click", () => decide(widget, "postpone"));
        widget.querySelector("[data-update-install]")?.addEventListener("click", () => installNow(widget));
        refresh(widget);
    }
})();
