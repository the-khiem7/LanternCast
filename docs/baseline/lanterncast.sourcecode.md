---
baseline_schema: "3.1.0"
pack: "lanterncast"
document: "sourcecode"
status: "active"
updated: "2026-12-18"
code_ref: "unknown"
---

# LanternCast - Source code

## Repository layout (Phase 2, steps 1 to 6)

| Path | What it holds |
|---|---|
| `main.go` | The Wails v3 app. Starts the host server on loopback, opens one window, closes the server on shutdown. |
| `frontend/dist/` | The host window's files, embedded with `go:embed`. Plain files, no node build. Holds a placeholder page until step 4. |
| `internal/host/` | The spike's server and forwarding code, moved here unchanged except for the package name. `run.go` is the former spike `main`, now `host.Start(Config)` and `Server.Close`. |
| `internal/host/network.go` | Step 2. Reads the interface addresses (`SystemIfaces`, injectable), keeps the private IPv4 addresses of interfaces that are up (`DetectNetwork`, active address = first one), polls every 2 s and reports a change (`WatchNetwork`), and holds the certificate (`certStore`) that is regenerated when the address set changes. `serveCerts` in `server.go` picks the certificate per connection, so a new connection gets the new one. |
| `internal/host/web/speaker.html`, `speaker-logic.js` | Step 3. The real speaker page at `/s/<id>` (Daylight look, both states) and its pure logic (caps, camera choice, badge text, screen audio state), served at `/assets/speaker-logic.js`. `speaker_logic.test.js` tests the logic with `node --test` (skipped when node is missing); `speaker_test.go` tests the routes and the served page. Switches and streams: a stream exists only while sharing; before sharing a switch only asks the browser for permission and releases the device. |
| `internal/host/run.go` (`planRun`), `timing.go`, `main.go` flags | Step 6. Run option `-lan` (`Config.LAN`, off by default): the speaker link and `/signal` listen on the active private IPv4 address of the watcher (read once at start), media (ICE UDP) uses only that address in 50000 to 50100, the OBS page stays on 127.0.0.1:8090; `planRun` decides this without opening a socket. Without `-lan` no non-loopback socket is opened. A LAN run keeps the address it started with and logs a warning when the network changes. The startup line (addresses and ports) goes to the log and, on Windows, to the terminal that started the app (`console_windows.go`). `-timing-log <file>` (off by default) appends one line per step of a speaker's arrival: `speaker-page-request`, `signalling-start`, `first-rtp-received`, `first-rtp-forwarded-to-obs-page` (plus `app-start`); no media, link id or remote address. The app creates no firewall rule. |
| `internal/host/links.go`, `window.go` | Step 4. `linkStore` holds the one current speaker link id (New link replaces it; `/s/<id>` and `/signal` accept only the current id when the app runs). `Server.State()` and `WindowHandler` give the host window its data: `GET /api/state` (link from the active address, OBS address, network line, live flag, version), `POST /api/new-link`, and the static files. Wails uses the handler as its asset handler, so it is not a network listener. The hub reports "a speaker is streaming" (first forwarded packet, speaker dropped) through `hubOptions.onStream`. The spike pages `/s/send` and `/s/test` post to `/signal` without a link and are refused in the app. |
| `frontend/dist/index.html`, `host-logic.js`, `qr.js` | The host window: setup view, live view (the muted OBS scene page in a frame as the stage, badge from its statistics, link and OBS address popover). It polls `/api/state` every 250 ms and keeps the live view after the last speaker leaves (undecided, sketch README part 4). `qr.js` is a small QR encoder (byte mode, level M, versions 1 to 10), verified against OpenCV's decoder. `frontend/test/` holds the node tests of the logic and the encoder. |
| `internal/host/web/scene.html`, `scene-logic.js` | Step 5. The OBS page at `/scene` (1920 x 1080, transparent background): screen full frame, camera 20 percent wide bottom right, every audio track played through the page at a fixed level (`LCScene.AUDIO_LEVEL`), `window.LanternScene.setCameraVisible(bool)` for the host (Phase 3 wires it). `GET /presence` on the OBS port says whether a speaker is streaming; with none the scene is empty. A camera with no bytes for 4 s is hidden; its bytes are read from the camera track's own receiver (eceiver.getStats()), never from mid. The page builds a new connection to the host for each speaker session (LCScene.presenceTracker over GET /presence, which returns live and poch; hub.Presence). ?stats=1 also shows the moving-screen check (LCScene.fpsCheck, at least 54 fps median for a moving screen). scene_page.test.js runs the page's script in a fake browser. `scene-logic.js` (served at `/assets/scene-logic.js`) holds the pure rules; `scene_logic.test.js` tests it with node. Query modes `stats=1`, `latency=1` stay for measurements. With `?preview=1` the scene page plays no audio and posts size, fps and bitrate to its parent each second (used by the host window). |
| `internal/host/web/` | The speaker test page, the OBS page and the motion page of the spike, embedded. Step 3 and step 5 replace them. |
| `Taskfile.yml` | The one `build` task that `wails3 build` runs (`go build`, tags `production`, output `bin/lanterncast.exe`). No installer, icon or signing yet (Phase 5). |
| `scripts/build.ps1` | Builds the app to a temporary folder. Run it with `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/build.ps1`. |
| `docs/baseline/`, `docs/sketches/` | The documentation pack and the approved sketches. |

Rules that hold for this layout:

- Both listeners are loopback only: the speaker link `https://127.0.0.1:8443` and the OBS page `http://127.0.0.1:8090/scene`. `host.Start` rejects a non-loopback address unless the spike's LAN option is set, which the app does not do before step 7.
- The certificate lists loopback, localhost and every private IPv4 address of the host. Listening stays on loopback; the extra addresses only prepare the certificate for step 7. `host.Config.OnNetwork` is the change event for the host window (first state, then every change, within one poll of 2 s).
- Network tests use fake address lists and loopback listeners only.
- The app adds no firewall rule before Phase 4.
- Check: `go vet ./...`, `go test ./...`, `wails3 build`. `bin/` is git-ignored.
- Wails v3 is `v3.0.0-beta.8` (the installed tool's version); pion stays at the spike's versions.
