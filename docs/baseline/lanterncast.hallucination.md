---
baseline_schema: "3.1.0"
pack: "lanterncast"
document: "hallucination"
status: "active"
updated: "2026-12-18"
code_ref: "unknown"
---

# LanternCast - Hallucination

## Entry index

| ID | About | Status | Related |
|---|---|---|---|
| LCS-D1 | Core feature scope | closed | LCS-D9 |
| LCS-D2 | Self-signed certificate with a guide page | closed | LCS-D8, LCS-D15, LCS-Q2 |
| LCS-D3 | Media path through the host app | closed | - |
| LCS-D4 | Tech stack | closed | - |
| LCS-D5 | Name and logo | closed | - |
| LCS-D6 | Sketch approval before UI code | closed | - |
| LCS-D7 | Information must not drift between people | closed | LCS-D6 |
| LCS-D8 | Certificate bypass is explained by voice, no guide screen | closed | LCS-D2 |
| LCS-D9 | Speaker page can turn on mic and camera by default | closed | LCS-D1 |
| LCS-D10 | Mic and camera switches, screen audio, one ready-made OBS scene, device lists | closed | LCS-D9 |
| LCS-D11 | Speaker page visual direction chosen | closed | LCS-D6 |
| LCS-D12 | Sketches approved, scene layout and audio text | closed | LCS-D6, LCS-D10, LCS-D11 |
| LCS-D13 | Phase 1 run A, local part allowed, LAN part not yet | closed | LCS-D14, LCS-D15 |
| LCS-D14 | Light pre-check on the owner's home server before run B | closed | LCS-D13, LCS-Q3 |
| LCS-D15 | Capture after the certificate bypass works on the tested company laptop | closed | LCS-D2, LCS-Q2 |
| LCS-D16 | Phase 1 run B1 allowed: forwarding on the host PC with real OBS | closed | LCS-D3, LCS-D10, LCS-D14 |
| LCS-D17 | Who decides what: small questions go to the butler | closed | LCS-D7 |
| LCS-D18 | Forwarding with pion to the real OBS works on the host PC | closed | LCS-D3, LCS-D10, LCS-D16 |
| LCS-D19 | Run B1b results: 10 Mbps reached, camera fixed, delay on one PC | closed | LCS-D18 |
| LCS-D20 | Phase 1 closed by the owner, the LAN and offline runs skipped | closed | LCS-D15, LCS-D18, LCS-D19 |
| LCS-D21 | Phase 2 started, one-time download allowed, no-internet acceptance dropped | closed | LCS-D20, LCS-D17 |
| LCS-Q2 | Fallback when bypass is blocked | open | LCS-D2 |
| LCS-Q3 | `.local` mDNS candidates | open | LCS-D3 |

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
- Details: LCS-D10.
- Rejected: screen-only speaker page - the owner wants mic and camera available [user].

### LCS-D10: Mic and camera switches, screen audio, one ready-made OBS scene, device lists

- Decision: Four owner choices, 2026-12-17, quoted verbatim.
  1. Mic and camera: "Công tắc, speaker tự bật". They are switches the speaker turns on; they are not on by default.
  2. Screen or tab audio to OBS: "Có, nếu trình duyệt cho". Yes, when the browser allows it.
  3. In OBS: "Một cảnh dựng sẵn". One Browser Source shows one ready-made scene; there is no separate OBS source per speaker.
  4. Devices: "Chọn từ danh sách". The speaker picks the microphone and the camera from a list.
