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
| LCS-D8 | Certificate bypass is explained by voice, no guide screen | closed | LCS-D2 |
| LCS-D9 | Speaker page can turn on mic and camera by default | closed | LCS-D1 |
| LCS-Q6 | Mic and camera defaults, and how they reach OBS | open | LCS-D9 |

## Closed decisions

### LCS-D1: Core feature scope

- Decision: The core feature is: start the app, get a LAN link; the speaker opens it and their screen reaches OBS; works with no internet. The host control panel comes after it. Decided by the owner, 2026-12-17. Amended by LCS-D9: the speaker page also carries the microphone and the camera.
- Why: the owner chose this as the selling point [user].
- Rejected: the host control panel (preview, Go live, network stats) as the core - the owner chose the LAN link to OBS [user].

### LCS-D2: Self-signed certificate with a guide page

- Decision: The app serves HTTPS with its own self-signed certificate; the speaker passes the browser warning once (Advanced > Proceed), and the app shows a guide page before the warning. Decided by the owner, 2026-12-17. Amended by LCS-D8: the guide page is dropped; the speaker is told the steps by voice.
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

- Decision: The speaker page (its sharing state; the guide state was dropped by LCS-D8) and the host window each get a plain-word description, a sketch and measurable acceptance criteria; the owner approves the sketch before any code for that screen. Owner standing rule for all projects; recorded for this pack 2026-12-17.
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

### LCS-D8: Certificate bypass is explained by voice, no guide screen

- Decision: The app has no guide page or guide screen for the certificate warning. The host tells the speaker the bypass steps by voice. Decided by the owner, 2026-12-17. Owner's words: "cái này chỉ có thể hướng dẫn bằng miệng cho speaker thôi, ko cần làm UI".
- Why: the owner answered the question in LCS-Q4 (what "màn hình chờ" in the certificate answer meant) this way [user].
- Rejected: a guide page before the warning, and a waiting screen for the bypass - the owner said no UI is needed [user].

### LCS-D9: Speaker page can turn on mic and camera by default

- Decision: The speaker page must be able to turn on the microphone and the camera by default, not only share the screen. This replaces "no camera or mic" in LCS-D1's reading. Decided by the owner, 2026-12-17. Owner's words, first sentence: "mặc định phải bật được mic, cam." The owner's second sentence names the reference product and stays in the private reference layer, where the feature research is kept.
- Why: the owner asked for the features the current setup offers speakers to be covered [user].
- Open points: LCS-Q6.
- Rejected: screen-only speaker page - the owner wants mic and camera available [user].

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

### LCS-Q6: Mic and camera defaults, and how they reach OBS

The owner's answer on mic and camera (LCS-D9) leaves four points open:

1. "mặc định phải bật được mic, cam" can mean the speaker page turns the mic and camera on by default, or that the page offers them as controls the speaker can switch on. Which one?
2. Does the screen (or tab) audio also have to reach OBS, besides the mic?
3. Does OBS receive the screen, the camera and the mic as separate sources (one Browser Source each) or as one scene the host arranges?
4. Does the speaker need to choose a microphone and a camera from a list, or does the page use the browser's default devices?

- Recommendation: ask the owner before the speaker page sketch is drawn; the answers change the page layout and the Phase 1 spike.