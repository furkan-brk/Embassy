// Readable report and organisation names, explorer links, the report view and
// where the decision sits on the approval page.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

final _agreement = '0x${'ab' * 32}';
final _template = 'cd' * 32;
final _peer = '0x${'22' * 20}';
final _tx = '0x${'77' * 32}';
const _report = '{"rapor_tarihi":"2026-12-18","kalemler":'
    '[{"sku":"SKU-401","onerilen":54}],"ozet":"54 birim"}';

http.Response _j(Object o) => http.Response.bytes(
      utf8.encode(jsonEncode(o)),
      200,
      headers: {'content-type': 'application/json'},
    );

Map<String, Object?> _run({String state = 'pending_approval', String tx = ''}) {
  return {
    'reportId': 'rep-1',
    'assignmentId': 7,
    'agreementId': _agreement,
    'state': state,
    'status': 'success',
    'format': 'json',
    'templateHash': _template,
    'startedAt': '2026-12-18T09:00:00Z',
    'finishedAt': '2026-12-18T09:02:00Z',
    'summary': _report,
    'outputJson': _report,
    'contentHash': embassyReportContentHash('json', _report),
    'anchorTx': tx,
  };
}

Future<List<String>> _pump(
  WidgetTester t,
  Widget child, {
  Size size = const Size(1440, 900),
  Set<NodeRole> roles = const {NodeRole.officer},
  int chainId = 10143,
  Map<String, Object?>? run,
  bool shell = true,
  Locale locale = const Locale('en'),
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final calls = <String>[];
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) async {
      calls.add(r.url.path);
      return switch (r.url.path) {
        '/api/v1/node' => _j({
            'displayName': 'TedarikPlus',
            'chainId': chainId,
          }),
        '/api/v1/agreements' => _j({
            'agreements': [
              {
                'agreement_id': _agreement,
                'local_role': 'provider',
                'counterparty_wallet': _peer,
                'template_hash': '0x$_template',
              },
            ],
          }),
        '/api/v1/templates' => _j({
            'templates': [
              {
                'templateId': 'stok',
                'version': 1,
                'name': 'Stok Yenileme',
                'format': 'json',
                'templateHash': _template,
                'schema': {
                  'properties': {
                    'rapor_tarihi': {'type': 'string'},
                    'kalemler': {'type': 'array'},
                    'ozet': {'type': 'string'},
                  },
                },
              },
            ],
          }),
        '/api/v1/peers' => _j({
            'peers': [
              {'wallet': _peer, 'display_name': 'NovaRetail'},
            ],
          }),
        '/api/v1/directory' => _j({'nodes': <Object>[]}),
        '/api/v1/approvals' => _j({
            'items': [_run()],
            'total': 4,
            'page': 1,
            'size': 20,
          }),
        '/api/v1/approvals/rep-1' => _j(run ?? _run()),
        _ => http.Response('{"code":"NOT_FOUND"}', 404),
      };
    }),
  )..token = 'tok';
  final session = NodeSession(api: api)
    ..roles = roles
    ..address = '0x${'11' * 20}';
  final events =
      NodeEventStream(api: api, opener: (_, __) => const Stream.empty());
  addTearDown(events.stop);
  addTearDown(session.dispose);
  await t.pumpWidget(
    MaterialApp(
      locale: locale,
      theme: AppTheme.midnightTheme,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(
        body: NodeScope(
          session: session,
          events: events,
          child:
              shell ? NodeShell(location: '/approvals', child: child) : child,
        ),
      ),
    ),
  );
  for (var i = 0; i < 12; i++) {
    await t.pump(const Duration(milliseconds: 60));
  }
  return calls;
}

Future<void> _openTechnical(WidgetTester t) async {
  final toggle = find.byWidgetPredicate(
    (w) =>
        w is AppIconButton && w.tooltip.contains('Technical details'),
  );
  await t.ensureVisible(toggle);
  await t.tap(toggle);
  await t.pump(const Duration(milliseconds: 300));
}