- Why: the owner chose these options for the open question on mic, camera and OBS routing that this entry closes [user].
- Consequences for design [agent]:
  - The host app still forwards each speaker's RTP unchanged (LCS-D3). The scene is put together in the OBS page: the page receives the forwarded streams from the host app and arranges them with HTML, so the host app does not decode or re-encode.
  - Audio: OBS sees one audio source for the whole page, so it has one volume fader for all speakers and the screen audio together. Per-speaker and per-track volume and mute must be done inside the page and driven from the host window (Phase 3). Until then the page plays every incoming audio track at a fixed level.
  - Cost: the OBS page decodes every visible stream inside OBS's browser, so host CPU and GPU use grows with the number of visible 1080p streams; Phase 1 measures it for one speaker.
  - Layout rules are new work: settled in LCS-D12.
- Rejected: one Browser Source per speaker or per stream - the owner chose one ready-made scene [user]. Mic and camera on by default - the owner chose switches [user].

### LCS-D11: Speaker page visual direction chosen

- Decision: The owner chose the direction named "Daylight" for the speaker page, 2026-12-17. Owner's words: "B Daylight". Daylight is a warm white page with a rounded stage for the shared screen and a floating dock of toggles. The agent adds a small switch shape inside each toggle, because the owner asked for switches (LCS-D10). The page before sharing (a Share screen button instead of Stop sharing) is drawn as its own picture for approval. The sketch itself still needs the owner's approval before UI code (LCS-D6).
- Host window: the owner said none of the four directions shown was usable. Owner's words: "ko có cái nào dùng đươc,". No reason was given. The host window is redrawn from the host's job in a new round, using the speaker page as the visual language.
- Why: owner choice on the design board [user].
- Rejected: the other speaker page directions shown in that round - the owner did not choose them [user].

### LCS-D12: Sketches approved, scene layout and audio text

