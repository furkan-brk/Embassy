// Single decode point for base64 Sigil PNGs returned by the AI pipeline.
// Memoized so scrolling a grid of agent cards doesn't re-run base64Decode
// on every rebuild. This is the only file allowed to call base64Decode
// directly — check_conventions.sh's raw-base64Decode gate enforces it.

import 'dart:convert';
import 'dart:typed_data';

class SigilImageCache {
  SigilImageCache._();

  static final Map<String, Uint8List> _cache = {};

  static Uint8List decode(String base64Str) =>
      _cache.putIfAbsent(base64Str, () => base64Decode(base64Str));
}
