// Node assignments and runs (F-UI-12): binding with the mandatory dry run,
// real runs only after it passed, the run list and the value-free trace.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

class _Wallet implements NodeWallet {
  @override
  Future<String?> connect() async => null;
  @override
  Future<String?> personalSign(String m) async => null;
  @override
  Future<String?> signTypedData(String json, {String? signer}) async => null;
  @override
  Future<int?> chainId() async => kMonadTestnetChainId;
  @override
  Future<void> switchToMonad() async {}
}

const _agreementId =
    '0xab00000000000000000000000000000000000000000000000000000000000001';

Map<String, Object?> run(
  String id, {
  String state = 'delivered',
  String started = '2026-12-01T10:00:00Z',
  bool detail = false,
  String failure = '',
}) =>
    {
      'reportId': id,
      'assignmentId': 7,
      'state': state,
      'agreementId': _agreementId,
      'startedAt': started,
      'finishedAt': '0001-01-01T00:00:00Z',
      'toolCalls': 2,
      'dryRun': state == 'dry_run',
      if (failure.isNotEmpty) 'failureReason': failure,
      if (detail) ...{
        'toolCallLog': [
          {
            'name': 'get_stock',
            'seq': 1,
            'args_bytes': 12,
            'result_bytes': 840,
            'result_sha256': 'ab' * 32,
            'ms': 120,
          },
          {'name': 'list_orders', 'seq': 2, 'is_error': true, 'err': 'timeout'},
        ],
        'violations': [
          {'path': 'rows[3].phone', 'kind': 'forbidden_field'},
        ],
        'contentHash': '0x${'cd' * 32}',
        'traceDigest': 'ef' * 32,
      },
    };

Map<String, Object?> bind({required bool enabled}) => {
      'assignmentId': 7,
      'agreementId': _agreementId,
      'allowList': ['get_stock'],
      'maxTurns': 8,
      'cron': '',
      'enabled': enabled,
      'dryRun': run(
        'dry-1',
        state: enabled ? 'dry_run' : 'failed',
        detail: true,
        failure: enabled ? '' : 'no_tool_call',
      ),
    };

Future<void> frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

Future<List<http.Request>> pump(
  WidgetTester t,
  Widget child,
  Future<http.Response> Function(http.Request) handler, {
  Set<NodeRole> roles = const {NodeRole.operator},
  Locale locale = const Locale('en'),
}) async {
  t.view.physicalSize = const Size(1400, 3000);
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
  final session = NodeSession(api: api, wallet: _Wallet())..roles = roles;
  final events =
      NodeEventStream(api: api, opener: (_, __) => const Stream.empty());
  await t.pumpWidget(
    MaterialApp(
      locale: locale,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(
        body: NodeScope(session: session, events: events, child: child),
      ),
    ),
  );
  await t.pumpAndSettle();
  return requests;
}

http.Response j(Object o, [int s = 200]) => http.Response(jsonEncode(o), s);

