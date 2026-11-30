import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';

import 'screens/scan_screen.dart';
import 'theme.dart';

void main() => runApp(const SlideRemoteApp());

class SlideRemoteApp extends StatelessWidget {
  const SlideRemoteApp({super.key, this.home});
  final Widget? home;

  @override
  Widget build(BuildContext context) => MaterialApp(
    title: 'Slide Remote',
    debugShowCheckedModeBanner: false,
    theme: buildTheme(),
    localizationsDelegates: GlobalMaterialLocalizations.delegates,
    supportedLocales: const [Locale('en'), Locale('ar')],
    home: home ?? const ScanScreen(),
  );
}
