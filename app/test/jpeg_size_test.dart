import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:slide_remote/jpeg_size.dart';

void main() {
  test('reads size from SOF0', () {
    final b = Uint8List.fromList([
      0xFF, 0xD8, // SOI
      0xFF, 0xE0, 0x00, 0x04, 0x00, 0x00, // APP0 length 4
      0xFF,
      0xC0,
      0x00,
      0x0B,
      0x08,
      0x01,
      0xC2,
      0x03,
      0x20,
      0x01,
      0x01,
      0x11,
      0x00,
    ]);
    final s = jpegSize(b)!;
    expect(s.w, 800);
    expect(s.h, 450);
  });
  test('rejects non-jpeg', () {
    expect(jpegSize(Uint8List.fromList([1, 2, 3, 4, 5])), isNull);
  });
}
