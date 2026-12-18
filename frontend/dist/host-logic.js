"use strict";
// Pure logic of the host window. No DOM and no browser API, so `node --test` runs it
// (frontend/test/host-logic.test.js). The page reads window.LCHost.
(function (root) {
  // The scene page is 1920 x 1080; the stage shows it scaled down to the stage width.
  var SCENE_W = 1920, SCENE_H = 1080;
  // The badge is hidden when no statistics arrived for this long (no speaker streaming).
  var STATS_STALE_MS = 3000;

  function sceneScale(stageWidth) { return stageWidth > 0 ? stageWidth / SCENE_W : 1; }

  function formatMbps(bps) {
    var m = bps / 1e6;
    if (m >= 10) { return String(Math.round(m)); }
    return (Math.round(m * 10) / 10).toFixed(1).replace(/\.0$/, "");
  }

  // badgeText is the text of the badge on the stage: the real size, rate and bitrate of the scene's
  // screen. The delay of the sketch is Phase 3.
  function badgeText(s) {
    // No frames and no bits means the stream has stopped: no badge.
    if (!s || !s.width || !s.height || (!s.fps && !s.bps)) { return ""; }
    return "Live " + s.width + " x " + s.height + ", " + Math.round(s.fps || 0) + " fps, " + formatMbps(s.bps || 0) + " Mbps";
  }

  function statsFresh(lastAt, now) { return lastAt > 0 && now - lastAt <= STATS_STALE_MS; }

  // viewFor decides the view. The window goes to the live view when a speaker streams and stays
  // there afterwards: what to show after the last speaker leaves is not decided (sketch README, part 4).
  function viewFor(sawLive, state) {
    if (sawLive || (state && state.live)) { return "live"; }
    return "setup";
  }

  root.LCHost = { SCENE_W: SCENE_W, SCENE_H: SCENE_H, STATS_STALE_MS: STATS_STALE_MS, sceneScale: sceneScale, formatMbps: formatMbps, badgeText: badgeText, statsFresh: statsFresh, viewFor: viewFor };
  if (typeof module !== "undefined" && module.exports) { module.exports = root.LCHost; }
})(typeof window !== "undefined" ? window : globalThis);
