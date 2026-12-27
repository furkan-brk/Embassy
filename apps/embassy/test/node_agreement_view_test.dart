// The agreement as a document: opened from the list under its own address,
// with the report's purpose and fields from the agreed template version.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import 'node_agreements_layout_test.dart' show loadBundledFonts;

const _self = '0x3333333333333333333333333333333333333333';
const _peer = '0x2222222222222222222222222222222222222222';
final _id = '0x${'1' * 64}';

// Marshalled by the node (embassyfed.HashTemplate).
const _tplJson =
    '{"templateId":"stock","version":2,"name":"Stock","purpose":"Daily stock","format":"json","schema":{"\$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","required":["sku"],"properties":{"sku":{"type":"string"},"qty":{"type":"integer","minimum":0}}},"maxBytes":4096,"templateHash":"4e6c82865307f639fa83d3ca7f353cfb1a05ba4d64a7b2b195fd4cca99d5d502","createdAt":1795000000000}';

Map<String, Object?> _agreement({bool withTemplate = false, String? hash}) => {
      'agreement_id': _id,
      'local_role': 'requester',
      'counterparty_wallet': _peer,
      'counterparty_name': 'Kuzey Logistics',
      'requester_wallet': _self,
      'provider_wallet': _peer,
      'template_name': 'Stock',
      'template_version': 2,
      'template_format': 'json',
      'template_hash': hash ??
          '4e6c82865307f639fa83d3ca7f353cfb1a05ba4d64a7b2b195fd4cca99d5d502',
      'terms_hash': 'b' * 64,
      'valid_from': DateTime.utc(2026, 12, 26, 12).millisecondsSinceEpoch,
      'valid_until':
          DateTime.utc(2027, 1, 24, 23, 59, 59).millisecondsSinceEpoch,
      'max_runs': 8,
      'runs_confirmed': 1,
      'status': 'active',
      'chain_status': 'active',
      'conditions': {
        'localLlmOnly': true,
        'humanApproval': true,
        'noPii': true,
      },
      if (withTemplate) 'template': jsonDecode(_tplJson),
    };

Future<GoRouter> _open(
  WidgetTester t,
  Map<String, Object?> single, {
  Size size = const Size(1700, 1600),
  double textScale = 1,
  bool viaList = false,
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) async {
      final path = r.url.path;
      final body = path == '/api/v1/agreements'
          ? {
              'agreements': [_agreement()],
            }
          : path.startsWith('/api/v1/agreements/')
              ? single
              : <String, Object?>{};
      return http.Response.bytes(
        utf8.encode(jsonEncode(body)),
        200,
        headers: {'content-type': 'application/json; charset=utf-8'},
      );
    }),
  )..token = 'tok';
  final session = NodeSession(api: api)
    ..roles = {NodeRole.owner, NodeRole.operator, NodeRole.officer}
    ..address = '0x9999999999999999999999999999999999999999'
    ..nodeAddress = _self;
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
  );
  addTearDown(events.dispose);
  addTearDown(session.dispose);
  final router = buildNodeRouter(session);
  addTearDown(router.dispose);
  await t.pumpWidget(
    MaterialApp.router(
      locale: const Locale('tr'),
      theme: NodeDesign.themeFor(AppColors.light),
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      routerConfig: router,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context)
            .copyWith(textScaler: TextScaler.linear(textScale)),
        child: NodeScope(
          session: session,
          events: events,
          child: NodeDesign(child: Scaffold(body: child!)),
        ),
      ),
    ),
  );
  Future<void> settle() async {
    for (var i = 0; i < 8; i++) {
      await t.pump(const Duration(milliseconds: 250));
    }
  }

  await settle();
  router.go(viaList ? '/agreements?status=active' : '/agreements/$_id');
  await settle();
  if (viaList) {
    await t.tap(find.text('Anlaşmayı görüntüle'));
    await settle();
  }
  return router;
}

NodeTemplate _template(String format, Map<String, dynamic> definition) =>
    NodeTemplate(
      templateId: 't',
      version: 1,
      name: 'T',
      format: format,
      maxBytes: 1,
      templateHash: '0x00',
      definition: definition,
    );

List<String> _fields(NodeTemplate t) => [
      for (final f in nodeTemplateFields(t))
        '${'-' * f.depth}${f.name}:${f.type}'
            '${f.itemType.isEmpty ? '' : '<${f.itemType}>'}'
            '${f.required ? '*' : ''}',
    ];

