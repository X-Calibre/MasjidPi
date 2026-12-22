"use strict";
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");

function element() {
    return {
        dataset:{}, children:[], events:{}, classes:new Set(),
        get classList() { return {toggle:(name,on) => on ? this.classes.add(name) : this.classes.delete(name)}; },
        append(...nodes) { this.children.push(...nodes); },
        replaceChildren() { this.children = []; },
        closest() { return this; },
        setAttribute(key,value) { this[key] = value; },
        querySelectorAll() { return []; },
        addEventListener(name,handler) { this.events[name] = handler; }
    };
}

async function test() {
    const nodes = {};
    const get = id => nodes[id] ||= element();
    let poll, selected = "usb", fail = false;
    let devices = [{name:"usb",description:"MasjidFrame Built-In Audio"},
        {name:"jack",description:"External Stereo Output"}, {name:"missing",unavailable:true}];
    const posts = [];
    async function fetch(url, options) {
        let result = {};
        if (url === "/api/player/volume?devices=1") result = devices;
        if (url === "/api/listen/status") result = {audio_device:selected, master_volume_supported:selected === "usb"};
        if (url.includes("/streams")) result = [];
        if (options.method === "POST") {
            assert.equal(url, "/api/player/volume");
            const body = JSON.parse(options.body);
            posts.push(body);
            if (fail) return {ok:false, json:async () => ({error:"Device disconnected"})};
            selected = body.audio_device;
        }
        return {ok:true, json:async () => result};
    }
    const document = {...element(), body:element(), getElementById:get, createElement:element};
    const window = {location:{search:"?profile=appliance-720"},dispatchEvent(){},clearTimeout(){},
        setTimeout(fn,ms) { if (ms === 1000) poll = fn; }};
    vm.runInNewContext(fs.readFileSync(path.join(__dirname,"../frontend/masjidboard-touch-controls.js"),"utf8"),
        {document,window,fetch,URLSearchParams,CustomEvent:class {}});
    const flush = () => new Promise(resolve => setImmediate(resolve));
    const state = get("applianceState");
    state.events.pointerdown({clientX:100, clientY:5});
    state.events.pointerup({clientX:100, clientY:150});
    await flush();
    const choices = get("audioOutputChoices");
    assert.equal(choices.children.length, 2);
    assert.equal(choices.children[0]["aria-pressed"], "true");
    const click = index => choices.events.click({target:choices.children[index]});
    click(0);
    click(1);
    click(1);
    await flush();
    assert.deepEqual(posts, [{audio_device:"jack"}]);
    assert.equal(choices.children[1]["aria-pressed"], "true");
    assert.equal(get("applianceMasterVolume").disabled, true);
    selected = "usb";
    await poll();
    assert.equal(choices.children[0]["aria-pressed"], "true");
    assert.equal(get("applianceMasterVolume").disabled, false);
    fail = true;
    click(1);
    await flush();
    assert.match(get("audioOutputMessage").textContent,/Could not save/);
    assert.equal(choices.children[0]["aria-pressed"], "true");
    devices = [];
    await get("refreshAudioOutputs").events.click();
    assert.match(get("audioOutputMessage").textContent,/No audio outputs/);
    assert.equal(choices.children.length,0);
}
test().then(() => console.log("Touchscreen audio output tests passed"));
