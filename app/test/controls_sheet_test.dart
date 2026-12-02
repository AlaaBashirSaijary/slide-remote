import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:slide_remote/main.dart';
import 'package:slide_remote/remote_client.dart';
import 'package:slide_remote/screens/controls_sheet.dart';

class FakeClient extends RemoteClient {
  final sent = <RemoteAction>[];
  final launched = <String>[];
  final gotos = <int>[];
  int appRequests = 0;
  @override
  ConnState get current => ConnState.connected;
  @override
  void send(RemoteAction a) => sent.add(a);
  @override
  void requestApps() => appRequests++;
  @override
  void launch(String id) => launched.add(id);
  @override
  void gotoSlide(int n) => gotos.add(n);
}

Future<void> open(WidgetTester t, FakeClient c) async {
  await t.pumpWidget(
    SlideRemoteApp(
      home: Scaffold(body: ControlsSheet(client: c)),
    ),
  );
  await t.pump();
}

void main() {
  testWidgets('volume and switch app send actions', (t) async {
    final c = FakeClient();
    await open(t, c);
    await t.tap(find.text('Vol +'));
    await t.tap(find.text('Switch app'));
    await t.tap(find.text('First'));
    expect(c.sent, [
      RemoteAction.volup,
      RemoteAction.switchapp,
      RemoteAction.first,
    ]);
  });

  testWidgets('close file asks first and cancel sends nothing', (t) async {
    final c = FakeClient();
    await open(t, c);
    await t.tap(find.text('Close file'));
    await t.pumpAndSettle();
    expect(find.text('Close the file on the laptop?'), findsOneWidget);
    await t.tap(find.text('Cancel'));
    await t.pumpAndSettle();
    expect(c.sent, isEmpty);
  });

  testWidgets('close file sends after confirm', (t) async {
    final c = FakeClient();
    await open(t, c);
    await t.tap(find.text('Close file'));
    await t.pumpAndSettle();
    await t.tap(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.text('Close file'),
      ),
    );
    await t.pumpAndSettle();
    expect(c.sent, [RemoteAction.close]);
  });

  testWidgets('go to slide sends the number', (t) async {
    final c = FakeClient();
    await open(t, c);
    await t.tap(find.text('Go to…'));
    await t.pumpAndSettle();
    await t.enterText(find.byType(TextField), '14');
    await t.tap(find.text('Go'));
    await t.pumpAndSettle();
    expect(c.gotos, [14]);
  });

  testWidgets('apps tab requests list, filters, and launches', (t) async {
    final c = FakeClient();
    await open(t, c);
    await t.tap(find.text('Apps'));
    await t.pumpAndSettle();
    expect(c.appRequests, 1);
    expect(find.text('Loading apps…'), findsOneWidget);
    // The list arrives from the laptop.
    c.pushApps([const AppInfo('a1', 'Keynote'), const AppInfo('b2', 'Safari')]);
    await t.pumpAndSettle();
    expect(find.text('Keynote'), findsOneWidget);
    await t.enterText(find.byType(TextField), 'saf');
    await t.pump();
    expect(find.text('Keynote'), findsNothing);
    await t.tap(find.text('Safari'));
    await t.pump();
    expect(c.launched, ['b2']);
  });
}
