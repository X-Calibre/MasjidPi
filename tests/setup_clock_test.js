"use strict";
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const code = fs.readFileSync(path.join(__dirname, "../frontend/setup.js"), "utf8");
const html = fs.readFileSync(path.join(__dirname, "../frontend/setup.html"), "utf8");
const flush = () => new Promise(resolve => setImmediate(resolve));

function start({sync = 0, failures = 0, cached = false, direct = false, status = 502} = {}) {
    const nodes = {};
    for (const [, id] of html.matchAll(/ id="([^"]+)"/g)) {
        nodes[id] = {hidden:true, addEventListener(event, fn) {this[event] = fn;}};
    }
    const calls = [];
    let now = 0;
    const fetch = async url => {
        calls.push([url,now]);
        let body = {};
        let error = false;
        if (url === "/api/setup/clock") body.synchronized = now >= sync;
        if (url.endsWith("/hierarchy/refresh")) {
            error = failures-- > 0;
            cached = !error;
        }
        if (url.endsWith("/hierarchy") && cached) body.countries = [{name:"South Africa"}];
        return {ok:!error, status:error ? status : 200, json:async()=>body};
    };
    const document = {body:{dataset:{},classList:{add(){},remove(){}}},getElementById:id=>nodes[id]};
    const window = {location:{search:direct ? "?step=location" : ""}};
    const timers = new Map();
    function setTimeout(fn, ms) {
        timers.set(fn,ms);
        setImmediate(() => { if (timers.delete(fn)) { now += ms; fn(); } });
        return fn;
    }
    vm.runInNewContext(code.replace("else scanNetworks();","else void showConnectedStep();"),
        {window,document,fetch,URLSearchParams,AbortController,setTimeout,clearTimeout:fn=>timers.delete(fn),performance:{now:()=>now}});
    return {nodes, at:suffix=>calls.filter(([url])=>url.endsWith(suffix)).map(([,time])=>time)};
}
async function settle() {
    for (let i=0; i<80; i++) await flush();
}
async function test() {
    const normal = start({sync:14000,failures:3});
    await settle();
    assert.deepEqual(normal.at("/hierarchy/refresh"),[14000,16000,21000,31000]);
    assert.equal(normal.nodes.countryButton.textContent,"South Africa");
    assert.equal(normal.nodes.clockStep.hidden,true);
    const late = start({direct:true,sync:35000});
    await settle();
    assert.equal(late.nodes.clockRecovery.hidden,false);
    assert.equal(late.at("/clock").length,30);
    assert.deepEqual(late.at("/hierarchy/refresh"),[]);
    await late.nodes.retryClock.click();
    await settle();
    assert.deepEqual(late.at("/hierarchy/refresh"),[35000]);
    const skip = start({sync:Infinity,failures:4});
    await settle();
    skip.nodes.skipClock.click();
    await settle();
    assert.deepEqual(skip.at("/hierarchy/refresh"),[30000,32000,37000,47000]);
    assert.equal(skip.nodes.locationRecovery.hidden,false);
    skip.nodes.retryLocationsButton.click();
    await settle();
    assert.equal(skip.nodes.countryButton.textContent,"South Africa");
    const cached = start({direct:true,cached:true});
    const rejected = start({status:400,failures:1});
    await settle();
    assert.deepEqual(cached.at("/clock"),[]);
    assert.equal(cached.nodes.countryButton.textContent,"South Africa");
    assert.deepEqual(rejected.at("/hierarchy/refresh"),[0]);
    console.log("Setup clock and location recovery passed");
}
test().catch(error=>{console.error(error);process.exitCode=1;});
