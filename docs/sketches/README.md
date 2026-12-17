# LanternCast sketches for owner approval

Status: the owner finds these two sketches acceptable as a fallback but not final, and asked for better directions (2026-12-17). Three alternative directions per screen are on the local design board. No UI code is written until the owner approves a sketch (LCS-D6 in `docs/baseline/lanterncast.hallucination.md`).

Sources for this page: `docs/baseline/lanterncast.introduction.md` (Target, Core), `docs/baseline/lanterncast.roadmap.md` (Phase 2, Phase 3), and the decisions LCS-D8, LCS-D9 and LCS-D10. The owner's words that shaped the sketches are quoted in those entries.

Look: warm off-white surface, ink text, one accent. The accent color is used for "Lan" in the logo and for switches that are on, never for capital letters. Wordmark: `LanternCast`, with "Lan" in the accent color.

## 1. Speaker page, sharing state

File: `speaker-sharing.png` (source `speaker-sharing.html`).

Plain words: the speaker opened the link and passed the certificate warning with the host's spoken help (LCS-D8, so the app shows no guide). The page shows the speaker's inputs on the left and a preview of what the host receives on the right. Microphone and camera are switches the speaker turns on, not on by default (LCS-D10). Each has a list to choose a device. The screen has a Stop sharing button and an option to include screen or tab audio when the browser allows it. The page only sends.

Numbers in the sketch:

1. Microphone switch and microphone list.
2. Camera switch and camera list. Camera is off in this sketch.
3. Screen row with Stop sharing, and the screen audio option.
4. Preview of what the host receives, with resolution, frame rate and bitrate.
5. A line saying the page never plays sound.

Measurable acceptance criteria:

- At first load the microphone and camera switches are off.
- The microphone list and the camera list show the device names the browser reports; choosing another device changes what is sent within 2 seconds.
- Turning a switch off stops that input being sent within 1 second; the host sees it disappear.
- The screen audio option is shown on and enabled only when the browser reports that it can capture audio for the chosen surface; otherwise it is shown off with the text "Not available in this browser" (the text to be confirmed by the owner).
- The preview shows 1920 x 1080, 60 fps and 10 Mbps while the screen is shared at the defaults.
- The page plays no audio at any time.
- The wordmark shows "Lan" in the accent color and the rest in the ink color, in lower and upper case exactly as `LanternCast`.

States not drawn, because LCS-D6 asks for the sharing state and the guest has one page: the same page before the screen is shared, where the Screen row shows a Share screen button instead of Stop sharing. The owner can ask for it as its own sketch.

## 2. Host window

File: `host-window.png` (source `host-window.html`).

Plain words: the host starts the app and sees everything on one window. At the top right, the network chip shows the active network and its address, and says it works without internet. The speaker link has a Copy link button, a New link button and a QR code. The OBS source shows the `http://localhost` address to paste into a Browser Source, with the size and the audio setting. The scene preview shows what OBS shows: the speaker's screen full frame, and the camera in a corner when it is on. The speakers list shows each speaker, what they send, and Mute and Remove.

Numbers in the sketch:

1. Speaker link, copy, new link, QR code.
2. OBS source address and how to set it up in OBS.
3. Scene preview with resolution, fps, bitrate and latency.
4. Speakers list; Mute and Remove are marked "after the core" (Phase 3 in the roadmap).
5. Network chip.

Measurable acceptance criteria:

- Opening the app shows the speaker link and the OBS address without any click or setting.
- Copy link and Copy address put the exact text shown on the clipboard.
- The network chip shows the address of the active network and changes within 5 seconds after the network changes (for example Wi-Fi to hotspot); the speaker link changes with it.
- The window works with no internet connection.
- The wordmark follows the same case and color rule as the speaker page.

Assumptions the owner should check:

- The OBS address path `/scene` and the port 8443 are placeholders.
- The scene layout (screen full frame, camera in a corner) is a placeholder until the owner answers LCS-Q7.
- Mute and Remove, the latency chip and the multi-speaker list belong to Phase 3; the sketch shows them so the owner sees where they go.
