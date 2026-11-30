import 'dart:async';

import 'package:flutter/material.dart';
import 'package:wakelock_plus/wakelock_plus.dart';

import '../remote_client.dart';
import '../strings.dart';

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
    return '${two(d.inMinutes)}:${two(d.inSeconds % 60)}';
  }

  Widget _big(String label, RemoteAction a, {int flex = 1}) => Expanded(
        flex: flex,
        child: Padding(
          padding: const EdgeInsets.all(6),
          child: SizedBox.expand(
            child: FilledButton(
              style: FilledButton.styleFrom(
                shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(28)),
              ),
              onPressed: () => widget.client.send(a),
              child: Text(label, style: const TextStyle(fontSize: 32)),
            ),
          ),
        ),
      );

  Widget _small(String label, RemoteAction a) => Expanded(
        child: Padding(
          padding: const EdgeInsets.all(6),
          child: OutlinedButton(
            onPressed: () => widget.client.send(a),
            child: Text(label),
          ),
        ),
      );

  @override
  Widget build(BuildContext context) {
    final s = Strings.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(s.title), actions: [
        Center(
            child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16),
          child: Text(_elapsed, style: const TextStyle(fontSize: 18)),
        )),
      ]),
      body: SafeArea(
        child: StreamBuilder<ConnState>(
          stream: widget.client.state,
          initialData: widget.client.current,
          builder: (context, snap) {
            final st = snap.data ?? ConnState.disconnected;
            final (label, color) = switch (st) {
              ConnState.connected => (s.connected, Colors.green),
              ConnState.connecting => (s.connecting, Colors.orange),
              ConnState.disconnected => (s.disconnected, Colors.red),
            };
            return Column(children: [
              Container(
                width: double.infinity,
                color: color,
                padding: const EdgeInsets.all(8),
                child: Text(label,
                    textAlign: TextAlign.center,
                    style: const TextStyle(color: Colors.white)),
              ),
              _row([_big(s.next, RemoteAction.next)], 3),
              _row([_big(s.prev, RemoteAction.prev)], 2),
              SizedBox(
                height: 72,
                child: Row(children: [
                  _small(s.start, RemoteAction.start),
                  _small(s.stop, RemoteAction.stop),
                  _small(s.blank, RemoteAction.blank),
                ]),
              ),
            ]);
          },
        ),
      ),
    );
  }

  Widget _row(List<Widget> kids, int flex) =>
      Expanded(flex: flex, child: Row(children: kids));
}
