slide-remote agent for macOS (Apple Silicon and Intel)

1. Open Terminal and go to this folder, for example:
     cd ~/Downloads/slide-remote-agent-macos
2. Allow the downloaded file to run (needed once):
     xattr -d com.apple.quarantine slide-remote-agent-macos
     chmod +x slide-remote-agent-macos
3. Start it:
     ./slide-remote-agent-macos
4. A QR code appears. Scan it with the slide-remote app on your phone.

If the phone shows a permission message, open
System Settings > Privacy & Security and switch on Terminal in:
  - Accessibility    (so Next/Previous and taps work)
  - Screen Recording (so the phone can show your screen)
Then press Ctrl+C in Terminal and start the program again.

Use your phone hotspot: connect the Mac to it first. No internet is needed.
