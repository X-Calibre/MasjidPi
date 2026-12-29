const assert = require("node:assert/strict");
const {sourceState} = require("../frontend/masjidboard-listen-toast.js");

const status = {listening: true, active_source: "radio", active_stream_id: "radio-cii", radio_name: "Cii"};
assert.equal(sourceState({...status, playback_state: "offline"}).kind, "offline");
assert.equal(sourceState({...status, playback_state: "connecting"}).kind, "none");
assert.equal(sourceState({...status, playback_state: "playing"}).kind, "radio");
assert.equal(sourceState({...status, playback_state: "offline", listening: false}).kind, "none");
assert.equal(sourceState({...status, playback_state: "offline", active_source: "masjid"}).kind, "masjid");
console.log("Radio offline toast tests passed");
