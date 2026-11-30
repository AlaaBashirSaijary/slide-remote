class PairInfo {
  final String host;
  final int port;
  final String token;
  const PairInfo(this.host, this.port, this.token);
}

/// Parses `slideremote://host:port?t=token`; null if invalid.
PairInfo? parsePairUri(String raw) {
  final Uri u;
  try {
    u = Uri.parse(raw.trim());
  } catch (_) {
    return null;
  }
  final token = u.queryParameters['t'];
  if (u.scheme != 'slideremote' ||
      u.host.isEmpty ||
      !u.hasPort ||
      token == null ||
      token.isEmpty) {
    return null;
  }
  return PairInfo(u.host, u.port, token);
}
