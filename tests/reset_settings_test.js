"use strict";
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const source = name => fs.readFileSync(path.join(__dirname, "../frontend", name), "utf8");

function element() {
    const events = {};
    const classes = new Set();
    return {
        classList: {add: key => classes.add(key), remove: key => classes.delete(key), contains: key => classes.has(key)},
        addEventListener(name, handler) { events[name] = handler; },
        fire(name, data = {}) { return events[name](data); },
        showModal() { this.open = true; }, close() { this.open = false; },
        setAttribute() {}, setPointerCapture() {}, append() {}, closest() {},
        getBoundingClientRect() { return {left: 0, top: 0, right: 100, bottom: 50}; },
    };
}

async function test(touch) {
    const html = source(touch ? "masjidboard.html" : "updates.html");
    assert.match(html, />System</);
    assert.match(html, /data-reset-open>Reset Settings/);
    assert.match(html, /reset-settings\.js/);
    const root = element(), dialog = element(), hold = element(), cancel = element(), open = element();
    root.querySelector = () => open;
    const fields = {"[data-hold]": hold, "[data-cancel]": cancel, "[role=status]": element()};
    dialog.querySelector = name => fields[name];
    const document = {...element(), body: element(), querySelector: () => root, createElement: () => dialog};
    if (touch) document.body.classList.add("appliance-720-layout");
    let timer;
    const actions = [];
    const context = {
        document, window: element(),
        setTimeout(fn, ms) { assert.equal(ms, 5000); timer = fn; return fn; },
        clearTimeout(fn) { if (timer === fn) timer = null; },
        async fetch(url, options) {
            assert.equal(url, "/api/system/reset");
            if (options.method === "POST") actions.push(options.headers["X-MasjidFrame-Reset"]);
            return {ok: true, json: async () => ({supported: true, token: "test-token"})};
        },
    };
    const flush = () => new Promise(resolve => setImmediate(resolve));
    vm.runInNewContext(source("reset-settings.js"), context);
    await flush();
    assert.equal(root.hidden, false);
    open.fire("click");
    assert.equal(dialog.innerHTML.includes("lose its connection"), !touch);
    const event = {pointerId: 1, button: 0, isPrimary: true};
    hold.fire("pointerdown", event);
    hold.fire("pointerup", event);
    await flush();
    assert.ok(!timer);
    for (const name of ["pointerup", "pointercancel", "lostpointercapture", "pointermove", "blur"]) {
        hold.fire("pointerdown", event);
        await flush();
        assert.ok(timer);
        hold.fire(name, {...event, clientX: 101});
        assert.ok(!timer);
        assert.ok(!hold.classList.contains("holding"));
    }
    hold.fire("pointerdown", event);
    await flush();
    cancel.fire("click");
    assert.ok(!timer && !dialog.open);
    open.fire("click");
    hold.fire("pointerdown", event);
    await flush();
    timer();
    await flush();
    assert.deepEqual(actions.filter(a => a !== "begin"), ["test-token"]);
    assert.ok(hold.disabled && cancel.disabled);
}

Promise.all([test(true), test(false)]).then(() => console.log("Reset Settings tests passed"));
