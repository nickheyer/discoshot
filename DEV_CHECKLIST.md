# Discoshot — Development Checklist

## Top-Level Objective

Build a universal Linux screen capture & recording GUI tool that auto-detects the display environment (Wayland compositor, X11, or fallback) and uses the best available capture method. No CLI — GUI only. Built in Go with Gio for UI, pure-Go Wayland/X11 bindings, and minimal CGo.

**Core innovation**: An ordered fallback chain that tries capture backends by priority and caches the first that succeeds, so it "just works" on any Linux desktop.

---

## Current State (What Works / What Doesn't)

### Working
- Environment detection (session type, compositor, protocol probing, portal detection)
- Portal fullscreen screenshot capture (the only backend that works on KDE Wayland)
- PNG/JPEG encoding and saving to `~/Pictures/discoshot/`
- Config via Viper (TOML, `~/.config/discoshot/config.toml`)
- Main window renders via Gio with action buttons
- Project compiles cleanly (`go build ./...`, `go vet ./...`)

### Broken / Incomplete
- **Region selection**: Always returns "cancelled" — the Wayland layer-shell overlay never receives pointer events on KDE (KDE may not support `zwlr_layer_shell_v1` pointer grab properly despite advertising it)
- **Window capture**: Falls through to portal interactive mode which may not work
- **Recording**: "no recording backend available" — KDE doesn't have wlr-screencopy, and the Portal PipeWire recorder (`internal/record/pipewire.go`) was never implemented
- **Main window UI**: Layout has issues — action buttons may not render correctly, the `actionButton` function uses `layout.Stack` in a way that doesn't size properly
- **Preview window**: Untested, keyboard shortcuts may not work with Gio's event system
- **Settings window**: Untested end-to-end
- **Hotkeys**: Portal GlobalShortcuts registration is fire-and-forget, likely not working
- **Tray**: SNI registration may silently fail, no icon pixmap (uses icon name only)
- **Output detection**: Returns `default (0x0+0+0)` — no actual resolution on KDE because swaymsg/hyprctl aren't available and we don't parse wl_output events from a full Wayland connection

---

## Project Structure

### Entry Point
| File | Purpose |
|------|---------|
| `cmd/discoshot/main.go` | Creates App, calls `app.Run()` |

### Application Lifecycle (`internal/app/`)
| File | Purpose |
|------|---------|
| `app.go` | App struct, startup sequence, action routing, main window launch, signal handling |

### Configuration (`internal/config/`)
| File | Purpose |
|------|---------|
| `config.go` | Viper-based config: Init(), Save(), typed getters/setters (SaveDir, Format, RecordFPS, etc.) |

### Environment Detection (`internal/detect/`)
| File | Purpose |
|------|---------|
| `capabilities.go` | Types: SessionType, Compositor, OutputInfo, Environment struct |
| `detect.go` | `Detect()` entry point — session type, compositor, delegates to probers |
| `wayland.go` | Raw Wayland wire protocol to read advertised globals; output enumeration |
| `x11.go` | xrandr parsing for X11 output info |
| `ipc.go` | Sway/Hyprland JSON IPC for output details |
| `portal.go` | D-Bus introspection to check portal availability |

### Screenshot Capture (`internal/capture/`)
| File | Purpose |
|------|---------|
| `capture.go` | `Capturer` interface (Name, Available, CaptureFullScreen, CaptureRegion, CaptureWindow, Close) |
| `chain.go` | Fallback chain orchestrator — tries backends in priority order, caches winner |
| `portal.go` | XDG Desktop Portal screenshot via D-Bus — **WORKING** |
| `extcopy.go` | ext-image-copy-capture-v1 (COSMIC, Sway, Labwc) — compiles, **UNTESTED** |
| `wlrscreencopy.go` | wlr-screencopy-unstable-v1 (Sway, Hyprland) — compiles, **UNTESTED** |
| `x11.go` | X11 XGetImage via jezek/xgb — compiles, **UNTESTED** |
| `drm.go` | DRM/KMS `/dev/fb0` framebuffer fallback — compiles, **UNTESTED** |

### Recording (`internal/record/`)
| File | Purpose |
|------|---------|
| `recorder.go` | `Recorder` interface (Name, Available, Start, Stop, Close) |
| `session.go` | Recording state machine (idle→recording→encoding→done), backend selection |
| `screencopy_stream.go` | Continuous wlr-screencopy loop at 30fps — **ONLY WORKS ON WLROOTS** |
| `x11_record.go` | X11 XGetImage polling loop at 30fps — compiles, **UNTESTED** |
| *(missing)* | `pipewire.go` — Portal ScreenCast + PipeWire consumer — **NOT IMPLEMENTED** |

### Region Selection (`internal/region/`)
| File | Purpose |
|------|---------|
| `selector.go` | `RegionSelector` interface, `NewSelector()` factory |
| `geometry.go` | Point, SelectionState, CombinedBounds helper |
| `render.go` | Pixel-level overlay rendering: crosshair, selection rect, dimension labels, mini bitmap font |
| `overlay_wayland.go` | Layer-shell surface with shm buffer, pointer/keyboard handlers — **BROKEN ON KDE** |
| `overlay_x11.go` | Override-redirect ARGB window with XGrab — compiles, **UNTESTED** |

