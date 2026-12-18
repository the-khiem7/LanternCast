---
baseline_schema: "3.1.0"
pack: "lanterncast"
document: "roadmap"
status: "active"
updated: "2026-12-17"
code_ref: "unknown"
---

# LanternCast - Roadmap

## Status

| Phase | Scope | Depends on | Status |
|---|---|---|---|
| Phase 1 | Spike: capture after bypass, forward 1080p60 to OBS | - | in progress: capture after bypass done (LCS-D15); forwarding code built and tested, forwarding to the real OBS works on the host PC at about 10 Mbps, 1920 x 1080 at 52 to 57 fps, with the camera and sound (LCS-D18, LCS-D19); the home server pre-check was tried and is inconclusive, the server being too weak for the browser image; no retry (LCS-D14); still open: delay and CPU with a real company laptop over the LAN (B2), run C (router without upstream, hotspot); B2, pre-check and run C wait for the owner's yes |
| Phase 2 | Core: server, speaker page, forwarding, OBS source | Phase 1 | planned |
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

## Phase 2: Core

The core feature LCS-D1 on the simplest setup: one host, one speaker, no internet.

- Embedded HTTPS/WSS server, certificate covering every LAN IP, regenerated on IP change.
- Speaker page: no guide page (LCS-D8); mic and camera can be turned on by default and the screen can be shared (LCS-D9, LCS-D10: switches, device lists, screen audio when the browser allows); screen 1080p60 10 Mbps; send only.
- Forwarding through the host (LCS-D3) with NACK, PLI and bandwidth feedback.
- OBS page at `http://localhost`, 1920x1080, with audio.

Acceptance:
- With internet unplugged, a speaker who opens the link reaches OBS within 30 seconds of opening it, bypass included.
- The stream survives the router losing upstream mid-session.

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

## Next action

- Phase 1: step 1 (local Go scaffold) is done. Step 2, local part (HTTPS server and capture test page, tested on 127.0.0.1 only) is done; it does not answer the question about capture after the bypass on a speaker's laptop. Step 2 on the LAN is done: capture works after the bypass on the tested company laptop (LCS-D15). Steps 3 and 4 touch the real machine and network (port, firewall, hotspot, real laptop and OBS) and each run needs the owner's yes, with backup and rollback.
- Phase 2 starts only after Phase 1 and a confirmed write-back of the phase.
