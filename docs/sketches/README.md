# LanternCast approved sketches

Status: approved by the owner on 2026-12-17. Each picture below is the reference for its screen. UI code starts in Phase 2 and its report includes a screenshot compared side by side with the approved picture (LCS-D7, rule 4 in `docs/baseline/lanterncast.hallucination.md`).

Sources: `docs/baseline/lanterncast.introduction.md`, `docs/baseline/lanterncast.roadmap.md`, and the decisions LCS-D8 to LCS-D12. The owner's words are quoted in those entries.

Look: the direction the owner named Daylight. Warm white page, ink text, one accent color. The accent color is used for "Lan" in the wordmark and for switches that are on, and never for capital letters. Wordmark: `LanternCast`, with "Lan" in the accent color. Text sizes are 13 px or more. The HTML behind each picture is in `source/`.

Placeholders that Phase 1 and Phase 2 replace with real values: port 8443, the address path `/scene`, the sample numbers (1920 x 1080, 60 fps, 9.8 Mbps, 80 ms) and the sample address 192.168.1.10.

## 1. Speaker page, sharing state

File: `speaker-sharing.png` (source `source/speaker-sharing.html`).

Plain words: the speaker opened the link and passed the browser warning with the host's spoken help (LCS-D8), so the app shows no guide. The stage shows the shared screen. A floating dock below it holds three toggles, each with a small switch inside: Microphone, Camera and Screen audio, then Stop sharing. Each of the microphone and camera toggles opens a list of devices. The page only sends.

Numbered parts:

1. Wordmark and the line "Connected to the host".
2. Stage with the shared screen. A badge at its top left shows the real size, frame rate and bitrate being sent. When the camera is on, its picture sits small in the bottom right corner of the stage.
3. Microphone toggle with its device list (opened in the picture).
4. Camera toggle with its device list.
5. Screen audio toggle.
6. Stop sharing.
7. The line "This page only sends. It never plays sound."

Measurable acceptance criteria:

- On first load the Microphone, Camera and Screen audio switches are off (LCS-D10).
- Share screen opens the browser's own picker within 1 second of the click; after a choice the page shows this sharing state within 2 seconds.
- The badge shows the real values being sent and updates at least once per second.
- Turning a switch off stops that input being sent within 1 second.
- The device lists show the names the browser reports; choosing another device changes what is sent within 2 seconds.
- The Screen audio toggle is enabled only when the browser reports that it can capture audio for the chosen surface. Otherwise it is off, disabled, and its label reads "Not available in this browser" (owner's choice, LCS-D12).
- Stop sharing returns the page to the state before sharing within 1 second and keeps the Microphone and Camera switch positions.
- The page plays no audio at any time.
- Every toggle and button can be reached with Tab and used with Space or Enter, and shows a visible focus mark.
- The wordmark reads `LanternCast` with "Lan" in the accent color and the rest in the ink color.

## 2. Speaker page, before sharing

File: `speaker-before-sharing.png` (source `source/speaker-before-sharing.html`).

Plain words: the same page before the screen is shared. The stage shows the line "Ready when you are", a sentence about what to do, and a Share screen button. The dock has the same three toggles, all off, and a Share screen button in place of Stop sharing.

Numbered parts:

1. Wordmark and the line "Connected to the host".
2. Stage text and the Share screen button.
3. Dock: Microphone, Camera and Screen audio toggles, all off, and Share screen.
4. The line "Screen audio is only available when your browser allows it. This page only sends."

Measurable acceptance criteria:

- All three switches are off on first load, and switching them on before sharing keeps them on after sharing starts.
- The two Share screen buttons do the same thing.
- If the browser cannot capture audio for screens at all, the Screen audio toggle is disabled and its label reads "Not available in this browser".
- All criteria of the sharing state on keyboard use, focus and wordmark apply.

## 3. Host window, setup view

File: `host-setup.png` (source `source/host-setup.html`).

Plain words: what the host sees first. One calm column. A box holds the speaker link in large type with Copy link, New link and a QR code. Under it, three steps: the link is ready (with a one-line hint about the browser warning), add the OBS source once (address and Copy address, with the Browser Source setting), and waiting for a speaker. The window switches to the live view when the first speaker connects (owner's choice, LCS-D12).

Numbered parts:

1. Wordmark and the network line "Wi-Fi 192.168.1.10, works without internet".
2. Link box with Copy link, New link and the QR code.
3. Step "Link is ready" with the hint.
4. Step "Add the OBS source once" with the address and Copy address.
5. Step "Waiting for a speaker".

Measurable acceptance criteria:

- Opening the app shows this view with the link and the OBS address, without any click or setting.
- Copy link and Copy address put exactly the text shown on the clipboard.
- New link makes a new link and the old one stops working.
- The network line shows the address of the active network and changes within 5 seconds after the network changes (for example Wi-Fi to hotspot); the link changes with it.
- Everything works with no internet connection.
- When the first speaker's stream starts, the window shows the live view within 2 seconds.

## 4. Host window, live view

File: `host-live.png` (source `source/host-live.html`).

Plain words: what the host sees while a speaker presents. The stage is the one ready-made scene that OBS shows (LCS-D10): the speaker's screen full frame and, when the speaker's camera is on, the camera small in the bottom right corner, which the host can hide with Camera in scene (LCS-D12). A dock below holds the speaker's name with a sound level, a Sound switch, a Camera in scene switch, Remove, and a button that brings back the link and the OBS address.

Numbered parts:

1. Wordmark and the network line.
2. Stage with the scene, and a badge with size, frame rate, bitrate and delay.
3. Speaker name with a sound level bar.
4. Sound switch: on means the speaker is heard; off removes the speaker's sound from the scene.
5. Camera in scene switch.
6. Remove.
7. Link and OBS address button. Its popover is not drawn; it holds the same two Copy buttons as the setup view.

Phase 1 and 2 build parts 1, 2 (stage and badge with real numbers) and 7. Parts 3 to 6 (sound level, Sound, Camera in scene, Remove, and the delay figure) belong to Phase 3 in the roadmap.

Measurable acceptance criteria:

- The stage shows what the OBS page shows, with no visible difference other than size.
- The badge updates at least once per second.
- Phase 3: Sound off removes the speaker's sound from OBS within 1 second; Camera in scene off hides the camera picture in the scene within 1 second; Remove disconnects the speaker within 2 seconds.
- Link and OBS address brings back the two addresses with working Copy buttons.
- Not decided: what the window shows after the last speaker leaves (proposal: stay in the live view with the stage reading "Waiting for a speaker"). The owner is asked before Phase 3.
