"use strict";
// Runs the inline script of web/scene.html in a fake browser (fake DOM, RTCPeerConnection, fetch and
// timers) to check what the OBS page does with its tracks. No real media, no network.
const test = require("node:test");
const assert = require("node:assert");
const fs = require("node:fs");
const vm = require("node:vm");
const path = require("node:path");

const html = fs.readFileSync(path.join(__dirname, "web/scene.html"), "utf8");
const inline = html.split("<script>")[1].split("</script>")[0];
const logic = fs.readFileSync(path.join(__dirname, "web/scene-logic.js"), "utf8");
const flush = () => new Promise((r) => setImmediate(r));

function makePage(opts = {}) {
  const intervals = [];
  const pcs = [];
  const presence = { live: false, epoch: 0 };
  const els = {};
  const mkEl = (id) => ({
    id, srcObject: null, videoWidth: 1280, children: [],
    classList: { s: new Set(id === "screen" || id === "camera" || id === "stats" ? ["hidden"] : []),
      add(c) { this.s.add(c); }, remove(c) { this.s.delete(c); }, contains(c) { return this.s.has(c); },
      toggle(c, on) { if (on) { this.s.add(c); } else { this.s.delete(c); } } },
    play() { return Promise.resolve(); }, remove() {}, appendChild() {},
    getVideoPlaybackQuality() { return { totalVideoFrames: 0 }; }
  });
  const sandbox = {
    console, Date, Promise, JSON, Number, String, Math, Map, Set,
    location: { search: opts.search || "" },
    URLSearchParams,
    setInterval: (f, ms) => { intervals.push({ f, ms, on: true }); return intervals.length; },
    clearInterval: (i) => { if (intervals[i - 1]) { intervals[i - 1].on = false; } },
    setTimeout: () => 0, clearTimeout: () => {},
    fetch: async (url) => {
      if (url === "/presence") { return { ok: true, json: async () => ({ ...presence }) }; }
      if (url === "/view") { return { ok: true, json: async () => ({ sdp: "answer" }) }; }
      return { ok: true, json: async () => ({}) };
    },
    RTCPeerConnection: function () {
      const pc = { closed: false, iceGatheringState: "complete", localDescription: { sdp: "offer" }, transceivers: 0,
        addTransceiver() { this.transceivers++; },
        async createOffer() { return { type: "offer", sdp: "offer" }; },
        async setLocalDescription() {}, async setRemoteDescription() {},
        async getStats() { return new Map(); },
        close() { this.closed = true; } };
      pcs.push(pc);
      return pc;
    }
  };
  sandbox.window = sandbox; sandbox.window.parent = sandbox;
  sandbox.document = {
    getElementById: (id) => (els[id] = els[id] || mkEl(id)),
    createElement: (t) => { const e = mkEl(t); e.getContext = () => ({ drawImage() {}, getImageData: () => ({ data: new Uint8Array(4) }) }); return e; },
    body: { appendChild() {} }
  };
  const ctx = vm.createContext(sandbox);
  vm.runInContext(logic, ctx);
  vm.runInContext(inline.replace('"use strict";', ""), ctx);
  const visible = (id) => !els[id].classList.contains("hidden");
  // A fake track arriving on the newest connection. camBytes sets what its receiver reports; the
  // report has no mid, like OBS 30.1.2.
  function ontrack(label, kind, bytes) {
    const pc = pcs[pcs.length - 1];
    const track = { kind, muted: false, readyState: "live" };
    const stream = { id: label, getVideoTracks: () => (kind === "video" ? [track] : []) };
    const receiver = { getStats: async () => new Map([["x", { type: "inbound-rtp", kind, ssrc: label === "camera" ? 4 : 1, bytesReceived: bytes.n }]]) };
    pc.ontrack({ streams: [stream], track, receiver });
    return { track, stream };
  }
  const tick = async (ms) => { for (const i of intervals) { if (i.on && i.ms === ms) { i.f(); } } await flush(); await flush(); };
  return { pcs, presence, els, visible, ontrack, tick, ctx };
}

