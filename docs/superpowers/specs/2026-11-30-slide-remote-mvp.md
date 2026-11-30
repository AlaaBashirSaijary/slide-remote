# slide-remote MVP Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Flutter phone app that, after scanning a QR code shown by a Go laptop program, sends next/prev/start/stop/blank to the laptop over the local network with no internet.

**Architecture:** The Go agent runs a WebSocket server on the LAN, prints a QR containing `slideremote://<ip>:<port>?t=<token>`, authenticates the first message with the token, and translates actions into OS key presses through a `KeySender` interface (one implementation per OS, a fake for tests). The Flutter app scans the QR, connects, and sends action messages.

**Tech Stack:** Go 1.22+, `nhooyr.io/websocket`, `github.com/skip2/go-qrcode`; Flutter stable, `web_socket_channel`, `mobile_scanner`; GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-11-30-slide-remote-design.md`

## Global Constraints

- License: MIT. Repo public, name `slide-remote`, account `AlaaBashirSaijary`.
- Zero internet at runtime: no network call except to the paired LAN address.
- Default port `8765`; token = 16 random bytes, hex-encoded (32 chars), new on every agent start.
- Wire format (JSON text frames): `{"t":"hello","token":"<hex>"}`, `{"t":"key","k":"next|prev|start|stop|blank"}`, replies `{"t":"ok"}` or `{"t":"err","error":"<text>"}`.
- Key mapping: next=Right, prev=Left, start=F5, stop=Esc, blank=`b`.
- Docs in Arabic and English.

## Review Focus

- Wrong or missing token: connection rejected, no key is ever sent.
- Phone drops mid-talk (screen lock, Wi-Fi blip) and reconnects with the same token: must work without restarting the agent.
- Malformed JSON, unknown action, or oversized frame: error reply, agent keeps running.
- Rapid repeated taps (>20 messages/second): no crash and no key flood beyond the rate limit.
- Laptop with several interfaces or only a hotspot/link-local address: agent still picks a usable private IPv4, or exits with a clear message if none.
- macOS without Accessibility permission: clear error to the phone and terminal, not silence.

## File Structure

- `agent/internal/protocol/protocol.go`: message types, `Parse`.
- `agent/internal/keys/keys.go` (interface + `Fake`), `keys_windows.go`, `keys_darwin.go`, `keys_linux.go`.
- `agent/internal/pairing/pairing.go`: token, LAN IP, pair URI.
- `agent/internal/server/server.go`: WebSocket handler, auth, rate limit.
- `agent/main.go`: wiring, QR print.
- `app/lib/remote_client.dart`, `app/lib/pair_uri.dart`, `app/lib/screens/scan_screen.dart`, `app/lib/screens/remote_screen.dart`, `app/lib/main.dart`.
- `.github/workflows/ci.yml`, `release.yml`; `README.md`, `README.ar.md`, `LICENSE`.

---

### Task 1: Repo scaffold

**Files:**
- Create: `LICENSE`, `README.md`, `README.ar.md` (stubs with project name and one-line purpose), `agent/go.mod` (module `github.com/AlaaBashirSaijary/slide-remote/agent`), `.gitignore`
- Create: Flutter app via `flutter create --org dev.alaa --project-name slide_remote app`

**Interfaces:** Produces: buildable empty Go module and Flutter app.

- [ ] **Step 1:** Create the files above; `LICENSE` is standard MIT, copyright "Alaa Sijary".
- [ ] **Step 2:** Run `cd agent && go build ./... && cd ../app && flutter analyze`. Expected: no errors.
- [ ] **Step 3:** `git init`, commit `chore: scaffold repo`. Create the public GitHub repo under `AlaaBashirSaijary` and push (needs her authenticated `gh` or git credentials; if unavailable, stop and hand her the push commands).

### Task 2: Protocol parsing

**Files:** Create `agent/internal/protocol/protocol.go`, Test `agent/internal/protocol/protocol_test.go`

**Interfaces:** Produces:
```go
type Action string
const (ActionNext Action = "next"; ActionPrev Action = "prev"; ActionStart Action = "start"; ActionStop Action = "stop"; ActionBlank Action = "blank")
type Message struct { Type string `json:"t"`; Token string `json:"token,omitempty"`; Action Action `json:"k,omitempty"`; Error string `json:"error,omitempty"` }
func Parse(b []byte) (Message, error)   // validates type and action; frames > 1024 bytes rejected
```

- [ ] **Step 1:** Write failing tests: `TestParseHello`, `TestParseKeyNext`, `TestParseUnknownAction` (error), `TestParseMalformedJSON` (error), `TestParseOversized` (1025 bytes → error).
- [ ] **Step 2:** `cd agent && go test ./internal/protocol` → FAIL (undefined).
- [ ] **Step 3:** Implement per the signatures above.
- [ ] **Step 4:** Same command → PASS.
- [ ] **Step 5:** Commit `feat(agent): protocol parsing`.

### Task 3: Key sending

**Files:** Create `agent/internal/keys/keys.go`, `keys_windows.go`, `keys_darwin.go`, `keys_linux.go`; Test `agent/internal/keys/keys_test.go`

**Interfaces:** Consumes: `protocol.Action`. Produces:
```go
type KeySender interface { Send(a protocol.Action) error }
func New() (KeySender, error)           // per-OS, in keys_<os>.go
type Fake struct{ Sent []protocol.Action; Err error }   // implements KeySender
func KeyFor(a protocol.Action) (name string, ok bool)   // "Right","Left","F5","Escape","b"
```

- [ ] **Step 1:** Failing tests: `TestKeyForMapping` (all five actions per Global Constraints; unknown → ok=false), `TestFakeRecords`.
- [ ] **Step 2:** `go test ./internal/keys` → FAIL.
- [ ] **Step 3:** Implement `KeyFor` and `Fake` in `keys.go`. Real senders: Windows via `user32.keybd_event` (syscall, no cgo); macOS via cgo `CGEventCreateKeyboardEvent`, and `New()` returns an error mentioning "Accessibility" if `AXIsProcessTrusted()` is false; Linux via `exec.Command("xdotool","key",name)`, and `New()` errors with install hint if `xdotool` is missing.
- [ ] **Step 4:** `go test ./internal/keys` → PASS. Manual check per OS (not automated): run a tiny `main` that sends `next` and observe a slide change; record result in PR description.
- [ ] **Step 5:** Commit `feat(agent): per-OS key sender`.

### Task 4: Pairing helpers

**Files:** Create `agent/internal/pairing/pairing.go`; Test `agent/internal/pairing/pairing_test.go`

**Interfaces:** Produces:
```go
func NewToken() string                                   // 32 hex chars
func PairURI(ip net.IP, port int, token string) string   // "slideremote://192.168.43.1:8765?t=<token>"
func PickIPv4(addrs []net.IP) (net.IP, error)            // prefers 192.168/16, then 10/8, then 172.16/12; never loopback or 169.254
```

- [ ] **Step 1:** Failing tests: `TestNewTokenLengthAndUnique`, `TestPairURI`, `TestPickIPv4PrefersPrivate`, `TestPickIPv4OnlyLinkLocalErrors`, `TestPickIPv4EmptyErrors`.
- [ ] **Step 2:** `go test ./internal/pairing` → FAIL.
- [ ] **Step 3:** Implement; token from `crypto/rand`.
- [ ] **Step 4:** → PASS.
- [ ] **Step 5:** Commit `feat(agent): pairing helpers`.

### Task 5: WebSocket server

**Files:** Create `agent/internal/server/server.go`; Test `agent/internal/server/server_test.go`

**Interfaces:** Consumes: `protocol.Parse`, `keys.KeySender`. Produces:
```go
func New(sender keys.KeySender, token string) *Server
func (s *Server) Handler() http.Handler        // WebSocket at /ws
```
Behavior: first frame must be `hello` with the exact token, else reply `err` and close; then `key` frames call `sender.Send` and reply `ok` or `err`; one controller at a time (a new valid hello replaces the old connection, so reconnects work); max 20 key frames/second per connection, excess replied `err` "rate limited" and not sent.

- [ ] **Step 1:** Failing tests using `httptest` + a websocket client and `keys.Fake`: `TestRejectsWrongToken` (Sent stays empty), `TestRejectsKeyBeforeHello`, `TestKeyNextSendsOnce`, `TestReconnectSameTokenWorks` (drop, reconnect, send), `TestMalformedFrameKeepsServing`, `TestSenderErrorReturnedAsErr` (Fake.Err set → `err` reply with its text), `TestRateLimit` (50 frames in a burst → fewer than 50 sent).
- [ ] **Step 2:** `go test ./internal/server` → FAIL.
- [ ] **Step 3:** Implement with `nhooyr.io/websocket`; limit read size to 1024 bytes; rate limit with `golang.org/x/time/rate`.
- [ ] **Step 4:** → PASS (run with `-race`).
- [ ] **Step 5:** Commit `feat(agent): websocket server`.

### Task 6: Agent main + QR

**Files:** Create `agent/main.go`

**Interfaces:** Consumes: `keys.New`, `pairing.*`, `server.New`.

- [ ] **Step 1:** Implement: flag `--port` (default 8765); collect interface IPv4s via `net.InterfaceAddrs`; `PickIPv4` (on error print "Connect this laptop to your phone's hotspot or the room Wi-Fi, then restart" and exit 1); `keys.New()` errors printed and exit 1; print the pair URI and an ASCII QR (`go-qrcode` `ToSmallString`); serve `Handler()` at `/ws`.
- [ ] **Step 2:** Run `go run ./agent --port 8765`; Expected: QR and URI appear. Manual smoke with `websocat ws://127.0.0.1:8765/ws` sending hello then key next.
- [ ] **Step 3:** Commit `feat(agent): main with QR pairing`.

