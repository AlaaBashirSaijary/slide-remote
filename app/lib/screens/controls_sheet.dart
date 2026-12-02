import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../remote_client.dart';
import '../strings.dart';
import '../theme.dart';

/// Extra controls: slides, windows, sound, scrolling, and opening programs.
Future<void> showControlsSheet(BuildContext context, RemoteClient client) {
  return showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    backgroundColor: Palette.night,
    showDragHandle: true,
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(28)),
    ),
    builder: (_) => FractionallySizedBox(
      heightFactor: 0.88,
      child: ControlsSheet(client: client),
    ),
  );
}

class ControlsSheet extends StatelessWidget {
  const ControlsSheet({super.key, required this.client});
  final RemoteClient client;

  @override
  Widget build(BuildContext context) {
    final s = Strings.of(context);
    return DefaultTabController(
      length: 2,
      child: Column(
        children: [
          TabBar(
            indicatorColor: Palette.beam,
            labelColor: Palette.beam,
            unselectedLabelColor: Palette.muted,
            dividerColor: Palette.surface,
            labelStyle: const TextStyle(
              fontSize: 17,
              fontWeight: FontWeight.w700,
            ),
            tabs: [
              Tab(text: s.controls),
              Tab(text: s.appsTab),
            ],
          ),
          Expanded(
            child: TabBarView(
              children: [
                _ControlsTab(client: client),
                _AppsTab(client: client),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _ControlsTab extends StatelessWidget {
  const _ControlsTab({required this.client});
  final RemoteClient client;

  void _send(RemoteAction a) {
    HapticFeedback.lightImpact();
    client.send(a);
  }

  Future<void> _confirmClose(BuildContext context) async {
    final s = Strings.of(context);
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        backgroundColor: Palette.surface,
        title: Text(
          s.closeConfirmTitle,
          style: const TextStyle(color: Palette.chalk, fontSize: 20),
        ),
        content: Text(
          s.closeConfirmBody,
          style: const TextStyle(color: Palette.muted),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(s.cancel, style: const TextStyle(color: Palette.muted)),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(
              s.closeWindow,
              style: const TextStyle(color: Palette.bad),
            ),
          ),
        ],
      ),
    );
    if (ok == true) _send(RemoteAction.close);
  }

  Future<void> _askSlide(BuildContext context) async {
    final s = Strings.of(context);
    final ctl = TextEditingController();
    final n = await showDialog<int>(
      context: context,
      builder: (ctx) => AlertDialog(
        backgroundColor: Palette.surface,
        title: Text(s.gotoSlide, style: const TextStyle(color: Palette.chalk)),
        content: TextField(
          controller: ctl,
          autofocus: true,
          keyboardType: TextInputType.number,
          inputFormatters: [FilteringTextInputFormatter.digitsOnly],
          style: const TextStyle(color: Palette.chalk, fontSize: 24),
          decoration: InputDecoration(
            hintText: s.slideNumber,
            hintStyle: const TextStyle(color: Palette.muted),
          ),
          onSubmitted: (v) => Navigator.pop(ctx, int.tryParse(v)),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(s.cancel, style: const TextStyle(color: Palette.muted)),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx, int.tryParse(ctl.text)),
            child: Text(s.go, style: const TextStyle(color: Palette.beam)),
          ),
        ],
      ),
    );
    if (n != null && n >= 1 && n <= 9999) {
      HapticFeedback.lightImpact();
      client.gotoSlide(n);
    }
  }

  @override
  Widget build(BuildContext context) {
    final s = Strings.of(context);
    Widget tool(
      String label,
      IconData icon,
      VoidCallback onTap, {
      bool danger = false,
    }) => _Tool(label: label, icon: icon, onTap: onTap, danger: danger);
    Widget row(List<Widget> kids) => Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: SizedBox(
        height: 84,
        child: Row(
          children: [
            for (var i = 0; i < kids.length; i++) ...[
              if (i > 0) const SizedBox(width: 10),
              Expanded(child: kids[i]),
            ],
          ],
        ),
      ),
    );
    Widget title(String t) => Padding(
      padding: const EdgeInsets.fromLTRB(4, 14, 4, 8),
      child: Text(
        t,
        style: const TextStyle(
          color: Palette.muted,
          fontSize: 14,
          fontWeight: FontWeight.w500,
        ),
      ),
    );
    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 0, 16, 24),
      children: [
        title(s.slidesSection),
        row([
          tool(
            s.first,
            Icons.first_page_rounded,
            () => _send(RemoteAction.first),
          ),
          tool(s.last, Icons.last_page_rounded, () => _send(RemoteAction.last)),
          tool(s.gotoSlide, Icons.pin_rounded, () => _askSlide(context)),
        ]),
        title(s.windowSection),
        row([
          tool(
            s.switchApp,
            Icons.swap_horiz_rounded,
            () => _send(RemoteAction.switchapp),
          ),
          tool(
            s.desktop,
            Icons.desktop_windows_rounded,
            () => _send(RemoteAction.desktop),
          ),
          tool(
            s.closeWindow,
            Icons.close_rounded,
            () => _confirmClose(context),
            danger: true,
          ),
        ]),
        title(s.soundSection),
        row([
          tool(
            s.volDown,
            Icons.volume_down_rounded,
            () => _send(RemoteAction.voldown),
          ),
          tool(
            s.mute,
            Icons.volume_off_rounded,
            () => _send(RemoteAction.mute),
          ),
          tool(
            s.volUp,
            Icons.volume_up_rounded,
            () => _send(RemoteAction.volup),
          ),
          tool(
            s.playPause,
            Icons.play_circle_rounded,
            () => _send(RemoteAction.playpause),
          ),
        ]),
        title(s.scrollSection),
        row([
          tool(
            s.scrollUp,
            Icons.keyboard_arrow_up_rounded,
            () => _send(RemoteAction.scrollup),
          ),
          tool(
            s.scrollDown,
            Icons.keyboard_arrow_down_rounded,
            () => _send(RemoteAction.scrolldown),
          ),
        ]),
      ],
    );
  }
}

