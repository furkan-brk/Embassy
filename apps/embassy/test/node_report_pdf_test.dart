// The report card as a PDF. Set REPORT_PDF_DIR to keep the files and look at
// them.
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:agent_tale_embassy_ui/model/node/node_report_sheet.dart';
import 'package:agent_tale_embassy_ui/service/node/node_report_pdf.dart';
import 'package:flutter_test/flutter_test.dart';

NodeReportSheetField _f(
  String label,
  String name,
  String type, {
  String description = '',
  bool required = true,
  int depth = 0,
  bool isGroup = false,
}) =>
    NodeReportSheetField(
      label: label,
      name: name,
      type: type,
      description: description,
      required: required,
      requirement: required ? 'Zorunlu' : 'İsteğe bağlı',
      depth: depth,
      isGroup: isGroup,
    );

NodeReportSheet _sheet(List<NodeReportSheetField> fields, {String note = ''}) =>
    NodeReportSheet(
      title: 'Haftalık stok yenileme raporu',
      purpose: 'Depo stoğuna göre mağazalara önerilen sevkiyatlar',
      kicker: 'RAPOR',
      version: 'v2 · JSON Schema',
      facts: const [
        ('Hazırlayan', 'Kuzey Logistics panel (siz)'),
        ('İsteyen', 'Ege Market'),
        ('Geçerlilik', '26 Ara 2026 – 25 Oca 2027'),
        ('Kullanım', '0 / 8 çalıştırma'),
      ],
      columns: ('Alan', 'Tür', 'Zorunlu'),
      fields: fields,
      fieldsNote: note,
      conditionsLabel: 'Koşullar',
      conditions: const [
        NodeReportSheetCondition('Kişisel veri içermez'),
        NodeReportSheetCondition('Yalnızca yerel model'),
        NodeReportSheetCondition('Bulut modeli kullanılamaz'),
        NodeReportSheetCondition('Yetkili onayı gerekmez', protects: false),
        NodeReportSheetCondition('En büyük rapor boyutu 65.536 bayt'),
      ],
      fileName: 'haftalik-stok-yenileme-raporu-v2.pdf',
    );

Future<int> _pages(String name, NodePdfSheet sheet) async {
  final Uint8List bytes = await buildReportPdf(sheet);
  final dir = Platform.environment['REPORT_PDF_DIR'];
  if (dir != null) File('$dir/$name.pdf').writeAsBytesSync(bytes);
  final text = latin1.decode(bytes);
  expect(text, startsWith('%PDF-'));
  return RegExp(r'/Type\s*/Page\b').allMatches(text).length;
}

NodeReportContentSheet _delivered({
  List<(String, String)> values = const [],
  List<String> columns = const [],
  List<List<String>> rows = const [],
  String text = '',
}) =>
    NodeReportContentSheet(
      title: 'Mağaza stok özeti',
      kicker: 'RAPOR',
      version: 'v1 · JSON',
      facts: const [
        ('Gönderen', 'Kuzey Logistics panel'),
        ('Alıcı', 'NovaRetail panel'),
        ('Tarih', '27 Ara 2026 · 18:09'),
        ('Durum', 'Doğrulandı · Zincir kaydı doğrulandı'),
      ],
      values: values,
      columns: columns,
      rows: rows,
      text: text,
      note: 'Bu PDF okumak içindir. İmzalı ve doğrulanan dosya, '
          '"Raporu indir" ile inen dosyadır.',
      ids: [('Rapor', '0x${'cd' * 32}'), ('İçerik özeti', '0x${'4a' * 32}')],
      fileName: 'magaza-stok-ozeti-2026-12-27.pdf',
    );

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  final weekly = [
    _f(
      'Ozet',
      'ozet',
      'metin',
      description: 'Copy summary from get_low_stock unchanged',
    ),
    _f('Rapor tarihi', 'rapor_tarihi', 'metin', required: false),
    _f(
      'Kalemler',
      'kalemler',
      'liste (grup)',
      isGroup: true,
      description: 'Copy every get_low_stock item in order: sku, '
          'depo = warehouse, depo_stogu = available, rezerve = reserved',
    ),
    _f('Depo', 'depo', 'metin', depth: 1),
    _f('Depo stogu', 'depo_stogu', 'tam sayı', depth: 1),
    _f('Onerilen sevkiyat', 'onerilen_sevkiyat', 'tam sayı', depth: 1),
    _f('Rezerve', 'rezerve', 'tam sayı', depth: 1),
    _f('SKU', 'sku', 'metin', depth: 1),
  ];

  test('a short report is one page', () async {
    expect(await _pages('short', _sheet(weekly)), 1);
  });

  test('a long report continues on more pages', () async {
    final long = [
      ...weekly,
      for (var i = 1; i <= 60; i++)
        _f(
          'Ölçüm $i',
          'olcum_$i',
          'sayı',
          depth: 1,
          description: 'ığüşöç İĞÜŞÖÇ',
        ),
    ];
    expect(await _pages('long', _sheet(long)), greaterThan(2));
  });

  test('a delivered report prints its values and its table', () async {
    final sheet = _delivered(
      values: const [
        ('Ozet', '3 ürün kritik eşiğin altında; toplam değer ₺12.450 (≥ %20).'),
        ('Rapor tarihi', '2026-12-27'),
      ],
      columns: const ['Mağaza', 'Kritik SKU sayısı', 'Kritik skular', 'Satış'],
      rows: const [
        ['Kadıköy', '2', 'SKU-1001, SKU-1002', '140'],
        ['Beşiktaş', '1', 'SKU-1003', '95'],
        ['İzmir Göztepe', '0', '', '61'],
      ],
    );
    expect(await _pages('delivered', sheet), 1);
  });

  test('long and wide delivered reports keep every row', () async {
    final sheet = _delivered(
      values: [('Ozet', 'Uzun açıklama cümlesi. ' * 400)],
      columns: [for (var c = 1; c <= 12; c++) 'Sütun $c'],
      rows: [
        for (var r = 1; r <= 300; r++) [for (var c = 1; c <= 12; c++) '$r.$c'],
      ],
    );
    expect(await _pages('delivered-long', sheet), greaterThan(8));
  });

  test('a nested delivered report prints as text', () async {
    final text = const JsonEncoder.withIndent('  ').convert({
      'depo': {
        'ad': 'İstanbul',
        'raflar': [
          for (var i = 0; i < 80; i++) {'kod': 'R-$i'},
        ],
      },
      'not': 'x' * 5000,
    });
    expect(
      await _pages('delivered-text', _delivered(text: text)),
      greaterThan(2),
    );
  });

  test('a report without listed fields says so', () async {
    expect(
      await _pages('empty', _sheet([], note: 'Şablon alanlarını belirtmiyor.')),
      1,
    );
  });
}
