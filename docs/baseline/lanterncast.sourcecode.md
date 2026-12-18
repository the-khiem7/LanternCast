---
baseline_schema: "3.1.0"
pack: "lanterncast"
document: "sourcecode"
status: "active"
updated: "2026-12-18"
code_ref: "unknown"
---

# LanternCast - Source code

## Repository layout (Phase 2, step 1)

| Path | What it holds |
|---|---|
| `main.go` | The Wails v3 app. Starts the host server on loopback, opens one window, closes the server on shutdown. |
| `frontend/dist/` | The host window's files, embedded with `go:embed`. Plain files, no node build. Holds a placeholder page until step 4. |
| `internal/host/` | The spike's server and forwarding code, moved here unchanged except for the package name. `run.go` is the former spike `main`, now `host.Start(Config)` and `Server.Close`. |
| `internal/host/web/` | The speaker test page, the OBS page and the motion page of the spike, embedded. Step 3 and step 5 replace them. |
| `Taskfile.yml` | The one `build` task that `wails3 build` runs (`go build`, tags `production`, output `bin/lanterncast.exe`). No installer, icon or signing yet (Phase 5). |
| `scripts/build.ps1` | Builds the app to a temporary folder. Run it with `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/build.ps1`. |
| `docs/baseline/`, `docs/sketches/` | The documentation pack and the approved sketches. |

Rules that hold for this layout:

- Both listeners are loopback only: the speaker link `https://127.0.0.1:8443` and the OBS page `http://127.0.0.1:8090/scene`. `host.Start` rejects a non-loopback address unless the spike's LAN option is set, which the app does not do before step 7.
- The app adds no firewall rule before Phase 4.
- Check: `go vet ./...`, `go test ./...`, `wails3 build`. `bin/` is git-ignored.
- Wails v3 is `v3.0.0-beta.8` (the installed tool's version); pion stays at the spike's versions.
