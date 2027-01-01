// Filling the template form from a CSV or Excel file, editing the columns as
// a list or as text, and what the node is then asked to save.
import 'dart:convert';
import 'dart:typed_data';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _draft = {
  'templateId': 'stok-raporu',
  'name': 'Stok Raporu',
  'sheet': 'Stok',
  'sheets': ['Kapak', 'Stok'],
  'headerRow': 3,
  'headerChoices': [
    {'row': 1, 'text': 'Haftalık'},
    {'row': 3, 'text': 'SKU · Fiyat · E-posta'},
  ],
  'rows': 12,
  'delimiter': ';',
  'decimalSeparator': ',',
  'columns': [
    {
      'name': 'SKU',
      'type': 'string',
      'required': true,
      'sample': '007',
      'notes': ['code'],
    },
    {'name': 'Fiyat', 'type': 'decimal', 'required': true, 'sample': '9,90'},
    {
      'name': 'E-posta',
      'type': 'string',
      'required': false,
      'notes': ['personal'],
    },
  ],
  'notes': ['total_row'],
};

Future<List<http.Request>> _pump(
  WidgetTester t, {
  NodeTemplate? base,
  PickedFile? file,
  http.Response Function(http.Request)? reply,
  Size size = const Size(1000, 1600),
  double textScale = 1,
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final requests = <http.Request>[];
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) async {
      requests.add(r);
      return reply?.call(r) ??
          http.Response.bytes(
            utf8.encode(
              jsonEncode(
                r.url.path.endsWith('/from-file') ? _draft : jsonDecode(r.body),
              ),
            ),
            200,
            headers: {'content-type': 'application/json; charset=utf-8'},
          );
    }),
  )..token = 'tok';
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
  );
  addTearDown(events.stop);
  await t.pumpWidget(
    MaterialApp(
      key: UniqueKey(),
      locale: const Locale('tr'),
      theme: AppTheme.midnightTheme,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: MediaQuery(
        data: MediaQueryData(
          size: size,
          textScaler: TextScaler.linear(textScale),
        ),
        child: Scaffold(
          body: NodeScope(
            session: NodeSession(api: api)
              ..roles = {NodeRole.officer}
              ..address = '0x9999999999999999999999999999999999999999',
            events: events,
            child: NodeTemplateEditor(
              base: base,
              pickFile: () async =>
                  file ??
                  PickedFile(
                    name: 'Stok_Raporu.xlsx',
                    size: 3,
                    bytes: Uint8List.fromList([1, 2, 3]),
                  ),
            ),
          ),
        ),
      ),
    ),
  );
  await t.pumpAndSettle();
  return requests;
}

Future<void> _tap(WidgetTester t, String text) async {
  await t.ensureVisible(find.text(text).last);
  await t.pumpAndSettle();
  await t.tap(find.text(text).last);
  await t.pumpAndSettle();
}

Map<String, dynamic> _body(http.Request r) =>
    jsonDecode(r.body) as Map<String, dynamic>;

