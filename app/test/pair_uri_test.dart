import 'package:flutter_test/flutter_test.dart';
import 'package:slide_remote/pair_uri.dart';

void main() {
  test('parses valid uri', () {
    final p = parsePairUri('slideremote://192.168.43.1:8765?t=abc123')!;
    expect(p.host, '192.168.43.1');
    expect(p.port, 8765);
    expect(p.token, 'abc123');
  });
  test('rejects wrong scheme', () {
    expect(parsePairUri('http://192.168.43.1:8765?t=abc'), isNull);
  });
  test('rejects missing token', () {
    expect(parsePairUri('slideremote://192.168.43.1:8765'), isNull);
    expect(parsePairUri('slideremote://192.168.43.1:8765?t='), isNull);
  });
  test('rejects missing port and garbage', () {
    expect(parsePairUri('slideremote://192.168.43.1?t=abc'), isNull);
    expect(parsePairUri('not a uri at all'), isNull);
  });
}
