"use strict";
const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");
const path = require("node:path");
class Element {
    constructor() {
        this.children = [];
        this.style = {};
        this.dataset = {};
        this.classList = {contains: () => false, add() {}, remove() {}};
        this.clientWidth = this.clientHeight = 300;
        this.events = {};
    }
    append(...els) { this.children.push(...els); }
    setAttribute(name, value) { this[name] = value; }
    showModal() { this.open = true; }
    close() { this.open = false; }
    remove() { this.removed = true; }
    querySelector() { return this.children.at(-1); }
    replaceChildren(...els) { this.children = els; }
    addEventListener(name, fn) { (this.events[name] ||= []).push(fn); }
    setPointerCapture() {}
    getBoundingClientRect() { return {left:0, top:0, width:300, height:300}; }
    fire(type, id, x) {
        for (const fn of this.events[type]) fn({type, pointerId:id, clientX:x, clientY:100, stopPropagation() {}});
    }
}
class Picture extends Element {
    naturalWidth = 500;
    naturalHeight = 500;
    removeAttribute() { this.src = ""; }
}
const env = {window:{}, document:{createElement:()=>new Element(), body:new Element()}, Image:Picture,
    DOMParser:require("./helpers/test_dom_parser.js"), Intl, Date, AbortController, setTimeout, clearTimeout};
for (const file of ["community-utils","posters"]) {
    vm.runInNewContext(fs.readFileSync(path.join(__dirname,"../frontend/masjidboard-"+file+".js"),"utf8"),env);
}
const board = {name:"Fawkner", posters:Array.from({length:13},(_,i)=>({url:"/"+i,community:i===12}))};
const groups = env.window.MasjidBoardCommunityUtils.orderedCommunityItemGroups(board,new Date(),()=>false);
assert.equal(groups.length,13);
const ui=env.window.MasjidPosters;
const cards=groups.map(([item])=>ui.create(item,true));
const frame=cards[0].querySelector();
assert.equal(frame.children.length,0);
ui.activate(cards[0],assert.fail);
const image=frame.children.at(-1);
image.onload();
assert.equal(image.src,"/0");
assert.equal(image.draggable,false);
frame.fire("pointerdown",1,75);
frame.fire("pointerdown",2,175);
frame.fire("pointermove",2,275);
frame.fire("pointerup",2,275);
frame.fire("pointermove",1,90);
frame.fire("pointerup",1,90);
assert.match(image.style.transform,/scale\(2\)/);
assert.equal(ui.paused(),true);
ui.activate(cards[1],assert.fail);
cards[1].querySelector().children.at(-1).onload();
assert.equal(ui.paused(),false);
assert.equal(cards[12].children[0].textContent,"Community poster · Fawkner");
const target = cards[1].querySelector();
const tap = () => {
    target.fire("pointerdown",1,80);
    target.fire("pointerup",1,80);
};
tap();
const dialog = env.document.body.children.at(-1);
assert.ok(dialog.open && ui.paused());
assert.equal(dialog.children.at(-1).autofocus,true);
tap();
assert.match(target.children.at(-1).style.transform,/scale\(2\)/);
dialog.children.at(-1).fire("click");
assert.ok(dialog.removed && !ui.paused());
tap();
ui.activate(null);
assert.ok(env.document.body.children.at(-1).removed && !ui.paused());
assert.equal(image.src,"");
assert.equal(frame.children.length,0);
let skipped=false;
ui.activate(cards[2],()=>{skipped=true;});
cards[2].querySelector().children.at(-1).onerror();
assert.ok(skipped && !ui.available(cards[2]));
ui.activate(null);

const cycle = ui.rotation(["a","b","c","d"],[1,2,3]);
assert.deepEqual(cycle(),["a","b",1,"c","d",2]);
assert.deepEqual(cycle(),["a","b",3,"c","d",1]);
assert.deepEqual(ui.rotation(["a"],[1,2])(),["a",1]);
assert.deepEqual(ui.rotation(["a","b"],[])(),["a","b"]);
