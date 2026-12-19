"use strict";
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const code = fs.readFileSync(path.join(__dirname, "../frontend/setup.js"), "utf8");
const html = fs.readFileSync(path.join(__dirname, "../frontend/setup.html"), "utf8");
const board = {id:"board-only-id",name:"Masjid Taqwa",city:"Brits"};
const streams = [
    {id:"alternate",name:"Masjid Taqwa - Azaadville"},
    {id:"local",name:"Masjid Taqwa",location:"Brits, NW",online:false},
    {id:"elsewhere",name:"An-Nūr",location:"Cape Town"}
];
const flush = () => new Promise(resolve => setImmediate(resolve));

function element() {
    return {
        hidden:true, value:"", maxLength:100, children:[], dataset:{}, events:{},
        classList:{add(){}, remove(){}, toggle(){}},
        append(...items) { this.children.push(...items); },
        appendChild(item) { this.append(item); },
        replaceChildren() { this.children = []; },
        setAttribute(key,value) { this[key] = value; },
        querySelectorAll() { return this.children; },
        addEventListener(event,fn) { this.events[event] = fn; },
        click() { if (!this.disabled) return this.events.click(); }
    };
}

function wizard(options = {}) {
    const nodes = {};
    for (const [,id] of html.matchAll(/ id="([^"]+)"/g)) nodes[id] = element();
    const calls = [];
    const document = {body:element(),getElementById:id=>nodes[id],createElement:element};
    const window = {location:{search:"",replace(url){ this.url = url; }}};
    const fetch = async (url, config) => {
        calls.push([url,config.method,config.body && JSON.parse(config.body)]);
        const responses = {
            "/api/setup/wifi/networks":{networks:[]},
            "/api/components":{listen:options.listen !== false},
            "/api/listen/status":options.current || {},
            "/api/streams?kind=masjid":options.streams || streams,
            "/api/listen/selection":{masjid_enabled:options.enabled !== false}
        };
        return {ok:url !== options.fail,json:async()=>responses[url] || {}};
    };
    // Enter at the Board results without simulating a Wi-Fi connection.
    const source = code.replace("else scanNetworks();",
        "else { masjidStep.hidden = false; renderMasjids(window.records); }");
    window.records = options.records || [board];
    vm.runInNewContext(source,{window,document,fetch,URLSearchParams});
    async function chooseBoard() {
        nodes.masjidList.children[0].click();
        await nodes.finishSetupButton.click();
    }
    function key(value) {
        nodes.keyboardRows.events.click({target:{closest:()=>({dataset:{key:value}})}});
    }
    return {nodes, calls, chooseBoard, key, window};
}

async function test() {
    const {nodes:n,calls,chooseBoard,key,window} = wizard({enabled:false});
    await chooseBoard();
    assert.equal(n.audioStep.hidden,false);
    assert.equal(n.saveAudio.disabled,true);
    assert.equal(n.audioList.children[0].children[0].children[1].textContent,"Brits, NW");
    assert.equal(n.audioList.children[0]["aria-pressed"],"false");
    n.audioSearch.click();
    for (const c of "nur") key(c);
    assert.equal(n.audioList.children.length,1);
    key("backspace");
    assert.equal(n.audioSearch.value,"nu");
    n.clearAudio.click();
    n.audioList.children[0].click();
    assert.equal(n.keyboard.hidden,true);
    assert.equal(n.saveAudio.disabled,false);
    const saving = n.saveAudio.click();
    n.saveAudio.click();
    await saving;
    assert.deepEqual(calls.filter(([url,method])=>url.startsWith("/api/listen/") && method),[
        ["/api/listen/selection","PUT",{masjid_id:"local"}],
        ["/api/listen/power","PUT",{module:"masjid",enabled:true}],
        ["/api/listen/start","POST",undefined]
    ]);
    assert.deepEqual(calls.filter(([url])=>url==="/api/favourites"), [
        ["/api/favourites","POST",{id:"local"}]
    ]);
    assert.match(n.successAudio.textContent,/Masjid Taqwa/);
    assert.match(n.successNetwork.textContent,/Masjid Taqwa/);
    n.continueButton.click();
    assert.match(window.location.url,/masjidboard.html/);

    for (const opts of [{listen:false},{current:{masjid_id:"old",masjid_name:"Existing"}}]) {
        const w = wizard(opts);
        await w.chooseBoard();
        assert.equal(w.nodes.audioStep.hidden,true);
        assert.equal(w.nodes.successStep.hidden,false);
        assert.ok(!w.calls.some(([url])=>url.includes("streams")));
        if (opts.current) assert.match(w.nodes.successAudio.textContent,/Existing/);
    }
    const opts = {records:[],streams:[]};
    const deferred = wizard(opts);
    await deferred.nodes.skipEmptyBoard.click();
    assert.equal(deferred.nodes.retryAudio.hidden,false);
    opts.streams = streams;
    await deferred.nodes.retryAudio.click();
    assert.equal(deferred.nodes.audioList.children.length,3);
    deferred.nodes.skipAudio.click();
    assert.equal(deferred.nodes.successStep.hidden,false);
    assert.ok(!deferred.calls.some(([url,method])=>url.startsWith("/api/listen/") && method));

    const retry = wizard({fail:"/api/listen/selection"});
    retry.nodes.deferBoardSetupButton.click();
    await flush();
    retry.nodes.audioList.children[0].click();
    await retry.nodes.saveAudio.click();
    assert.match(retry.nodes.audioStatus.textContent,/Could not save/);
    assert.equal(retry.nodes.saveAudio.disabled,false);
    assert.equal(retry.nodes.audioStep.hidden,false);
    for (const w of [retry, deferred]) assert.ok(!w.calls.some(([url])=>url==="/api/favourites"));
    const failed = wizard({fail:"/api/favourites"});
    await failed.chooseBoard();
    failed.nodes.audioList.children[0].click();
    await failed.nodes.saveAudio.click();
    assert.match(failed.nodes.audioStatus.textContent,/Could not add to favourites/);
    assert.ok(failed.calls.some(([url])=>url==="/api/listen/start"));
    const partial = wizard({fail:"/api/listen/start"});
    await partial.chooseBoard();
    partial.nodes.audioList.children[1].click();
    await partial.nodes.saveAudio.click();
    assert.match(partial.nodes.audioStatus.textContent,/Stream saved/);
    assert.deepEqual(partial.calls.find(([url])=>url==="/api/favourites")[2],{id:"alternate"});
    partial.nodes.skipAudio.click();
    assert.match(partial.nodes.successAudio.textContent,/Azaadville/);
}
test().then(()=>console.log("First-run audio selection tests passed"));
