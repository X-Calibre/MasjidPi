"use strict";

const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const root = path.resolve(__dirname, "..");
const script = fs.readFileSync(path.join(root, "frontend/update-status.js"), "utf8");

function element() {
    const classes = new Set();
    return {
        classList: {
            add: name => classes.add(name),
            remove: name => classes.delete(name),
            toggle: (name, force) => force ? classes.add(name) : classes.delete(name),
            contains: name => classes.has(name)
        },
        removeAttribute() {},
        addEventListener() {},
        textContent: "",
        disabled: false
    };
}

async function render(state) {
    const nodes = new Map();
    const widget = {
        querySelector(selector) {
            if (!nodes.has(selector)) nodes.set(selector, element());
            return nodes.get(selector);
        }
    };
    vm.runInNewContext(script, {
        document: {querySelectorAll: () => [widget]},
        fetch: async () => ({ok: true, json: async () => state}),
        clearTimeout: () => {},
        setTimeout: () => 1
    });
    await new Promise(resolve => setImmediate(resolve));
    return selector => widget.querySelector(selector);
}

async function main() {
    const release = {
        version: "v1.7.3",
        published_at: "2026-12-29T10:00:00Z",
        page_url: "https://example.test/release"
    };
    const state = {
        schema_version: 1,
        current_version: "v1.7.2",
        available_release: release,
        download: {status: "verified"}
    };
    const reason = "Standalone in-app updates are not yet supported.";
    let get = await render({...state, platform: {kind: "standalone", supported: false, reason}});
    assert.equal(get("[data-update-state]").textContent, "In-app updates unavailable");
    assert.equal(get("[data-update-error-summary]").textContent, reason);
    assert.equal(get("[data-update-available]").textContent, "Not supported");
    assert.equal(get("[data-update-check]").disabled, true);
    assert.equal(get("[data-update-actions]").classList.contains("hidden"), true);
    assert.equal(get("[data-update-install]").classList.contains("hidden"), true);
    assert.equal(get("[data-update-link]").classList.contains("hidden"), true);

    get = await render({...state, platform: {kind: "appliance_ab", supported: true}});
    assert.equal(get("[data-update-state]").textContent, "v1.7.3 is available");
    assert.equal(get("[data-update-check]").disabled, false);
    assert.equal(get("[data-update-install]").classList.contains("hidden"), true);
    get = await render({...state, approved_at: "2026-12-29T10:30:00Z", platform: {kind: "appliance_ab", supported: true}});
    assert.equal(get("[data-update-install]").classList.contains("hidden"), false);
    assert.equal(get("[data-update-error-summary]").textContent, "");
    console.log("Update platform UI tests passed");
}

main().catch(error => {
    console.error(error);
    process.exitCode = 1;
});
