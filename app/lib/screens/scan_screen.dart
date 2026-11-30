import 'package:flutter/material.dart';
import 'package:mobile_scanner/mobile_scanner.dart';

import '../pair_uri.dart';
import '../remote_client.dart';
import '../strings.dart';
import 'remote_screen.dart';

class ScanScreen extends StatefulWidget {
  const ScanScreen({super.key});
  @override
  State<ScanScreen> createState() => _ScanScreenState();
}

class _ScanScreenState extends State<ScanScreen> {
  bool _handled = false;
  String? _error;

  Future<void> _onDetect(BarcodeCapture cap) async {
    if (_handled) return;
    final raw = cap.barcodes.map((b) => b.rawValue).whereType<String>().firstOrNull;
    if (raw == null) return;
    final info = parsePairUri(raw);
    if (info == null) {
      setState(() => _error = Strings.of(context).badCode);
      return;
    }
    _handled = true;
    final client = RemoteClient();
    final nav = Navigator.of(context);
    client.connect(info); // keeps retrying in the background
    await nav.push(MaterialPageRoute(builder: (_) => RemoteScreen(client: client)));
    // push completes when the remote screen is popped: stop reconnecting.
    await client.dispose();
    _handled = false;
  }

  @override
  Widget build(BuildContext context) {
    final s = Strings.of(context);
    return Scaffold(
      appBar: AppBar(title: Text(s.title)),
      body: Stack(children: [
        MobileScanner(onDetect: _onDetect),
        Positioned(
          left: 0,
          right: 0,
          bottom: 32,
          child: Text(_error ?? s.scanHint,
              textAlign: TextAlign.center,
              style: const TextStyle(
                  color: Colors.white, fontSize: 18, backgroundColor: Colors.black54)),
        ),
      ]),
    );
  }
}
