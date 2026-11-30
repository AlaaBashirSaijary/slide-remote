# slide-remote Design

## Intent
A phone app that remotely controls a presentation (PowerPoint, Keynote, LibreOffice, PDF, or any HTML deck) running on a laptop, with no internet. Students present without needing a helper at the laptop. The repo also serves as a CV showpiece and the base of a future product (sold later, e.g. via Sham Cash; out of scope now).

## Goals
- Works offline: phone and laptop on the same local network (phone hotspot or venue router without internet).
- Laptops: Windows, macOS, Linux. Phones: Android first; iOS builds from the same Flutter code.
- Pairing by QR code shown by the laptop program; no accounts, no typing IPs.
- MVP actions: next, previous, start show (F5), stop show (Esc), blank screen.

## Non-goals (for now)
Selling/licensing, deep PowerPoint integration (notes, thumbnails), touchpad/laser pointer, Bluetooth-HID mode, Wayland support, iOS store release.

## Approaches considered
- A) Fully public repo: best for CV, hard to sell.
- B) Private repo + public showcase: protects code, weak for CV.
- C) Open-core: public core now, paid features later. **Chosen.** Start with a public repo; add a private repo for paid features only when needed.

## Decisions
- Repo `slide-remote` (name is the builder's call, changeable) under GitHub account `AlaaBashirSaijary`, public, MIT license (call).
- Layout: `app/` (Flutter), `agent/` (Go), `docs/`, `.github/workflows/`.
- Laptop program ("agent") in Go: one small binary per OS (call). Phone app in Flutter.
- Transport: WebSocket on the LAN, JSON messages, one random token per agent run, delivered via QR.
- Releases: GitHub Actions builds agent binaries for 3 OSes and an Android APK on version tags.
- README in Arabic and English.

## Left to the builder
Library choices inside Go/Flutter, UI visual details, exact port fallback behavior.