void main() {
  setUpAll(loadBundledFonts);

  testWidgets('the card opens the agreement under its own address', (t) async {
    final router =
        await _open(t, _agreement(withTemplate: true), viaList: true);
    expect(find.byType(NodeAgreementDetailScreen), findsOneWidget);
    expect(
      router.routerDelegate.currentConfiguration.uri.toString(),
      '/agreements/$_id?status=active',
    );
    await t.tap(
      find.descendant(
        of: find.byType(NodeAgreementDetailScreen),
        matching: find.text('Anlaşmalar'),
      ),
    );
    await t.pump(const Duration(seconds: 1));
    await t.pump(const Duration(seconds: 1));
    expect(
      router.routerDelegate.currentConfiguration.uri.toString(),
      '/agreements?status=active',
    );
  });

  testWidgets('the page says what the report contains', (t) async {
    await _open(t, _agreement(withTemplate: true));
    for (final text in [
      'Stock',
      'Etkin',
      'Daily stock',
      'JSON Schema · v2',
      'sku',
      'metin · zorunlu',
      'qty',
      'tam sayı · isteğe bağlı',
      'Kuzey Logistics',
      '1 / 8 çalıştırma',
    ]) {
      expect(find.text(text), findsWidgets, reason: text);
    }
    expect(find.textContaining('Rapor içeriği anlaşmadaki'), findsNothing);
    // Ids and hashes wait in the closed technical section.
    expect(find.text(_id), findsNothing);
    final toggle = find.byWidgetPredicate(
      (w) => w is Tooltip && (w.message ?? '').contains('Teknik ayrıntılar'),
    );
    await t.ensureVisible(toggle);
    await t.tap(toggle);
    await t.pump();
    expect(find.text(_id), findsOneWidget);
    expect(t.takeException(), isNull);
  });

  testWidgets('a template of another hash is flagged', (t) async {
    await _open(t, _agreement(withTemplate: true, hash: 'c' * 64));
    expect(find.textContaining('Rapor içeriği anlaşmadaki'), findsOneWidget);
  });

  testWidgets('without the template the agreement still opens', (t) async {
    await _open(t, _agreement());
    expect(find.text('Rapor içeriği bu düğümde yok.'), findsOneWidget);
    expect(find.text('1 / 8 çalıştırma'), findsOneWidget);
    expect(t.takeException(), isNull);
  });

  for (final scale in [1.0, 1.6]) {
    testWidgets('fits a 375 px phone at x$scale', (t) async {
      await _open(
        t,
        _agreement(withTemplate: true),
        size: const Size(375, 3200),
        textScale: scale,
      );
      expect(find.text('metin · zorunlu'), findsOneWidget);
      expect(t.takeException(), isNull);
    });
  }

  test('fields of a nested JSON schema', () {
    expect(
      _fields(
        _template('json', {
          'schema': {
            'type': 'object',
            'required': ['stores'],
            r'$defs': {
              'store': {
                'type': 'object',
                'required': ['name'],
                'properties': {
                  'name': {'type': 'string'},
                  'skus': {
                    'type': 'array',
                    'items': {'type': 'string'},
                  },
                },
              },
            },
            'properties': {
              'day': {
                'type': ['string', 'null'],
                'format': 'date',
              },
              'stores': {
                'type': 'array',
                'items': {r'$ref': r'#/$defs/store'},
              },
            },
          },
        }),
      ),
      [
        'day:date',
        'stores:array<object>*',
        '-name:string*',
        '-skus:array<string>',
      ],
    );
  });

  test('a schema that refers to itself ends, a bare one has no fields', () {
    final loop = nodeTemplateFields(
      _template('json', {
        'schema': {
          'type': 'object',
          'properties': {
            'child': {r'$ref': '#'},
          },
        },
      }),
    );
    expect(loop.length, lessThan(10));
    expect(_fields(_template('json', {'schema': true})), isEmpty);
    expect(_fields(_template('json', {})), isEmpty);
  });

  test('columns of a CSV template', () {
    expect(
      _fields(
        _template('csv', {
          'csv': {
            'columns': [
              {'name': 'day', 'type': 'date', 'required': true},
              {'name': 'total', 'type': 'decimal', 'required': false},
              {'name': 'note'},
            ],
          },
        }),
      ),
      ['day:date*', 'total:number', 'note:string'],
    );
  });
}
