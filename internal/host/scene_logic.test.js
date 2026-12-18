const test = require("node:test");
const assert = require("node:assert");
const S = require("./web/scene-logic.js");

test("fixed audio level", () => {
  assert.strictEqual(S.AUDIO_LEVEL, 1);
});

test("a box is drawn only for a live speaker with a live, unmuted, sized track", () => {
  const base = { kind: "screen", live: true, trackLive: true, hasSize: true, wanted: true, flowing: false };
  assert.ok(S.showBox(base));
  assert.ok(!S.showBox({ ...base, live: false }), "no speaker, empty scene");
  assert.ok(!S.showBox({ ...base, trackLive: false }));
  assert.ok(!S.showBox({ ...base, hasSize: false }));
  assert.ok(!S.showBox({ ...base, wanted: false }));
});

test("a still screen stays drawn without flowing bytes, the camera does not", () => {
  const base = { live: true, trackLive: true, hasSize: true, wanted: true, flowing: false };
  assert.ok(S.showBox({ ...base, kind: "screen" }));
  assert.ok(!S.showBox({ ...base, kind: "camera" }));
  assert.ok(S.showBox({ ...base, kind: "camera", flowing: true }));
});

test("the host can hide the camera, and show it again", () => {
  const cam = { kind: "camera", live: true, trackLive: true, hasSize: true, flowing: true };
  assert.ok(S.showBox({ ...cam, wanted: true }));
  assert.ok(!S.showBox({ ...cam, wanted: false }));
});

test("flow tracker: bytes growing means flowing, silence for 4 s means stopped", () => {
  const f = S.flowTracker(0);
  assert.ok(!f.flowing(100), "no bytes yet");
  f.update(1000, 1000);
  assert.ok(f.flowing(1500));
  f.update(2000, 2000);
  f.update(2000, 3000);
  f.update(2000, 5000);
  assert.ok(f.flowing(5900), "under 4 s since the last growth");
  assert.ok(!f.flowing(6100), "over 4 s since the last growth");
  f.update(3000, 7000);
  assert.ok(f.flowing(7100), "switched on again");
});
