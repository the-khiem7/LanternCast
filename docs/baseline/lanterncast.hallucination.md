---
baseline_schema: "3.1.0"
pack: "lanterncast"
document: "hallucination"
status: "active"
updated: "2026-12-17"
code_ref: "unknown"
---

# LanternCast - Hallucination

## Entry index

| ID | About | Status | Related |
|---|---|---|---|
| LCS-D1 | Core feature scope | closed | - |
| LCS-D2 | Self-signed certificate with a guide page | closed | LCS-Q1, LCS-Q2 |
| LCS-D3 | Media path through the host app | closed | - |
| LCS-D4 | Tech stack | closed | - |
| LCS-D5 | Name and logo | closed | - |
| LCS-D6 | Sketch approval before UI code | closed | - |
| LCS-D7 | Information must not drift between people | closed | LCS-D6 |
| LCS-Q1 | Screen capture after certificate bypass | open | LCS-D2 |
| LCS-Q2 | Fallback when bypass is blocked | open | LCS-D2 |
| LCS-Q3 | `.local` mDNS candidates | open | LCS-D3 |
| LCS-Q4 | Meaning of "màn hình chờ" in the certificate answer | open | LCS-D2 |
| LCS-Q5 | Does the speaker's shared screen carry audio | open | LCS-D1 |

## Closed decisions

### LCS-D1: Core feature scope

- Decision: The core feature is: start the app, get a LAN link; the speaker opens it and their screen reaches OBS; works with no internet. The host control panel comes after it. Decided by the owner, 2026-12-17.
- Why: the owner chose this as the selling point [user].
- Rejected: the host control panel (preview, Go live, network stats) as the core - the owner chose the LAN link to OBS [user].

### LCS-D2: Self-signed certificate with a guide page

- Decision: The app serves HTTPS with its own self-signed certificate; the speaker passes the browser warning once (Advanced > Proceed), and the app shows a guide page before the warning. Decided by the owner, 2026-12-17.
- Why: `getDisplayMedia` requires a secure context; offline there is no public DNS or public certificate for a LAN IP, and installing a local CA on the speaker's laptop needs admin rights, which the no-install constraint forbids [agent].
- Rejected: another approach than the one-time bypass - the owner accepted the bypass [user].

### LCS-D3: Media path through the host app

- Decision: Media goes through the host app: the speaker sends one stream, the app forwards it unchanged to OBS and the preview. Decided by the owner, 2026-12-17.
- Why: the speaker's laptop uploads once however many viewers there are [agent].
- Rejected: direct peer-to-peer from the speaker's browser to OBS - the owner chose through the host [user].

### LCS-D4: Tech stack

- Decision: Go + pion/webrtc v4 + Wails v3, with Go's standard library for certificate generation and goobs for obs-websocket. Decided by the owner, 2026-12-17.
- Why: the hardest part is the forwarding unit; pion is a mature pure-Go WebRTC stack with a broadcast example and interceptors for NACK, PLI and TWCC; single executable; same stack as the owner's other Go projects [agent].
- Rejected: Rust + webrtc-rs + Tauri - the owner chose Go [user]. Electron + mediasoup - the owner chose Go [user].

### LCS-D5: Name and logo

- Decision: The name is `LanternCast` everywhere. The logo shows "Lan" in a different color from the rest; "Lan" is never emphasised by capital letters. Decided by the owner, 2026-12-17.
- Why: the owner wants the LAN emphasis carried by color, not by text [user].
- Rejected: `LANternCast` with capitals - the owner chose color over capitals [user]. StreamKit, LanStage, Landline, LanyardCast and other candidates - the owner chose LanternCast [user].

### LCS-D6: Sketch approval before UI code

- Decision: The speaker page (guide state and sharing state) and the host window each get a plain-word description, a sketch and measurable acceptance criteria; the owner approves the sketch before any code for that screen. Owner standing rule for all projects; recorded for this pack 2026-12-17.
- Why: text alone drifted between owner, analyst, orchestrator and workers on an earlier project [user].

### LCS-D7: Information must not drift between people

- Decision: The pack and the owner's own words are the source of truth; a summary is only a pointer. Standing owner rule, instruction 2026-12-17, first sentence verbatim: "Nhớ đảm bảo rằng ko bị `tam sao thất bản ` khi thông tin được truyền qua nhiều người." The rest of the owner's sentence names an earlier project and stays in the private reference layer. The seven working rules below follow from it.
- Why: on an earlier project a text-only spec passed owner to analyst to butler to orchestrator to workers was built as a full-screen grid instead of a small panel by the cursor [user].
- Rules:
  1. Workers read the pack files and the private owner brief themselves. A handoff or spec that paraphrases them is only a pointer.
  2. A worker spec cites pack sections by path and identifier and copies acceptance criteria verbatim, never reworded.
  3. An owner message passed down the chain is quoted verbatim first, then explained if needed.
  4. A screen with a visual interaction needs an owner-approved sketch before code (LCS-D6); a worker report on UI work includes a screenshot compared side by side with the approved sketch.
  5. Before building any phase, the orchestrator writes its own understanding of that phase back to the butler, and the owner confirms it.
  6. When the owner changes a spec, the pack changes first, then workers receive the new pack reference.
  7. When anything is unclear, ask the owner and record the answer verbatim in the pack.
- Rejected: none.

## Open questions

### LCS-Q1: Screen capture after certificate bypass

Do Chrome and Edge allow `getDisplayMedia` on an HTTPS page whose self-signed certificate the user bypassed?

- Recommendation: test first in the Phase 1 spike on both browsers; everything else depends on it.

### LCS-Q2: Fallback when bypass is blocked

What does the app offer when a company policy removes the Proceed option?

- Recommendation: record the case in Phase 1; candidates are an online mode with a real certificate when internet exists, or a browser flag that marks the origin as secure. Decide with the owner after the spike.

### LCS-Q3: `.local` mDNS candidates

Chrome may hide local IPs behind `.local` mDNS ICE candidates. Does the host still connect on Wi-Fi and on a hotspot?

- Recommendation: rely on peer-reflexive candidates learned from the speaker's connectivity checks; verify in Phase 1.

### LCS-Q4: Meaning of "màn hình chờ" in the certificate answer

The owner's answer on the certificate was: "Chấp nhận, app hướng dẫn bằng màn hình chờ". The pack reads it as a guide page shown before the browser warning (LCS-D2). "màn hình chờ" can also mean a waiting or holding screen. Which screen does the owner mean, and where does it appear: on the speaker's laptop, in the host window, or in OBS?

- Technical note: a page on the same HTTPS origin cannot show before the warning, so a guide before the warning has to be served on a separate plain-HTTP address or port, or the guide appears after the first bypass. The choice depends on the owner's answer.
- Recommendation: ask the owner before the speaker page sketch is final.

### LCS-Q5: Does the speaker's shared screen carry audio

The brief says "Đường truyền video/audio" and OBS "Control audio via OBS". The pack says the speaker page has no camera or mic and only sends. Should the shared screen or tab audio (slide video, demo sound) reach OBS?

- Recommendation: ask the owner; `getDisplayMedia` can carry tab or system audio depending on browser and OS, so it affects the Phase 1 spike.