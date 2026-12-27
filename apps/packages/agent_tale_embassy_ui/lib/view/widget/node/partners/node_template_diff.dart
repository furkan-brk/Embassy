// Reads the fields out of a template version and compares two versions line
// by line.
part of 'node_partner_widgets.dart';

/// Extracts a deterministic map of `fieldName -> spec` (e.g. `integer*` for
/// required integer) from a JSON Schema or CSV template definition.
Map<String, String> extractTemplateFieldSpecs(NodeTemplate tpl) {
  final out = <String, String>{};
  if (tpl.format.toLowerCase() == 'csv') {
    final csv = tpl.definition['csv'];
    final cols = (csv is Map ? csv['columns'] : null) as List? ?? const [];
    for (final c in cols) {
      if (c is Map) {
        final name = '${c['name'] ?? ''}'.trim();
        if (name.isEmpty) continue;
        final type = '${c['type'] ?? 'string'}'.trim();
        final req = c['required'] == true ? '*' : '';
        out[name] = '$type$req';
      }
    }
    return out;
  }
  final schema = tpl.definition['schema'];
  if (schema is Map) {
    final props = schema['properties'];
    final requiredSet = {
      for (final r in (schema['required'] as List?) ?? const []) '$r',
    };
    if (props is Map) {
      for (final entry in props.entries) {
        final name = '${entry.key}'.trim();
        if (name.isEmpty) continue;
        final spec = entry.value;
        final type = spec is Map ? '${spec['type'] ?? 'any'}' : '$spec';
        final req = requiredSet.contains(name) ? '*' : '';
        out[name] = '$type$req';
      }
    }
  }
  return out;
}

/// Field-level difference between [selected] and [baseline].
({
  List<String> added,
  List<String> removed,
  List<({String name, String selectedSpec, String baselineSpec})> changed,
}) diffTemplateFields(NodeTemplate selected, NodeTemplate baseline) {
  final a = extractTemplateFieldSpecs(selected);
  final b = extractTemplateFieldSpecs(baseline);
  final added = <String>[];
  final removed = <String>[];
  final changed = <({String name, String selectedSpec, String baselineSpec})>[];
  final keys = {...a.keys, ...b.keys}.toList()..sort();
  for (final k in keys) {
    final inA = a[k];
    final inB = b[k];
    if (inA != null && inB == null) {
      added.add('$k: $inA');
    } else if (inA == null && inB != null) {
      removed.add('$k: $inB');
    } else if (inA != null && inB != null && inA != inB) {
      changed.add((name: k, selectedSpec: inA, baselineSpec: inB));
    }
  }
  return (added: added, removed: removed, changed: changed);
}

/// Line diff classification for side-by-side template schema comparison.
enum TemplateDiffKind { equal, added, removed }

/// One aligned row of a side-by-side template definition diff.
typedef TemplateDiffRow = ({
  int? leftLine,
  String? leftText,
  TemplateDiffKind leftKind,
  int? rightLine,
  String? rightText,
  TemplateDiffKind rightKind,
});

/// Computes an aligned side-by-side line diff between [selectedText] (left)
/// and [baselineText] (right) using LCS so added lines highlight green on the
/// left and removed lines highlight red on the right.
List<TemplateDiffRow> diffTemplateDefinitionLines(
  String selectedText,
  String baselineText,
) {
  final a = const LineSplitter().convert(selectedText);
  final b = const LineSplitter().convert(baselineText);
  final m = a.length;
  final n = b.length;
  final rows = <TemplateDiffRow>[];

  void flushHunk(
    List<(int, String)> added,
    List<(int, String)> removed,
  ) {
    final count = added.length > removed.length ? added.length : removed.length;
    for (var k = 0; k < count; k++) {
      final l = k < added.length ? added[k] : null;
      final r = k < removed.length ? removed[k] : null;
      rows.add(
        (
          leftLine: l?.$1,
          leftText: l?.$2,
          leftKind: l != null ? TemplateDiffKind.added : TemplateDiffKind.equal,
          rightLine: r?.$1,
          rightText: r?.$2,
          rightKind:
              r != null ? TemplateDiffKind.removed : TemplateDiffKind.equal,
        ),
      );
    }
    added.clear();
    removed.clear();
  }

  // Fallback for unusually large schemas to keep layout instantaneous.
  if (m * n > 250000) {
    final count = m > n ? m : n;
    for (var i = 0; i < count; i++) {
      final hasL = i < m;
      final hasR = i < n;
      final same = hasL && hasR && a[i] == b[i];
      rows.add(
        (
          leftLine: hasL ? i + 1 : null,
          leftText: hasL ? a[i] : null,
          leftKind:
              same || !hasL ? TemplateDiffKind.equal : TemplateDiffKind.added,
          rightLine: hasR ? i + 1 : null,
          rightText: hasR ? b[i] : null,
          rightKind:
              same || !hasR ? TemplateDiffKind.equal : TemplateDiffKind.removed,
        ),
      );
    }
    return rows;
  }

  final dp = List.generate(m + 1, (_) => List<int>.filled(n + 1, 0));
  for (var i = m - 1; i >= 0; i--) {
    for (var j = n - 1; j >= 0; j--) {
      if (a[i] == b[j]) {
        dp[i][j] = 1 + dp[i + 1][j + 1];
      } else {
        dp[i][j] = dp[i + 1][j] >= dp[i][j + 1] ? dp[i + 1][j] : dp[i][j + 1];
      }
    }
  }

  final pendingAdded = <(int, String)>[];
  final pendingRemoved = <(int, String)>[];
  var i = 0;
  var j = 0;
  while (i < m && j < n) {
    if (a[i] == b[j]) {
      if (pendingAdded.isNotEmpty || pendingRemoved.isNotEmpty) {
        flushHunk(pendingAdded, pendingRemoved);
      }
      rows.add(
        (
          leftLine: i + 1,
          leftText: a[i],
          leftKind: TemplateDiffKind.equal,
          rightLine: j + 1,
          rightText: b[j],
          rightKind: TemplateDiffKind.equal,
        ),
      );
      i++;
      j++;
    } else if (dp[i + 1][j] >= dp[i][j + 1]) {
      pendingAdded.add((i + 1, a[i]));
      i++;
    } else {
      pendingRemoved.add((j + 1, b[j]));
      j++;
    }
  }
  while (i < m) {
    pendingAdded.add((i + 1, a[i]));
    i++;
  }
  while (j < n) {
    pendingRemoved.add((j + 1, b[j]));
    j++;
  }
  if (pendingAdded.isNotEmpty || pendingRemoved.isNotEmpty) {
    flushHunk(pendingAdded, pendingRemoved);
  }
  return rows;
}

/// Formats a template's JSON Schema or CSV column definition for inspection.
String formatTemplateDefinitionText(NodeTemplate tpl) {
  if (tpl.format.toLowerCase() == 'csv') {
    final lines = formatCsvColumns(tpl.definition['csv']);
    return lines.isEmpty ? '—' : lines;
  }
  final schema = tpl.definition['schema'];
  if (schema == null) return '—';
  return const JsonEncoder.withIndent('  ').convert(schema);
}
