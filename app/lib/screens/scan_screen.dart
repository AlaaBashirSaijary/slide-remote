import 'dart:async';

import 'package:flutter/material.dart';
import 'package:mobile_scanner/mobile_scanner.dart';

import '../pair_uri.dart';
import '../remote_client.dart';
import '../strings.dart';
import '../theme.dart';
import 'guide_screen.dart';
import 'remote_screen.dart';

class ScanScreen extends StatefulWidget {
  const ScanScreen({super.key});
  @override
  State<ScanScreen> createState() => _ScanScreenState();
}

class _ScanScreenState extends State<ScanScreen> {
  bool _handled = false;
  bool _bad = false;
  Timer? _badTimer;

  @override
  void dispose() {
    _badTimer?.cancel();
    super.dispose();
  }

  Future<void> _onDetect(BarcodeCapture cap) async {
    if (_handled) return;
    final raw = cap.barcodes
        .map((b) => b.rawValue)
        .whereType<String>()
        .firstOrNull;
    if (raw == null) return;
    final info = parsePairUri(raw);
    if (info == null) {
      setState(() => _bad = true);
      _badTimer?.cancel();
      _badTimer = Timer(const Duration(seconds: 2), () {
        if (mounted) setState(() => _bad = false);
      });
      return;
    }
    _handled = true;
    final client = RemoteClient();
    final nav = Navigator.of(context);
    client.connect(info); // keeps retrying in the background
    await nav.push(
      MaterialPageRoute(builder: (_) => RemoteScreen(client: client)),
    );
    // push completes when the remote screen is popped: stop reconnecting.
    await client.dispose();
    _handled = false;
  }

  @override
  Widget build(BuildContext context) {
    final s = Strings.of(context);
    return Scaffold(
      body: Stack(
        fit: StackFit.expand,
        children: [
          MobileScanner(
            onDetect: _onDetect,
            errorBuilder: (context, error) => Center(
              child: Padding(
                padding: const EdgeInsets.all(32),
                child: Text(
                  s.cameraDenied,
                  textAlign: TextAlign.center,
                  style: const TextStyle(
                    color: Palette.chalk,
                    fontSize: 18,
                    height: 1.5,
                  ),
                ),
              ),
            ),
          ),
          const IgnorePointer(
            child: CustomPaint(painter: _ViewfinderPainter()),
          ),
          SafeArea(
            child: Column(
              children: [
                Padding(
                  padding: const EdgeInsets.fromLTRB(24, 20, 24, 0),
                  child: Text(
                    _bad ? s.badCode : s.scanHint,
                    textAlign: TextAlign.center,
                    style: TextStyle(
                      color: _bad ? Palette.bad : Palette.chalk,
                      fontSize: 20,
                      fontWeight: FontWeight.w500,
                      height: 1.4,
                    ),
                  ),
                ),
                const Spacer(),
                _SetupCard(s: s),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _SetupCard extends StatelessWidget {
  const _SetupCard({required this.s});
  final Strings s;

  @override
  Widget build(BuildContext context) {
    Widget step(int n, String text) => Padding(
      padding: const EdgeInsets.only(top: 10),
      child: Row(
        children: [
          Container(
            width: 28,
            height: 28,
            alignment: Alignment.center,
            decoration: const BoxDecoration(
              color: Palette.surfaceHigh,
              shape: BoxShape.circle,
            ),
            child: Text(
              '$n',
              style: const TextStyle(
                color: Palette.beam,
                fontWeight: FontWeight.w700,
              ),
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Text(
              text,
              style: const TextStyle(color: Palette.chalk, fontSize: 16),
            ),
          ),
        ],
      ),
    );
    return Container(
      margin: const EdgeInsets.all(16),
      padding: const EdgeInsets.fromLTRB(20, 16, 20, 18),
      decoration: BoxDecoration(
        color: Palette.night.withValues(alpha: 0.92),
        borderRadius: BorderRadius.circular(28),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            s.setupTitle,
            style: const TextStyle(
              color: Palette.muted,
              fontSize: 14,
              fontWeight: FontWeight.w500,
            ),
          ),
          step(1, s.step1),
          step(2, s.step2),
          step(3, s.step3),
          const SizedBox(height: 8),
          TextButton.icon(
            onPressed: () => Navigator.of(
              context,
            ).push(MaterialPageRoute(builder: (_) => const GuideScreen())),
            icon: const Icon(Icons.play_circle_rounded, color: Palette.beam),
            label: Text(
              s.watchGuide,
              style: const TextStyle(color: Palette.beam, fontSize: 16),
            ),
          ),
        ],
      ),
    );
  }
}

class _ViewfinderPainter extends CustomPainter {
  const _ViewfinderPainter();

  @override
  void paint(Canvas canvas, Size size) {
    final side = size.width * 0.66;
    final rect = Rect.fromCenter(
      center: Offset(size.width / 2, size.height * 0.40),
      width: side,
      height: side,
    );
    final hole = RRect.fromRectAndRadius(rect, const Radius.circular(28));
    final scrim = Path()
      ..addRect(Offset.zero & size)
      ..addRRect(hole)
      ..fillType = PathFillType.evenOdd;
    canvas.drawPath(
      scrim,
      Paint()..color = Palette.night.withValues(alpha: 0.72),
    );

    final p = Paint()
      ..color = Palette.beam
      ..style = PaintingStyle.stroke
      ..strokeWidth = 5
      ..strokeCap = StrokeCap.round;
    const len = 36.0;
    final r = rect.deflate(0);
    for (final c in [r.topLeft, r.topRight, r.bottomLeft, r.bottomRight]) {
      final dx = c.dx == r.left ? 1.0 : -1.0;
      final dy = c.dy == r.top ? 1.0 : -1.0;
      canvas.drawPath(
        Path()
          ..moveTo(c.dx, c.dy + dy * len)
          ..lineTo(c.dx, c.dy)
          ..lineTo(c.dx + dx * len, c.dy),
        p,
      );
    }
  }

  @override
  bool shouldRepaint(covariant CustomPainter old) => false;
}