class _Tool extends StatelessWidget {
  const _Tool({
    required this.label,
    required this.icon,
    required this.onTap,
    this.danger = false,
  });
  final String label;
  final IconData icon;
  final VoidCallback onTap;
  final bool danger;

  @override
  Widget build(BuildContext context) {
    final fg = danger ? Palette.bad : Palette.chalk;
    return Material(
      color: Palette.surface,
      borderRadius: BorderRadius.circular(20),
      child: InkWell(
        borderRadius: BorderRadius.circular(20),
        onTap: onTap,
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Icon(icon, color: fg, size: 28),
            const SizedBox(height: 4),
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: 4),
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  color: fg,
                  fontSize: 13,
                  fontWeight: FontWeight.w500,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _AppsTab extends StatefulWidget {
  const _AppsTab({required this.client});
  final RemoteClient client;
  @override
  State<_AppsTab> createState() => _AppsTabState();
}

class _AppsTabState extends State<_AppsTab> {
  List<AppInfo>? _apps;
  String _q = '';
  late final _sub = widget.client.apps.listen((a) => setState(() => _apps = a));

  @override
  void initState() {
    super.initState();
    _sub; // start listening before asking
    widget.client.requestApps();
  }

  @override
  void dispose() {
    _sub.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final s = Strings.of(context);
    final apps = _apps;
    final shown = apps == null
        ? const <AppInfo>[]
        : apps
              .where((a) => a.name.toLowerCase().contains(_q.toLowerCase()))
              .toList();
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 8),
          child: TextField(
            onChanged: (v) => setState(() => _q = v),
            style: const TextStyle(color: Palette.chalk),
            decoration: InputDecoration(
              hintText: s.searchApps,
              hintStyle: const TextStyle(color: Palette.muted),
              prefixIcon: const Icon(
                Icons.search_rounded,
                color: Palette.muted,
              ),
              filled: true,
              fillColor: Palette.surface,
              border: OutlineInputBorder(
                borderRadius: BorderRadius.circular(16),
                borderSide: BorderSide.none,
              ),
            ),
          ),
        ),
        Expanded(
          child: apps == null
              ? Center(
                  child: Text(
                    s.loadingApps,
                    style: const TextStyle(color: Palette.muted),
                  ),
                )
              : shown.isEmpty
              ? Center(
                  child: Text(
                    s.noApps,
                    style: const TextStyle(color: Palette.muted),
                  ),
                )
              : ListView.builder(
                  padding: const EdgeInsets.fromLTRB(16, 4, 16, 24),
                  itemCount: shown.length,
                  itemBuilder: (context, i) {
                    final a = shown[i];
                    return ListTile(
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(16),
                      ),
                      leading: CircleAvatar(
                        backgroundColor: Palette.surfaceHigh,
                        child: Text(
                          a.name.characters.first.toUpperCase(),
                          style: const TextStyle(
                            color: Palette.beam,
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                      ),
                      title: Text(
                        a.name,
                        style: const TextStyle(color: Palette.chalk),
                      ),
                      onTap: () {
                        HapticFeedback.mediumImpact();
                        widget.client.launch(a.id);
                        Navigator.of(context).pop();
                      },
                    );
                  },
                ),
        ),
      ],
    );
  }
}
