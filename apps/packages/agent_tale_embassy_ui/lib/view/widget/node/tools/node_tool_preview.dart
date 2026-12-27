// What a test call sends and what its answer looks like: arguments from the
// schema's fields, names the tool does not have, and the records that arrived
// whole in a preview the node cut at its size limit.
import 'dart:convert';

import '../../general/mcp_tool_call_form.dart';
import '../delivery/node_report_table.dart';

/// Parses the test sheet's argument text: empty = `{}`, else a JSON object.
Map<String, dynamic>? parseToolArgs(String text) {
  if (text.trim().isEmpty) return const {};
  try {
    final v = jsonDecode(text);
    return v is Map<String, dynamic> ? v : null;
  } on FormatException {
    return null;
  }
}

/// Parameter names the schema lists, or null when it lists none to check
/// against (no schema, or one that accepts any name).
List<String>? toolParameterNames(Object? schema) {
  if (schema is! Map) return null;
  final open = schema['additionalProperties'];
  if (open == true || open is Map) return null;
  final properties = schema['properties'];
  return properties is Map ? [for (final k in properties.keys) '$k'] : const [];
}

/// Arguments the tool does not have. The node ignores them and still calls the
/// service, so the answer would look like a result for them.
List<String> unknownToolArgs(Object? schema, Map<String, dynamic> args) {
  final names = toolParameterNames(schema);
  return names == null
      ? const []
      : [
          for (final k in args.keys)
            if (!names.contains(k)) k,
        ];
}

enum ToolArgIssue { required, type }

/// The form's arguments and what is wrong with them. Empty fields are left
/// out, booleans included: [booleans] holds only the ones that were chosen.
(Map<String, dynamic>, Map<String, ToolArgIssue>) toolFormArgs(
  List<McpFormField> fields,
  Map<String, bool> booleans,
) {
  final args = <String, dynamic>{};
  final issues = <String, ToolArgIssue>{};
  for (final f in fields) {
    final raw = f.controller?.text.trim() ?? '';
    final Object? value = switch (f.kind) {
      McpFieldKind.boolean => booleans[f.key],
      _ when raw.isEmpty => null,
      McpFieldKind.integer => int.tryParse(raw),
      McpFieldKind.number => num.tryParse(raw),
      McpFieldKind.string => raw,
      McpFieldKind.other => _jsonOrText(raw),
    };
    if (value != null) {
      args[f.key] = value;
    } else if (raw.isNotEmpty) {
      issues[f.key] = ToolArgIssue.type;
    } else if (f.required) {
      issues[f.key] = ToolArgIssue.required;
    }
  }
  return (args, issues);
}

Object? _jsonOrText(String raw) {
  try {
    return jsonDecode(raw);
  } on FormatException {
    return raw;
  }
}

/// A preview ready to show: its records when it is a list, and its text.
class ToolPreview {
  const ToolPreview._({
    required this.text,
    this.records,
    this.facts = const [],
    this.total,
    this.empty = false,
  });

  /// Indented when the whole answer arrived as JSON, else as it came.
  final String text;
  final ReportTable? records;

  /// Plain values that came beside the records.
  final List<(String, String)> facts;

  /// How many records the service says it has, when it says so.
  final int? total;

  /// The answer is a list without records.
  final bool empty;

  static const _countKeys = ['count', 'total', 'total_count'];
  static const _listKeys = ['items', 'data', 'results', 'records', 'rows'];

  factory ToolPreview.parse(String body, {required bool truncated}) {
    final json = truncated ? _wholeRecords(body) : body;
    Object? data;
    try {
      data = json == null ? null : jsonDecode(json);
    } on FormatException {
      data = null;
    }
    if (json == null || data == null) return ToolPreview._(text: body);
    final text =
        truncated ? body : const JsonEncoder.withIndent('  ').convert(data);
    final list = data is Map
        ? _listKeys.map((k) => (data! as Map)[k]).whereType<List>().firstOrNull
        : data;
    if (list is List && list.isEmpty) {
      return ToolPreview._(text: text, empty: true);
    }
    final doc = ReportDocument.parse(json, 'json');
    final table = doc?.table;
    if (table == null || table.rows.isEmpty) return ToolPreview._(text: text);
    final total = data is Map
        ? _countKeys.map((k) => (data! as Map)[k]).whereType<int>().firstOrNull
        : null;
    return ToolPreview._(
      text: text,
      records: table,
      facts: doc!.facts,
      total: total != null && total >= table.rows.length ? total : null,
    );
  }

  /// [body] up to the last record of its outermost list that arrived whole,
  /// with the open brackets closed. Null when none did.
  static String? _wholeRecords(String body) {
    final open = <String>[];
    var quoted = false;
    String? whole;
    for (var i = 0; i < body.length; i++) {
      final ch = body[i];
      if (quoted) {
        if (ch == r'\') {
          i++;
        } else if (ch == '"') {
          quoted = false;
        }
        continue;
      }
      switch (ch) {
        case '"':
          quoted = true;
        case '{':
          open.add('}');
        case '[':
          open.add(']');
        case '}' || ']':
          if (open.isEmpty) return null;
          open.removeLast();
          if (ch == '}' &&
              open.isNotEmpty &&
              open.last == ']' &&
              open.where((c) => c == ']').length == 1) {
            whole = body.substring(0, i + 1) + open.reversed.join();
          }
      }
    }
    return whole;
  }
}
