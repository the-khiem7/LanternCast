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

test("presence tracker: the first answer is only a baseline", () => {
  const p = S.presenceTracker();
  assert.ok(!p.update({ live: true, epoch: 1 }));
  assert.ok(!p.update({ live: true, epoch: 1 }), "same speaker, no reconnect");
});

test("presence tracker: a speaker who leaves and joins again, 6 times, reconnects each time", () => {
  const p = S.presenceTracker();
  assert.ok(!p.update({ live: false, epoch: 0 }));
  for (let n = 1; n <= 6; n++) {
    assert.ok(p.update({ live: true, epoch: n }), "join " + n);
    assert.ok(!p.update({ live: true, epoch: n }), "still the same speaker " + n);
    assert.ok(!p.update({ live: false, epoch: n }), "leave " + n);
  }
});

test("presence tracker: a leave and join between two polls is seen through the epoch", () => {
  const p = S.presenceTracker();
  p.update({ live: true, epoch: 1 });
  assert.ok(p.update({ live: true, epoch: 2 }));
});

test("camera bytes come from the receiver report without a mid", () => {
  const report = [
    { type: "inbound-rtp", kind: "video", bytesReceived: 5000, ssrc: 7 }, // no mid field at all, as in CEF 103
    { type: "codec" }, { type: "inbound-rtp", kind: "audio", bytesReceived: 99 }
  ];
  assert.strictEqual(S.receiverBytes(report), 5000);
  assert.strictEqual(S.receiverBytes([{ type: "codec" }]), -1);
  assert.strictEqual(S.flowValue(5000, 10), 5000);
  assert.strictEqual(S.flowValue(-1, 10), 10, "frames stand in when the report has no bytes");
  assert.strictEqual(S.flowValue(-1, 0), 0);
});

test("moving screen check: near 60 fps passes, 33 fps fails, too few samples wait", () => {
  assert.ok(!S.fpsCheck([60, 60]).ready);
  assert.ok(S.fpsCheck([58, 59, 60, 60, 59, 60]).ok);
  const slow = S.fpsCheck([33, 32, 33, 34, 33, 32]);
  assert.ok(slow.ready && !slow.ok);
});