### Encoding (`internal/encode/`)
| File | Purpose |
|------|---------|
| `encoder.go` | `ImageEncoder` and `VideoEncoder` interfaces |
| `png.go` | PNG encoder via stdlib — **WORKING** |
| `jpg.go` | JPEG encoder via stdlib — compiles, untested |
| `gif.go` | Animated GIF with Floyd-Steinberg dithering — compiles, untested |
| `video.go` | FFmpeg subprocess encoder (H.264/VP9) — compiles, **UNTESTED** |
| `pipeline.go` | Buffered frame channel with drop strategy for recording — compiles, untested |

### Clipboard (`internal/clipboard/`)
| File | Purpose |
|------|---------|
| `clipboard.go` | `Clipboard` interface, `New()` factory |
| `wayland.go` | Shells out to `wl-copy` — compiles, untested |
| `x11.go` | Shells out to `xclip` — compiles, untested |

### Hotkeys (`internal/hotkey/`)
| File | Purpose |
|------|---------|
| `hotkey.go` | `Manager` interface, Action constants, DefaultBindings, `NewManager()` factory |
| `portal.go` | Portal GlobalShortcuts D-Bus — compiles, **LIKELY BROKEN** (no error handling on async signals) |
| `x11.go` | X11 XGrabKey on root window — compiles, untested |

### System Tray (`internal/tray/`)
| File | Purpose |
|------|---------|
| `sni.go` | StatusNotifierItem via D-Bus + dbusmenu — compiles, **PARTIALLY WORKING** (no icon pixmap) |

### GUI (`internal/ui/`)
| File | Purpose |
|------|---------|
| `main_window.go` | Primary Gio window with screenshot/record/settings/quit buttons — **LAYOUT ISSUES** |
| `preview.go` | Post-capture preview with Save/Copy/Discard — compiles, **UNTESTED** |
| `recording.go` | Recording indicator overlay (red dot, timer, stop button) — compiles, untested |
| `settings.go` | Settings dialog reading/writing config directly — compiles, **UNTESTED** |
| `theme.go` | Dark/light theme detection and color palettes |
| `toolbar.go` | Annotation tool type stubs (Phase 6) — **NOT IMPLEMENTED** |

### Wayland Protocol Bindings (`pkg/wayland/`)
| File | Purpose |
|------|---------|
| `generate.go` | `//go:generate` directives for go-wayland-scanner |
| `client.go` | Wayland connection manager, global discovery |
| `layershell.go` | **GENERATED** — zwlr-layer-shell-v1 bindings |
| `screencopy.go` | **GENERATED** — zwlr-screencopy-unstable-v1 bindings |
| `extcapture.go` | **GENERATED** — ext-image-copy-capture-v1 bindings |
| `extcapturesource.go` | **GENERATED** — ext-image-capture-source-v1 bindings |
| `stubs.go` | Stub type for ExtForeignToplevelHandleV1 |

### D-Bus Helpers (`pkg/dbus/`)
| File | Purpose |
|------|---------|
| `portal.go` | Shared portal helpers: session bus, request tokens, paths |
| `screenshot.go` | Portal Screenshot wrapper — **WORKING** |
| `screencast.go` | Portal ScreenCast session setup (CreateSession→SelectSources→Start→OpenPipeWireRemote) — compiles, **UNTESTED** |
| `globalshortcuts.go` | Interface name constant |
| `sni.go` | Interface name constants |

### Frame Types (`pkg/frame/`)
| File | Purpose |
|------|---------|
| `frame.go` | Frame struct (Pix, Width, Height, Stride, Format), PixelFormat enum, ToRGBA/ToNRGBA converters, BGRA→RGBA |
| `pool.go` | sync.Pool-based buffer recycling for recording |

### Protocol XML Files (`protocols/`)
| File | Purpose |
|------|---------|
| `wlr-layer-shell-unstable-v1.xml` | Source for layer-shell bindings |
| `wlr-screencopy-unstable-v1.xml` | Source for screencopy bindings |
| `ext-image-copy-capture-v1.xml` | Source for ext-image-copy-capture bindings |
| `ext-image-capture-source-v1.xml` | Source for ext-image-capture-source bindings |

---

## Roadmap to Production

### Phase A: Fix the Main Window UI (Priority: Critical)
1. Rewrite `main_window.go` — the `actionButton` layout.Stack sizing is broken; simplify to `material.Button` or a flat `layout.Flex` row with icon+text
2. Test that each button dispatches the correct action to `app.go`
3. Minimize the window to tray on close instead of quitting (or add a "minimize to tray" option)

