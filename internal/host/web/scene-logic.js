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

  // presenceTracker decides when the page must build a new connection to the host. A speaker that
  // leaves and joins again leaves the old receiving connection with stale state (the picture can stay
  // black while the sound plays), so the page starts a fresh one for every new speaker session: when
  // the host reports live after not live, or reports another epoch while live. The first answer only
  // sets the baseline, because the page connects once when it loads.
  function presenceTracker() {
    var known = false, live = false, epoch = 0;
    return {
      update: function (p) {
        var nowLive = !!(p && p.live), nowEpoch = (p && p.epoch) | 0;
        var reconnect = known && nowLive && (!live || nowEpoch !== epoch);
        known = true; live = nowLive; epoch = nowEpoch;
        return reconnect;
      }
    };
  }

  // receiverBytes sums the bytes received by the video inbound-rtp entries of a stats report taken
  // from one receiver (RTCRtpReceiver.getStats). It does not look at the mid, which OBS 30.1.2's
  // Chromium (CEF 103) does not put into the report. Returns -1 when the report has no such entry.
  function receiverBytes(entries) {
    var sum = -1;
    entries.forEach(function (s) {
      if (s && s.type === "inbound-rtp" && s.kind === "video" && typeof s.bytesReceived === "number") { sum = (sum < 0 ? 0 : sum) + s.bytesReceived; }
    });
    return sum;
  }

  // flowValue is the number the flow tracker watches: received bytes when the report gave them, else
  // the count of frames the video element has decoded. Both only grow while the camera sends.
  function flowValue(bytes, frames) { return bytes > 0 ? bytes : (frames > 0 ? frames : 0); }

  // The owner accepts up to 60 fps with a 10 Mbps cap. A MOVING screen is expected to come close to
  // 60 fps; a still screen sends only the frames that change and is not judged. fpsCheck takes the
  // frame rates read once a second from the screen's inbound-rtp and passes when the median of the
  // last 10 (at least 5 needed) is at least minFps.
  var MOVING_SCREEN_MIN_FPS = 54;
  function fpsCheck(samples, minFps) {
    var s = samples.slice(-10);
    if (s.length < 5) { return { ready: false, ok: false, median: 0 }; }
    var sorted = s.slice().sort(function (a, b) { return a - b; });
    var median = sorted[Math.floor(sorted.length / 2)];
    return { ready: true, ok: median >= (minFps || MOVING_SCREEN_MIN_FPS), median: median };
  }
  root.LCScene = { AUDIO_LEVEL: AUDIO_LEVEL, CAMERA_STALL_MS: CAMERA_STALL_MS, PRESENCE_MS: PRESENCE_MS, flowTracker: flowTracker, showBox: showBox, presenceTracker: presenceTracker, receiverBytes: receiverBytes, flowValue: flowValue, fpsCheck: fpsCheck, MOVING_SCREEN_MIN_FPS: MOVING_SCREEN_MIN_FPS };
  if (typeof module !== "undefined" && module.exports) { module.exports = root.LCScene; }
})(typeof window !== "undefined" ? window : globalThis);
