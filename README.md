# slide-remote

Control your presentation (PowerPoint, Keynote, LibreOffice, PDF, any HTML deck) from your phone — **no internet needed**. Works on Windows, macOS and Linux laptops. [العربية](README.ar.md)

## How to use (offline)
1. Turn on your phone's **hotspot**.
2. Connect the laptop to that hotspot.
3. Run the agent on the laptop (download from Releases). It prints a QR code.
4. Open the app on your phone and scan the QR code.
5. Use Next / Previous / Start / Stop / Blank.

If the connection drops (screen lock, Wi-Fi blip), the app reconnects automatically.

## Laptop notes
- **macOS:** allow the agent in System Settings → Privacy & Security → Accessibility, then restart it.
- **Windows:** allow the network prompt from the firewall once (private networks).
- **Linux:** install `xdotool` (`sudo apt install xdotool`). X11 only; Wayland is not supported yet.

## Build from source
```bash
cd agent && go test -race ./... && go run . --port 8765
cd app && flutter test && flutter run
```

## Roadmap
Touchpad / laser pointer, speaker notes and next-slide preview, Bluetooth mode (Android), Wayland. See Issues.

## License
MIT
