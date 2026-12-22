// Node Lore screen: Agent Tale Lore layout over the node's own inbound
// reports — Indexed / Not indexed tabs, list + detail, chunk search, the
// agreement-level Lore gate, and the narrow single-column layout.
import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _officer = '0x9999999999999999999999999999999999999999';
const _provider = '0x2222222222222222222222222222222222222222';
const _agreement =
    '0xab00000000000000000000000000000000000000000000000000000000000001';
const _hash =
    '0x4444444444444444444444444444444444444444444444444444444444444444';

String _rid(int n) => '0xcd${n.toString().padLeft(62, '0')}';

Map<String, dynamic> _report(
  int n, {
  String lore = '',
  String status = 'verified',
  String summary = '',
  String anchored = _hash,
  String manualDisputeTx = '',
}) =>
    {
      'reportId': _rid(n),
      'agreementId': _agreement,
      'sender': _provider,
      'status': status,
      'receivedHash': _hash,
      'recomputedHash': _hash,
      'anchoredHash': anchored,
      'schemaOk': true,
      'violations': <Object>[],
      'format': 'json',
      'receiptTx': '0xreceipt',
      'loreStatus': lore,
      'summary': summary,
      if (manualDisputeTx.isNotEmpty) 'manualDisputeTx': manualDisputeTx,
      'receivedAt': 1796000000000 + n * 1000,
    };

Map<String, dynamic> _agreementJson(bool lore) => {
      'agreement_id': _agreement,
      'local_role': 'requester',
      'counterparty_wallet': _provider,
      'requester_wallet': _officer,
      'provider_wallet': _provider,
      'status': 'active',
      'chain_status': 'Active',
      'lore_enabled': lore,
    };

http.Response _j(Object o, [int status = 200]) =>
    http.Response(jsonEncode(o), status);

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 60));
  }
}

Future<List<http.Request>> _pump(
  WidgetTester t,
  Future<http.Response> Function(http.Request) handler, {
  Size size = const Size(1440, 1400),
  Locale locale = const Locale('en'),
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final requests = <http.Request>[];
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) {
      requests.add(r);
      return handler(r);
    }),
  )..token = 'tok';
  final session = NodeSession(api: api)
    ..roles = const {NodeRole.officer}
    ..address = _officer;
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => const Stream.empty(),
  );
  addTearDown(events.stop);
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
          child: const NodeLoreScreen(),
        ),
      ),
    ),
  );
  await _frames(t);
  return requests;
}

/// Two indexed, one not indexed, and three that never belong in Lore.
List<Map<String, dynamic>> _mixed() => [
      _report(1, lore: 'indexed', summary: 'Stock levels week 50'),
      _report(2, lore: 'InLore', summary: 'Stock levels week 51'),
      _report(3, summary: 'Low stock alert'),
      _report(4, status: 'verified_with_violations', summary: 'Broken'),
      _report(5, anchored: '0x55', summary: 'Hash mismatch'),
      _report(6, manualDisputeTx: '0xd1', summary: 'Disputed by hand'),
    ];

