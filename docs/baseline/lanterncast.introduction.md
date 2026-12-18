---
baseline_schema: "3.1.0"
pack: "lanterncast"
document: "introduction"
status: "active"
updated: "2026-12-17"
code_ref: "unknown"
---

# LanternCast - Introduction

Name: **LanternCast** everywhere (repository, folder, binary, display name). The logo highlights "Lan" with a different color, never with capital letters (LCS-D5 in `lanterncast.hallucination.md`).

## Pain points

- Routing a speaker's screen through a video meeting service to the streaming laptop compresses the video twice and depends on internet bandwidth, so the stream stutters and lags.
- Browser-based peer-to-peer tools can be forced onto the LAN, but loading their page and completing the connection handshake still needs internet. When the router loses its upstream connection, the session breaks.
- Their join links are long parameter strings rebuilt by hand for each event, with room names and passwords in the URL.

## Problem

No app lets an event host start one program and immediately have a LAN link for speakers, a source for OBS Studio and a control panel, while working with no internet (router without upstream, or the host laptop's mobile hotspot) and without installing anything on the speaker's laptop.

## Example situation

1. The host starts LanternCast. It shows `https://192.168.1.10:8443/s/abc` and a QR code.
2. The speaker opens the link in Chrome. The host has told the speaker by voice how to pass the certificate warning once (Advanced > Proceed) (LCS-D8).
3. The speaker page lets the speaker switch on the microphone and the camera and share a screen (LCS-D9, LCS-D10).
4. The host sees a preview with fps and bitrate and presses Go live. OBS shows the speaker's screen.
5. The router loses internet mid-session; the video keeps running.

## Hard constraints (owner)

1. The speaker's laptop is a company machine: no third-party software may be installed on it.
2. The speaker only opens one link in Chrome or Edge.
3. Video and audio travel directly over the LAN for low latency and high bitrate.
4. Works with no internet: a router without upstream, or the host laptop's mobile hotspot.

## Core feature (selling point)

Start the app, get a LAN link; the speaker opens it and their screen reaches OBS; works with no internet (LCS-D1).

Simplest setup the core must work on: one host laptop, one speaker, one Wi-Fi network or hotspot, no internet.

## Current truth

- A small spike exists (Go standard library only): an HTTPS test server with a bare capture test page, which listens on loopback or on one chosen private LAN address. Capture after the certificate bypass works in Chrome and Edge on one tested company laptop (LCS-D15). The spike also forwards the speaker's screen, microphone and camera with pion to an OBS page, tested with the real OBS on the host PC at about 10 Mbps (LCS-D18, LCS-D19). Phase 1 is closed (LCS-D20). Phase 2 step 1 is done: the spike's server and forwarding code live in `internal/host` and a Wails v3 app skeleton builds (not run); see `lanterncast.sourcecode.md`. The product (host window, real speaker page, OBS page) is not built. Sketches for the speaker page and the host window are approved (LCS-D12, docs/sketches/README.md). Everything else below is planned.

## Target

### Core (MVP)

- Embedded HTTPS and WSS server. The app generates its own certificate covering every LAN IP and regenerates it when the IP changes (for example Wi-Fi to hotspot).
- Speaker page: no guide page (LCS-D8). The page can turn on the microphone and the camera by default, and share a screen (LCS-D9, LCS-D10: switches the speaker turns on, device lists, screen audio when the browser allows it). Screen default 1080p, 60 fps, 10 Mbps. The speaker only sends and never receives audio, so there is no echo in the hall.
- Media path through the host app (LCS-D3): the speaker sends one stream; the app forwards the RTP packets unchanged (no decode, no re-encode) to OBS and to the preview, with NACK retransmission, PLI keyframe requests when a viewer joins, and bandwidth feedback (REMB/TWCC) so the browser holds 10 Mbps.
- OBS source: an `http://localhost` page used as a Browser Source, 1920x1080, with audio controlled by OBS. `localhost` is a secure context, so OBS sees no certificate warning.
- LAN only: no STUN or TURN servers.

### After MVP

- obs-websocket v5: create the Browser Source and switch sources automatically.
- Host control panel: preview several speakers, Go live, kick, mute, fps/bitrate/latency, holding screen on disconnect, auto reconnect.
- Network helpers: detect the active adapter (Wi-Fi, Ethernet, hotspot), QR code, short link, one-time Windows Firewall rule.
- Fallback when a company browser policy blocks the certificate warning bypass.

## Constraints

- Screen capture in the browser (`getDisplayMedia`) needs a secure context. Offline, no public certificate can cover a LAN IP, so the speaker passes a self-signed certificate warning once (LCS-D2). Capture after that bypass works on Chrome and Edge on one tested company laptop (LCS-D15).
- Public project material names no other product as the source of the idea.
- Screens with a visual interaction (speaker page, host window) need a sketch the owner approves before code (LCS-D6, approved in LCS-D12).
- Brand, README and landing page are the orchestrator's work; the logo color rule in LCS-D5 applies.