- Decision: The owner approved the sketches on 2026-12-17, with these words.
  1. Speaker page, Daylight direction, two pictures (sharing, before sharing): "Duyệt".
  2. Host window layout, the one that shows a setup view and then a live view: "A Setup rồi live".
  3. Scene layout for one speaker (the speaker's screen full frame, the camera small in the bottom right corner, the host can hide it): "Đồng ý".
  4. Text when the screen audio is not available, "Not available in this browser": "Đồng ý".
- The approved pictures, numbered parts and measurable acceptance criteria are in `docs/sketches/README.md`. UI code starts in Phase 2.
- Why: owner choice on the design board [user].
- Not decided: what the host window shows after the last speaker leaves; the proposal is in `docs/sketches/README.md`, and the owner is asked before Phase 3.
- Rejected: the other host window layouts shown in that round - the owner chose the setup then live layout [user].

### LCS-D13: Phase 1 run A, local part allowed, LAN part not yet

- Decision: The local part of run A (the HTTPS server and the bare capture test page, tested only on 127.0.0.1 with no firewall rule and no LAN listener) is allowed. Owner's word: "Cho". Run A on the LAN is not allowed yet. Owner's words: "Chưa, hỏi lại sau khi phần local xong". After the local part is done and reported, the owner is asked again for the LAN part. Decided by the owner, 2026-12-17.
- Update, 2026-12-17: after the local part was reported done, the owner answered the question about the LAN part with: "Chưa, tôi sẽ báo khi có laptop speaker". The LAN part stays not allowed until the owner says that the speaker laptop is available and gives a yes.
- Update, 2026-12-17, later: the owner said the speaker machine is a company laptop with both Chrome and Edge, and chose to run the LAN part on the host PC with a temporary firewall rule. Owner's words: "Đồng ý cách 1". Scope of that yes: run A on the LAN only (TCP 8443, one inbound rule named "LanternCast spike" bound to the spike program in a temporary folder, profile Public because this network is Public, remote address limited to the local subnet, firewall policy saved first, rule deleted and checked afterwards, one administrator prompt clicked by the owner). It is not a yes for the pre-check or for runs B and C.
- Why: the owner wants to see the local results before a port is opened on the real network [user].
- Rejected: opening the LAN port now - the owner said not yet [user].

### LCS-D14: Light pre-check on the owner's home server before run B

- Decision: The owner approved, as a plan and not as a go for any run, a light pre-check between run A and run B, using the owner's home server on the same wired LAN as a second sending machine. Owner's words, 2026-12-17: "Phê duyệt phương án: sau Run A, chạy như một bước kiểm tra nhẹ trước Run B, có đồng ý riêng: một container tạm (1 CPU, 1,5 GB RAM), xóa sau khi xong, có giới hạn thời gian và dừng ngay nếu dịch vụ khác trên máy chủ chậm".
- Shape of the plan: one temporary container (1 CPU, 1.5 GB of memory) running a Chromium browser with fake devices as the sender; deleted afterwards; a time limit; stop at once if other services on the server slow down. A lower video profile (for example 720p at 30 fps, or a video file as the fake camera) and functional numbers only; these numbers do not count for the Phase 1 acceptance lines, which need the real speaker laptop. The Windows Firewall rule on the host PC is limited to the server's address. It cannot answer the capture questions (LCS-D15, LCS-Q2), because the devices are fake and the certificate warning is not the real one. It can exercise the forwarding path over a real wired network and the case of hidden local addresses (LCS-Q3).
- Update, 2026-12-18: the owner chose this step next (owner's words, the server's product name left out: "Thử nhẹ trên máy chủ"; the full quote is in the private reference layer); the butler approved the write-back with these conditions: no host network, no privileged mode, no mounted folders and no published port on the server; the server bot confirms the thresholds for load and free memory and that the other containers are not at risk before it starts, and may refuse or stop at any time; nothing is left on either side. On this PC two temporary rules are limited to the server's address. The OBS profile is not touched; the viewer is a browser page on this PC. The company laptop test and the run without internet still need their own yes.
- Result, 2026-12-18: run once and stopped by the server's load limit after about 2 minutes. The container started its virtual desktop, using about 1.1 GB of its 1.5 GB, and the server's 1-minute load rose from about 2.1 to 3.8 (limit 3.5 for three samples on 4 threads); no other container became unhealthy and memory stayed fine. The browser page never opened: no connection from the server reached the host app, so no media was sent and no forwarding number exists. Cleanup on both sides was checked: on the server the container lists, networks, volumes and images match the state before (one anonymous volume the image had created was removed); on the host PC 0 rules named LanternCast are left and the rule total equals the total before, nothing listens and the temporary files are deleted. Conclusion: inconclusive for the forwarding path; the cause is that this server is too weak to run this browser image safely next to its other services. No retry. The host app's log on the PC showed no request and no connection from the server's address during the run. A lighter sender (a small program instead of a desktop browser) would be another plan and needs its own decision. The company laptop test (B2) remains the real next test.
- Still needed (before the update above): the pre-check has its own yes when its turn comes, and a write-back first that says what is created on the server and on the host PC, the backup, the rollback, the time limit and the stop condition.
- Why: lighter risk than the real speaker laptop for the forwarding path, with a second machine on the LAN [user].
- Rejected: using it to answer the capture questions - it cannot [agent].

### LCS-D15: Capture after the certificate bypass works on the tested company laptop

- Decision: This is a test result, recorded as a closed entry. On a company laptop on the same Wi-Fi as the host, Chrome 158 and Edge 159 both allowed screen, microphone and camera capture on an HTTPS page served by the host app at its LAN address, after the speaker chose Advanced and then Proceed on the certificate warning. Test run 2026-12-17 with the spike server (run A on the LAN, LCS-D13). Owner's words about the result: "Cả chrome và edge hoạt động ổn hết".
- Numbers from the page and the server's reports (8 reports, all ok, 4 per browser):
  - Screen, window share: 1 video track, 1920 x 1080 at 60 fps.
  - Screen with audio: 1 video track (1920 x 1080 at 60 fps) and 1 audio track; the picker offered "Share with system audio" for a window.
  - Microphone: 1 audio track.
  - Camera: 1 video track, 640 x 480 at 30 fps.
  - The page reported a secure context over https at the host's LAN address in both browsers. Chrome showed the Chrome Tab, Window and Entire Screen choices.
- Limits: one laptop, one network (Wi-Fi with internet), one company policy. It does not show what a stricter company policy does (LCS-Q2 stays open), does not measure forwarding, delay or CPU (runs B and C), and shows a screen-share size and rate as the browser reports them, not as received by OBS.
- Why: the question whether capture works after the bypass is the base of the whole product (LCS-D2); the result is yes on this laptop [agent].
- Rejected: none.

### LCS-D16: Phase 1 run B1 allowed, forwarding on the host PC with the real OBS

- Decision: The owner approved run B1 on 2026-12-17, with the three conditions listed to the owner: (1) a one-time download of the pion library from the Go module proxy (a real network call; go.mod and go.sum change); (2) a temporary OBS scene collection named "LanternCast spike", with the OBS profile folder saved first and the collection deleted and compared with the original afterwards; (3) a spike listener on 127.0.0.1 only for the OBS page. Owner's words: "Phê duyệt, ngoài ra còn có thể dùng /orca-computer-use khi cần".
- Scope of B1: the speaker page runs in Chrome on the host PC itself, with the real screen, microphone and camera; the host app receives with pion and forwards the packets unchanged to the OBS page, which the real OBS shows as one Browser Source, 1920 x 1080, "Control audio via OBS". No firewall rule, no LAN listener. Orca-computer-use may be used for the OBS and browser windows, after focusing the window first.
- Update, 2026-12-17: the worker could not click inside the Chrome window with the background method. The owner chose the worker acting with foreground mouse and keyboard on the Chrome window for about 3 minutes, while the owner does not touch the mouse or keyboard. Owner's words: "cách 1". The mDNS option of the spike stays off for B1 (the owner did not object) and is turned on for B2.
- Update, 2026-12-17, second: media between Chrome and the host app on one PC needs the host app to use the PC's own LAN address, so the owner chose a temporary allow rule for this run only. Owner's words: "Cách 3: rule firewall tạm cho spike.exe, UDP 50000-50100, Public, chỉ mạng nội bộ, một lần bấm UAC". Plan: save the firewall policy first, add one inbound rule named with the prefix "LanternCast spike" (program = the spike exe in a temporary folder, UDP 50000-50100, profile Public, remote address limited to the local subnet, local address = the PC's own address), the owner clicks one administrator prompt, run B1, then delete the rule by name and show 0 rules left. The owner is told before any step that brings a window to the front.
- Update, 2026-12-18: the owner gave the go to run part 2 of B1 now, with the temporary rule as described, with the elevation done the way that works on this PC and with orca-computer-use as needed. Owner's words: "Máy để UAC thấp nhất, ko bị dính đâu. Cứ thực hiện, cần thì cứ dùng /orca-computer-use".
- Update, 2026-12-18: the owner approved a short re-run on this PC (B1b) with the same temporary rule: fix the camera picture, use a moving screen to reach about 10 Mbps, and measure the delay on this machine. Owner's words: "Chạy lại trên máy này, ngắn: sửa camera, màn hình chuyển động để đo 10 Mbps, đo độ trễ".
- Not allowed by this decision: B2 (the company laptop as speaker over the LAN, with a UDP firewall rule on the host PC), the home server pre-check, and run C. Each needs its own yes.
- Clarification given to the owner: the firewall rule in B2 would be on the host PC only; nothing is changed on the company laptop.
- Why: OBS runs on the host PC, so the host to OBS leg is local and can be tested first without any firewall change [user].
- Rejected: none.

### LCS-D17: Who decides what, small questions go to the butler

- Decision: Standing rule from the owner, 2026-12-18, relayed by the butler. The butler decides small, technical and reversible questions; the orchestrator sends such a question with a recommendation and the butler answers, and tells the owner afterwards. The owner decides only: anything public (push, release), deleting or rewriting data that cannot be recovered, money or accounts, real-machine writes that have a per-run rule (firewall, registry, credential store, Windows settings, clipboard, real network, owner profile or client configuration), a UI sketch or design pick, and a change of scope or product direction. For those the write-back (what, steps, backup, rollback, exit criteria) goes to the butler and the owner's yes is needed. When the pack already gives a direction for a small decision, the orchestrator decides it, records it in the pack and mentions it in one line in the next report. Messages to the butler are short: what moved, what was decided, what is needed.
- Why: the owner is tired of babysitting the process [user].
- Rejected: none.

### LCS-D18: Forwarding with pion to the real OBS works on the host PC

- Decision: This is a test result, recorded as a closed entry. Run B1 on 2026-12-18, on the host PC only (speaker page in Chrome on the same PC, real screen with system audio, microphone and camera; host app with pion; OBS 30.1.2 with one Browser Source, 1920 x 1080, "Control audio via OBS"; one temporary firewall rule UDP 50000-50100, deleted afterwards, 0 rules left; OBS profile restored with 0 differences).
- Results, in plain words:
  - The shared screen filled the whole frame in OBS, and a small camera box sat in the bottom right corner. The camera box showed no live picture (dark with one symbol); the camera stream was 1280 x 720 at about 31 fps but only about 0.09 Mbps, so the frames were probably dark or still. Cause not yet found.
  - OBS's Audio Mixer showed the Browser Source with its level moving while a test tone played: sound reaches OBS and OBS controls it.
  - Received at the OBS page: screen 1920 x 1080 at 58 fps; camera 1280 x 720 at 31 fps; 0 packets lost on every track; connection round trip about 0 ms.
  - The packets are forwarded unchanged (payload bytes proven in tests); a picture-loss request and a keyframe happened when the viewer joined.
  - Bitrate: the screen was mostly still, so only 0.14 to 0.92 Mbps was forwarded; the browser's own estimate stayed at 5.3 Mbps. 10 Mbps was not shown and needs a moving screen. Delay from glass to glass was not measured.
  - CPU, percent of the whole 16-thread machine over 90 seconds: host app 0.0 to 0.2, Chrome 1.4 to 9.0 (mostly about 2), OBS 0.0 to 0.9 plus its browser page 0.7 to 3.7. OBS ran at 60 fps with 0.5 to 0.7 percent.
- Candidate data (LCS-Q3): Chrome's speaker offer had host candidates on real addresses and no `.local` names (camera and microphone permission was given), and connected host to host on the Wi-Fi address. The OBS page offered only `.local` names and connected through a local host and a peer-reflexive candidate with multicast DNS off in the host app.
- Limits: one machine, speaker and host on the same PC, a mostly still screen, no company laptop over the LAN yet, no delay figure, no 10 Mbps figure.
- Open from this run: the camera showed no live picture in OBS; the 5.3 Mbps estimate and a 10 Mbps test with a moving screen; the delay measurement.
- Why: the forwarding path was the largest technical risk (LCS-D3, LCS-D4) [agent].
- Rejected: none.

### LCS-D19: Run B1b results, 10 Mbps reached, camera fixed, delay on one PC

- Decision: This is a test result, recorded as a closed entry. Run B1b on 2026-12-18 on the host PC only, with the same temporary firewall rule as in LCS-D18, deleted afterwards (0 rules left, the rule count equal to before), the OBS profile restored with 0 differences, all temporary files deleted. Elevation worked with no prompt on this PC.
- Camera: the picture was dark because the browser's default camera was a virtual camera that delivers a black picture (brightness 1 of 255 at the speaker, 2 at OBS). With the real colour camera the brightness was 59 to 130 (it changed with the lighting), the same at the speaker and at OBS, and the camera box showed in OBS. The test page now avoids virtual cameras, shows the camera in use and its brightness, and shows the OBS camera box only after its first frame. The camera is capped at 1.5 Mbps. Not covered: a browser that starts with a remembered virtual camera.
- Bitrate: at first the screen was limited by bandwidth (2 to 3 fps at about 2 Mbps), because the camera was also allowed 10 Mbps and took 3.5 Mbps of a 7.4 Mbps estimate. After the camera cap the screen sent 9.6 to 10.3 Mbps at 55 to 58 fps, 1920 x 1080; the estimate rose to 21 to 25 Mbps; OBS received 1920 x 1080 at 52 to 57 fps and 9.4 to 10.9 Mbps. Lesson for the product: the camera and microphone budgets must be capped so the screen keeps its bitrate.
- Packets lost: 11 screen packets and 1 audio packet once, then 0 on every track.
- Delay, measured on one machine with a time strip in the shared screen read from the OBS page (capture, encode, forward, decode and render in the page; one shared clock): at 10 Mbps minimum 134 to 174 ms, median 165 to 202 ms, 95th percentile 187 to 223 ms, maximum 202 to 240 ms. At the starved 2 to 3 fps the median was 240 to 280 ms. This is NOT the delay over a real network and does not include OBS's own output delay.
- CPU, percent of the whole 16-thread machine at 10 Mbps: host app 0.1 to 0.3, Chrome 3.3 to 5.1, OBS 0.1 to 0.3 plus its browser page 1.3 to 2.8.
- Sound: the test tone reached the OBS page (screen audio level up to 0.84).
- Candidates: the speaker connected host to host on the PC's Wi-Fi address with no `.local` names; the OBS page offered only `.local` names and connected as a local host with a peer-reflexive remote.
- Still not measured: the delay over a real network (run B2), OBS's own output delay, the camera at 1280 x 720 (this camera gave 640 x 480), a speaker laptop's CPU.
- Why: these numbers are the Phase 1 acceptance lines for one machine [agent].
- Rejected: none.

### LCS-D20: Phase 1 closed by the owner, the LAN and offline runs skipped

- Decision: The owner closed Phase 1 on 2026-12-18 and skipped the remaining runs: the company laptop as speaker over the LAN (B2) and the measurements without internet (run C). Owner's words: "Bỏ qua bước này, đủ cho giai đoạn này". The result is written in `lanterncast.roadmap.md`, "Phase 1 result".
- Limits that follow: the delay is measured only on one PC, there is no delay over a real network, no speaker laptop CPU, and no measurement without internet. The Phase 1 acceptance line "OBS shows 1920x1080 at 60 fps near 10 Mbps; glass-to-glass latency, host CPU and speaker CPU are measured and recorded here" is met only for one PC (52 to 57 fps, about 10 Mbps, delay and host CPU on one PC, no speaker CPU). Phase 2's acceptance lines (no internet, a router losing upstream) will be the first real test of the offline case.
- Why: the owner judged the evidence enough for this stage [user].
- Rejected: running B2 and run C now - skipped by the owner [user].

### LCS-D21: Phase 2 started, one-time download allowed, no-internet acceptance dropped

- Decision: On 2026-12-18 the owner (via the butler, item 34) started Phase 2 and allowed one download of Wails v3 and its dependencies. Owner's words: "Cho bắt đầu và cho tải (đề xuất)". The download is allowed once: the Go module proxy and the Wails v3 tool, no other download. The owner dropped the Phase 2 acceptance conditions with the internet unplugged and the router losing upstream mid-session. Owner's words: "Bỏ điều kiện này". The Phase 2 acceptance in `lanterncast.roadmap.md` is now: a speaker who opens the link on the same Wi-Fi or hotspot reaches OBS within 30 seconds of opening it, bypass included, and the stream stays up for a few minutes, checked in the real run on the host PC; the company laptop is used only if the owner asks later. The real runs of step 7 still need a write-back and a yes each. No push without the owner's go.
- Why: the owner chose this [user].
- Rejected: keeping the unplugged-internet and lost-upstream acceptance lines - the owner dropped them [user].
- Limit that follows: the product is no longer accepted against the offline case in Phase 2, although the offline case stays part of the Introduction's hard constraints (hard constraint 4); no test of it is planned.

### LCS-D22: Phase 2 step 7 closed on the R1/R2 run and the loopback fixes, re-run declined

- Decision: On 2026-12-18 the owner (via the butler) declined any further real run and agreed to close Phase 2 step 7. The owner's exact words are not available to this entry; this is a paraphrase. The closing evidence is the real R1/R2 run on the host PC (3 x R1, 1 x R2, real OBS 30.1.2, speaker page in a throwaway Chrome profile over the PC's LAN address) plus the loopback fixes made after it (camera read from its own receiver, a new OBS connection per speaker session with `epoch` in `/presence`, one timing line per track).
- What the real run showed: the link opened after Advanced and Proceed 3 of 3; screen and audio reached OBS in runs 1 and 2; the camera never appeared in OBS in any run; run 3 and the 5 minute R2 session showed a black picture in OBS until the browser source was refreshed, while audio stayed up and the session did not disconnect; from the Share click to the first media forwarded took under 1 s each time; the screen was sent at 1920 x 1080, 32 to 33 fps, 0.5 to 2 Mbps; OBS rendered 60 fps. The temporary firewall rule, the temporary OBS scene collection and the browser profile were removed and the OBS profile was restored with 0 differences. No screenshot from the run is kept in the repository.
- Known limits, UNPROVEN on real OBS: (1) the camera in OBS 30.1.2 after the fix; (2) recovery from the black picture after a reconnect; (3) the 30 second line timed by a person (measured only: the app's part is under 1 s; the whole-run times 202, 41.3 and 103.8 s were automation latency, not a person's time); (4) 60 fps at 10 Mbps on a moving screen (10 Mbps is only the cap; the static screen sent 32 to 33 fps at 0.5 to 2 Mbps); (5) the company laptop was never run as a speaker.
- Why: the owner judged the evidence enough for this stage and declined the re-run [user].
- Rejected: a re-run in real OBS 30.1.2 to check the fixes - declined by the owner [user].
## Open questions

### LCS-Q2: Fallback when bypass is blocked

Update 2026-12-17: on the company laptop tested in run A, the Proceed option was present in both browsers and nothing blocked the bypass, so this case did not occur. Other company policies may differ; the question stays open until more laptops are tried or the owner decides it is not needed.

What does the app offer when a company policy removes the Proceed option?

- Recommendation: record the case in Phase 1; candidates are an online mode with a real certificate when internet exists, or a browser flag that marks the origin as secure. Decide with the owner after the spike.

### LCS-Q3: `.local` mDNS candidates

Partial data 2026-12-17 (run B1, host PC only): the browser inside OBS 30.1.2 offered only .local host candidates. The host app ran with multicast DNS resolution off, and the connection still came up, as a local host connection with the remote side learned as a peer-reflexive loopback candidate. This is one machine with loopback; the LAN case with a separate speaker laptop is not tested yet. Second finding, same run: Chrome on the host PC offered host candidates only on the PC's real addresses (Wi-Fi and link-local), never on 127.0.0.1, and Windows did not pair them with the host app's loopback candidates, so the media connection failed after 30 seconds with nothing sent. Media between a browser and the host app on the same PC therefore needs the host app to gather on the PC's own LAN address, which is a UDP socket on a non-loopback address and can trigger a Windows Firewall prompt unless an allow rule exists.

Chrome may hide local IPs behind `.local` mDNS ICE candidates. Does the host still connect on Wi-Fi and on a hotspot?

- Recommendation: rely on peer-reflexive candidates learned from the speaker's connectivity checks; verify in Phase 1.
