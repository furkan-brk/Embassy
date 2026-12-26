// The tool test dialog: fields from the schema, what is sent, and how the
// node's masked and shortened answer is shown.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

class _Wallet implements NodeWallet {
  @override
  dynamic noSuchMethod(Invocation i) => null;
}

const _salesSchema = {
  'type': 'object',
  'properties': {
    'date': {'type': 'string', 'description': 'Gün, YYYY-AA-GG'},
    'sku': {'type': 'string', 'description': 'SKU kodu'},
    'store': {'type': 'string', 'description': 'Mağaza'},
  },
};

NodeTool _tool({Object? schema = _salesSchema, String cls = 'internal'}) =>
    NodeTool(
      id: 'get_daily_sales',
      name: 'get_daily_sales',
      service: 'retail',
      method: 'GET',
      path: '/sales',
      description: 'Günlük satışlar',
      dataClass: cls,
      inputSchema: schema,
    );

String _sales(int n) => jsonEncode({
      'count': n,
      'items': [
        for (var i = 0; i < n; i++)
          {'date': '2026-12-12', 'store': 'Kadıköy', 'units': i},
      ],
    });

Map<String, Object?> _ok(String preview, {bool truncated = false}) => {
      'ok': true,
      'called': true,
      'status': 200,
      'latency_ms': 29,
      'bytes': 13478,
      'truncated': truncated,
      'masked': 0,
      'preview': preview,
    };

/// Opens the dialog and returns the bodies sent to the node.
Future<List<Map>> _open(
  WidgetTester t,
  NodeTool tool, {
  Map<String, Object?>? answer,
  Size size = const Size(1200, 900),
  double textScale = 1,
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final sent = <Map>[];
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((req) async {
      expect(req.url.path, '/api/v1/mcp/tools/get_daily_sales/test');
      sent.add(jsonDecode(req.body) as Map);
      return http.Response(
        jsonEncode(answer ?? _ok(_sales(2))),
        200,
        headers: const {'content-type': 'application/json; charset=utf-8'},
      );
    }),
  );
  await t.pumpWidget(
    MaterialApp(
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context)
            .copyWith(textScaler: TextScaler.linear(textScale)),
        child: child!,
      ),
      home: Scaffold(
        body: NodeScope(
          session: NodeSession(api: api, wallet: _Wallet())
            ..roles = {NodeRole.operator},
          events: NodeEventStream(
            api: api,
            opener: (_, __) => const Stream.empty(),
          ),
          child: Builder(
            builder: (context) => TextButton(
              onPressed: () => showNodeToolTestDialog(context, tool),
              child: const Text('open'),
            ),
          ),
        ),
      ),
    ),
  );
  await t.tap(find.text('open'));
  await t.pumpAndSettle();
  return sent;
}

Finder _arg(String key) => find.byKey(ValueKey('tool-arg-$key'));

Future<void> _run(WidgetTester t) async {
  final button = find.byType(PrimaryButton);
  await t.ensureVisible(button);
  await t.tap(button);
  await t.pumpAndSettle();
}

