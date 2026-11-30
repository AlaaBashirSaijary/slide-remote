import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:slide_remote/main.dart';
import 'package:slide_remote/remote_client.dart';
import 'package:slide_remote/screens/remote_screen.dart';

class FakeClient extends RemoteClient {
  final sent = <RemoteAction>[];
  ConnState fakeState = ConnState.connected;
  @override
  ConnState get current => fakeState;
  @override
  void send(RemoteAction a) => sent.add(a);
}

Widget app(RemoteClient c) => SlideRemoteApp(home: RemoteScreen(client: c));

void main() {
  testWidgets('tapping Next sends next', (t) async {
    final c = FakeClient();
    await t.pumpWidget(app(c));
    await t.tap(find.text('Next'));
    expect(c.sent, [RemoteAction.next]);
  });

  testWidgets('shows disconnected status', (t) async {
    final c = FakeClient()..fakeState = ConnState.disconnected;
    await t.pumpWidget(app(c));
    expect(find.text('Disconnected'), findsOneWidget);
  });

  testWidgets('Arabic locale renders Arabic and RTL', (t) async {
    t.platformDispatcher.localesTestValue = const [Locale('ar')];
    addTearDown(t.platformDispatcher.clearLocalesTestValue);
    await t.pumpWidget(app(FakeClient()));
    await t.pump();
    expect(find.text('التالي'), findsOneWidget);
    expect(
      Directionality.of(t.element(find.text('التالي'))),
      TextDirection.rtl,
    );
  });
}
