---
baseline_schema: "3.1.0"
pack: "lanterncast"
document: "roadmap"
status: "active"
updated: "2026-12-18"
code_ref: "unknown"
---

# LanternCast - Roadmap

## Status

| Phase | Scope | Depends on | Status |
|---|---|---|---|
| Phase 1 | Spike: capture after bypass, forward 1080p60 to OBS | - | done, closed by the owner (LCS-D20); see "Phase 1 result" |
| Phase 2 | Core: server, speaker page, forwarding, OBS source | Phase 1 | in progress, started by the owner (LCS-D21) |
| Phase 3 | Host control panel | Phase 2, sketch approved | planned |
| Phase 4 | Network helpers, OBS automation | Phase 2 | planned |
| Phase 5 | Packaging, single exe | Phase 3, Phase 4 | planned |

## Phase 1: Spike

Answer the capture-after-bypass question (answered for one company laptop in LCS-D15), LCS-Q3 (mDNS candidates) and record data for LCS-Q2 (blocked bypass), all in `lanterncast.hallucination.md`.

- Self-signed HTTPS on the LAN IP; open it in Chrome and Edge, bypass the warning, call `getDisplayMedia`, and also `getUserMedia` for the microphone and the camera (LCS-D9).
- pion receives the stream and forwards it to an OBS Browser Source at `http://localhost`.
- Run on Wi-Fi with no upstream and on the host laptop's hotspot.

Acceptance:
- Screen capture works after the bypass on Chrome and Edge, or the failure is recorded.
- OBS shows 1920x1080 at 60 fps near 10 Mbps; glass-to-glass latency, host CPU and speaker CPU are measured and recorded here.

Verification gate: a real speaker laptop and a real OBS, not a build or a loopback test.

Order of the real-machine runs: run A (capture on the speaker laptop, LAN), then a light pre-check of the forwarding path with the owner's home server as a second sender (LCS-D14, its own yes and write-back first), then run B (forwarding with pion and OBS), proposed in two parts: B1 with the speaker page in a browser on the host PC itself and the real OBS on that PC (no firewall rule, a one-time module download and a temporary OBS scene collection), then B2 with the company laptop as the speaker over the LAN (adds the UDP firewall rule); then run C (measurements on a router without upstream and on the hotspot).

### Phase 1 result (closed 2026-12-18, LCS-D20)

Proven:
- Capture after the certificate bypass: on a company laptop on the LAN, Chrome 158 and Edge 159 allowed screen (1920 x 1080 at 60 fps), screen with system audio, microphone and camera after Advanced and Proceed (LCS-D15).
- Forwarding through the host app with pion, packets unchanged, to one OBS Browser Source on the host PC: 1920 x 1080 at 52 to 57 fps and 9.4 to 10.9 Mbps, sound in the OBS mixer, the camera small in the bottom right corner, almost no packet loss (LCS-D18, LCS-D19).
- Delay on one PC (capture, encode, forward, decode, render in the OBS page): median about 165 to 200 ms, maximum about 240 ms (LCS-D19).
- Low CPU on the host at 10 Mbps: host app under 0.3 percent, OBS and its page under 4 percent of a 16-thread machine (LCS-D19).
- Two product rules learned: cap the camera (1.5 Mbps) and the microphone so the screen keeps its bitrate; avoid virtual cameras that give a black picture (LCS-D19). Media between a browser and the host app needs the host app on the PC's LAN address, not loopback (LCS-Q3 notes).

Not proven (skipped by the owner, LCS-D20):
- The delay over a real network and the CPU of a speaker laptop (run B2).
- Anything without internet: a router without upstream, the host laptop's hotspot (run C).
- The case of a company policy that removes Proceed (LCS-Q2), the `.local` names over the LAN (LCS-Q3).
- The home server pre-check is inconclusive (LCS-D14).
## Phase 2: Core

The core feature LCS-D1 on the simplest setup: one host, one speaker, no internet.

- Embedded HTTPS/WSS server, certificate covering every LAN IP, regenerated on IP change.
- Speaker page: no guide page (LCS-D8); mic and camera can be turned on by default and the screen can be shared (LCS-D9, LCS-D10: switches, device lists, screen audio when the browser allows); screen 1080p60 10 Mbps; send only.
- Forwarding through the host (LCS-D3) with NACK, PLI and bandwidth feedback.
- OBS page at `http://localhost`, 1920x1080, with audio.

Acceptance:
- A speaker who opens the link on the same Wi-Fi or hotspot reaches OBS within 30 seconds of opening it, bypass included.
- The stream stays up for a few minutes. Checked in the real run on the host PC; the company laptop only if the owner asks later.
- The owner dropped the earlier lines (internet unplugged, router losing upstream mid-session): "Bỏ điều kiện này" (LCS-D21).