void main() {
  testWidgets('a fast search waits for the verified report list', (t) async {
    final pending = Completer<http.Response>();
    await _pump(t, (r) async {
      if (r.url.path == '/api/v1/inbound') return pending.future;
      return _j({
        'chunks': [
          {'report_id': _rid(1), 'chunk_no': 2, 'content': 'Found stock'},
        ],
      });
    });
    await t.enterText(find.byType(TextField).first, 'stock');
    await t.pump(const Duration(milliseconds: 500));
    await _frames(t);
    expect(find.text('Found stock'), findsNothing);
    pending.complete(_j({'reports': _mixed()}));
    await _frames(t);
    expect(find.text('Found stock'), findsOneWidget);
  });
  testWidgets('splits verified reports into Indexed and Not indexed tabs',
      (t) async {
    await _pump(t, (r) async {
      if (r.url.path == '/api/v1/inbound') return _j({'reports': _mixed()});
      if (r.url.path == '/api/v1/agreements/$_agreement') {
        return _j(_agreementJson(true));
      }
      return _j({'code': 'NOT_FOUND'}, 404);
    });

    expect(find.text('Indexed'), findsOneWidget);
    expect(find.text('Not indexed'), findsOneWidget);
    // Newest first; the first one is shown in the detail pane too.
    expect(find.text('Stock levels week 51'), findsNWidgets(2));
    expect(find.text('Stock levels week 50'), findsOneWidget);
    expect(find.text('Low stock alert'), findsNothing);
    for (final hidden in ['Broken', 'Hash mismatch', 'Disputed by hand']) {
      expect(find.text(hidden), findsNothing);
    }
    expect(find.text(_rid(2)), findsOneWidget);

    await t.tap(find.text('Not indexed'));
    await _frames(t);
    expect(find.text('Low stock alert'), findsNWidgets(2));
    expect(find.text('Stock levels week 50'), findsNothing);
    expect(t.takeException(), isNull);
  });

  testWidgets('indexing a report moves it to the Indexed tab', (t) async {
    final reports = [_report(3, summary: 'Low stock alert')];
    final requests = await _pump(t, (r) async {
      if (r.url.path == '/api/v1/inbound') return _j({'reports': reports});
      if (r.url.path == '/api/v1/agreements/$_agreement') {
        return _j(_agreementJson(true));
      }
      if (r.url.path == '/api/v1/inbound/${_rid(3)}/lore' &&
          r.method == 'POST') {
        return _j({'reportId': _rid(3), 'loreStatus': 'InLore', 'chunks': 4});
      }
      return _j({'code': 'NOT_FOUND'}, 404);
    });

    expect(find.text('No reports in the index.'), findsOneWidget);
    await t.tap(find.text('Not indexed'));
    await _frames(t);
    await t.ensureVisible(find.byType(ToggleSwitch));
    await t.tap(find.byType(ToggleSwitch));
    await _frames(t);

    expect(
      requests.any(
        (r) => r.method == 'POST' && r.url.path.endsWith('/${_rid(3)}/lore'),
      ),
      isTrue,
    );
    expect(find.textContaining('4 chunks'), findsOneWidget);
    // The report followed itself to the Indexed tab.
    expect(find.text('Low stock alert'), findsNWidgets(2));
    expect(find.text('No reports in the index.'), findsNothing);
  });

  testWidgets('agreement with Lore off offers to turn it on first', (t) async {
    var agreementLore = false;
    final requests = await _pump(t, (r) async {
      if (r.url.path == '/api/v1/inbound') {
        return _j({
          'reports': [_report(3, summary: 'Low stock alert')],
        });
      }
      if (r.url.path == '/api/v1/agreements/$_agreement/lore' &&
          r.method == 'PATCH') {
        agreementLore = true;
        return _j({'agreementId': _agreement, 'lore_enabled': true});
      }
      if (r.url.path == '/api/v1/agreements/$_agreement') {
        return _j(_agreementJson(agreementLore));
      }
      return _j({'code': 'NOT_FOUND'}, 404);
    });

    await t.tap(find.text('Not indexed'));
    await _frames(t);
    final cta = find.text('Enable local Lore for agreement');
    expect(cta, findsOneWidget);
    await t.ensureVisible(cta);
    await t.tap(cta);
    await _frames(t);

    expect(
      requests.any((r) => r.method == 'PATCH' && r.url.path.endsWith('/lore')),
      isTrue,
    );
    expect(find.text('Enable local Lore for agreement'), findsNothing);
  });

  testWidgets('search lists chunks of indexed reports and opens one',
      (t) async {
    await _pump(t, (r) async {
      if (r.url.path == '/api/v1/inbound') return _j({'reports': _mixed()});
      if (r.url.path == '/api/v1/agreements/$_agreement') {
        return _j(_agreementJson(true));
      }
      if (r.url.path == '/api/v1/inbound/lore/search') {
        expect(r.url.queryParameters.values, contains('BEV-12'));
        return _j({
          'chunks': [
            {
              'report_id': _rid(1),
              'chunk_no': 2,
              'agreement_id': _agreement,
              'content': '{"sku":"BEV-12","qty":42}',
            },
            // Not indexed on this node any more: dropped.
            {
              'report_id': _rid(3),
              'chunk_no': 0,
              'agreement_id': _agreement,
              'content': '{"sku":"BEV-12","qty":1}',
            },
          ],
        });
      }
      return _j({'code': 'NOT_FOUND'}, 404);
    });

    await t.enterText(find.byType(TextField).first, 'BEV-12');
    await t.pump(const Duration(milliseconds: 400));
    await _frames(t);

    expect(find.text('{"sku":"BEV-12","qty":42}'), findsOneWidget);
    expect(find.text('{"sku":"BEV-12","qty":1}'), findsNothing);
    expect(find.text('Chunk #2'), findsOneWidget);
    expect(find.text('1 chunks · 1 reports'), findsOneWidget);
    // Tabs give way to results while searching.
    expect(find.text('Not indexed'), findsNothing);

    await t.tap(find.text('{"sku":"BEV-12","qty":42}'));
    await _frames(t);
    expect(find.text('Not indexed'), findsOneWidget);
    expect(find.text(_rid(1)), findsOneWidget);
  });

  testWidgets('phone width shows the list, then the report behind Back',
      (t) async {
    await _pump(
      t,
      (r) async {
        if (r.url.path == '/api/v1/inbound') return _j({'reports': _mixed()});
        if (r.url.path == '/api/v1/agreements/$_agreement') {
          return _j(_agreementJson(true));
        }
        return _j({'code': 'NOT_FOUND'}, 404);
      },
      size: const Size(360, 900),
      locale: const Locale('tr'),
    );

    expect(find.text('Dizinde'), findsOneWidget);
    expect(find.text(_rid(2)), findsNothing);
    await t.tap(find.text('Stock levels week 51'));
    await _frames(t);
    expect(find.text(_rid(2)), findsOneWidget);
    await t.tap(find.byTooltip('Geri'));
    await _frames(t);
    expect(find.text(_rid(2)), findsNothing);
    expect(t.takeException(), isNull);
  });

  for (final cfg in [
    (size: const Size(360, 900), locale: const Locale('tr')),
    (size: const Size(768, 1000), locale: const Locale('tr')),
    (size: const Size(1440, 1000), locale: const Locale('en')),
  ]) {
    testWidgets('no overflow at ${cfg.size.width.toInt()} px', (t) async {
      final errors = <FlutterErrorDetails>[];
      final previous = FlutterError.onError;
      FlutterError.onError = errors.add;
      addTearDown(() => FlutterError.onError = previous);
      await _pump(
        t,
        (r) async {
          if (r.url.path == '/api/v1/inbound') {
            return _j({'reports': _mixed()});
          }
          if (r.url.path == '/api/v1/agreements/$_agreement') {
            return _j(_agreementJson(false));
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
        size: cfg.size,
        locale: cfg.locale,
      );
      FlutterError.onError = previous;
      expect(errors, isEmpty);
    });
  }
}
