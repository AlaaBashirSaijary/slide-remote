# slide-remote

Control your presentation (PowerPoint, Keynote, LibreOffice, PDF, any HTML deck) from your phone — **no internet needed**. Works on Windows, macOS and Linux laptops. [العربية](README.ar.md)

## Install
- **Phone (Android):** on GitHub open **Actions** → latest run → **Artifacts** → `slide-remote-android`, unzip and install the `.apk` (allow "install unknown apps"). Tagged versions appear under **Releases**.
- **Laptop:** from the same page download `slide-remote-agent-windows.exe`, `slide-remote-agent-macos` (zip, with its own instructions) or `slide-remote-agent-linux`.
- The app also has an animated **setup guide** (button on the scan screen) that works offline.

## How to use (offline)
1. Turn on your phone's **hotspot**.
2. Connect the laptop to that hotspot.
3. Run the agent on the laptop (download from Releases). It prints a QR code.
4. Open the app on your phone and scan the QR code.
5. Use Next / Previous / Start / Stop / Blank.
6. The top of the phone shows your laptop screen. **Tap it to click** at the same spot (buttons inside HTML slides, videos, etc.).

If the connection drops (screen lock, Wi-Fi blip), the app reconnects automatically.

## Laptop notes
- **macOS:** allow the agent in System Settings → Privacy & Security → **Accessibility** (keys and clicks) and **Screen Recording** (screen preview), then restart it.
- **Windows:** allow the network prompt from the firewall once (private networks).
- **Linux:** install `xdotool` (`sudo apt install xdotool`). X11 only; Wayland is not supported yet.

## More controls
The **sliders button** at the top of the remote screen opens extra controls:
- **Slides:** first, last, go to slide number. **Windows:** switch app, show desktop, close the open file (asks first). **Sound & video:** volume, mute, play/pause. **Scroll:** page up/down.
- **Apps:** a searchable list of the programs installed on the laptop; tap one to open it. Only programs found by the agent's own scan can be opened. The phone can never send a command or a file path.
- Shortcuts used: Close = Cmd+W (macOS) / Ctrl+W; Switch app = Cmd+Tab / Alt+Tab; Desktop = F11 (macOS, the default Show Desktop key) / Win+D.

## Screen preview and clicking
- The agent shows the main display. Use `--display 1` to show another one (e.g. the projector).
- The picture travels unencrypted over your local network and is protected only by the pairing code, so use your own hotspot rather than shared Wi-Fi.
- Tap-to-click is not available on Linux Wayland.

## Build from source
```bash
cd agent && go test -race ./... && go run . --port 8765
cd app && flutter test && flutter run
```

## Roadmap
Touchpad / laser pointer, speaker notes and next-slide preview, Bluetooth mode (Android), Wayland. See Issues.

## License
MIT
