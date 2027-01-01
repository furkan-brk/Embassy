// An agreed report, or a delivered one with its values, as an A4 PDF. Imported deferred: the PDF
// writer is only downloaded when someone asks for the file, so nothing else
// may import this library.
import 'dart:typed_data';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/services.dart' show rootBundle;
import 'package:flutter/widgets.dart' show Color;
import 'package:pdf/pdf.dart';
import 'package:pdf/widgets.dart' as pw;

import '../../model/node/node_report_sheet.dart';
import '../../tokens/report_pdf_type.dart';

const _fonts = 'packages/agent_tale_embassy_ui/assets/fonts';

// Paper is light whatever theme the panel uses.
const _ink = AppColors.light;
const _side = AppSpacing.x16;
const _margin = AppSpacing.x32;

// Lucide circle-check, as LineIconGlyph.checkCircle draws it.
const _check = '<circle cx="12" cy="12" r="10"/><path d="m16 9-5.5 5.5L8 12"/>';
const _dash = '<path d="M5 12h14"/>';

PdfColor _color(Color c) => PdfColor.fromInt(c.toARGB32());

final _line = pw.BorderSide(color: _color(_ink.hairline), width: 0.75);

/// Signs the PDF font does not have, in letters it has.
const _spelled = {
  '₺': 'TL',
  '№': 'No',
  '→': '->',
  '≥': '>=',
  '≤': '<=',
  '\t': '  ',
};

/// A row cannot continue on the next page, so a longer value gets more rows.
const _maxCell = 1200;

Future<Uint8List> buildReportPdf(NodePdfSheet sheet) async {
  Future<pw.Font> font(String weight) async =>
      pw.Font.ttf(await rootBundle.load('$_fonts/HankenPdf-$weight.ttf'));
  final regular = await font('Regular');
  final bold = await font('SemiBold');
  final doc = pw.Document(
    title: sheet.title,
    theme: pw.ThemeData.withFont(base: regular, bold: bold),
  );
  final wide = sheet is NodeReportContentSheet && sheet.columns.length > 6;
  doc.addPage(
    pw.MultiPage(
      pageFormat: wide ? PdfPageFormat.a4.landscape : PdfPageFormat.a4,
      margin: const pw.EdgeInsets.all(_margin),
      maxPages: 1000,
      footer: (page) => pw.Padding(
        padding: const pw.EdgeInsets.only(top: AppSpacing.x12),
        child: pw.Row(
          mainAxisAlignment: pw.MainAxisAlignment.spaceBetween,
          children: [
            pw.Expanded(
              child: _text(
                '${sheet.title} · ${sheet.version}',
                type: ReportPdfType.small,
              ),
            ),
            _text(
              '${page.pageNumber} / ${page.pagesCount}',
              type: ReportPdfType.small,
            ),
          ],
        ),
      ),
      build: (_) => [
        _block(
          top: true,
          child: pw.Column(
            children: [_header(sheet), _rule(), _facts(sheet)],
          ),
        ),
        ...switch (sheet) {
          NodeReportSheet() => _form(sheet),
          NodeReportContentSheet() => _content(sheet),
        },
      ],
    ),
  );
  return doc.save();
}

/// The agreed fields and conditions.
List<pw.Widget> _form(NodeReportSheet sheet) {
  final (field, type, requirement) = sheet.columns;
  return [
    if (sheet.fields.isEmpty)
      _sides(_text(sheet.fieldsNote))
    else
      _table(
        widths: const {
          0: pw.FlexColumnWidth(52),
          1: pw.FlexColumnWidth(28),
          2: pw.FlexColumnWidth(20),
        },
        rows: [
          pw.TableRow(
            repeat: true,
            children: [
              for (final name in [field, type, requirement])
                _cell(_text(name, type: ReportPdfType.small, bold: true)),
            ],
          ),
          for (final f in sheet.fields) _field(f),
        ],
      ),
    _block(child: _conditions(sheet)),
  ];
}

