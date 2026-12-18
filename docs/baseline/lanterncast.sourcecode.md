---
baseline_schema: "3.1.0"
pack: "lanterncast"
document: "sourcecode"
status: "active"
updated: "2026-12-18"
code_ref: "unknown"
---

# LanternCast - Source code

## Repository layout (Phase 2, steps 1 to 3)

| Path | What it holds |
|---|---|
| `main.go` | The Wails v3 app. Starts the host server on loopback, opens one window, closes the server on shutdown. |
| `frontend/dist/` | The host window's files, embedded with `go:embed`. Plain files, no node build. Holds a placeholder page until step 4. |
| `internal/host/` | The spike's server and forwarding code, moved here unchanged except for the package name. `run.go` is the former spike `main`, now `host.Start(Config)` and `Server.Close`. |
| `internal/host/network.go` | Step 2. Reads the interface addresses (`SystemIfaces`, injectable), keeps the private IPv4 addresses of interfaces that are up (`DetectNetwork`, active address = first one), polls every 2 s and reports a change (`WatchNetwork`), and holds the certificate (`certStore`) that is regenerated when the address set changes. `serveCerts` in `server.go` picks the certificate per connection, so a new connection gets the new one. |
| `internal/host/web/speaker.html`, `speaker-logic.js` | Step 3. The real speaker page at `/s/<id>` (Daylight look, both states) and its pure logic (caps, camera choice, badge text, screen audio state), served at `/assets/speaker-logic.js`. `speaker_logic.test.js` tests the logic with `node --test` (skipped when node is missing); `speaker_test.go` tests the routes and the served page. Switches and streams: a stream exists only while sharing; before sharing a switch only asks the browser for permission and releases the device. |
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
