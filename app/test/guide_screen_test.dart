import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:slide_remote/main.dart';
import 'package:slide_remote/screens/guide_screen.dart';

void main() {
  testWidgets('guide shows first step and advances', (t) async {
    await t.pumpWidget(const SlideRemoteApp(home: GuideScreen()));
    expect(find.text('Get the laptop program'), findsOneWidget);
    await t.tap(find.text('Next'));
    await t.pump(); // starts the page animation
    await t.pump(const Duration(milliseconds: 500));
    expect(find.text('Turn on your phone hotspot'), findsOneWidget);
    // dispose timers
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('guide has Arabic text', (t) async {
    t.platformDispatcher.localesTestValue = const [Locale('ar')];
    addTearDown(t.platformDispatcher.clearLocalesTestValue);
    await t.pumpWidget(const SlideRemoteApp(home: GuideScreen()));
    await t.pump();
    expect(find.text('حمّل برنامج اللابتوب'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });
}
