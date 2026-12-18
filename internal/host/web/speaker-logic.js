"use strict";
// Pure logic of the speaker page. No DOM and no browser API is used here, so `node --test` can run
// it (see speaker_logic_test.go). The page loads it as a plain script and reads window.LCSpeaker.
(function (root) {
  // Bitrate and frame-rate caps (spike lessons, LCS-D19): the screen keeps 10 Mbps because the camera
  // and the microphone are capped.
  var CAPS = {
    "screen": { maxBitrate: 10000000, maxFramerate: 60 },
    "camera": { maxBitrate: 1500000, maxFramerate: 30 },
    "mic": { maxBitrate: 64000 },
    "screen-audio": { maxBitrate: 128000 }
  };
  // Transceiver order, which is also the mid.
  var LABELS = ["screen", "screen-audio", "mic", "camera"];

  // Virtual cameras (and IR or depth sensors) show a black picture or no colour (LCS-D19).
  var NOT_COLOUR = /\b(ir|infrared|depth|virtual|vcam)\b|obs virtual|snap camera|manycam|xsplit|\bndi\b|droidcam|epoccam/i;

  function isVirtualCamera(label) { return NOT_COLOUR.test(label || ""); }

  // pickCamera returns the device id to use by default: the first camera that is not virtual and has
  // a name; "" when the list has none, so the browser's own default is used.
  function pickCamera(devices) {
    var list = (devices || []).filter(function (d) { return d.kind === "videoinput"; });
    for (var i = 0; i < list.length; i++) {
      if (list[i].label && !isVirtualCamera(list[i].label)) { return list[i].deviceId; }
    }
    return "";
  }

  // deviceItems turns the browser's device list into the rows of one popover. Names are the ones the
  // browser reports; before permission they are empty, so a numbered name stands in.
  function deviceItems(devices, kind, selectedId) {
    var noun = kind === "audioinput" ? "microphone" : "camera";
    var list = (devices || []).filter(function (d) { return d.kind === kind && d.deviceId !== "default" && d.deviceId !== "communications"; });
    var items = [{ id: "", name: "Default " + noun, selected: !selectedId }];
    list.forEach(function (d, i) {
      items.push({ id: d.deviceId, name: d.label || (noun.charAt(0).toUpperCase() + noun.slice(1) + " " + (i + 1)), selected: d.deviceId === selectedId });
    });
    return items;
  }

  function formatMbps(bps) {
    var m = bps / 1e6;
    if (m >= 10) { return String(Math.round(m)); }
    return (Math.round(m * 10) / 10).toFixed(1).replace(/\.0$/, "");
  }

  // badgeText is the text of the badge on the stage: the real size, rate and bitrate being sent.
  function badgeText(v) {
    if (!v || !v.width || !v.height) { return "Sending, measuring"; }
    return "Sending " + v.width + " x " + v.height + ", " + Math.round(v.fps || 0) + " fps, " + formatMbps(v.bps || 0) + " Mbps";
  }

  // bitrateBps is the bitrate between two samples of {bytes, ts (ms)}; 0 without a usable pair.
  function bitrateBps(prev, cur) {
    if (!prev || !cur || cur.ts <= prev.ts || cur.bytes < prev.bytes) { return 0; }
    return (cur.bytes - prev.bytes) * 8 / ((cur.ts - prev.ts) / 1000);
  }

  var NOT_AVAILABLE = "Not available in this browser";

  // screenAudioState decides the Screen audio toggle. capable: the browser can capture audio for
  // screens at all (read before sharing). shared: a screen is being shared. hasTrack: the chosen
  // surface gave an audio track. Without capability, or after sharing a surface with no audio track,
  // the toggle is off, disabled and carries the text of LCS-D12.
  function screenAudioState(s) {
    if (!s.capable || (s.shared && !s.hasTrack)) { return { enabled: false, on: false, label: NOT_AVAILABLE }; }
    return { enabled: true, on: !!s.on, label: "Screen audio" };
  }

  // audioCapable reads the supported constraints of the browser: Chromium based browsers (Chrome,
  // Edge) list suppressLocalAudioPlayback or systemAudio, which are the ones that can capture audio
  // from a screen, a window or a tab.
  function audioCapable(supported, hasGetDisplayMedia) {
    return !!hasGetDisplayMedia && !!supported && (!!supported.suppressLocalAudioPlayback || !!supported.systemAudio);
  }

  // validID is the rule for the id in the speaker link /s/<id>.
  function validID(id) { return /^[A-Za-z0-9_-]{1,64}$/.test(id || ""); }

  root.LCSpeaker = {
    CAPS: CAPS, LABELS: LABELS, NOT_AVAILABLE: NOT_AVAILABLE,
    isVirtualCamera: isVirtualCamera, pickCamera: pickCamera, deviceItems: deviceItems,
    formatMbps: formatMbps, badgeText: badgeText, bitrateBps: bitrateBps,
    screenAudioState: screenAudioState, audioCapable: audioCapable, validID: validID
  };
  if (typeof module !== "undefined" && module.exports) { module.exports = root.LCSpeaker; }
})(typeof window !== "undefined" ? window : globalThis);
