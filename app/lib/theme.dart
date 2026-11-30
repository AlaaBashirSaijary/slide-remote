import 'package:flutter/material.dart';

/// "Projector dark": a calm night-blue stage with one warm beam color.
/// Dark on purpose: presenting happens in dim rooms and a bright phone
/// screen pulls the audience's eyes.
class Palette {
  static const night = Color(0xFF171A2E);
  static const surface = Color(0xFF232846);
  static const surfaceHigh = Color(0xFF2E3560);
  static const chalk = Color(0xFFF3F0E8);
  static const muted = Color(0xFFA9ACC4);
  static const beam = Color(0xFFFFD166);
  static const ok = Color(0xFF5BD9A0);
  static const bad = Color(0xFFFF7A7A);
}

ThemeData buildTheme() {
  final scheme =
      ColorScheme.fromSeed(
        seedColor: Palette.beam,
        brightness: Brightness.dark,
      ).copyWith(
        surface: Palette.night,
        primary: Palette.beam,
        onPrimary: Palette.night,
        onSurface: Palette.chalk,
      );
  return ThemeData(
    useMaterial3: true,
    colorScheme: scheme,
    scaffoldBackgroundColor: Palette.night,
    fontFamily: 'PlexArabic',
    splashFactory: NoSplash.splashFactory,
  );
}