void main() {
  testWidgets('A file fills the form and the saved template keeps its rules',
      (t) async {
    final requests = await _pump(t);
    await _tap(t, "CSV veya Excel'den doldur");
    expect(_body(requests.single), {
      'filename': 'Stok_Raporu.xlsx',
      'content': 'AQID',
    });
    expect(
      find.text('Stok_Raporu.xlsx: 12 satırdan 3 kolon okundu'),
      findsOneWidget,
    );
    expect(find.text('Örnek: 007'), findsOneWidget);
    expect(find.textContaining('kod olabilir'), findsOneWidget);
    expect(find.textContaining('kişisel veriye benziyor'), findsOneWidget);

    await t.ensureVisible(find.byTooltip('Kolonu kaldır').last);
    await t.tap(find.byTooltip('Kolonu kaldır').last);
    await t.pumpAndSettle();
    await _tap(t, 'Sürümü kaydet');
    final saved = _body(requests.last);
    expect(saved['templateId'], 'stok-raporu');
    expect(saved['name'], 'Stok Raporu');
    expect(saved['format'], 'csv');
    expect(saved['csv'], {
      'delimiter': ';',
      'decimal_separator': ',',
      'columns': [
        {'name': 'SKU', 'type': 'string', 'required': true},
        {'name': 'Fiyat', 'type': 'decimal', 'required': true},
      ],
    });
    expect(saved['example'], 'SKU;Fiyat\nsample;1,5\n');
    // Values from the file never leave the screen.
    expect(requests.last.body, isNot(contains('007')));
  });

  testWidgets('The sheet and the header row are read again', (t) async {
    final requests = await _pump(t);
    await _tap(t, "CSV veya Excel'den doldur");
    await _tap(t, 'Stok');
    await _tap(t, 'Kapak');
    expect(_body(requests.last)['sheet'], 'Kapak');
    await _tap(t, '3: SKU · Fiyat · E-posta');
    await _tap(t, '1: Haftalık');
    expect(_body(requests.last)['headerRow'], 1);
    expect(_body(requests.last)['sheet'], 'Stok');
  });

  testWidgets('JSON lists the same columns as records', (t) async {
    final requests = await _pump(t);
    await _tap(t, "CSV veya Excel'den doldur");
    await _tap(t, 'CSV');
    await _tap(t, 'JSON');
    expect(find.text('Kolonlar'), findsOneWidget);
    await _tap(t, 'Sürümü kaydet');
    final saved = _body(requests.last);
    expect(saved['format'], 'json');
    expect(saved.containsKey('csv'), isFalse);
    final items = ((saved['schema'] as Map)['properties']
        as Map)[templateRowsKey]['items'] as Map;
    expect(items['required'], ['SKU', 'Fiyat']);
    expect(items['properties']['Fiyat'], {'type': 'number'});
    expect(saved['example'], {
      templateRowsKey: [
        {'SKU': 'sample', 'Fiyat': 0.0},
      ],
    });

    // Text and back; a schema edited by hand stays as text.
    await _pump(t);
    await _tap(t, "CSV veya Excel'den doldur");
    await _tap(t, 'CSV');
    await _tap(t, 'JSON');
    await _tap(t, 'Metin olarak düzenle');
    expect(find.text('Liste olarak düzenle'), findsOneWidget);
    await t.enterText(find.byType(AppTextField).last, '{"type":"object"}');
    await t.pumpAndSettle();
    expect(find.text('Liste olarak düzenle'), findsNothing);
  });

  testWidgets('A new version keeps the delimiter; text and list agree',
      (t) async {
    final base = NodeTemplate.fromJson({
      'templateId': 'stok',
      'version': 1,
      'name': 'Stok',
      'format': 'csv',
      'maxBytes': 4096,
      'csv': {
        'delimiter': ';',
        'max_rows': 20,
        'columns': [
          {'name': 'Saat 10:30', 'type': 'int', 'required': true},
        ],
      },
      'templateHash': '0x${'ab' * 32}',
    });
    final requests = await _pump(t, base: base);
    await _tap(t, 'Metin olarak düzenle');
    await t.enterText(
      find.byType(AppTextField).last,
      'Saat 10:30:int*\nDepo;Ad:string',
    );
    await _tap(t, 'Liste olarak düzenle');
    await _tap(t, 'Sürümü kaydet');
    final saved = _body(requests.last);
    expect(saved['csv'], {
      'delimiter': ';',
      'max_rows': 20,
      'columns': [
        {'name': 'Saat 10:30', 'type': 'int', 'required': true},
        {'name': 'Depo;Ad', 'type': 'string', 'required': false},
      ],
    });
    expect(saved['example'], 'Saat 10:30;"Depo;Ad"\n1;sample\n');
  });

  testWidgets('Refused files and repeated names are explained', (t) async {
    var requests = await _pump(
      t,
      reply: (_) => http.Response.bytes(
        utf8.encode(
          jsonEncode({
            'code': 'BAD_REQUEST',
            'message': 'x',
            'detail': 'Makrolu dosyalar kabul edilmiyor.',
            'detail_code': 'file_macros',
          }),
        ),
        400,
        headers: {'content-type': 'application/json; charset=utf-8'},
      ),
    );
    await _tap(t, "CSV veya Excel'den doldur");
    expect(find.text('Makrolu dosyalar kabul edilmiyor.'), findsOneWidget);

    requests = await _pump(
      t,
      file: const PickedFile(name: 'a.csv', size: 6 * 1024 * 1024),
    );
    await _tap(t, "CSV veya Excel'den doldur");
    expect(find.textContaining("5 MB'tan büyük"), findsOneWidget);
    expect(requests, isEmpty);
  });

  testWidgets('Two columns cannot share a name', (t) async {
    final requests = await _pump(t);
    await _tap(t, "CSV veya Excel'den doldur");
    await t.enterText(find.widgetWithText(TextField, 'Fiyat'), 'SKU');
    await _tap(t, 'Sürümü kaydet');
    expect(find.textContaining('İki kolonun adı aynı'), findsOneWidget);
    expect(requests, hasLength(1));
  });

  for (final (width, scale) in [(360.0, 1.0), (360.0, 1.3), (740.0, 1.0)]) {
    testWidgets('Nothing overflows at $width, text $scale', (t) async {
      await _pump(t, size: Size(width, 2400), textScale: scale);
      await _tap(t, "CSV veya Excel'den doldur");
      expect(t.takeException(), isNull);
      expect(find.text('Örnek: 007'), findsOneWidget);
    });
  }
}
