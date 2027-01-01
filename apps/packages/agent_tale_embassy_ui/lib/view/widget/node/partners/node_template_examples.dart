// Builds an example report from a template: a value for every JSON Schema
// field or CSV column.
part of 'node_partner_widgets.dart';

/// `name:type` per line, `*` after the type marks a required column.
List<Map<String, dynamic>> parseCsvColumns(String text) => [
      for (final line in const LineSplitter().convert(text))
        if (line.trim().isNotEmpty)
          () {
            // The last colon: a column name may hold one of its own.
            final at = line.lastIndexOf(':');
            var type = at < 0 ? '' : line.substring(at + 1).trim();
            final req = type.endsWith('*');
            if (req) type = type.substring(0, type.length - 1).trim();
            return {
              'name': (at < 0 ? line : line.substring(0, at)).trim(),
              'type': type.isEmpty ? 'string' : type,
              'required': req,
            };
          }(),
    ];

String formatCsvColumns(Object? csv) {
  final cols = (csv is Map ? csv['columns'] : null) as List? ?? const [];
  return [
    for (final c in cols)
      if (c is Map)
        '${c['name']}:${c['type'] ?? 'string'}${c['required'] == true ? '*' : ''}',
  ].join('\n');
}

/// Synthesizes a minimal conforming JSON value from a JSON Schema 2020-12
/// object so template validation and saving satisfy the node's example check
/// without requiring a separate manual example input.
Object? synthesizeJsonSchemaExample(Object? rawSchema, {int depth = 0}) {
  if (depth > 8 || rawSchema is! Map) return <String, dynamic>{};
  if (rawSchema.containsKey('const')) return rawSchema['const'];
  final enumVals = rawSchema['enum'];
  if (enumVals is List && enumVals.isNotEmpty) return enumVals.first;
  if (rawSchema.containsKey('default')) return rawSchema['default'];
  final examples = rawSchema['examples'];
  if (examples is List && examples.isNotEmpty) return examples.first;

  String type = '';
  final rawType = rawSchema['type'];
  if (rawType is String) {
    type = rawType;
  } else if (rawType is List) {
    type = rawType
        .whereType<String>()
        .firstWhere((t) => t != 'null', orElse: () => 'string');
  }
  if (type.isEmpty) {
    if (rawSchema['properties'] is Map) {
      type = 'object';
    } else if (rawSchema['items'] is Map) {
      type = 'array';
    }
  }

  switch (type) {
    case 'object':
      final props = rawSchema['properties'] is Map
          ? rawSchema['properties'] as Map
          : const {};
      final requiredKeys = <String>[
        for (final r in (rawSchema['required'] as List?) ?? const []) '$r',
      ];
      final out = <String, dynamic>{};
      for (final key in requiredKeys) {
        out[key] = synthesizeJsonSchemaExample(
          props[key] ?? const {'type': 'string'},
          depth: depth + 1,
        );
      }
      if (out.isEmpty) {
        for (final entry in props.entries) {
          out['${entry.key}'] = synthesizeJsonSchemaExample(
            entry.value,
            depth: depth + 1,
          );
        }
      }
      return out;
    case 'array':
      final minItems = (rawSchema['minItems'] as num?)?.toInt() ?? 1;
      final count = minItems > 0 ? minItems : 0;
      if (count == 0) return const <Object?>[];
      final itemSchema = rawSchema['items'] ?? const {'type': 'string'};
      return [
        for (var i = 0; i < count; i++)
          synthesizeJsonSchemaExample(itemSchema, depth: depth + 1),
      ];
    case 'integer':
      final min = (rawSchema['minimum'] as num?)?.ceil();
      final exMin = (rawSchema['exclusiveMinimum'] as num?)?.floor();
      var v = min ?? (exMin != null ? exMin + 1 : 0);
      final max = (rawSchema['maximum'] as num?)?.floor();
      if (max != null && v > max) v = max;
      final exMax = (rawSchema['exclusiveMaximum'] as num?)?.ceil();
      if (exMax != null && v >= exMax) v = exMax - 1;
      return v;
    case 'number':
      final min = (rawSchema['minimum'] as num?)?.toDouble();
      final exMin = (rawSchema['exclusiveMinimum'] as num?)?.toDouble();
      var v = min ?? (exMin != null ? exMin + 0.5 : 0.0);
      final max = (rawSchema['maximum'] as num?)?.toDouble();
      if (max != null && v > max) v = max;
      return v;
    case 'boolean':
      return true;
    case 'null':
      return null;
    default:
      final fmt = '${rawSchema['format'] ?? ''}';
      if (fmt == 'date') return '2026-01-01';
      if (fmt == 'date-time') return '2026-01-01T00:00:00Z';
      if (fmt == 'email') return 'sample@example.com';
      if (fmt == 'uri' || fmt == 'url') return 'https://example.com';
      if (fmt == 'uuid') return '00000000-0000-4000-8000-000000000000';
      final pattern = rawSchema['pattern'];
      if (pattern is String) {
        final match = exampleForPattern(pattern);
        if (match != null) return match;
      }
      var s = 'sample';
      final minLen = (rawSchema['minLength'] as num?)?.toInt() ?? 0;
      if (minLen > s.length) s = s.padRight(minLen, 'x');
      final maxLen = (rawSchema['maxLength'] as num?)?.toInt();
      if (maxLen != null && maxLen >= 0 && s.length > maxLen) {
        s = s.substring(0, maxLen);
      }
      return s;
  }
}

