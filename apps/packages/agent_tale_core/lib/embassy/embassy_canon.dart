/// RFC 8785 JSON Canonicalization Scheme (JCS), the canonical form behind
/// every Embassy hash and signature (plan §7, F-FND-05).
///
/// Kept byte-identical with the Go implementation
/// (`services/shared/pkg/canon`) and the Hardhat helper through the shared
/// vector file `services/shared/pkg/canon/testdata/vectors.json`.
///
/// Dart's `double.toString()` and `jsonEncode` differ from ECMAScript (e.g.
/// `100.0`), so numbers and strings are written here explicitly.
library;

/// Thrown for values JCS cannot represent (NaN, Infinity, unsupported types).
class EmbassyCanonException implements Exception {
  EmbassyCanonException(this.message);
  final String message;
  @override
  String toString() => 'EmbassyCanonException: $message';
}

/// Returns the JCS form of [value]: `null`, `bool`, `num`, `String`, `List`
/// and `Map<String, dynamic>` (as produced by `jsonDecode`).
String embassyCanonicalize(Object? value) {
  final b = StringBuffer();
  _write(b, value);
  return b.toString();
}

void _write(StringBuffer b, Object? v) {
  if (v == null) {
    b.write('null');
  } else if (v is bool) {
    b.write(v ? 'true' : 'false');
  } else if (v is num) {
    b.write(embassyFormatNumber(v.toDouble()));
  } else if (v is String) {
    _writeString(b, v);
  } else if (v is List) {
    b.write('[');
    for (var i = 0; i < v.length; i++) {
      if (i > 0) b.write(',');
      _write(b, v[i]);
    }
    b.write(']');
  } else if (v is Map) {
    // String.compareTo orders by UTF-16 code units, as JCS requires.
    final keys = v.keys.map((k) {
      if (k is! String) {
        throw EmbassyCanonException('object member name is not a string: $k');
      }
      return k;
    }).toList()
      ..sort();
    b.write('{');
    for (var i = 0; i < keys.length; i++) {
      if (i > 0) b.write(',');
      _writeString(b, keys[i]);
      b.write(':');
      _write(b, v[keys[i]]);
    }
    b.write('}');
  } else {
    throw EmbassyCanonException('unsupported type ${v.runtimeType}');
  }
}

const _hex = '0123456789abcdef';

/// ECMAScript JSON.stringify string escaping (RFC 8785 §3.2.2.2).
void _writeString(StringBuffer b, String s) {
  b.write('"');
  for (final r in s.runes) {
    switch (r) {
      case 0x22:
        b.write(r'\"');
      case 0x5c:
        b.write(r'\\');
      case 0x08:
        b.write(r'\b');
      case 0x0c:
        b.write(r'\f');
      case 0x0a:
        b.write(r'\n');
      case 0x0d:
        b.write(r'\r');
      case 0x09:
        b.write(r'\t');
      default:
        if (r < 0x20) {
          b
            ..write(r'\u00')
            ..write(_hex[r >> 4])
            ..write(_hex[r & 0xf]);
        } else {
          b.writeCharCode(r);
        }
    }
  }
  b.write('"');
}

/// ECMAScript Number::toString (radix 10), as RFC 8785 §3.2.2.3 requires.
String embassyFormatNumber(double f) {
  if (f.isNaN || f.isInfinite) {
    throw EmbassyCanonException('$f is not a JSON number');
  }
  if (f == 0) return '0'; // also -0
  final neg = f < 0;
  if (neg) f = -f;
  // Shortest round-tripping digits: "d.ddde+x".
  final e = f.toStringAsExponential();
  final parts = e.split('e');
  final digits = parts[0].replaceFirst('.', '');
  final exp = int.parse(parts[1]);
  final k = digits.length;
  final n = exp + 1;
  String out;
  if (k <= n && n <= 21) {
    out = digits + '0' * (n - k);
  } else if (0 < n && n <= 21) {
    out = '${digits.substring(0, n)}.${digits.substring(n)}';
  } else if (-6 < n && n <= 0) {
    out = '0.${'0' * -n}$digits';
  } else {
    final sign = n - 1 < 0 ? '-' : '+';
    final absExp = (n - 1).abs();
    out = k == 1
        ? '${digits}e$sign$absExp'
        : '${digits[0]}.${digits.substring(1)}e$sign$absExp';
  }
  return neg ? '-$out' : out;
}