/// The values of a delivered report.
List<pw.Widget> _content(NodeReportContentSheet sheet) {
  final numeric = [
    for (var i = 0; i < sheet.columns.length; i++)
      sheet.rows.every((r) => r[i].isEmpty || num.tryParse(r[i]) != null),
  ];
  pw.Widget at(int i, pw.Widget child) => _cell(
        numeric[i]
            ? pw.Align(alignment: pw.Alignment.centerRight, child: child)
            : child,
      );
  return [
    if (sheet.values.isNotEmpty)
      _table(
        widths: const {0: pw.FlexColumnWidth(28), 1: pw.FlexColumnWidth(72)},
        rows: [
          for (final (label, value) in sheet.values)
            for (final (i, part) in _parts(value).indexed)
              pw.TableRow(
                children: [
                  _cell(_text(i == 0 ? label : '', bold: true)),
                  _cell(_text(part, color: _ink.textH)),
                ],
              ),
        ],
      ),
    if (sheet.values.isNotEmpty && sheet.rows.isNotEmpty) _rule(),
    if (sheet.rows.isNotEmpty)
      _table(
        rows: [
          pw.TableRow(
            repeat: true,
            decoration: pw.BoxDecoration(color: _color(_ink.card2)),
            children: [
              for (final (i, name) in sheet.columns.indexed)
                at(i, _text(name, type: ReportPdfType.small, bold: true)),
            ],
          ),
          for (final row in sheet.rows)
            pw.TableRow(
              children: [
                for (final (i, value) in row.indexed)
                  at(i, _text(value, color: _ink.textH)),
              ],
            ),
        ],
      ),
    if (sheet.text.isNotEmpty)
      for (final line in sheet.text.split('\n'))
        for (final part in _parts(line))
          _sides(_text(part), vertical: AppSpacing.x2),
    _block(
      child: pw.Padding(
        padding: const pw.EdgeInsets.all(_side),
        child: pw.Column(
          crossAxisAlignment: pw.CrossAxisAlignment.start,
          children: [
            _text(sheet.note, type: ReportPdfType.small),
            for (final (label, value) in sheet.ids) ...[
              pw.SizedBox(height: AppSpacing.x4),
              _text('$label: $value', type: ReportPdfType.small),
            ],
          ],
        ),
      ),
    ),
  ];
}

/// [value] cut at spaces into pieces a page can hold.
List<String> _parts(String value) {
  final parts = <String>[];
  var rest = value;
  while (rest.length > _maxCell) {
    final space = rest.lastIndexOf(' ', _maxCell);
    final end = space > 0 ? space : _maxCell;
    parts.add(rest.substring(0, end));
    rest = rest.substring(end).trimLeft();
  }
  return [...parts, rest];
}

/// Rows between the card's side lines; they may run over several pages.
pw.Widget _table({
  required List<pw.TableRow> rows,
  Map<int, pw.TableColumnWidth>? widths,
}) =>
    pw.Table(
      columnWidths: widths,
      border: pw.TableBorder(
        left: _line,
        right: _line,
        horizontalInside: _line,
      ),
      defaultVerticalAlignment: pw.TableCellVerticalAlignment.middle,
      children: rows,
    );

pw.Widget _sides(pw.Widget child, {double vertical = _side}) => pw.Container(
      width: double.infinity,
      padding: pw.EdgeInsets.symmetric(horizontal: _side, vertical: vertical),
      decoration: pw.BoxDecoration(
        border: pw.Border(left: _line, right: _line),
      ),
      child: child,
    );

pw.Widget _text(
  String text, {
  ReportPdfType type = ReportPdfType.body,
  bool bold = false,
  Color? color,
}) =>
    pw.Text(
      _spelled.entries
          .fold(text, (out, sign) => out.replaceAll(sign.key, sign.value)),
      style: type.style(
        bold: bold,
        color: _color(
          color ?? (type == ReportPdfType.small ? _ink.textM : _ink.textB),
        ),
      ),
    );

pw.Widget _icon(String shape, Color color) => pw.SvgImage(
      width: ReportPdfType.body.size,
      height: ReportPdfType.body.size,
      svg: '<svg viewBox="0 0 24 24" fill="none" '
          'stroke="${_color(color).toHex()}" stroke-width="2" '
          'stroke-linecap="round" stroke-linejoin="round">$shape</svg>',
    );

pw.Widget _rule() => pw.Container(height: 0.75, color: _color(_ink.hairline));

/// The first or last part of the card, which carries its round corners.
pw.Widget _block({bool top = false, required pw.Widget child}) => pw.Container(
      width: double.infinity,
      decoration: pw.BoxDecoration(
        border: pw.Border.fromBorderSide(_line),
        borderRadius: pw.BorderRadius.vertical(
          top: pw.Radius.circular(top ? AppRadius.lg : 0),
          bottom: pw.Radius.circular(top ? 0 : AppRadius.lg),
        ),
      ),
      child: child,
    );

