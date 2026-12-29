"use strict";

const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const source = fs.readFileSync(path.join(__dirname, "..", "frontend", "update-status.js"), "utf8");
const flush = () => new Promise(resolve => setImmediate(resolve));

async function fixture(initialState) {
    const nodes = new Map();
    const timers = new Map();
    const requests = [];
    const confirmations = [];
    let state = initialState;
    let nextResponse;
    let timerID = 0;
    const widget = {
        querySelector(selector) {
            if (!nodes.has(selector)) {
                const classes = new Set();
                const handlers = {};
                nodes.set(selector, {
                    classList: {
                        add: name => classes.add(name),
                        remove: name => classes.delete(name),
                        toggle: (name, force) => force ? classes.add(name) : classes.delete(name),
                        contains: name => classes.has(name)
                    },
                    addEventListener: (name, handler) => { handlers[name] = handler; },
                    click: () => handlers.click?.(),
                    removeAttribute() {},
                    disabled: false,
                    textContent: ""
                });
            }
            return nodes.get(selector);
        }
    };
    vm.runInNewContext(source, {
        document: {querySelectorAll: () => [widget]},
        window: {confirm: message => { confirmations.push(message); return true; }},
        fetch: async (url, options) => {
            requests.push({url, options});
            if (nextResponse && options.method === "POST") {
                const response = nextResponse;
                nextResponse = null;
                state = response;
            }
            return {ok: true, json: async () => state};
        },
        setTimeout: callback => { timers.set(++timerID, callback); return timerID; },
        clearTimeout: id => timers.delete(id)
    });
    await flush();
    return {
        node: selector => widget.querySelector(selector),
        requestLog: requests,
        confirmations,
        timers,
        respond: response => { nextResponse = response; },
        changeState: response => { state = response; },
        async poll() {
            assert.equal(timers.size, 1);
            const [id, callback] = timers.entries().next().value;
            timers.delete(id);
            await callback();
            await flush();
        }
    };
}

async function main() {
    const base = {
        schema_version: 1,
        current_version: "v1.7.2-image",
        platform: {kind: "appliance_ab", supported: true},
        available_release: {version: "v1.7.3", page_url: "https://example.test/release"}
    };
    const approved = {...base, approved_at: "2026-12-29T10:00:00Z"};
    const queued = {
        ...approved,
        download: {status: "downloading"},
        immediate_install: {version: "v1.7.3", status: "preparing"}
    };
    const installSelector = "[data-update-install]";
    let ui = await fixture(base);
    assert.equal(ui.node(installSelector).classList.contains("hidden"), true);

    ui = await fixture(approved);
    assert.equal(ui.node(installSelector).disabled, false);
    assert.equal(ui.node(installSelector).classList.contains("hidden"), false);
    ui.respond(queued);
    await ui.node(installSelector).click();
    await flush();
    assert.match(ui.confirmations[0], /Download and verify/);
    assert.equal(ui.requestLog.at(-1).url, "/api/update/install");
    assert.equal(JSON.parse(ui.requestLog.at(-1).options.body).interrupt_playback, true);
    assert.equal(ui.node(installSelector).disabled, true);
    assert.match(ui.node("[data-update-progress]").textContent, /Audio continues/);
    assert.equal(ui.node("[data-update-installation]").textContent, "Waiting for verification");
    assert.equal(ui.node("[data-update-postpone]").disabled, false);
    assert.equal(ui.timers.size, 1);
    const requestCount = ui.requestLog.length;
    await ui.node(installSelector).click();
    assert.equal(ui.requestLog.length, requestCount);

    // A newly opened page observes and polls the server-side request.
    ui = await fixture(queued);
    assert.equal(ui.node(installSelector).disabled, true);
    assert.equal(ui.timers.size, 1);
    ui.changeState({
        ...approved,
        download: {status: "verified"},
        immediate_install: {version: "v1.7.3", status: "blocked", last_error: "an Adhan is within 15 minutes"}
    });
    await ui.poll();
    assert.match(ui.node("[data-update-error-summary]").textContent, /Adhan/);
    assert.equal(ui.node(installSelector).disabled, false);
    assert.equal(ui.timers.size, 0);

    ui = await fixture(queued);
    ui.changeState({
        ...approved,
        download: {status: "verified"},
        installation: {version: "v1.7.3", status: "installing"}
    });
    await ui.poll();
    assert.equal(ui.node("[data-update-installation]").textContent, "Installing…");
    assert.equal(ui.timers.size, 1);
    ui.changeState({
        ...approved,
        installation: {version: "v1.7.3", status: "installed"}
    });
    await ui.poll();
    assert.equal(ui.node("[data-update-installation]").textContent, "Installed and confirmed");
    assert.equal(ui.timers.size, 0);

    ui = await fixture({
        ...approved,
        download: {status: "failed"},
        immediate_install: {version: "v1.7.3", status: "failed", last_error: "signature verification failed"}
    });
    assert.equal(ui.node(installSelector).disabled, false);
    assert.match(ui.node("[data-update-error-summary]").textContent, /verification failed/);
    const rebootPending = {
        ...approved,
        current_version: "v1.7.3",
        platform: {kind: "standalone", supported: true},
        installation: {
            version: "v1.7.3", status: "reboot_pending",
            standalone: {reboot_required: true}
        }
    };
    ui = await fixture(rebootPending);
    assert.equal(ui.node(installSelector).classList.contains("hidden"), false);
    assert.equal(ui.node(installSelector).disabled, false);
    assert.equal(ui.node(installSelector).textContent, "Restart now");
    ui.respond({
        ...rebootPending,
        installation: {...rebootPending.installation, reboot_requested_at: new Date().toISOString()}
    });
    await ui.node(installSelector).click();
    await flush();
    assert.match(ui.confirmations[0], /Restart now/);
    assert.equal(ui.requestLog.at(-1).url, "/api/update/restart");
    assert.equal(JSON.parse(ui.requestLog.at(-1).options.body).interrupt_playback, true);
    assert.equal(ui.node(installSelector).disabled, true);
    ui.changeState({...rebootPending, installation: {version: "v1.7.3", status: "probation"}});
    await ui.poll();
    assert.match(ui.node("[data-update-installation]").textContent, /Checking services after restart/);
    ui.changeState({...rebootPending, installation: {version: "v1.7.3", status: "installed"}});
    await ui.poll();
    assert.equal(ui.node(installSelector).classList.contains("hidden"), true);
    console.log("Install Now and Restart Now UI lifecycle tests passed");
}

main().catch(error => {
    console.error(error);
    process.exitCode = 1;
});
