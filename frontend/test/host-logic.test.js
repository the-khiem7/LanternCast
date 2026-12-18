const test = require("node:test");
const assert = require("node:assert");
const H = require("../dist/host-logic.js");

test("scene scale fits the 1920 wide scene to the stage", () => {
  assert.strictEqual(H.sceneScale(960), 0.5);
  assert.strictEqual(H.sceneScale(1920), 1);
  assert.strictEqual(H.sceneScale(0), 1);
});

test("badge text shows real size, rate and bitrate, without the Phase 3 delay", () => {
  assert.strictEqual(H.badgeText({ width: 1920, height: 1080, fps: 59.7, bps: 9.8e6 }), "Live 1920 x 1080, 60 fps, 9.8 Mbps");
  assert.strictEqual(H.badgeText({ width: 1920, height: 1080, fps: 30, bps: 10.4e6 }), "Live 1920 x 1080, 30 fps, 10 Mbps");
  assert.strictEqual(H.badgeText({ width: 0, height: 0, fps: 0, bps: 0 }), "");
  assert.strictEqual(H.badgeText({ width: 1920, height: 1080, fps: 0, bps: 0 }), "", "a stopped stream shows no badge");
  assert.strictEqual(H.badgeText(null), "");
});

test("stats are fresh for 3 seconds", () => {
  assert.ok(H.statsFresh(1000, 3500));
  assert.ok(!H.statsFresh(1000, 4500));
  assert.ok(!H.statsFresh(0, 100));
});

test("the view switches to live with the first stream and stays live", () => {
  assert.strictEqual(H.viewFor(false, { live: false }), "setup");
  assert.strictEqual(H.viewFor(false, { live: true }), "live");
  assert.strictEqual(H.viewFor(true, { live: false }), "live");
  assert.strictEqual(H.viewFor(false, null), "setup");
});