pw.Widget _header(NodePdfSheet sheet) => pw.Padding(
      padding: const pw.EdgeInsets.all(_side),
      child: pw.Row(
        crossAxisAlignment: pw.CrossAxisAlignment.start,
        children: [
          pw.Expanded(
            child: pw.Column(
              crossAxisAlignment: pw.CrossAxisAlignment.start,
              children: [
                _text(
                  sheet.title,
                  type: ReportPdfType.title,
                  bold: true,
                  color: _ink.textH,
                ),
                if (sheet.purpose.isNotEmpty) ...[
                  pw.SizedBox(height: AppSpacing.x4),
                  _text(sheet.purpose),
                ],
              ],
            ),
          ),
          pw.SizedBox(width: _side),
          pw.Column(
            crossAxisAlignment: pw.CrossAxisAlignment.end,
            children: [
              // Not letter-spaced as on screen: PDF search would miss the word.
              _text(sheet.kicker, bold: true, color: _ink.textH),
              pw.SizedBox(height: AppSpacing.x4),
              _text(sheet.version, type: ReportPdfType.small),
            ],
          ),
        ],
      ),
    );

/// [cells] in rows of [perRow] equal columns.
pw.Widget _grid(List<pw.Widget> cells, int perRow) => pw.Column(
      children: [
        for (var i = 0; i < cells.length; i += perRow) ...[
          if (i > 0) pw.SizedBox(height: AppSpacing.x8),
          pw.Row(
            crossAxisAlignment: pw.CrossAxisAlignment.start,
            children: [
              for (var j = i; j < i + perRow; j++) ...[
                if (j > i) pw.SizedBox(width: AppSpacing.x12),
                pw.Expanded(
                  child: j < cells.length ? cells[j] : pw.SizedBox(),
                ),
              ],
            ],
          ),
        ],
      ],
    );

pw.Widget _facts(NodePdfSheet sheet) => pw.Padding(
      padding: const pw.EdgeInsets.symmetric(
        horizontal: _side,
        vertical: AppSpacing.x12,
      ),
      child: _grid(
        [
          for (final (label, value) in sheet.facts)
            pw.Column(
              crossAxisAlignment: pw.CrossAxisAlignment.start,
              children: [
                _text(label, type: ReportPdfType.small, bold: true),
                pw.SizedBox(height: AppSpacing.x4),
                _text(value),
              ],
            ),
        ],
        4,
      ),
    );

pw.Widget _cell(pw.Widget child, {double indent = 0}) => pw.Padding(
      padding: pw.EdgeInsets.fromLTRB(
        _side + indent,
        AppSpacing.x8,
        AppSpacing.x8,
        AppSpacing.x8,
      ),
      child: child,
    );

pw.TableRow _field(NodeReportSheetField f) => pw.TableRow(
      decoration:
          f.isGroup ? pw.BoxDecoration(color: _color(_ink.card2)) : null,
      children: [
        _cell(
          indent: AppSpacing.x16 * f.depth,
          pw.Column(
            crossAxisAlignment: pw.CrossAxisAlignment.start,
            children: [
              _text(f.label, bold: true, color: _ink.textH),
              if (f.description.isNotEmpty) ...[
                pw.SizedBox(height: AppSpacing.x2),
                _text(f.description, type: ReportPdfType.small),
              ],
            ],
          ),
        ),
        _cell(
          pw.Column(
            crossAxisAlignment: pw.CrossAxisAlignment.start,
            children: [
              _text(f.type),
              pw.SizedBox(height: AppSpacing.x2),
              _text(f.name, type: ReportPdfType.small),
            ],
          ),
        ),
        _cell(
          pw.Row(
            children: [
              if (f.required) ...[
                _icon(_check, _ink.success),
                pw.SizedBox(width: AppSpacing.x4),
              ],
              pw.Expanded(
                child: _text(
                  f.requirement,
                  bold: true,
                  color: f.required ? _ink.success : _ink.textM,
                ),
              ),
            ],
          ),
        ),
      ],
    );

pw.Widget _conditions(NodeReportSheet sheet) => pw.Padding(
      padding: const pw.EdgeInsets.all(_side),
      child: pw.Column(
        crossAxisAlignment: pw.CrossAxisAlignment.start,
        children: [
          _text(sheet.conditionsLabel, bold: true, color: _ink.textH),
          pw.SizedBox(height: AppSpacing.x8),
          _grid(
            [
              for (final rule in sheet.conditions)
                pw.Row(
                  crossAxisAlignment: pw.CrossAxisAlignment.start,
                  children: [
                    pw.Padding(
                      padding: const pw.EdgeInsets.only(top: AppSpacing.x2),
                      child: rule.protects
                          ? _icon(_check, _ink.success)
                          : _icon(_dash, _ink.textM),
                    ),
                    pw.SizedBox(width: AppSpacing.x6),
                    pw.Expanded(child: _text(rule.text)),
                  ],
                ),
            ],
            2,
          ),
        ],
      ),
    );
