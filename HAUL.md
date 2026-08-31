# Gopeed — Haul Edition

A fork of [GopeedLab/gopeed](https://github.com/GopeedLab/gopeed) restructured
around a **resident headless daemon**, inspired by
[closedsrc/haul](https://github.com/closedsrc/haul)'s "tiny tray process owns the
downloads, the window is disposable" design. Goal: lower idle RAM and true
close-to-tray behavior without the jank of a from-scratch rewrite.

## What changed vs. upstream

### 1. New `cmd/daemon` — headless downloader + tray owner
Upstream loads the Go engine as a `libgopeed.dll` *inside* the Flutter process,
so the entire download engine dies when you close the window and its memory is
tied to the GUI. Haul Edition splits them:

- `cmd/daemon/main.go` — starts the REST server (`pkg/rest`) on a random
  loopback TCP port with a per-run API token, then writes
  `storage/daemon.json` (`{port, apiToken, pid}`) for the UI to discover it.
- `cmd/daemon/tray.go` — owns the system-tray icon (via `energye/systray`).
  "Show Gopeed" launches the Flutter window; "Exit" stops the daemon.
- `cmd/daemon/perf.go` — memory tuning: `GOGC=50` and a 512 MiB soft
  `GOMEMLIMIT` by default (both still overridable by env var) so resident heap
  stays small. Measured idle footprint: **~23 MB**.

The daemon keeps downloads running with the window closed, and closing the
window frees all Flutter/GUI memory while the daemon stays at its tray baseline.

### 2. Flutter window is now a thin client on Windows
`ui/flutter/lib/core/entry/libgopeed_boot_native.dart`:
- On **Windows**, instead of `DynamicLibrary.open("libgopeed.dll")`, boot
  installs the bundled `assets/exec/gopeed-daemon.exe` next to `gopeed.exe`
  (the dir the daemon uses for `storage/`), then attaches to a running daemon
  or spawns `gopeed-daemon.exe --hidden`. It reads `storage/daemon.json` and
  points the existing Dio REST client at `127.0.0.1:<port>` with the token. A
  stale discovery file is caught by a loopback liveness probe and the daemon is
  respawned, so a crashed daemon never wedges the UI.
- `stop()` is a **no-op** on Windows so closing the UI never kills the daemon.
- macOS/Linux keep the original in-process FFI path unchanged.

`app_controller.dart` also changes the Windows window lifecycle:
- **Closing the window exits the Flutter process** (destroy, not hide-to-tray)
  so all GUI memory is freed; downloads keep running in the daemon and the
  window re-opens from the daemon tray.
- The UI no longer draws its own Windows tray icon (the daemon owns it) — one
  tray entry, not two.
- Windows **autostart launches the daemon** (`gopeed-daemon.exe --hidden`), not
  the full UI, so boot-time footprint stays at the tray baseline.

Because the UI already talked to the engine over HTTP (`ui/flutter/lib/api/api.dart`),
no API-call sites changed — only the transport wiring and window lifecycle.

### 3. Build wiring
`.github/workflows/build.yml` builds `gopeed-daemon.exe` into
`ui/flutter/assets/exec/` alongside the existing `host.exe`/`updater.exe`, using
`-trimpath -ldflags="-w -s"`.

## Building on Windows locally

```powershell
# 1. Go daemon (engine + tray)
go build -trimpath -ldflags="-w -s" -o ui/flutter/assets/exec/gopeed-daemon.exe ./cmd/daemon

# 2. Flutter UI
cd ui/flutter
flutter build windows --release
```

**Prerequisite:** the Flutter step needs the **"C++ ATL for latest v143 build
tools"** Visual Studio component (pulled in by gopeed's
`flutter_local_notifications_windows` dependency — this is an upstream
requirement, not specific to this fork). Add it via the Visual Studio Installer
if `flutter build windows` reports `Cannot open include file: 'atlbase.h'`.
GitHub Actions runners already include it, so CI builds unmodified.