### Task 7: Flutter client

**Files:** Create `app/lib/pair_uri.dart`, `app/lib/remote_client.dart`; Test `app/test/pair_uri_test.dart`, `app/test/remote_client_test.dart`

**Interfaces:** Produces:
```dart
class PairInfo { final String host; final int port; final String token; }
PairInfo? parsePairUri(String raw);        // null if not slideremote://host:port?t=...
enum RemoteAction { next, prev, start, stop, blank }
enum ConnState { disconnected, connecting, connected }
class RemoteClient {
  Stream<ConnState> get state;
  Future<void> connect(PairInfo info);     // opens ws, sends hello, waits for ok
  void send(RemoteAction a);               // no-op unless connected
  Future<void> dispose();
}
```
Reconnect: on drop, retry every 2 s with the same token until `dispose`.

- [ ] **Step 1:** Failing tests: `parsePairUri` valid/invalid/missing token; `RemoteClient` against a local `HttpServer` WebSocket fake: sends hello first, then `{"t":"key","k":"next"}`; reports `disconnected` when the server closes and reconnects.
- [ ] **Step 2:** `cd app && flutter test` → FAIL.
- [ ] **Step 3:** Implement with `web_socket_channel`.
- [ ] **Step 4:** → PASS.
- [ ] **Step 5:** Commit `feat(app): remote client`.

