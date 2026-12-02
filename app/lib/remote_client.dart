import 'dart:async';
import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:web_socket_channel/web_socket_channel.dart';

import 'pair_uri.dart';

enum RemoteAction {
  next,
  prev,
  start,
  stop,
  blank,
  first,
  last,
  close,
  switchapp,
  desktop,
  volup,
  voldown,
  mute,
  playpause,
  scrollup,
  scrolldown,
}

/// A program installed on the laptop that can be opened from the phone.
class AppInfo {
  final String id;
  final String name;
  const AppInfo(this.id, this.name);
}

enum ConnState { disconnected, connecting, connected }

class RemoteClient {
  RemoteClient({this.retryDelay = const Duration(seconds: 2)});

  final Duration retryDelay;
  final _state = StreamController<ConnState>.broadcast();
  final _frames = StreamController<Uint8List>.broadcast();
  final _errors = StreamController<String>.broadcast();
  final _apps = StreamController<List<AppInfo>>.broadcast();
  ConnState _current = ConnState.disconnected;
  WebSocketChannel? _channel;
  PairInfo? _info;
  bool _disposed = false;
  bool _rejected = false;
  Timer? _retry;

  Stream<ConnState> get state => _state.stream;

  /// JPEG pictures of the laptop screen.
  Stream<Uint8List> get frames => _frames.stream;

  /// The laptop's list of installed programs (reply to [requestApps]).
  Stream<List<AppInfo>> get apps => _apps.stream;

  /// Error texts sent by the laptop (e.g. missing screen permission).
  Stream<String> get errors => _errors.stream;
  ConnState get current => _current;

  void _set(ConnState s) {
    if (_current == s || _state.isClosed) return;
    _current = s;
    _state.add(s);
  }

  /// Connects and keeps reconnecting with the same token until [dispose].
  /// Completes after the first attempt finishes (connected or failed).
  Future<void> connect(PairInfo info) async {
    _info = info;
    _disposed = false;
    _rejected = false;
    await _attempt();
  }

  Future<void> _attempt() async {
    final info = _info;
    if (info == null || _disposed || _rejected) return;
    _set(ConnState.connecting);
    final done = Completer<void>();
    try {
      final ch = WebSocketChannel.connect(
        Uri.parse('ws://${info.host}:${info.port}/ws'),
      );
      _channel = ch;
      await ch.ready;
      ch.sink.add(jsonEncode({'t': 'hello', 'token': info.token}));
      ch.stream.listen(
        (m) {
          if (m is! String) {
            if (!_frames.isClosed) {
              _frames.add(Uint8List.fromList(m as List<int>));
            }
            return;
          }
          final j = jsonDecode(m);
          if (j['t'] == 'apps') {
            final list = [
              for (final a in (j['apps'] as List? ?? const []))
                AppInfo('${a['id']}', '${a['name']}'),
            ];
            if (!_apps.isClosed) _apps.add(list);
            return;
          }
          if (j['t'] == 'ok' && _current != ConnState.connected) {
            _set(ConnState.connected);
            ch.sink.add(jsonEncode({'t': 'mirror', 'on': true}));
            if (!done.isCompleted) done.complete();
          } else if (j['t'] == 'err') {
            if (_current != ConnState.connected) {
              _rejected = true; // bad token: retrying would not help
            } else if (!_errors.isClosed) {
              _errors.add('${j['error']}');
            }
          }
        },
        onDone: () {
          _lost();
          if (!done.isCompleted) done.complete();
        },
        onError: (_) {
          _lost();
          if (!done.isCompleted) done.complete();
        },
      );
    } catch (_) {
      _lost();
      if (!done.isCompleted) done.complete();
    }
    await done.future;
  }

  void _lost() {
    _channel = null;
    _set(ConnState.disconnected);
    if (_disposed || _rejected) return;
    _retry?.cancel();
    _retry = Timer(retryDelay, _attempt);
  }

  void send(RemoteAction a) {
    if (_current != ConnState.connected) return;
    _channel?.sink.add(jsonEncode({'t': 'key', 'k': a.name}));
  }

  void _sendJson(Map<String, Object?> msg) {
    if (_current != ConnState.connected) return;
    _channel?.sink.add(jsonEncode(msg));
  }

  /// Test hook: pretend the laptop sent this list.
  @visibleForTesting
  void pushApps(List<AppInfo> list) => _apps.add(list);

  /// Asks the laptop for its installed programs.
  void requestApps() => _sendJson({'t': 'apps'});

  /// Opens a program from the list sent by the laptop.
  void launch(String id) => _sendJson({'t': 'launch', 'id': id});

  /// Jumps to a slide number (types the number and presses Enter).
  void gotoSlide(int n) => _sendJson({'t': 'goto', 'n': n});

  /// Clicks on the laptop at a position given as fractions (0..1) of its screen.
  void sendTap(double x, double y) {
    if (_current != ConnState.connected) return;
    _channel?.sink.add(jsonEncode({'t': 'tap', 'x': x, 'y': y}));
  }

  Future<void> dispose() async {
    _disposed = true;
    _retry?.cancel();
    final ch = _channel;
    _channel = null;
    await ch?.sink.close();
    await _state.close();
    await _frames.close();
    await _errors.close();
    await _apps.close();
  }
}