void main() {
  testWidgets('requester keeps Runs and explains incoming delivery in Turkish',
      (t) async {
    final requests = await pump(
      t,
      const NodeRunsScreen(),
      (r) async {
        return j({
          'executionEnabled': false,
          r.url.pathSegments.last: [],
        });
      },
      locale: const Locale('tr'),
    );
    // Runs also hosts remote jobs, which load links and sent jobs.
    expect(
      requests.map((r) => r.url.path),
      containsAll(['/api/v1/runs', '/api/v1/assignments']),
    );
    expect(find.text('Bu düğümde yerel çalıştırma kapalı'), findsOneWidget);
    expect(find.text('Teslimatları görüntüle'), findsOneWidget);
    expect(find.text('Tekrar dene'), findsNothing);
    expect(find.text('Henüz çalıştırma yok.'), findsNothing);
    t.view.physicalSize = const Size(375, 812);
    await t.pumpAndSettle();
    expect(t.takeException(), isNull);
  });

  testWidgets('auditor sees requester explanation without operator actions',
      (t) async {
    final requests = await pump(
      t,
      const NodeRunsScreen(),
      (r) async {
        return j({'executionEnabled': false, 'runs': []});
      },
      roles: {NodeRole.auditor},
    );
    expect(requests.single.url.path, '/api/v1/runs');
    expect(
      find.text('Local execution is disabled on this node'),
      findsOneWidget,
    );
    expect(find.text('View deliveries'), findsNothing);
  });

  testWidgets('provider empty and real service failure stay distinct',
      (t) async {
    await pump(t, const NodeRunsScreen(), (r) async {
      return j({'executionEnabled': true, r.url.pathSegments.last: []});
    });
    expect(find.text('No jobs yet.'), findsOneWidget);
    await pump(t, const NodeRunsScreen(key: ValueKey('offline')), (r) async {
      return j({'code': 'SERVICE_UNAVAILABLE'}, 503);
    });
    // Both the local runs and the remote jobs section report the outage.
    expect(find.textContaining('503'), findsWidgets);
    expect(find.text('Local execution is disabled on this node'), findsNothing);
  });

  test('run parsing: zero times are absent, trace and violations read', () {
    final r = NodeRun.fromJson(run('r1', detail: true));
    expect(r.finishedAt, isNull);
    expect(r.startedAt, DateTime.utc(2026, 12, 1, 10));
    expect(r.toolCalls.map((c) => c.name), ['get_stock', 'list_orders']);
    expect(r.toolCalls[1].isError, isTrue);
    expect(r.violations.single.kind, 'forbidden_field');
    final b = NodeBindResult.fromJson(bind(enabled: false));
    expect(
      [b.assignmentId, b.enabled, b.dryRun!.failureReason],
      [7, false, 'no_tool_call'],
    );
  });

  testWidgets('bind: dry run fails → run stays off; dry run again passes',
      (t) async {
    var dryPasses = false;
    final agreement = NodeAgreement.fromJson({
      'agreement_id': _agreementId,
      'local_role': 'provider',
      'status': 'active',
      'chain_status': 'active',
      'conditions': {
        'requiredTools': ['get_stock'],
      },
    });
    final requests = await pump(
        t,
        SingleChildScrollView(
          child: NodeBindPanel(agreement: agreement),
        ), (r) async {
      switch (r.url.path) {
        case '/api/v1/mcp/tools':
          return j({
            'tools': [
              {
                'id': '1',
                'name': 'get_stock',
                'agent_enabled': true,
                'data_class': 'internal',
              },
              {
                'id': '2',
                'name': 'list_customers',
                'agent_enabled': true,
                'data_class': 'confidential',
              },
              {
                'id': '3',
                'name': 'off_tool',
                'agent_enabled': false,
                'data_class': 'public',
              },
            ],
          });
        case '/api/v1/agreements/$_agreementId/assignments':
          return j(bind(enabled: false));
        case '/api/v1/assignments/7/trigger':
          final mode = (jsonDecode(r.body) as Map)['mode'];
          if (mode == 'dry_run') {
            dryPasses = true;
            return j(bind(enabled: true));
          }
          return j({'assignmentId': '7', 'status': 'started'});
      }
      return j({'code': 'FORBIDDEN_ROUTE'}, 403);
    });
    // Confidential and agent-disabled tools are not offered.
    expect(find.text('get_stock'), findsOneWidget);
    expect(find.text('list_customers'), findsNothing);
    expect(find.text('off_tool'), findsNothing);

    await t.tap(find.text('Bind and dry run'));
    await frames(t);
    final bindBody = jsonDecode(requests.last.body) as Map;
    expect(bindBody['allowList'], ['get_stock']);
    expect(bindBody['maxTurns'], 5);
    expect(find.textContaining('did not pass'), findsOneWidget);
    expect(
      find.text(
        'The agent finished without calling any allowed tool, so its report was not trusted.',
      ),
      findsOneWidget,
    );
    final runNow = find.widgetWithText(PrimaryButton, 'Run now');
    expect(t.widget<PrimaryButton>(runNow).onPressed, isNull);

    await t.tap(find.text('Dry run again'));
    await frames(t);
    expect(dryPasses, isTrue);
    expect(find.textContaining('Real runs are enabled'), findsOneWidget);
    await t.tap(find.text('Run now'));
    await frames(t);
    expect(jsonDecode(requests.last.body), <String, dynamic>{});
    expect(find.textContaining('The run started'), findsOneWidget);
  });

  testWidgets('runs list newest first; detail shows the trace', (t) async {
    await pump(t, const NodeRunsScreen(assignment: 7), (r) async {
      if (r.url.path == '/api/v1/assignments') return j({'assignments': []});
      expect(r.url.queryParameters['assignment'], '7');
      return j({
        'runs': [
          run('0x1111aaaa', started: '2026-12-01T09:00:00Z'),
          run(
            '0x2222bbbb',
            state: 'failed',
            failure: 'egress',
            started: '2026-12-02T09:00:00Z',
          ),
        ],
      });
    });
    final table = t.widget<NodeJobsTable>(find.byType(NodeJobsTable));
    expect(table.items.map((i) => i.run!.id), ['0x2222bbbb', '0x1111aaaa']);
    expect(find.textContaining('data rules'), findsOneWidget);

    await pump(t, const NodeRunDetailScreen(id: 'r1'), (r) async {
      expect(r.url.path, '/api/v1/runs/r1');
      return j(run('r1', detail: true));
    });
    // Hashes and the tool trace open on demand.
    expect(find.text('get_stock'), findsNothing);
    expect(find.text('0x${'cd' * 32}'), findsNothing);
    final technical = find.byTooltip('Expand · Technical details');
    await t.ensureVisible(technical);
    await t.tap(technical);
    await t.pumpAndSettle();
    expect(find.text('get_stock'), findsOneWidget);
    expect(
      find.byWidgetPredicate(
        (w) => w is NodeStatusLabel && w.label == 'timeout',
      ),
      findsOneWidget,
    );
    expect(find.text('forbidden_field at rows[3].phone'), findsOneWidget);
    expect(find.text('0x${'cd' * 32}'), findsOneWidget);
  });

  testWidgets('the report sits beside its path with readable names', (t) async {
    const summary = '{"rapor_tarihi":"2026-12-23",'
        '"kalemler":[{"sku":"SKU-401","onerilen":54}]}';
    await pump(
      t,
      const NodeRunDetailScreen(id: 'r1'),
      (r) async => j(
        run('r1')
          ..['format'] = 'json'
          ..['summary'] = summary
          ..['outputJson'] = summary,
      ),
      locale: const Locale('tr'),
    );
    expect(find.text('Rapor tarihi'), findsOneWidget);
    expect(find.text('Onerilen'), findsOneWidget);
    expect(find.text('rapor_tarihi'), findsNothing);
    final path = find.text('Çalıştı');
    final report = find.text('Rapor tarihi');
    expect(t.getTopLeft(report).dx, greaterThan(t.getTopLeft(path).dx + 200));
    t.view.physicalSize = const Size(375, 1200);
    await t.pumpAndSettle();
    expect(t.getTopLeft(report).dy, greaterThan(t.getTopLeft(path).dy));
    expect(t.getTopLeft(report).dx, lessThan(60));
    expect(t.takeException(), isNull);
  });

  test('runs route reads the assignment filter', () {
    expect(isRunEvent(const NodeEvent(id: '1', type: 'run.finished')), isTrue);
    expect(
      isRunEvent(const NodeEvent(id: '1', type: 'agreement.status')),
      isFalse,
    );
  });

  testWidgets('jobs merge local runs and sent remote jobs, filter by kind',
      (t) async {
    await pump(t, const NodeRunsScreen(), (r) async {
      switch (r.url.path) {
        case '/api/v1/runs':
          return j({
            'executionEnabled': true,
            'runs': [
              {
                'reportId': '0x1111aaaa',
                'state': 'delivered',
                'assignmentId': 3,
                'startedAt': '2026-12-18T10:00:00Z',
              },
            ],
          });
        case '/api/v1/assignments':
          return j({'executionEnabled': true, 'assignments': []});
        case '/api/v1/links':
          return j({'links': []});
        case '/api/v1/jobs':
          return j({
            'jobs': [
              {
                'id': 5,
                'direction': 'out',
                'job_id': '77',
                'peer': '0x00000000000000000000000000000000000000b2',
                'state': 'failed',
                'tool': 'wms/stock_read',
                'created_at': '2026-12-18T11:00:00Z',
              },
            ],
          });
      }
      return j({}, 404);
    });
    List<String> ids() => t
        .widget<NodeJobsTable>(find.byType(NodeJobsTable))
        .items
        .map((i) => i.id)
        .toList();
    expect(ids(), ['job-5', '0x1111aaaa']);
    expect(find.text('Local agent'), findsWidgets);
    expect(find.text('Remote tool'), findsWidgets);

    await t.tap(find.byType(AppDropdown<String>).first);
    await t.pumpAndSettle();
    await t.tap(
      find.descendant(
        of: find.byType(MenuItemButton),
        matching: find.text('Remote tool'),
      ),
    );
    await t.pumpAndSettle();
    expect(ids(), ['job-5']);

    t.view.physicalSize = const Size(360, 800);
    await t.pumpAndSettle();
    expect(t.takeException(), isNull);
  });
}
