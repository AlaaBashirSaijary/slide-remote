import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../strings.dart';
import '../theme.dart';

/// Animated, offline walkthrough: how to install and run on a local network.
class GuideScreen extends StatefulWidget {
  const GuideScreen({super.key});
  @override
  State<GuideScreen> createState() => _GuideScreenState();
}

class _GuideScreenState extends State<GuideScreen>
    with SingleTickerProviderStateMixin {
  static const sceneTime = Duration(seconds: 6);
  late final AnimationController _loop = AnimationController(
    vsync: this,
    duration: const Duration(seconds: 2),
  )..repeat();
  final _page = PageController();
  Timer? _auto;
  int _i = 0;
  double _progress = 0;

  int get _count => 6;

  @override
  void initState() {
    super.initState();
    _auto = Timer.periodic(const Duration(milliseconds: 100), (_) {
      if (!mounted) return;
      setState(() => _progress += 100 / sceneTime.inMilliseconds);
      if (_progress >= 1) _go(_i + 1);
    });
  }

  void _go(int i) {
    if (i >= _count) {
      i = 0;
    }
    if (i < 0) i = 0;
    _progress = 0;
    _i = i;
    _page.animateToPage(
      i,
      duration: const Duration(milliseconds: 350),
      curve: Curves.easeOut,
    );
  }

  @override
  void dispose() {
    _auto?.cancel();
    _loop.dispose();
    _page.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final s = Strings.of(context);
    final scenes = s.guide;
    return Scaffold(
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(20, 12, 20, 20),
          child: Column(
            children: [
              Row(
                children: [
                  for (var k = 0; k < _count; k++)
                    Expanded(
                      child: Container(
                        height: 4,
                        margin: const EdgeInsets.symmetric(horizontal: 2),
                        decoration: BoxDecoration(
                          color: Palette.surfaceHigh,
                          borderRadius: BorderRadius.circular(4),
                        ),
                        child: FractionallySizedBox(
                          alignment: AlignmentDirectional.centerStart,
                          widthFactor: k < _i
                              ? 1
                              : (k == _i ? _progress.clamp(0, 1) : 0),
                          child: Container(
                            decoration: BoxDecoration(
                              color: Palette.beam,
                              borderRadius: BorderRadius.circular(4),
                            ),
                          ),
                        ),
                      ),
                    ),
                ],
              ),
              Align(
                alignment: AlignmentDirectional.centerEnd,
                child: TextButton(
                  onPressed: () => Navigator.of(context).pop(),
                  child: Text(
                    s.close,
                    style: const TextStyle(color: Palette.muted),
                  ),
                ),
              ),
              Expanded(
                child: PageView.builder(
                  controller: _page,
                  itemCount: _count,
                  onPageChanged: (i) => setState(() {
                    _i = i;
                    _progress = 0;
                  }),
                  itemBuilder: (context, i) => Column(
                    children: [
                      Expanded(
                        child: AnimatedBuilder(
                          animation: _loop,
                          builder: (context, _) =>
                              _Illustration(scene: i, t: _loop.value),
                        ),
                      ),
                      Text(
                        scenes[i].$1,
                        textAlign: TextAlign.center,
                        style: const TextStyle(
                          color: Palette.chalk,
                          fontSize: 26,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                      const SizedBox(height: 12),
                      Text(
                        scenes[i].$2,
                        textAlign: TextAlign.center,
                        style: const TextStyle(
                          color: Palette.muted,
                          fontSize: 17,
                          height: 1.5,
                        ),
                      ),
                      const SizedBox(height: 16),
                    ],
                  ),
                ),
              ),
              SizedBox(
                width: double.infinity,
                height: 56,
                child: FilledButton(
                  onPressed: () => _i == _count - 1
                      ? Navigator.of(context).pop()
                      : _go(_i + 1),
                  style: FilledButton.styleFrom(
                    backgroundColor: Palette.beam,
                    foregroundColor: Palette.night,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(20),
                    ),
                  ),
                  child: Text(
                    _i == _count - 1 ? s.close : s.guideNext,
                    style: const TextStyle(
                      fontSize: 18,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// One drawn scene per step; [t] loops 0..1 and drives the motion.
class _Illustration extends StatelessWidget {
  const _Illustration({required this.scene, required this.t});
  final int scene;
  final double t;

  Widget _device(
    IconData icon, {
    double size = 96,
    Color color = Palette.chalk,
  }) => Container(
    width: size + 40,
    height: size + 40,
    decoration: BoxDecoration(
      color: Palette.surface,
      borderRadius: BorderRadius.circular(32),
    ),
    child: Icon(icon, size: size, color: color),
  );

  @override
  Widget build(BuildContext context) {
    final pulse = (math.sin(t * 2 * math.pi) + 1) / 2;
    switch (scene) {
      case 0: // download to laptop
        return Center(
          child: Stack(
            alignment: Alignment.center,
            children: [
              _device(Icons.laptop_mac_rounded),
              Positioned(
                top: 20 + pulse * 30,
                child: const Icon(
                  Icons.download_rounded,
                  size: 56,
                  color: Palette.beam,
                ),
              ),
            ],
          ),
        );
      case 1: // hotspot waves around phone
        return Center(
          child: Stack(
            alignment: Alignment.center,
            children: [
              for (var k = 0; k < 3; k++)
                Opacity(
                  opacity: (1 - ((t + k / 3) % 1)) * 0.6,
                  child: Container(
                    width: 120 + ((t + k / 3) % 1) * 200,
                    height: 120 + ((t + k / 3) % 1) * 200,
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      border: Border.all(color: Palette.beam, width: 3),
                    ),
                  ),
                ),
              _device(Icons.smartphone_rounded, color: Palette.beam),
            ],
          ),
        );
      case 2: // phone <-> laptop link
        return _link(connected: true, middle: Icons.wifi_rounded);
      case 3: // run on laptop
        return Center(
          child: Stack(
            alignment: Alignment.center,
            children: [
              _device(Icons.laptop_mac_rounded),
              Positioned(
                right: 8,
                bottom: 8,
                child: Transform.scale(
                  scale: 0.9 + pulse * 0.2,
                  child: Container(
                    padding: const EdgeInsets.all(10),
                    decoration: const BoxDecoration(
                      color: Palette.beam,
                      shape: BoxShape.circle,
                    ),
                    child: const Icon(
                      Icons.qr_code_2_rounded,
                      size: 44,
                      color: Palette.night,
                    ),
                  ),
                ),
              ),
            ],
          ),
        );
      case 4: // scan QR
        return Center(
          child: Stack(
            alignment: Alignment.center,
            children: [
              _device(Icons.qr_code_2_rounded, size: 120),
              Positioned(
                top: 20 + pulse * 150,
                child: Container(
                  width: 170,
                  height: 4,
                  decoration: BoxDecoration(
                    color: Palette.beam,
                    borderRadius: BorderRadius.circular(4),
                    boxShadow: [
                      BoxShadow(
                        color: Palette.beam.withValues(alpha: 0.6),
                        blurRadius: 12,
                      ),
                    ],
                  ),
                ),
              ),
            ],
          ),
        );
      default: // present
        return Center(
          child: Stack(
            alignment: Alignment.center,
            children: [
              _device(Icons.slideshow_rounded, size: 110),
              Positioned(
                right: 30 + pulse * 10,
                bottom: 30 + pulse * 10,
                child: const Icon(
                  Icons.touch_app_rounded,
                  size: 64,
                  color: Palette.beam,
                ),
              ),
            ],
          ),
        );
    }
  }

  Widget _link({required bool connected, required IconData middle}) {
    return Center(
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          _device(Icons.smartphone_rounded, size: 64),
          SizedBox(
            width: 90,
            child: Stack(
              alignment: Alignment.center,
              children: [
                for (var k = 0; k < 3; k++)
                  Align(
                    alignment: Alignment(-1 + 2 * ((t + k / 3) % 1), 0),
                    child: Container(
                      width: 10,
                      height: 10,
                      decoration: const BoxDecoration(
                        color: Palette.beam,
                        shape: BoxShape.circle,
                      ),
                    ),
                  ),
              ],
            ),
          ),
          _device(Icons.laptop_mac_rounded, size: 64),
        ],
      ),
    );
  }
}
