import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:wakelock_plus/wakelock_plus.dart';

import '../jpeg_size.dart';
import '../remote_client.dart';
import 'controls_sheet.dart';
import '../strings.dart';
import '../theme.dart';

class RemoteScreen extends StatefulWidget {
  const RemoteScreen({super.key, required this.client});
  final RemoteClient client;

  @override
  State<RemoteScreen> createState() => _RemoteScreenState();
}

class _RemoteScreenState extends State<RemoteScreen> {
  final _watch = Stopwatch()..start();
  Timer? _tick;

  @override
  void initState() {
    super.initState();
    try {
      WakelockPlus.enable();
    } catch (_) {}
    _tick = Timer.periodic(const Duration(seconds: 1), (_) => setState(() {}));
  }

  @override
  void dispose() {
    _tick?.cancel();
    try {
      WakelockPlus.disable();
    } catch (_) {}
    super.dispose();
  }

  String get _elapsed {
    final d = _watch.elapsed;
    String two(int n) => n.toString().padLeft(2, '0');
    final h = d.inHours;
    final core = '${two(d.inMinutes % 60)}:${two(d.inSeconds % 60)}';
    return h > 0 ? '$h:$core' : core;
  }

  void _press(RemoteAction a) {
    HapticFeedback.lightImpact();
    widget.client.send(a);
  }

