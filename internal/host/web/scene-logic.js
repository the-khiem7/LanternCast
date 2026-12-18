"use strict";
// Pure logic of the OBS scene page: the fixed audio level, when a box is shown, and when the camera
// counts as flowing. No DOM and no browser API, so `node --test` runs it (scene_logic.test.js).
(function (root) {
  // Every audio track is played at this fixed level; mixing per track is Phase 3 (LCS-D10).
  var AUDIO_LEVEL = 1;
  // The camera is a continuous video; with no bytes for this long the speaker has switched it off.
  // The screen is not tested this way: a still screen may send nothing for a long time.
  var CAMERA_STALL_MS = 4000;
  // The host reports a speaker through /presence; the page asks this often.
  var PRESENCE_MS = 1000;

  // flowTracker remembers when the received byte count last grew.
  function flowTracker(now) {
    var bytes = -1, changedAt = now || 0;
    return {
      update: function (b, at) { if (b !== bytes) { if (bytes >= 0 && b > bytes) { changedAt = at; } bytes = b; } },
      sinceChange: function (at) { return at - changedAt; },
      flowing: function (at, stallMs) { return bytes > 0 && at - changedAt <= (stallMs || CAMERA_STALL_MS); }
    };
  }

  // showBox decides whether the screen box or the camera box is drawn. A box is drawn only when a
  // speaker is live, its track is live and unmuted, a first frame has a size, and the host has not
  // asked for it to be hidden. The camera also needs bytes flowing.
  function showBox(s) {
    if (!s.live || !s.trackLive || !s.hasSize || !s.wanted) { return false; }
    if (s.kind === "camera" && !s.flowing) { return false; }
    return true;
  }

  root.LCScene = { AUDIO_LEVEL: AUDIO_LEVEL, CAMERA_STALL_MS: CAMERA_STALL_MS, PRESENCE_MS: PRESENCE_MS, flowTracker: flowTracker, showBox: showBox };
  if (typeof module !== "undefined" && module.exports) { module.exports = root.LCScene; }
})(typeof window !== "undefined" ? window : globalThis);
