/// Keccak-256 (the Ethereum hash, original Keccak padding 0x01, not SHA3-256).
///
/// Lanes are kept as two 32-bit halves so the code gives the same result on
/// the Dart VM and on the web, where integers are JavaScript numbers and
/// 64-bit bit operations are not available.
library;

import 'dart:convert';
import 'dart:typed_data';

const List<int> _rcHi = [
  0x00000000, 0x00000000, 0x80000000, 0x80000000, 0x00000000, 0x00000000, //
  0x80000000, 0x80000000, 0x00000000, 0x00000000, 0x00000000, 0x00000000,
  0x00000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000, 0x80000000,
  0x00000000, 0x80000000, 0x80000000, 0x80000000, 0x00000000, 0x80000000,
];
const List<int> _rcLo = [
  0x00000001, 0x00008082, 0x0000808A, 0x80008000, 0x0000808B, 0x80000001, //
  0x80008081, 0x00008009, 0x0000008A, 0x00000088, 0x80008009, 0x8000000A,
  0x8000808B, 0x0000008B, 0x00008089, 0x00008003, 0x00008002, 0x00000080,
  0x0000800A, 0x8000000A, 0x80008081, 0x00008080, 0x80000001, 0x80008008,
];

// Rotation offsets by lane index x + 5y.
const List<int> _rot = [
  0, 1, 62, 28, 27, 36, 44, 6, 55, 20, 3, 10, 43, 25, 39, //
  41, 45, 15, 21, 8, 18, 2, 61, 56, 14,
];

const int _mask = 0xFFFFFFFF;
const int _rate = 136; // bytes, for a 256-bit output

void _keccakF(Uint32List lo, Uint32List hi) {
  final cLo = Uint32List(5), cHi = Uint32List(5);
  final bLo = Uint32List(25), bHi = Uint32List(25);
  for (var round = 0; round < 24; round++) {
    // theta
    for (var x = 0; x < 5; x++) {
      cLo[x] = lo[x] ^ lo[x + 5] ^ lo[x + 10] ^ lo[x + 15] ^ lo[x + 20];
      cHi[x] = hi[x] ^ hi[x + 5] ^ hi[x + 10] ^ hi[x + 15] ^ hi[x + 20];
    }
    for (var x = 0; x < 5; x++) {
      final pLo = cLo[(x + 1) % 5], pHi = cHi[(x + 1) % 5];
      // rotl 1
      final rLo = ((pLo << 1) | (pHi >>> 31)) & _mask;
      final rHi = ((pHi << 1) | (pLo >>> 31)) & _mask;
      final dLo = cLo[(x + 4) % 5] ^ rLo, dHi = cHi[(x + 4) % 5] ^ rHi;
      for (var y = 0; y < 25; y += 5) {
        lo[x + y] ^= dLo;
        hi[x + y] ^= dHi;
      }
    }
    // rho + pi
    for (var x = 0; x < 5; x++) {
      for (var y = 0; y < 5; y++) {
        final i = x + 5 * y;
        var l = lo[i], h = hi[i];
        var n = _rot[i];
        if (n >= 32) {
          final t = l;
          l = h;
          h = t;
          n -= 32;
        }
        int nl = l, nh = h;
        if (n > 0) {
          nl = ((l << n) | (h >>> (32 - n))) & _mask;
          nh = ((h << n) | (l >>> (32 - n))) & _mask;
        }
        final j = y + 5 * ((2 * x + 3 * y) % 5);
        bLo[j] = nl;
        bHi[j] = nh;
      }
    }
    // chi
    for (var y = 0; y < 25; y += 5) {
      for (var x = 0; x < 5; x++) {
        final a = x + y, b = (x + 1) % 5 + y, c = (x + 2) % 5 + y;
        lo[a] = (bLo[a] ^ ((~bLo[b] & _mask) & bLo[c])) & _mask;
        hi[a] = (bHi[a] ^ ((~bHi[b] & _mask) & bHi[c])) & _mask;
      }
    }
    // iota
    lo[0] ^= _rcLo[round];
    hi[0] ^= _rcHi[round];
  }
}

/// Keccak-256 of [data].
Uint8List embassyKeccak256(List<int> data) {
  final lo = Uint32List(25), hi = Uint32List(25);
  final padded = Uint8List(((data.length ~/ _rate) + 1) * _rate)
    ..setRange(0, data.length, data);
  padded[data.length] ^= 0x01;
  padded[padded.length - 1] ^= 0x80;
  for (var off = 0; off < padded.length; off += _rate) {
    for (var i = 0; i < _rate ~/ 8; i++) {
      final p = off + i * 8;
      lo[i] ^= padded[p] |
          (padded[p + 1] << 8) |
          (padded[p + 2] << 16) |
          (padded[p + 3] << 24);
      hi[i] ^= padded[p + 4] |
          (padded[p + 5] << 8) |
          (padded[p + 6] << 16) |
          (padded[p + 7] << 24);
    }
    _keccakF(lo, hi);
  }
  final out = Uint8List(32);
  for (var i = 0; i < 4; i++) {
    for (var k = 0; k < 4; k++) {
      out[i * 8 + k] = (lo[i] >>> (8 * k)) & 0xFF;
      out[i * 8 + 4 + k] = (hi[i] >>> (8 * k)) & 0xFF;
    }
  }
  return out;
}

/// Keccak-256 of the UTF-8 bytes of [s].
Uint8List embassyKeccak256Utf8(String s) => embassyKeccak256(utf8.encode(s));

/// 0x-prefixed lowercase hex.
String embassyHex(List<int> b) =>
    '0x${b.map((x) => x.toRadixString(16).padLeft(2, '0')).join()}';
