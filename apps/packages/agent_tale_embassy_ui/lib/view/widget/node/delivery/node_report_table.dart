// Report rows as a table: a JSON list of flat objects (or an object holding
// one such list) and CSV. Anything else stays with the text viewer.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

class ReportTable {
  const ReportTable(this.columns, this.rows);
  final List<String> columns;
  final List<List<String>> rows;

  static const _maxColumns = 12;

  static ReportTable? parse(String text, String format) {
    final table = format == 'csv' ? _csv(text) : _json(text);
    return table == null ||
            table.rows.isEmpty ||
            table.columns.length < 2 ||
            table.columns.length > _maxColumns
        ? null
        : table;
  }

  static ReportTable? _json(String text) {
    Object? data;
    try {
      data = jsonDecode(text);
    } on FormatException {
      return null;
    }
    // Only unwrap when nothing else would be hidden by it.
    if (data is Map && data.length == 1) data = data.values.first;
    return data is List ? _fromList(data) : null;
  }

  static ReportTable? _fromList(List<Object?> data) {
    final columns = <String>[];
    for (final row in data) {
      if (row is! Map || row.values.any((v) => _plain(v) == null)) {
        return null;
      }
      for (final key in row.keys) {
        if (!columns.contains('$key')) columns.add('$key');
      }
    }
    return ReportTable(columns, [
      for (final row in data)
        [for (final c in columns) _plain((row as Map)[c])!],
    ]);
  }

  /// A scalar, or a list of scalars joined; null when text would hide structure.
  static String? _plain(Object? v) => switch (v) {
        null => '',
        Map() => null,
        List() => v.any((e) => e is Map || e is List) ? null : v.join(', '),
        _ => '$v',
      };

  /// RFC 4180: quoted fields may hold commas, line breaks and doubled quotes.
  static ReportTable? _csv(String text) {
    final rows = <List<String>>[];
    var row = <String>[];
    final field = StringBuffer();
    var quoted = false;
    void endField() {
      row.add(field.toString());
      field.clear();
    }

    void endRow() {
      endField();
      if (row.length > 1 || row.first.isNotEmpty) rows.add(row);
      row = [];
    }

    for (var i = 0; i < text.length; i++) {
      final ch = text[i];
      if (quoted) {
        if (ch != '"') {
          field.write(ch);
        } else if (i + 1 < text.length && text[i + 1] == '"') {
          field.write('"');
          i++;
        } else {
          quoted = false;
        }
      } else if (ch == '"' && field.isEmpty) {
        quoted = true;
      } else if (ch == ',') {
        endField();
      } else if (ch == '\n') {
        endRow();
      } else if (ch != '\r') {
        field.write(ch);
      }
    }
    if (field.isNotEmpty || row.isNotEmpty) endRow();
    // A ragged file is shown as it came, not squeezed into columns.
    if (quoted ||
        rows.length < 2 ||
        rows.any((r) => r.length != rows.first.length)) {
      return null;
    }
    return ReportTable(rows.first, rows.sublist(1));
  }
}

/// A whole report as named values plus at most one table. Null when any part
/// of it would be left out, so the reader then gets the text as it came.
class ReportDocument {
  const ReportDocument(this.facts, this.table);
  final List<(String, String)> facts;
  final ReportTable? table;

  static ReportDocument? parse(String text, String format) {
    final whole = ReportTable.parse(text, format);
    if (whole != null) return ReportDocument(const [], whole);
    if (format == 'csv') return null;
    Object? data;
    try {
      data = jsonDecode(text);
    } on FormatException {
      return null;
    }
    if (data is! Map || data.isEmpty) return null;
    final facts = <(String, String)>[];
    ReportTable? table;
    for (final MapEntry(:key, :value) in data.entries) {
      final plain = ReportTable._plain(value);
      if (plain != null) {
        facts.add(('$key', plain));
      } else if (value is List && table == null) {
        table = ReportTable._fromList(value);
        if (table == null || table.columns.length > ReportTable._maxColumns) {
          return null;
        }
      } else {
        return null;
      }
    }
    return ReportDocument(facts, table);
  }
}

const _fieldAcronyms = {'id', 'sku', 'url', 'kdv', 'vkn'};

