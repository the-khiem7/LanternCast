# LanternCast

**LanternCast** sends a speaker's screen, microphone and camera to OBS Studio over a local network, with nothing to install on the speaker's machine.</p>

> **Pre-release (v0.1.0).** Windows only. Several points are not yet proven on real equipment; see [Known limits](#known-limits).

![Host window, live view (mocked media)](docs/sketches/host-live.png)

## What it is

A small Windows app for event hosts. The host starts one program and gets three things: a link for the speaker, a source page for OBS Studio, and a control window. It works without internet, on a router with no upstream or on the host PC's hotspot.

## How it works

1. The host starts `lanterncast.exe -lan`, so that speakers on the network can reach it.
2. The host sends the speaker link. The speaker opens it in Chrome or Edge, accepts the browser's one-time certificate warning (**Advanced**, then **Proceed**), and presses **Share screen**. The page only sends. It never plays sound.
3. The host adds the OBS page as a Browser Source in OBS Studio. It shows the shared screen, with the camera small in the bottom right corner, and plays the speaker's audio.
4. The host window shows the link, the OBS address and the live state, and can switch a speaker's sound or camera in or out of the scene.

The speaker's browser sends one WebRTC stream to the host app, which forwards it to the OBS page on the same PC. The speaker's machine uploads once, however many viewers there are.

![Speaker page, sharing state (mocked media)](docs/sketches/speaker-sharing.png)

## Requirements

- Windows 10 or 11, 64-bit
- Microsoft Edge WebView2 Runtime (included in current Windows 11 and most Windows 10 installs)
- OBS Studio with a Browser Source (tested with 30.1.2)
- A speaker with Chrome or Edge on the same network

## Run

```
lanterncast.exe                 loopback only: speaker link and OBS page on this PC
lanterncast.exe -lan            speaker link and media on the active private IPv4 address
lanterncast.exe -timing-log f   append timing lines of a speaker's arrival to file f
```

Ports: speaker link 8443 (HTTPS), OBS page `http://127.0.0.1:8090/scene`, media UDP 50000 to 50100 with `-lan`. The app adds no firewall rule; for a LAN run the host allows these ports by hand. The release exe is unsigned, so Windows SmartScreen may warn on first start.

## Build

Needs Go 1.26 or newer. No node step: the frontend is plain files.

```
pwsh scripts/build.ps1            # prints the path of the built lanterncast.exe
go vet ./... ; go test ./...
node --test frontend/test/*.test.js internal/host/*.test.js
```

The build uses `-trimpath`, `-buildvcs=false` and the `production` tag.

## Known limits

Not yet proven on real equipment:

1. The camera in OBS 30.1.2 after the fix.
2. Recovery from the black picture after a reconnect.
3. The 30 second line timed by a person. Only the app part, under 1 s from the Share click to first media, was measured.
4. 60 fps at 10 Mbps on a moving screen. This is a cap only; a static screen sent 32 to 33 fps at 0.5 to 2 Mbps.
5. A company laptop was never run as the speaker over the LAN.

Not in this release: host control panel extras, QR code or short link, a one-time firewall rule, OBS automation, and packaging or installer (Phase 3 and later in `docs/baseline/lanterncast.roadmap.md`).

## Documentation

Decisions, roadmap and source layout are in `docs/baseline/`. The approved Daylight sketches are in `docs/sketches/`.

## License

Copyright (C) 2026 the-khiem7

Licensed under the GNU AGPL-3.0. See [LICENSE](LICENSE).