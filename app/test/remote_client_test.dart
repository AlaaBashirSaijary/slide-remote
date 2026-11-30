import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:slide_remote/pair_uri.dart';
import 'package:slide_remote/remote_client.dart';

void main() {
  late HttpServer server;
  final received = <String>[];
  final sockets = <WebSocket>[];

  setUp(() async {
    received.clear();
    sockets.clear();
    server = await HttpServer.bind('127.0.0.1', 0);
    server.listen((req) async {
      final ws = await WebSocketTransformer.upgrade(req);
      sockets.add(ws);
      ws.listen((m) {
        received.add(m as String);
        if (m.contains('"hello"')) ws.add('{"t":"ok"}');
      });
    });
  });
  tearDown(() => server.close(force: true));

  PairInfo info() => PairInfo('127.0.0.1', server.port, 'tok');

  test('sends hello first, then key', () async {
    final c = RemoteClient(retryDelay: const Duration(milliseconds: 50));
    await c.connect(info());
    c.send(RemoteAction.next);
    await Future.delayed(const Duration(milliseconds: 100));
    expect(jsonDecode(received[0]), {'t': 'hello', 'token': 'tok'});
    expect(jsonDecode(received[1]), {'t': 'mirror', 'on': true});
    expect(jsonDecode(received[2]), {'t': 'key', 'k': 'next'});
    await c.dispose();
  });

  test('receives screen frames and sends taps', () async {
    final c = RemoteClient(retryDelay: const Duration(milliseconds: 50));
    final frames = <List<int>>[];
    c.frames.listen(frames.add);
    await c.connect(info());
    sockets.first.add([0xFF, 0xD8, 1, 2]);
    c.sendTap(0.25, 0.75);
    await Future.delayed(const Duration(milliseconds: 100));
    expect(frames.single, [0xFF, 0xD8, 1, 2]);
    expect(jsonDecode(received.last), {'t': 'tap', 'x': 0.25, 'y': 0.75});
    await c.dispose();
  });

  test('send is a no-op when not connected', () async {
    final c = RemoteClient();
    c.send(RemoteAction.next);
    expect(received, isEmpty);
    await c.dispose();
  });

  test('reports disconnected on close and reconnects', () async {
    final c = RemoteClient(retryDelay: const Duration(milliseconds: 50));
    final states = <ConnState>[];
    c.state.listen(states.add);
    await c.connect(info());
    await sockets.first.close();
    await Future.delayed(const Duration(milliseconds: 400));
    expect(states, contains(ConnState.disconnected));
    expect(states.last, ConnState.connected);
    expect(received.where((m) => m.contains('hello')).length, 2);
    await c.dispose();
  });
}