/// `rapor_tarihi` / `unitPrice` as "Rapor tarihi" / "Unit price". Display only:
/// the signed report keeps its own field names.
String reportFieldLabel(BuildContext context, String name) {
  final words = name
      .replaceAllMapped(RegExp('([a-z0-9])([A-Z])'), (m) => '${m[1]} ${m[2]}')
      .split(RegExp(r'[_\s-]+'))
      .where((w) => w.isNotEmpty)
      .map((w) {
    final low = w.toLowerCase();
    if (_fieldAcronyms.contains(low)) return low.toUpperCase();
    return w.length > 1 && w == w.toUpperCase() ? w : low;
  }).toList();
  if (words.isEmpty) return name;
  final first = words.first;
  final initial = context.upper(first[0]);
  return ['$initial${first.substring(1)}', ...words.skip(1)].join(' ');
}

class NodeReportTable extends StatefulWidget {
  const NodeReportTable(
    this.table, {
    super.key,
    this.pageSize = 40,
    this.readableNames = false,
    this.secondColumnAt,
  });
  final ReportTable table;
  final int pageSize;

  /// Shows column names through [reportFieldLabel].
  final bool readableNames;

  /// Where the second column's text starts, when every column has room.
  final double? secondColumnAt;

  @override
  State<NodeReportTable> createState() => _NodeReportTableState();
}

class _NodeReportTableState extends State<NodeReportTable> {
  final _scroll = ScrollController();
  late int _shown = widget.pageSize;

  @override
  void didUpdateWidget(NodeReportTable old) {
    super.didUpdateWidget(old);
    if (old.table != widget.table) _shown = widget.pageSize;
  }

  @override
  void dispose() {
    _scroll.dispose();
    super.dispose();
  }

  /// Room a column needs before the first one may be widened.
  static const _columnRoom = 104.0;

  double? _firstColumn(BuildContext context, double width) {
    final at = widget.secondColumnAt;
    if (at == null) return null;
    final others = widget.table.columns.length - 1;
    final room = MediaQuery.textScalerOf(context).scale(_columnRoom) * others;
    return width - at < room ? null : at - AppSpacing.x12;
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final table = widget.table;
    final rows = table.rows.take(_shown).toList();
    final numeric = [
      for (var i = 0; i < table.columns.length; i++)
        table.rows.every((r) => r[i].isEmpty || num.tryParse(r[i]) != null),
    ];
    Widget cell(String text, int i, TextStyle style) => Padding(
          padding: EdgeInsets.fromLTRB(
            i == 0 ? 0 : AppSpacing.x12,
            AppSpacing.x10,
            i == table.columns.length - 1 ? 0 : AppSpacing.x12,
            AppSpacing.x10,
          ),
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 320),
            child: Text(
              text,
              textAlign: numeric[i] ? TextAlign.end : TextAlign.start,
              style: style,
            ),
          ),
        );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        LayoutBuilder(
          builder: (context, box) {
            final first = _firstColumn(context, box.maxWidth);
            return Scrollbar(
              controller: _scroll,
              child: SingleChildScrollView(
                controller: _scroll,
                scrollDirection: Axis.horizontal,
                child: SelectionArea(
                  child: ConstrainedBox(
                    constraints: BoxConstraints(minWidth: box.maxWidth),
                    child: Table(
                      defaultColumnWidth: const IntrinsicColumnWidth(flex: 1),
                      columnWidths: {
                        if (first != null)
                          0: MaxColumnWidth(
                            FixedColumnWidth(first),
                            const IntrinsicColumnWidth(),
                          ),
                      },
                      defaultVerticalAlignment:
                          TableCellVerticalAlignment.middle,
                      border: TableBorder(
                        horizontalInside: BorderSide(color: c.hairline),
                      ),
                      children: [
                        TableRow(
                          children: [
                            for (final (i, name) in table.columns.indexed)
                              cell(
                                widget.readableNames
                                    ? reportFieldLabel(context, name)
                                    : name,
                                i,
                                context.type.small,
                              ),
                          ],
                        ),
                        for (final row in rows)
                          TableRow(
                            children: [
                              for (final (i, value) in row.indexed)
                                cell(value, i, context.type.body),
                            ],
                          ),
                      ],
                    ),
                  ),
                ),
              ),
            );
          },
        ),
        if (table.rows.length > _shown) ...[
          const Gap(AppSpacing.x8),
          Align(
            alignment: Alignment.centerLeft,
            child: TextLinkButton(
              label: context.l10n.embassyReportTableShowMoreRowsShownTotal(
                _shown,
                table.rows.length,
              ),
              onPressed: () => setState(() => _shown += widget.pageSize),
            ),
          ),
        ],
      ],
    );
  }
}
