import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:wakelock_plus/wakelock_plus.dart';

import '../remote_client.dart';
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
              padding: const EdgeInsets.fromLTRB(20, 12, 20, 20),
              child: Column(
                children: [
                  Align(
                    alignment: AlignmentDirectional.centerStart,
                    child: _StatusPill(state: st, s: s),
                  ),
                  Expanded(
                    child: Center(
                      child: GestureDetector(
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
                              fontSize: 88,
                              fontWeight: FontWeight.w500,
                              color: Palette.chalk,
                              height: 1,
                              fontFeatures: [FontFeature.tabularFigures()],
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                  AnimatedOpacity(
                    duration: const Duration(milliseconds: 200),
                    opacity: live ? 1 : 0.4,
                    child: Column(
                      children: [
                        SizedBox(
                          height: 84,
                          child: Row(
                            children: [
                              Expanded(
                                child: _Pad(
                                  label: s.start,
                                  icon: Icons.play_arrow_rounded,
                                  onTap: () => _press(RemoteAction.start),
                                ),
                              ),
                              const SizedBox(width: 12),
                              Expanded(
                                child: _Pad(
                                  label: s.blank,
                                  icon: Icons.tv_off_rounded,
                                  onTap: () => _press(RemoteAction.blank),
                                ),
                              ),
                              const SizedBox(width: 12),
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
                        const SizedBox(height: 12),
                        SizedBox(
                          height: MediaQuery.sizeOf(context).height * 0.34,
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
                              const SizedBox(width: 12),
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
            borderRadius: BorderRadius.circular(widget.big ? 32 : 24),
          ),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(widget.icon, color: fg, size: widget.big ? 64 : 30),
              SizedBox(height: widget.big ? 8 : 2),
              Text(
                widget.label,
                style: TextStyle(
                  color: fg,
                  fontSize: widget.big ? 22 : 14,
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