### Phase B: Fix Region Selection (Priority: Critical)
1. **KDE doesn't support wlr layer-shell pointer grabs** — the overlay appears but receives no input
2. Options to fix:
   - Use `slurp`-style approach: capture fullscreen screenshot first, then show a Gio window with the screenshot as background and let user draw a rectangle on it, then crop
   - Use XDG Desktop Portal `org.freedesktop.portal.Screenshot` with `interactive=true` for compositor-native region selection
   - Fall back to X11 overlay via XWayland on compositors without layer-shell input
3. The Gio-based approach (screenshot → overlay window → crop) is the most portable

### Phase C: Fix Recording (Priority: Critical)
1. **Implement Portal ScreenCast + PipeWire recorder** — this is the only recording method that works on GNOME/KDE
   - `pkg/dbus/screencast.go` already sets up the session and gets a PipeWire FD
   - Need `internal/record/pipewire.go` to consume frames from the PipeWire FD
   - Options: use `pw-cat`/`gst-launch` subprocess, or CGo with libpipewire, or pure Go PipeWire client (doesn't exist)
   - **Recommended**: Use `ffmpeg` with PipeWire source as a subprocess — avoids CGo entirely
2. Register the PipeWire recorder in `session.go`'s backend list
3. Test GIF and MP4 encoding end-to-end

### Phase D: Fix Output Detection (Priority: High)
1. Current: returns `default (0x0+0+0)` on KDE because compositor-specific IPC (swaymsg/hyprctl) isn't available
2. Fix: use a full Wayland client connection to read `wl_output` geometry/mode events, or parse `kscreen-doctor --outputs` for KDE
3. This affects region selection coordinates and multi-monitor support

### Phase E: Harden Hotkeys (Priority: Medium)
1. Portal GlobalShortcuts: add proper async signal handling, session recovery, error reporting
2. Test on GNOME (which supports GlobalShortcuts) and KDE (which may not fully support it yet)
3. Add fallback: if portal shortcuts fail, show a notice in the UI suggesting users bind compositor shortcuts to `discoshot --action=screenshot` (requires adding a minimal CLI flag)

### Phase F: Fix Preview Window (Priority: Medium)
1. Test the Gio preview window end-to-end
2. Fix keyboard shortcut handling (Ctrl+S, Ctrl+C, Escape) — Gio's key filter API may need adjustment for v0.9.0
3. Ensure image scaling works for HiDPI displays
4. Wire up "Copy" button to actually copy PNG to clipboard

### Phase G: Fix Clipboard (Priority: Medium)
1. `wl-copy` and `xclip` may not be installed — detect availability and show error
2. Consider pure D-Bus clipboard implementation for Wayland (wl_data_device protocol)
3. Test clipboard persistence (some Wayland compositors clear clipboard when the source app exits)

### Phase H: Tray Icon (Priority: Low)
1. Add icon pixmap data to SNI instead of relying on icon theme name
2. Implement dbusmenu properly (currently the menu items are defined but the dbusmenu protocol handler is incomplete)
3. Test on KDE, GNOME (with AppIndicator extension), and Sway (with waybar)

### Phase I: Recording UI Polish (Priority: Low)
1. Recording indicator: position it as a floating overlay (top-right corner)
2. Add pause/resume support
3. Show recording duration and file size estimate
4. Add audio recording option (PipeWire audio capture)

### Phase J: Annotations (Priority: Low — Phase 6 from original plan)
1. Implement toolbar with rectangle, arrow, text, freehand, blur tools
2. Render annotations on a Gio canvas over the captured image
3. Bake annotations into the saved image

### Phase K: Packaging & Distribution (Priority: Low)
1. AppImage build
2. Flatpak manifest (needs PipeWire portal permissions)
3. AUR PKGBUILD
4. Desktop file and icon

---

## Key Technical Decisions

- **Config**: Viper (spf13), TOML format, `~/.config/discoshot/config.toml`
- **GUI**: Gio (`gioui.org` v0.9.0) — note: `system.ActionClose` not `app.ActionClose`
- **Wayland bindings**: go-wayland-scanner generates from protocol XML
- **Video encoding**: FFmpeg subprocess (avoids CGo libav dependency)
- **Clipboard**: wl-copy/xclip subprocesses (may want pure D-Bus later)
- **No CLI mode**: GUI-only by design decision

## Key Dependencies

| Library | Version | Purpose |
|---------|---------|---------|
| `gioui.org` | v0.9.0 | GUI framework |
| `github.com/spf13/viper` | v1.21.0 | Configuration |
| `github.com/godbus/dbus/v5` | v5.2.2 | D-Bus for portals, tray, hotkeys |
| `github.com/rajveermalviya/go-wayland` | v0.0.0-20230130 | Wayland client + protocol scanner |
| `github.com/jezek/xgb` | v1.3.0 | X11 XCB bindings |

## Dev Environment

- Arch Linux, KDE Plasma Wayland (KWin)
- KWin advertises `zwlr_layer_shell_v1` but doesn't fully support pointer input on layer surfaces
- Portal Screenshot, ScreenCast, GlobalShortcuts all available
- No wlr-screencopy or ext-image-copy-capture (those are wlroots-only)