async function join(page, epoch, bytes) {
  page.presence.live = true; page.presence.epoch = epoch;
  await page.tick(1000); // presence poll
  await flush(); await flush();
  const pc = page.pcs[page.pcs.length - 1];
  const s = page.ontrack("screen", "video", bytes.screen);
  page.ontrack("screen-audio", "audio", { n: 1 });
  page.ontrack("mic", "audio", { n: 1 });
  const c = page.ontrack("camera", "video", bytes.camera);
  return { pc, s, c };
}

test("the camera shows from the receiver's own bytes, with no mid in the stats", async () => {
  const page = makePage();
  await flush(); await flush();
  const bytes = { screen: { n: 100 }, camera: { n: 1000 } };
  await join(page, 1, bytes);
  await page.tick(1000);
  bytes.camera.n += 50000; await page.tick(1000);
  assert.ok(page.visible("screen"), "screen shows");
  assert.ok(page.visible("camera"), "camera shows");
  // the host hides it by call, and shows it again
  page.ctx.window.LanternScene.setCameraVisible(false);
  assert.ok(!page.visible("camera"));
  page.ctx.window.LanternScene.setCameraVisible(true);
  assert.ok(page.visible("camera"));
  assert.strictEqual(page.ctx.window.LanternScene.cameraVisible(), true);
});

test("a camera that sends no bytes stays hidden", async () => {
  const page = makePage();
  await flush(); await flush();
  const bytes = { screen: { n: 100 }, camera: { n: 0 } };
  await join(page, 1, bytes);
  await page.tick(1000); await page.tick(1000);
  assert.ok(!page.visible("camera"));
});

test("a speaker who leaves and joins again 6 times: each join gets a fresh connection and the picture shows", async () => {
  const page = makePage();
  await flush(); await flush();
  assert.strictEqual(page.pcs.length, 1, "one connection at load");
  let previous = page.pcs[0];
  for (let n = 1; n <= 6; n++) {
    const bytes = { screen: { n: 100 }, camera: { n: 1000 } };
    const { pc, s } = await join(page, n, bytes);
    assert.strictEqual(page.pcs.length, n + 1, "join " + n + " built one new connection");
    assert.ok(previous.closed, "the stale connection of join " + n + " was closed");
    assert.notStrictEqual(pc, previous);
    assert.strictEqual(page.els.screen.srcObject, s.stream, "the video element holds the new stream");
    await page.tick(1000);
    bytes.camera.n += 50000; await page.tick(1000);
    assert.ok(page.visible("screen"), "screen shows after join " + n);
    assert.ok(page.visible("camera"), "camera shows after join " + n);
    // the speaker leaves: the scene empties
    page.presence.live = false;
    await page.tick(1000);
    assert.ok(!page.visible("screen") && !page.visible("camera"), "empty after leave " + n);
    previous = pc;
  }
});

test("a leave and join between two polls (same live, new epoch) still reconnects", async () => {
  const page = makePage();
  await flush(); await flush();
  const bytes = { screen: { n: 100 }, camera: { n: 1000 } };
  await join(page, 1, bytes);
  const before = page.pcs.length;
  await join(page, 2, bytes);
  assert.strictEqual(page.pcs.length, before + 1);
});

test("a page loaded while a speaker is live keeps its one connection", async () => {
  const page0 = makePage();
  await flush(); await flush();
  assert.strictEqual(page0.pcs.length, 1);
  page0.presence.live = true; page0.presence.epoch = 3;
  // baseline is taken at the first answer; a first answer of live must not rebuild the connection
  const page = makePage();
  page.presence.live = true; page.presence.epoch = 3;
  await page.tick(1000); await flush();
  assert.strictEqual(page.pcs.length, 1);
});