/// A short text matching [pattern], or null when the pattern uses something
/// beyond literals, classes, groups and repeats (the node then says why the
/// example failed, and the schema can carry its own `examples`).
String? exampleForPattern(String pattern) {
  final reader = _PatternReader(pattern);
  try {
    final text = reader.alternatives();
    return reader.done && RegExp(pattern).hasMatch(text) ? text : null;
  } on FormatException {
    return null;
  }
}

class _PatternReader {
  _PatternReader(this.source);
  final String source;
  int _at = 0;

  bool get done => _at >= source.length;
  String? get _peek => done ? null : source[_at];

  String _next() {
    if (done) throw const FormatException('unexpected end of pattern');
    return source[_at++];
  }

  /// The first branch of `a|b|c`; the others are read and dropped.
  String alternatives() {
    final first = _sequence();
    while (_peek == '|') {
      _at++;
      _sequence();
    }
    return first;
  }

  String _sequence() {
    final out = StringBuffer();
    while (!done && _peek != '|' && _peek != ')') {
      final piece = _atom();
      out.write(piece * _repeat());
    }
    return out.toString();
  }

  String _atom() {
    final c = _next();
    switch (c) {
      case '^' || r'$':
        return '';
      case '.':
        return 'a';
      case r'\':
        return _escape(_next());
      case '[':
        return _class();
      case '(':
        if (_peek == '?') {
          _at++;
          if (_next() != ':') throw const FormatException('lookaround');
        }
        final inner = alternatives();
        if (_next() != ')') throw const FormatException('open group');
        return inner;
      default:
        return c;
    }
  }

  String _escape(String c) => switch (c) {
        'd' => '0',
        'w' => 'a',
        's' => ' ',
        _ when RegExp('[A-Za-z0-9]').hasMatch(c) =>
          throw const FormatException('escape'),
        _ => c,
      };

  /// The first member of a character class.
  String _class() {
    if (_peek == '^') throw const FormatException('negated class');
    var first = _next();
    if (first == r'\') first = _escape(_next());
    while (_peek != ']') {
      if (_next() == r'\') _next();
    }
    _at++;
    return first;
  }

  int _repeat() {
    var count = 1;
    switch (_peek) {
      case '*' || '?':
        _at++;
        count = 0;
      case '+':
        _at++;
      case '{':
        final end = source.indexOf('}', _at);
        final min = end < 0
            ? null
            : int.tryParse(source.substring(_at + 1, end).split(',').first);
        if (min == null || min > 1000) throw const FormatException('repeat');
        _at = end + 1;
        count = min;
      default:
        return 1;
    }
    if (_peek == '?') _at++;
    return count;
  }
}

/// Synthesizes a valid two-line CSV sample (header + one conforming row) from
/// parsed CSV column definitions.
String synthesizeCsvExample(
  List<Map<String, dynamic>> columns, {
  String delimiter = ',',
  String decimalSeparator = '.',
}) {
  if (columns.isEmpty) return '';
  String cell(String v) =>
      v.contains(delimiter) || v.contains('"') || v.contains('\n')
          ? '"${v.replaceAll('"', '""')}"'
          : v;
  final header =
      [for (final c in columns) cell('${c['name'] ?? ''}')].join(delimiter);
  final row = [
    for (final c in columns)
      switch ('${c['type'] ?? 'string'}'.toLowerCase()) {
        'int' || 'integer' => '1',
        'number' => cell('1.5'),
        'decimal' => cell('1${decimalSeparator}5'),
        'bool' || 'boolean' => 'true',
        'date' => '2026-01-01',
        _ => 'sample',
      },
  ].join(delimiter);
  return '$header\n$row\n';
}