### Task 8: Flutter screens

**Files:** Create `app/lib/screens/scan_screen.dart`, `remote_screen.dart`, edit `app/lib/main.dart`; Test `app/test/remote_screen_test.dart`

**Interfaces:** Consumes: `RemoteClient`, `parsePairUri`. Produces: `ScanScreen` (camera QR via `mobile_scanner`, on valid URI connects and navigates), `RemoteScreen(client)`: large Next and Previous buttons filling most of the screen, Start, Stop, Blank buttons, a connection status bar, elapsed-time timer; also volume-button/screen-always-on is optional and out of MVP. Arabic and English strings (RTL aware), device locale chooses.

- [ ] **Step 1:** Failing widget tests with a fake client: tapping Next calls `send(RemoteAction.next)`; status bar shows disconnected text when state is `disconnected`; Arabic locale renders Arabic labels with RTL direction.
- [ ] **Step 2:** `flutter test` → FAIL.
- [ ] **Step 3:** Implement; keep screen awake with `wakelock_plus` while on `RemoteScreen`.
- [ ] **Step 4:** → PASS; `flutter analyze` clean.
- [ ] **Step 5:** Commit `feat(app): scan and remote screens`.

### Task 9: CI, releases, docs

**Files:** Create `.github/workflows/ci.yml`, `release.yml`; fill `README.md`, `README.ar.md`

- [ ] **Step 1:** `ci.yml`: on push/PR, run `go test -race ./...` on ubuntu, windows, macos runners, and `flutter test` + `flutter analyze` on ubuntu.
- [ ] **Step 2:** `release.yml`: on tag `v*`, build agent per OS natively on matching runners (macOS needs cgo), build `flutter build apk --release`, attach all to the GitHub Release.
- [ ] **Step 3:** READMEs (identical content in both languages): what it is, offline hotspot walkthrough (turn on phone hotspot → connect laptop → run agent → scan QR), macOS Accessibility permission steps, Windows firewall prompt, Linux `xdotool` install and X11-only note, supported presentation software, license, roadmap linking to Issues.
- [ ] **Step 4:** Push a test tag `v0.1.0-rc1`; Expected: release page shows 3 agent binaries and an APK.
- [ ] **Step 5:** Create GitHub Issues for the roadmap: touchpad/laser pointer, speaker notes + next-slide preview (HTML via reveal.js API first), Bluetooth-HID mode (Android), Wayland support, pro-features/licensing design (Sham Cash). Commit docs `docs: readmes and release workflow`.

---

## Self-Review

- Spec coverage: offline LAN (T5-6), QR pairing (T4, T6, T8), five actions (T2-3, T8), 3 OS laptops (T3, T9), releases (T9), bilingual docs (T9), roadmap/non-goals as Issues (T9). Covered.
- Types consistent: `Action`/`RemoteAction`, `KeySender.Send`, `PairInfo` used identically across tasks.
- Review Focus tests live in T5 (token, reconnect, malformed, rate limit, sender error), T4 (IP selection), T3 (macOS permission error).