  @override
  Widget build(BuildContext context) {
    final s = Strings.of(context);
    return Scaffold(
      body: SafeArea(
        child: StreamBuilder<ConnState>(
          stream: widget.client.state,
          initialData: widget.client.current,
          builder: (context, snap) {
            final st = snap.data ?? ConnState.disconnected;
            final live = st == ConnState.connected;
            return Padding(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
              child: Column(
                children: [
                  Row(
                    children: [
                      _StatusPill(state: st, s: s),
                      const Spacer(),
                      IconButton(
                        tooltip: s.controls,
                        onPressed: live
                            ? () => showControlsSheet(context, widget.client)
                            : null,
                        icon: const Icon(Icons.tune_rounded),
                        color: Palette.chalk,
                        iconSize: 28,
                      ),
                      const SizedBox(width: 8),
                      GestureDetector(
                        onLongPress: () {
                          HapticFeedback.mediumImpact();
                          _watch
                            ..reset()
                            ..start();
                          setState(() {});
                        },
                        child: Semantics(
                          hint: s.resetHint,
                          child: Text(
                            _elapsed,
                            style: const TextStyle(
                              fontSize: 30,
                              fontWeight: FontWeight.w500,
                              color: Palette.chalk,
                              fontFeatures: [FontFeature.tabularFigures()],
                            ),
                          ),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 12),
                  Expanded(
                    child: _MirrorPanel(
                      client: widget.client,
                      s: s,
                      live: live,
                    ),
                  ),
                  const SizedBox(height: 12),
                  AnimatedOpacity(
                    duration: const Duration(milliseconds: 200),
                    opacity: live ? 1 : 0.4,
                    child: Column(
                      children: [
                        SizedBox(
                          height: 64,
                          child: Row(
                            children: [
                              Expanded(
                                child: _Pad(
                                  label: s.start,
                                  icon: Icons.play_arrow_rounded,
                                  onTap: () => _press(RemoteAction.start),
                                ),
                              ),
                              const SizedBox(width: 10),
                              Expanded(
                                child: _Pad(
                                  label: s.blank,
                                  icon: Icons.tv_off_rounded,
                                  onTap: () => _press(RemoteAction.blank),
                                ),
                              ),
                              const SizedBox(width: 10),
                              Expanded(
                                child: _Pad(
                                  label: s.stop,
                                  icon: Icons.stop_rounded,
                                  onTap: () => _press(RemoteAction.stop),
                                ),
                              ),
                            ],
                          ),
                        ),
                        const SizedBox(height: 10),
                        SizedBox(
                          height: 92,
                          child: Row(
                            children: [
                              Expanded(
                                flex: 2,
                                child: _Pad(
                                  label: s.prev,
                                  icon: Icons
                                      .arrow_back_rounded, // mirrors itself in RTL
                                  big: true,
                                  onTap: () => _press(RemoteAction.prev),
                                ),
                              ),
                              const SizedBox(width: 10),
                              Expanded(
                                flex: 3,
                                child: _Pad(
                                  label: s.next,
                                  icon: Icons
                                      .arrow_forward_rounded, // mirrors itself in RTL
                                  big: true,
                                  primary: true,
                                  onTap: () => _press(RemoteAction.next),
                                ),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            );
          },
        ),
      ),
    );
  }
}

/// Live picture of the laptop screen. Tapping it clicks at the same spot
/// on the laptop (for buttons inside HTML slides, videos, etc.).
class _MirrorPanel extends StatefulWidget {
  const _MirrorPanel({
    required this.client,
    required this.s,
    required this.live,
  });
  final RemoteClient client;
  final Strings s;
  final bool live;

  @override
  State<_MirrorPanel> createState() => _MirrorPanelState();
}

class _MirrorPanelState extends State<_MirrorPanel> {
  StreamSubscription<Uint8List>? _fsub;
  StreamSubscription<String>? _esub;
  Uint8List? _frame;
  double _aspect = 16 / 9;
  String? _error;
  Offset? _mark;
  Timer? _markTimer;

  @override
  void initState() {
    super.initState();
    _fsub = widget.client.frames.listen((b) {
      final size = jpegSize(b);
      setState(() {
        _frame = b;
        _error = null;
        if (size != null && size.h > 0) _aspect = size.w / size.h;
      });
    });
    _esub = widget.client.errors.listen((e) => setState(() => _error = e));
  }

  @override
  void dispose() {
    _fsub?.cancel();
    _esub?.cancel();
    _markTimer?.cancel();
    super.dispose();
  }

  void _tap(Offset p, Size size) {
    if (!widget.live) return;
    HapticFeedback.selectionClick();
    widget.client.sendTap(
      (p.dx / size.width).clamp(0.0, 1.0),
      (p.dy / size.height).clamp(0.0, 1.0),
    );
    setState(() => _mark = p);
    _markTimer?.cancel();
    _markTimer = Timer(const Duration(milliseconds: 350), () {
      if (mounted) setState(() => _mark = null);
    });
  }

  @override
  Widget build(BuildContext context) {
    final frame = _frame;
    final Widget body;
    if (frame == null) {
      body = Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(
                Icons.desktop_windows_rounded,
                size: 40,
                color: Palette.muted,
              ),
              const SizedBox(height: 12),
              Text(
                _error ?? widget.s.mirrorWaiting,
                textAlign: TextAlign.center,
                style: TextStyle(
                  color: _error == null ? Palette.muted : Palette.bad,
                  fontSize: 15,
                  height: 1.4,
                ),
              ),
            ],
          ),
        ),
      );
    } else {
      body = Center(
        child: AspectRatio(
          aspectRatio: _aspect,
          child: LayoutBuilder(
            builder: (context, c) {
              final size = Size(c.maxWidth, c.maxHeight);
              return GestureDetector(
                behavior: HitTestBehavior.opaque,
                onTapUp: (d) => _tap(d.localPosition, size),
                child: Stack(
                  fit: StackFit.expand,
                  children: [
                    Image.memory(
                      frame,
                      fit: BoxFit.fill,
                      gaplessPlayback: true,
                    ),
                    if (_mark != null)
                      Positioned(
                        left: _mark!.dx - 22,
                        top: _mark!.dy - 22,
                        child: IgnorePointer(
                          child: Container(
                            width: 44,
                            height: 44,
                            decoration: BoxDecoration(
                              shape: BoxShape.circle,
                              color: Palette.beam.withValues(alpha: 0.35),
                              border: Border.all(color: Palette.beam, width: 3),
                            ),
                          ),
                        ),
                      ),
                  ],
                ),
              );
            },
          ),
        ),
      );
    }
    return Container(
      decoration: BoxDecoration(
        color: Palette.surface,
        borderRadius: BorderRadius.circular(20),
      ),
      clipBehavior: Clip.antiAlias,
      child: body,
    );
  }
}

class _StatusPill extends StatelessWidget {
  const _StatusPill({required this.state, required this.s});
  final ConnState state;
  final Strings s;

  @override
  Widget build(BuildContext context) {
    final (label, color) = switch (state) {
      ConnState.connected => (s.connected, Palette.ok),
      ConnState.connecting => (s.connecting, Palette.beam),
      ConnState.disconnected => (s.disconnected, Palette.bad),
    };
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
      decoration: BoxDecoration(
        color: Palette.surface,
        borderRadius: BorderRadius.circular(100),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(
            width: 10,
            height: 10,
            decoration: BoxDecoration(color: color, shape: BoxShape.circle),
          ),
          const SizedBox(width: 8),
          Text(
            label,
            style: const TextStyle(
              color: Palette.chalk,
              fontSize: 15,
              fontWeight: FontWeight.w500,
            ),
          ),
        ],
      ),
    );
  }
}

class _Pad extends StatefulWidget {
  const _Pad({
    required this.label,
    required this.icon,
    required this.onTap,
    this.big = false,
    this.primary = false,
  });
  final String label;
  final IconData icon;
  final VoidCallback onTap;
  final bool big;
  final bool primary;

  @override
  State<_Pad> createState() => _PadState();
}

class _PadState extends State<_Pad> {
  bool _down = false;

  @override
  Widget build(BuildContext context) {
    final bg = widget.primary ? Palette.beam : Palette.surface;
    final fg = widget.primary ? Palette.night : Palette.chalk;
    return GestureDetector(
      behavior: HitTestBehavior.opaque,
      onTapDown: (_) => setState(() => _down = true),
      onTapUp: (_) => setState(() => _down = false),
      onTapCancel: () => setState(() => _down = false),
      onTap: widget.onTap,
      child: AnimatedScale(
        scale: _down ? 0.96 : 1,
        duration: const Duration(milliseconds: 90),
        child: Container(
          decoration: BoxDecoration(
            color: _down && !widget.primary ? Palette.surfaceHigh : bg,
            borderRadius: BorderRadius.circular(widget.big ? 24 : 18),
          ),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(widget.icon, color: fg, size: widget.big ? 36 : 24),
              SizedBox(height: widget.big ? 2 : 0),
              Text(
                widget.label,
                style: TextStyle(
                  color: fg,
                  fontSize: widget.big ? 17 : 12,
                  fontWeight: widget.big ? FontWeight.w700 : FontWeight.w500,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
