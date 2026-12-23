"use strict";
const assert = require("node:assert/strict");
const vm = require("node:vm");
const read = name => require("node:fs").readFileSync(require("node:path").join(__dirname, "../frontend/masjidboard-"+name+".js"), "utf8");
const element = () => ({dataset:{}, append(){}, replaceChildren(){}, addEventListener(){}, setAttribute(){}});
const board = {name:"Test", time_zone:"UTC+02", prayers:[{adhan:{hour:12, minute:0}}],
    reminders:[{kind:"Hadith", title:"Test", body:"Reminder"}], posters:[{url:"/test"}]};
const latestView = {boards:[board], show_dua_after_adhan:true};
let now;
const env = {
    window:{}, document:{createElement:element}, Intl, Date, latestView,
    DOMParser:require("./helpers/test_dom_parser.js"),
    utils:{displayNow:()=>now, nextEventForBoard:()=>null},
    dateUtils:{isIslamicFriday:()=>false, formatGregorianDate:()=>""},
    element, slidesHost:element(), dotsHost:element(), formatEvent:()=>({}),
    clock:{}, gregorianDate:{}, islamicDate:{}, nextName:{}, nextTime:{}, countdown:{},
    activeSlide:0, showSlide(index){env.current=env.slides[index];},
    salaahSlide:()=>({dataset:{},type:"prayers"}), dailyItems:()=>[], economicSlide:()=>null,
    communitySlide:([item])=>({...item,dataset:{}}), communitySlides:items=>[env.communitySlide(items)],
    useCommunityFixtures:false, useDuaAfterAdhanFixture:false, useJumuahKhateebFixture:false,
    firstPosterURL:null
};
for (const name of ["posters","community-utils"]) vm.runInNewContext(read(name),env);
Object.assign(env,env.window.MasjidBoardCommunityUtils);
// Run the actual portrait slide and clock handlers with a simulated clock and DOM.
const source = read("appliance");
vm.runInNewContext(source.slice(source.indexOf("function renderSlides("), source.indexOf("function render(view)")),env);
const tick = time => { now = new Date("2026-12-18T"+time+"+02:00"); env.updateHeader(); };
for (const index of [1,2]) {
    now = new Date("2026-12-18T11:59:59+02:00");
    env.activeSlide = index;
    env.renderSlides([board],null,null,true);
    assert.ok(index===1 ? env.current.reminder : env.current.dataset.poster);
    for (const time of ["12:00:00","12:04:59"]) {
        tick(time);
        assert.equal(env.slides.length,1);
        assert.equal(env.current.type,"dua_after_adhan");
    }
    tick("12:05:00");
    assert.ok(env.slides.some(s=>s.reminder) && env.slides.some(s=>s.dataset.poster));
    assert.equal(env.slides.length,3);
    latestView.show_dua_after_adhan = false;
    tick("12:01:00");
    assert.equal(env.slides.length,3);
    latestView.show_dua_after_adhan = true;
}
console.log("Dua priority and rotation recovery passed");