## Phase 3: Host control panel

The host window and speaker page sketches are approved (LCS-D12, `docs/sketches/README.md`).

- Preview several speakers, Go live, kick, mute, fps/bitrate/latency, holding screen on disconnect, auto reconnect.

## Phase 4: Network helpers and OBS automation

- Detect the active adapter, QR code, short link, one-time Windows Firewall rule.
- obs-websocket v5: create the Browser Source and switch sources.

## Phase 5: Packaging

- One Windows executable; WebView2 is the only runtime prerequisite.

## Gate for every phase (LCS-D7)

Before a phase is built, the orchestrator writes its understanding of the phase back to the butler and the owner confirms it. Workers receive a pointer to this file and to the decision entries, not a rewritten spec.

## Risks

- Company browser policy may remove the certificate Proceed option (LCS-Q2).
- Capture after the bypass was verified on one company laptop in Chrome and Edge (LCS-D15); other policies may differ.
- Known limits at the close of Phase 2 step 7 (LCS-D22), all UNPROVEN on real OBS:
  - The camera in OBS 30.1.2 after the fix: in R1 the camera box never appeared in OBS (3 of 3) while the same page in Chrome showed it; the fix (reading the camera's flow from its own receiver) was tested only on loopback.
  - Recovery from the black picture after a reconnect: R1 run 3 and the whole of R2 stayed black until the browser source was refreshed; the fix (a new OBS connection for every speaker session, `epoch` in `/presence`) was tested only with mocks and headless Chrome.
  - The 30 second line timed by a person: only the app's part was measured, under 1 s from the Share click to the first media forwarded; the whole-run times 202, 41.3 and 103.8 s were the automation's own latency.
  - 60 fps at 10 Mbps on a moving screen: 10 Mbps is only a cap; the real run sent a static screen at 32 to 33 fps and 0.5 to 2 Mbps (OBS itself rendered 60 fps). The moving-screen check (`/s/motion`, `LCScene.fpsCheck`) was not run in real OBS.
  - The company laptop was never run as a speaker over the LAN.

## Next action

- Phase 1 is closed (LCS-D20). The owner started Phase 2 on 2026-12-18 and allowed the one-time download of Wails v3 and its dependencies (LCS-D21).
- Phase 2 step 7 is closed (LCS-D22) on the evidence of the real R1 and R2 run on the host PC (3 x R1, 1 x R2, real OBS 30.1.2) plus the loopback fixes below. The owner declined a re-run in real OBS. No further real run is planned; the known limits are listed under Risks and are UNPROVEN on real OBS. Nothing is pushed and there is no remote; a push or release needs the owner's go.
- Step 7 fixes after runs R1 and R2 on the host PC (2026-12-18, loopback only, not yet re-run in real OBS): (1) camera: the scene page no longer reads `mid` from the stats; the camera's flow is read from the receiver of the track it got in `ontrack` (`RTCRtpReceiver.getStats`, bytes of its video inbound-rtp; decoded frame count of the camera element as a fallback), and the screen entry for the host window's badge is found by ssrc through its receiver; `setCameraVisible` is unchanged; the camera box stays 384x216 bottom right (headless Chrome: x 1512, y 840). (2) black picture after the third connect: cause not proven (no real OBS here). The likely mechanism is that the one OBS receiving connection stayed open across speakers, so its receiver state met a new speaker's random RTP sequence, timestamp and VP8 picture ids. The page now starts a new connection for every speaker session: `/presence` returns `{"live":..., "epoch":n}`, `epoch` grows each time a speaker starts streaming, and the page reconnects when it sees live after not live or a new epoch while live (the first answer is only a baseline). Tested with a mocked leave and join repeated 6 times (node, fake RTCPeerConnection) and with headless Chrome against the real host with mocked media, 6 rounds, picture and camera shown each time. (3) timing log: one `first-rtp-received <label>` and one `first-rtp-forwarded-to-obs-page <label>` line per track (screen, screen-audio, mic, camera). (4) fps: see below.
- Step 7 fps finding: the speaker page already sets `contentHint = "detail"`, `maxBitrate` 10 Mbps and `maxFramerate` 60 on the screen sender; no setting was changed. Chrome's screen capture produces frames only when the picture changes, so a mostly static screen sends fewer frames and few bits: R2 measured 32 to 33 fps at 0.5 to 2 Mbps. The 10 Mbps is a cap, not a rate. Owner decision: up to 60 fps with a 10 Mbps cap is enough. For the real re-run: share a moving screen (`/s/motion`) and open `/scene?stats=1`; the page shows "moving-screen check" and passes when the median of the last 10 one-second frame rates is at least 54 fps (`LCScene.fpsCheck`). A still screen is not judged. Whether `"motion"` would hold 60 fps under CPU load is untried.
- Step 6 done 2026-12-18 (commit 5377af9): run option `-lan` (off by default; speaker link and signalling on the active private IPv4 address, media UDP 50000 to 50100 on that address, OBS page stays on 127.0.0.1:8090; no firewall rule is created) and `-timing-log <file>` (one line per arrival step). Checks on the tree at that commit: `go vet` clean, `go test ./...` 52 Go tests pass, 0 fail, 0 skipped; 23 node tests pass; build with `scripts/build.ps1` succeeds. Final side-by-side comparison of the four screens and the OBS page in headless Chrome with mocked media on loopback: no deviation beyond these. Speaker page: a chevron button per device list; the stage shows the test canvas, the badge shows measured values (60 fps and 5.9 Mbps on the speaker page, 59 fps and 7.8 Mbps in the host window) and real device names instead of the sample ones; the camera box is absent because the camera was off. Host setup: real 8-character link id at 21 px, real scannable QR code, OBS port 8090 instead of the sketch's placeholder 8443, heading and box about 8 px higher. Host live: no delay figure and no speaker name, Sound, Camera in scene or Remove (Phase 3), shortened footer line. The real Wails window, real LAN, real OBS and real devices are untried.
- Step 5 done 2026-12-18 (commit 3eda442): OBS page at `/scene`, 1920x1080, transparent background, screen full frame, camera 384x216 bottom right, audio at fixed level 1, `window.LanternScene.setCameraVisible`, empties when the speaker leaves. Proven in headless Chrome with mocked media only; real OBS, media over the LAN address and a real 10 Mbps stream wait for step 7.
- Step 4 done 2026-12-18 (commit f1ee504): host window with setup view (link, QR, Copy, New link, network line) and live view (stage, badge, link and OBS address popover); live view replaces setup 141 ms after the first stream; criteria met within harness limits (headless Chrome, fake interfaces, mocked media). The real Wails window and the real LAN are untried. After the last speaker leaves the window keeps the live view and hides the badge; this is undecided and the owner is asked before Phase 3 (LCS-D12).
- Step 3 done 2026-12-18 (commit b60036b): real speaker page at `/s/<id>`, both states rendered in headless Chrome with mocked media next to the approved pictures, every criterion met within the mock limits; real picker, real 10 Mbps and real devices wait for step 7. One deviation from the sketch: a small chevron button per device list so the list is reachable by keyboard; reported to the butler.
- Step 2 done 2026-12-18 (commit 9e1442a): LAN address set detection (2 s poll, change event under the 5 s limit), certificate regenerated only when the set changes; active address is the first private IPv4 of an up interface, untested on a multi-adapter PC until step 7.
- Step 1 done 2026-12-18 (commits 3e0d9d1, aeaf9f7, e7c9935): spike code moved into `internal/host`, Wails v3 beta.8 skeleton builds, tests pass, layout in `lanterncast.sourcecode.md`.

## Resume notes (how work is done here)

- Decision rules: LCS-D7 (no drift; workers read the pack and the private brief themselves; acceptance lines copied verbatim), LCS-D17 (small reversible questions to the butler with a recommendation, big ones to the owner through the butler with a write-back). Real-machine writes (firewall, Windows settings, clipboard, real network, owner profile or OBS profile) need a per-run yes with backup and rollback.
- Phase 2 write-back as sent: goal and acceptance from "Phase 2: Core" above; approved designs in `docs/sketches/README.md`; steps: (1) app skeleton, (2) network and certificate with regeneration on address change, (3) real speaker page, (4) host window setup view plus the live stage and badge and the link button, (5) OBS page, (6) tests and screenshot comparison with the sketches, (7) real runs at the end, each with its own yes: host PC with OBS, company laptop over the LAN, the acceptance runs without internet and with the hotspot. During development: loopback listeners only, no firewall rule; the app does not add its own firewall rule before Phase 4. Ports: 8443 for the speaker link, 8090 for the OBS page.
- Spike lessons to carry into Phase 2: media must use the PC's own LAN address (a browser never offers loopback); cap camera (1.5 Mbps) and microphone so the screen keeps 10 Mbps; avoid virtual cameras; send a keyframe request when a viewer joins; multicast DNS on would open a socket on all addresses, so it stays off unless decided otherwise.
- Test practice that worked: build with `scripts/build.ps1` (scripts are blocked on this machine, so it runs with a one-process execution policy bypass); temporary firewall rules created by an elevated script with a name prefix `LanternCast spike`, the policy exported first, deleted by name and checked to 0 left with the same total; OBS profile folder backed up and restored to 0 differences; Chrome in a throwaway profile; desktop automation needs extra browser flags to reach page content; no screenshot of the owner's camera or desktop is kept or quoted.
- Commits use the commit-composer convention; nothing is pushed; there is no remote.