void main() {
  testWidgets('queue names a report by template, organisation and date',
      (t) async {
    await _pump(t, const NodeApprovalsScreen());
    expect(find.text('Stok Yenileme · NovaRetail · Dec 18'), findsOneWidget);
    expect(find.textContaining('rep-1'), findsOneWidget);
    // The sidebar tells two nodes apart and counts waiting reports.
    expect(find.text('TedarikPlus'), findsOneWidget);
    expect(find.text('Provider'), findsOneWidget);
    expect(find.text('4'), findsOneWidget);
  });

  testWidgets('without names the short id stays', (t) async {
    await _pump(t, const NodeApprovalsScreen(), shell: false);
    expect(find.text('rep-1'), findsOneWidget);
    expect(find.textContaining('Stok Yenileme'), findsNothing);
  });

  testWidgets('an Owner never asks for agreements, templates or peers',
      (t) async {
    final calls = await _pump(
      t,
      const SizedBox(),
      roles: const {NodeRole.owner},
    );
    expect(calls, contains('/api/v1/node'));
    for (final path in ['agreements', 'templates', 'peers', 'approvals']) {
      expect(calls, isNot(contains('/api/v1/$path')));
    }
  });

  for (final (chainId, link) in [(10143, true), (31337, false)]) {
    testWidgets('chain $chainId: explorer link is $link', (t) async {
      await _pump(
        t,
        const NodeApprovalDetailScreen(id: 'rep-1'),
        chainId: chainId,
        run: _run(state: 'anchored', tx: _tx),
      );
      await _openTechnical(t);
      expect(
        find.byTooltip('Open transaction on Monad Explorer'),
        link ? findsOneWidget : findsNothing,
      );
      // Without an explorer the full hash is there to copy.
      expect(find.text(_tx), link ? findsNothing : findsOneWidget);
    });
  }

  for (final (size, locale) in const [
    (Size(375, 812), Locale('tr')),
    (Size(768, 1024), Locale('tr')),
    (Size(1440, 900), Locale('en')),
  ]) {
    testWidgets('decision is in view without scrolling at ${size.width}',
        (t) async {
      await _pump(
        t,
        const NodeApprovalDetailScreen(id: 'rep-1'),
        size: size,
        locale: locale,
      );
      expect(t.takeException(), isNull);
      final approve = find.byType(PrimaryButton);
      expect(approve.hitTestable(), findsOneWidget);
      expect(find.byType(NodeReportTable), findsOneWidget);
      expect(find.byType(TextField), findsNothing);
      // Beside the report when wide, under it otherwise.
      final beside = t.getTopLeft(approve).dx >
          t.getTopRight(find.byType(NodeReportTable)).dx;
      expect(beside, size.width == 1440);

      await t.tap(find.text(locale.languageCode == 'tr' ? 'Reddet' : 'Reject'));
      await t.pump(const Duration(milliseconds: 300));
      expect(find.byType(TextField), findsOneWidget);
      expect(find.byType(PrimaryButton), findsNothing);
      expect(t.takeException(), isNull);
    });
  }

  test('a report is shown as values and a table only when nothing is lost', () {
    final d = ReportDocument.parse(_report, 'json')!;
    expect(d.facts, [('rapor_tarihi', '2026-12-18'), ('ozet', '54 birim')]);
    expect(d.table!.columns, ['sku', 'onerilen']);
    // A list of plain values fits in one cell.
    final joined = ReportDocument.parse(
      '{"magazalar":[{"ad":"A","kritik":["x","y"]}]}',
      'json',
    )!;
    expect(joined.table!.rows.single, ['A', 'x, y']);
    expect(ReportDocument.parse('{"a":{"b":1}}', 'json'), isNull);
    expect(
      ReportDocument.parse('{"a":[{"x":1,"y":2}],"b":[{"x":1,"y":2}]}', 'json'),
      isNull,
    );
    expect(ReportDocument.parse('plain text', 'json'), isNull);
  });
}