void main() {
  group('arguments', () {
    test('empty fields and unset booleans are left out', () {
      final fields = buildMcpFormFields({
        'properties': {
          'store': {'type': 'string'},
          'limit': {'type': 'integer'},
          'low': {'type': 'boolean'},
          'tags': {'type': 'array'},
        },
        'required': ['store'],
      });
      final (args, issues) = toolFormArgs(fields, {});
      expect(args, isEmpty);
      expect(issues, {'store': ToolArgIssue.required});
      fields[0].controller!.text = ' Kadıköy ';
      fields[1].controller!.text = 'x';
      expect(toolFormArgs(fields, {}).$2, {'limit': ToolArgIssue.type});
      fields[1].controller!.text = '5';
      fields[3].controller!.text = '["a"]';
      expect(toolFormArgs(fields, {'low': false}).$1, {
        'store': 'Kadıköy',
        'limit': 5,
        'low': false,
        'tags': ['a'],
      });
    });

    test('unknown names, unless the schema takes any', () {
      expect(unknownToolArgs(_salesSchema, {'store': 1, 'type': 1}), ['type']);
      expect(unknownToolArgs(null, {'a': 1}), isEmpty);
      const open = {..._salesSchema, 'additionalProperties': true};
      expect(unknownToolArgs(open, {'a': 1}), isEmpty);
    });
  });

  group('preview', () {
    test('a cut answer keeps the records that arrived whole', () {
      const cut = '{"count":196,"items":[{"s":"a}\\"]","n":1},'
          '{"s":"b","n":2},{"s":"Kad';
      final p = ToolPreview.parse(cut, truncated: true);
      expect(p.records!.rows, [
        ['a}"]', '1'],
        ['b', '2'],
      ]);
      expect(p.total, 196);
      expect(p.text, cut);
    });

    test('a record cut inside its own list is not shown', () {
      final p = ToolPreview.parse(
        '[{"n":1,"tags":["x"]},{"n":2,"tags":["y",',
        truncated: true,
      );
      expect(p.records!.rows, [
        ['1', 'x'],
      ]);
    });

    test('no whole record, plain text and masked numbers stay as text', () {
      for (final (body, cut) in [
        ('{"items":[{"n":1', true),
        ('hello', false),
        ('{"tel":[MASKED:phone]}', false),
      ]) {
        final p = ToolPreview.parse(body, truncated: cut);
        expect(p.records, isNull, reason: body);
        expect(p.text, body);
      }
    });

    test('an empty list is empty, an object is indented text', () {
      expect(
        ToolPreview.parse('{"count":0,"items":[]}', truncated: false).empty,
        isTrue,
      );
      final p = ToolPreview.parse('{"a":{"b":1}}', truncated: false);
      expect(p.records, isNull);
      expect(p.empty, isFalse);
      expect(p.text, contains('\n  "a"'));
    });
  });

  testWidgets('sends the filled fields and shows the records', (t) async {
    final sent = await _open(t, _tool());
    expect(find.text('Gün, YYYY-AA-GG'), findsOneWidget);
    expect(find.textContaining('"properties"'), findsNothing);
    await t.enterText(_arg('store'), 'Kadıköy');
    await _run(t);
    expect(sent.single['args'], {'store': 'Kadıköy'});
    expect(find.text('HTTP 200 · 29 ms · 13.2 KB'), findsOneWidget);
    expect(find.byType(NodeReportTable), findsOneWidget);

    await t.tap(find.text('Raw answer'));
    await t.pumpAndSettle();
    expect(find.byType(NodeReportTable), findsNothing);
    expect(find.textContaining('"items"'), findsOneWidget);

    // The answer belongs to the old parameters.
    await t.enterText(_arg('store'), 'Beşiktaş');
    await t.pumpAndSettle();
    expect(find.textContaining('HTTP 200'), findsNothing);
  });

  testWidgets('a shortened answer says how many records arrived', (t) async {
    final body = _sales(196).substring(0, 2048);
    final shown = ToolPreview.parse(body, truncated: true).records!.rows.length;
    await _open(t, _tool(), answer: _ok(body, truncated: true));
    await _run(t);
    expect(
      find.textContaining('The first $shown of 196 records'),
      findsOneWidget,
    );
  });

  testWidgets('the schema pasted as arguments is stopped', (t) async {
    final sent = await _open(t, _tool());
    await t.tap(find.text('Edit as JSON'));
    await t.pumpAndSettle();
    final editor = find.descendant(
      of: find.byType(NodeToolTestForm),
      matching: find.byType(TextField),
    );
    await t.enterText(editor, jsonEncode(_salesSchema));
    await _run(t);
    expect(sent, isEmpty);
    expect(find.textContaining('type, properties'), findsOneWidget);
    expect(find.textContaining('date, sku, store'), findsOneWidget);

    await t.enterText(editor, '{"store": "Kadıköy"}');
    await t.tap(find.text('Back to the form'));
    await t.pumpAndSettle();
    expect(t.widget<AppTextField>(_arg('store')).controller!.text, 'Kadıköy');
    await _run(t);
    expect(sent.single['args'], {'store': 'Kadıköy'});
  });

  testWidgets('arguments the node refused are named', (t) async {
    await _open(
      t,
      _tool(),
      answer: {
        'ok': false,
        'called': false,
        'invalid_args': [
          {'path': r'$.date', 'kind': 'pattern'},
        ],
      },
    );
    await _run(t);
    expect(find.textContaining('the service was not called'), findsOneWidget);
    expect(
      find.text('date: The tool does not accept this value.'),
      findsOneWidget,
    );
    expect(find.textContaining('HTTP'), findsNothing);
  });

  testWidgets('a timeout says so', (t) async {
    await _open(
      t,
      _tool(),
      answer: {
        'ok': false,
        'called': true,
        'latency_ms': 10000,
        'error': 'timeout',
      },
    );
    await _run(t);
    expect(find.text('The service did not answer in time'), findsOneWidget);
    expect(find.text('timeout'), findsNothing);
  });

  testWidgets('a confidential tool waits for the confirmation', (t) async {
    final sent = await _open(t, _tool(cls: 'confidential'));
    expect(t.widget<PrimaryButton>(find.byType(PrimaryButton)).onPressed, null);
    await t.tap(find.byType(AppCheckboxRow));
    await t.pumpAndSettle();
    await _run(t);
    expect(sent.single['confirm_confidential'], isTrue);
  });

  testWidgets('a tool without a schema starts with JSON', (t) async {
    final sent = await _open(t, _tool(schema: null));
    expect(find.text('Back to the form'), findsNothing);
    await _run(t);
    expect(sent.single['args'], isEmpty);
  });

  for (final scale in [1.0, 1.3]) {
    testWidgets('fits a phone at text scale $scale', (t) async {
      await _open(
        t,
        _tool(cls: 'confidential'),
        size: const Size(375, 812),
        textScale: scale,
      );
      expect(
        t.getTopLeft(_arg('sku')).dy,
        greaterThan(t.getBottomLeft(_arg('date')).dy),
      );
      await t.ensureVisible(find.byType(AppCheckboxRow));
      await t.tap(find.byType(AppCheckboxRow));
      await t.pumpAndSettle();
      await _run(t);
      expect(find.byType(NodeReportTable), findsOneWidget);
      expect(t.takeException(), isNull);
    });
  }
}
