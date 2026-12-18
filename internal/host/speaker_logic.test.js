const test = require("node:test");
const assert = require("node:assert");
const L = require("./web/speaker-logic.js");

test("caps: screen 10 Mbps at 60 fps, camera 1.5 Mbps, microphone capped", () => {
  assert.deepStrictEqual(L.CAPS.screen, { maxBitrate: 10000000, maxFramerate: 60 });
  assert.strictEqual(L.CAPS.camera.maxBitrate, 1500000);
  assert.ok(L.CAPS.mic.maxBitrate > 0 && L.CAPS.mic.maxBitrate <= 128000);
  assert.deepStrictEqual(L.LABELS, ["screen", "screen-audio", "mic", "camera"]);
});

test("virtual cameras, IR and depth sensors are recognised", () => {
  for (const n of ["OBS Virtual Camera", "Snap Camera", "Integrated IR Camera", "Depth Camera", "ManyCam Virtual Webcam", "NDI Video"]) {
    assert.ok(L.isVirtualCamera(n), n);
  }
  for (const n of ["USB2.0 HD UVC WebCam", "Integrated Camera", "Logitech C920", "Indigo Cam"]) {
    assert.ok(!L.isVirtualCamera(n), n);
  }
});

test("pickCamera takes the first real colour camera, else the browser default", () => {
  const d = [
    { kind: "audioinput", deviceId: "m", label: "Mic" },
    { kind: "videoinput", deviceId: "v1", label: "OBS Virtual Camera" },
    { kind: "videoinput", deviceId: "v2", label: "USB2.0 HD UVC WebCam" },
  ];
  assert.strictEqual(L.pickCamera(d), "v2");
  assert.strictEqual(L.pickCamera([d[1]]), "");
  assert.strictEqual(L.pickCamera([{ kind: "videoinput", deviceId: "x", label: "" }]), "");
  assert.strictEqual(L.pickCamera([]), "");
});

test("deviceItems shows the names the browser reports and marks the selected one", () => {
  const d = [
    { kind: "audioinput", deviceId: "default", label: "Default - USB Microphone" },
    { kind: "audioinput", deviceId: "a", label: "USB Microphone" },
    { kind: "audioinput", deviceId: "b", label: "Laptop array microphone" },
    { kind: "videoinput", deviceId: "c", label: "" },
  ];
  const mic = L.deviceItems(d, "audioinput", "a");
  assert.deepStrictEqual(mic.map((i) => i.name), ["Default microphone", "USB Microphone", "Laptop array microphone"]);
  assert.deepStrictEqual(mic.map((i) => i.selected), [false, true, false]);
  const cam = L.deviceItems(d, "videoinput", "");
  assert.deepStrictEqual(cam.map((i) => i.name), ["Default camera", "Camera 1"]);
  assert.strictEqual(cam[0].selected, true);
});

test("badge text shows real size, rate and bitrate", () => {
  assert.strictEqual(L.badgeText({ width: 1920, height: 1080, fps: 59.6, bps: 10.2e6 }), "Sending 1920 x 1080, 60 fps, 10 Mbps");
  assert.strictEqual(L.badgeText({ width: 1280, height: 720, fps: 30, bps: 1.46e6 }), "Sending 1280 x 720, 30 fps, 1.5 Mbps");
  assert.strictEqual(L.badgeText({ width: 1920, height: 1080, fps: 2, bps: 0 }), "Sending 1920 x 1080, 2 fps, 0 Mbps");
  assert.strictEqual(L.badgeText(null), "Sending, measuring");
});

test("bitrate between two samples", () => {
  assert.strictEqual(L.bitrateBps({ bytes: 0, ts: 1000 }, { bytes: 1250000, ts: 2000 }), 10e6);
  assert.strictEqual(L.bitrateBps(null, { bytes: 5, ts: 1 }), 0);
  assert.strictEqual(L.bitrateBps({ bytes: 9, ts: 5 }, { bytes: 5, ts: 6 }), 0);
  assert.strictEqual(L.bitrateBps({ bytes: 1, ts: 5 }, { bytes: 5, ts: 5 }), 0);
});

test("screen audio toggle: enabled only when the browser can capture audio", () => {
  const na = L.NOT_AVAILABLE;
  assert.strictEqual(na, "Not available in this browser");
  assert.deepStrictEqual(L.screenAudioState({ capable: false, shared: false, hasTrack: false, on: true }), { enabled: false, on: false, label: na });
  assert.deepStrictEqual(L.screenAudioState({ capable: true, shared: false, hasTrack: false, on: false }), { enabled: true, on: false, label: "Screen audio" });
  assert.deepStrictEqual(L.screenAudioState({ capable: true, shared: false, hasTrack: false, on: true }), { enabled: true, on: true, label: "Screen audio" });
  // after sharing a surface that gave no audio track: off, disabled, text
  assert.deepStrictEqual(L.screenAudioState({ capable: true, shared: true, hasTrack: false, on: true }), { enabled: false, on: false, label: na });
  assert.deepStrictEqual(L.screenAudioState({ capable: true, shared: true, hasTrack: true, on: true }), { enabled: true, on: true, label: "Screen audio" });
});

test("audioCapable reads the supported constraints", () => {
  assert.ok(L.audioCapable({ suppressLocalAudioPlayback: true }, true));
  assert.ok(L.audioCapable({ systemAudio: true }, true));
  assert.ok(!L.audioCapable({ width: true }, true));
  assert.ok(!L.audioCapable({ suppressLocalAudioPlayback: true }, false));
  assert.ok(!L.audioCapable(null, true));
});

test("link id rule", () => {
  assert.ok(L.validID("abc"));
  assert.ok(L.validID("A_b-9"));
  assert.ok(!L.validID(""));
  assert.ok(!L.validID("a.b"));
  assert.ok(!L.validID("a/b"));
  assert.ok(!L.validID("x".repeat(65)));
});
