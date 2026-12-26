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
    expect(
      find.textContaining('Bu düğüm diğer düğümlerden rapor talep eder.'),
      findsOneWidget,
    );
    // What this node never does takes no room.
    expect(find.text('YEREL ÇALIŞTIRMA'), findsNothing);
    expect(find.text('GÖREVLER'), findsNothing);
    expect(find.byType(NodeAssignmentRow), findsNothing);
    expect(find.text('Teslimatları görüntüle'), findsOneWidget);
    expect(find.text('Tekrar dene'), findsNothing);
    expect(find.text('Henüz çalıştırma yok.'), findsNothing);
    final headerRefresh = find.descendant(
      of: find.byType(ModulePageHeader),
      matching: find.widgetWithText(TextLinkButton, 'Yenile'),
    );
    expect(headerRefresh, findsOneWidget);
    expect(
      t.widget<TextLinkButton>(headerRefresh).icon,
      LineIconGlyph.refresh,
    );
    final runsBefore =
        requests.where((r) => r.url.path == '/api/v1/runs').length;
    final jobsBefore =
        requests.where((r) => r.url.path == '/api/v1/jobs').length;
    await t.tap(headerRefresh);
    await t.pumpAndSettle();
    expect(
      requests.where((r) => r.url.path == '/api/v1/runs').length,
      runsBefore + 1,
    );
    expect(
      requests.where((r) => r.url.path == '/api/v1/jobs').length,
      jobsBefore + 1,
    );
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
      find.textContaining('This node requests reports from other nodes.'),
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
    expect(
      find.textContaining('This node requests reports from other nodes.'),
      findsNothing,
    );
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

  testWidgets('bind: follows a dry run that goes on in the background',
      (t) async {
    var state = 'running';
    final requests = await pump(
        t,
        SingleChildScrollView(
          child: NodeBindPanel(
            agreement: NodeAgreement.fromJson({
              'agreement_id': _agreementId,
              'local_role': 'provider',
              'conditions': {
                'requiredTools': ['get_stock'],
              },
            }),
          ),
        ), (r) async {
      switch (r.url.path) {
        case '/api/v1/mcp/tools':
          return j({
            'tools': [
              {'id': '1', 'name': 'get_stock', 'agent_enabled': true},
            ],
          });
        case '/api/v1/agreements/$_agreementId/assignments':
          return j({
            ...bind(enabled: false),
            'dryRun': run('dry-1', state: 'running'),
          });
        case '/api/v1/runs/dry-1':
          return j(run('dry-1', state: state));
      }
      return j({}, 404);
    });
    await t.tap(find.text('Bind and dry run'));
    await frames(t);
    expect((jsonDecode(requests.last.body) as Map)['background'], isTrue);
    expect(find.textContaining('dry run is in progress'), findsOneWidget);
    expect(find.text('Watch'), findsOneWidget);
    await t.pump(const Duration(seconds: 3));
    await frames(t);
    expect(find.textContaining('dry run is in progress'), findsOneWidget);
    state = 'dry_run';
    await t.pump(const Duration(seconds: 3));
    await frames(t);
    expect(find.textContaining('Real runs are enabled'), findsOneWidget);
  });

  group('an assignment says what comes next', () {
    Map<String, Object?> asn({
      int id = 7,
      bool enabled = false,
      bool local = true,
    }) =>
        {
          'id': id,
          'agent_title': 'Stock agent',
          'enabled': enabled,
          'local': local,
          'agreement_id': _agreementId,
          'max_turns': 5,
        };
    Map<String, Object?> dry(String state, {String error = ''}) => {
          ...run('dry-1', state: state),
          'dryRun': true,
          if (state == 'failed') 'failureReason': 'model_error',
          'lastError': error,
        };

    Future<List<http.Request>> show(
      WidgetTester t,
      List<Map<String, Object?>> assignments, [
      List<Map<String, Object?>> runs = const [],
      http.Response? answer,
    ]) =>
        pump(t, const NodeRunsScreen(), (r) async {
          if (r.method != 'GET') return answer ?? j({});
          return switch (r.url.path) {
            '/api/v1/assignments' => j({'assignments': assignments}),
            '/api/v1/runs' => j({'runs': runs}),
            _ => j({'jobs': <Object>[]}),
          };
        });

    testWidgets('no dry run yet: starts one without asking', (t) async {
      final requests = await show(t, [asn()]);
      expect(find.text('Dry run needed'), findsOneWidget);
      expect(find.text('Run now'), findsNothing);
      await t.tap(find.text('Start dry run'));
      await frames(t);
      final sent = requests.singleWhere((r) => r.method == 'POST');
      expect(jsonDecode(sent.body), {'mode': 'dry_run', 'background': true});
    });

    testWidgets('dry run going: watch it', (t) async {
      await show(t, [asn()], [dry('running')]);
      expect(find.text('Dry run in progress'), findsOneWidget);
      expect(find.byType(NodeElapsed), findsOneWidget);
      expect(find.widgetWithText(SecondaryButton, 'Watch'), findsOneWidget);
      expect(find.text('Start dry run'), findsNothing);
      await t.pumpWidget(const SizedBox());
    });

    testWidgets('dry run failed: the real reason and another try', (t) async {
      await show(
        t,
        [asn()],
        [dry('failed', error: 'cudaMalloc failed: out of memory')],
      );
      expect(find.text('Dry run failed'), findsOneWidget);
      expect(find.textContaining('did not fit in memory'), findsNWidgets(2));
      expect(find.text('Try again'), findsOneWidget);
      expect(find.text('See the error'), findsOneWidget);
      // A dry run is not a lost report.
      expect(find.text('1 record'), findsOneWidget);
    });

    testWidgets('ready, and turned off on the platform', (t) async {
      await show(t, [asn(enabled: true)], [dry('dry_run')]);
      expect(find.text('Ready'), findsOneWidget);
      expect(find.text('Run now'), findsOneWidget);
      expect(find.text('Passed'), findsOneWidget);

      await t.pumpWidget(const SizedBox());
      await show(t, [asn(local: false)]);
      expect(find.text('Off'), findsOneWidget);
      expect(find.text('Run now'), findsNothing);
      expect(find.text('Start dry run'), findsNothing);
      await t.tap(find.text('Details'));
      await t.pumpAndSettle();
      expect(find.text('Remove assignment'), findsNothing);
    });

    testWidgets('same name: ids tell them apart; one can be removed',
        (t) async {
      final requests = await show(
        t,
        [asn(), asn(id: 8, enabled: true)],
        [dry('failed')],
      );
      expect(find.textContaining('Last dry run'), findsOneWidget);
      expect(find.textContaining('Assignment 8'), findsOneWidget);
      await t.tap(find.text('Details').first);
      await t.pumpAndSettle();
      await t.tap(find.text('Remove assignment'));
      await t.pumpAndSettle();
      expect(requests.where((r) => r.method == 'DELETE'), isEmpty);
      await t.tap(find.text('Remove'));
      await t.pumpAndSettle();
      expect(
        requests.singleWhere((r) => r.method == 'DELETE').url.path,
        '/api/v1/assignments/7',
      );
      expect(find.text('Assignment removed'), findsOneWidget);
      await t.pump(const Duration(seconds: 5));
      await t.pumpAndSettle();
    });

    testWidgets('a refused removal says so', (t) async {
      await show(t, [asn()], const [], j({'code': 'CONFLICT'}, 409));
      await t.tap(find.text('Details'));
      await t.pumpAndSettle();
      await t.tap(find.text('Remove assignment'));
      await t.pumpAndSettle();
      await t.tap(find.text('Remove'));
      await t.pumpAndSettle();
      expect(find.byType(EmbassyErrorNote), findsOneWidget);
      expect(find.text('Assignment removed'), findsNothing);
    });

    testWidgets('rows fit a phone', (t) async {
      await show(t, [asn(), asn(id: 8)], [dry('failed')]);
      t.view.physicalSize = const Size(375, 900);
      await t.pumpAndSettle();
      expect(t.takeException(), isNull);
    });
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

  testWidgets('an assignment is one row; its limits open under Details',
      (t) async {
    await pump(
      t,
      const NodeRunsScreen(),
      (r) async => j({
        'executionEnabled': true,
        'runs': [
          run('0x1111aaaa')..['finishedAt'] = '2026-12-02T10:55:00Z',
        ],
        'assignments': [
          {
            'id': 7,
            'agent_title': 'Stock agent',
            'enabled': true,
            'schedule': '0 8 * * *',
            'agreement_id': _agreementId,
            'allow_list': ['get_stock'],
            'max_turns': 8,
            'prompt': 'Read the stock.',
            'prompt_version': 3,
          },
        ],
      }),
    );
    expect(find.widgetWithText(PrimaryButton, 'Run now'), findsOneWidget);
    expect(find.textContaining('0 8 * * *'), findsNothing);
    expect(find.textContaining('Every day'), findsOneWidget);
    // 24 h 55 min, not 89700 s.
    expect(find.textContaining('24 h 55 min'), findsOneWidget);
    expect(find.text('Read the stock.'), findsNothing);
    await t.tap(find.text('Details'));
    await t.pumpAndSettle();
    expect(find.text('Read the stock.'), findsOneWidget);
    expect(find.text('8 turns'), findsOneWidget);
    await t.tap(find.text('Hide details'));
    await t.pumpAndSettle();
    expect(find.text('Read the stock.'), findsNothing);
  });

  testWidgets('schedules read in the viewer’s zone, durations in words',
      (t) async {
    late BuildContext context;
    await pump(
      t,
      Builder(
        builder: (c) {
          context = c;
          return const SizedBox.shrink();
        },
      ),
      (_) async => j({}),
      locale: const Locale('tr'),
    );
    String at(String cron, {int hours = 3}) =>
        nodeScheduleText(context, cron, offset: Duration(hours: hours));
    expect(at('0 8 * * *'), 'Her gün 11:00');
    expect(at('30 22 * * *'), 'Her gün 01:30');
    // 22:30 UTC on Monday is already Tuesday in Istanbul.
    expect(at('30 22 * * 1'), 'Her Salı 01:30');
    expect(at('0 1 * * 0', hours: -5), 'Her Cumartesi 20:00');
    expect(at('0 6 * * 1-5'), 'Hafta içi her gün 09:00');
    expect(at('0 6 * * 0,1'), 'Her Pazartesi, Pazar 09:00');
    for (final raw in [
      '*/15 * * * *',
      '0 8 1 * *',
      '0 8 * 1 *',
      '0 8 * * MON',
      '0 8 * * 5-1',
      '61 8 * * *',
      '@daily',
    ]) {
      expect(at(raw), '$raw · UTC', reason: raw);
    }
    String d(int s) => nodeDuration(context, Duration(seconds: s));
    expect([
      d(0),
      d(42),
      d(100),
      d(120),
      d(3600),
      d(89700),
    ], [
      '0 sn',
      '42 sn',
      '1 dk 40 sn',
      '2 dk',
      '1 sa',
      '24 sa 55 dk',
    ]);
    String name(String s) => reportFieldLabel(context, s);
    expect(
      [name('rapor_tarihi'), name('sku'), name('iadeSayisi'), name('onerilen')],
      ['Rapor tarihi', 'SKU', 'İade sayisi', 'Onerilen'],
    );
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

  testWidgets('a dry run shows its report to an Officer', (t) async {
    const summary = '{"sku":"SKU-403","onerilen":70}';
    var asked = false;
    await pump(
      t,
      const NodeRunDetailScreen(id: 'dry-1'),
      (r) async {
        final full = r.url.path == '/api/v1/approvals/dry-1';
        asked = asked || full;
        return j(
          run('dry-1', state: 'dry_run')
            ..['lastError'] = 'repaired output on retry 1'
            ..['format'] = 'json'
            ..['summary'] = full ? summary : '',
        );
      },
      roles: {NodeRole.officer},
      locale: const Locale('tr'),
    );
    expect(asked, isTrue);
    expect(
      find.textContaining(RegExp('deneme raporu', caseSensitive: false)),
      findsOneWidget,
    );
    expect(find.text('Onerilen'), findsOneWidget);
    expect(find.textContaining('repaired output'), findsNothing);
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
    // The kind and why it failed; ids and call counts are on the job's page.
    expect(find.text('Report'), findsOneWidget);
    expect(find.text('Remote job'), findsOneWidget);
    expect(find.textContaining('tool calls'), findsNothing);
    expect(find.text('1 failed · 2 records'), findsOneWidget);

    expect(find.byType(AppDropdown<String>), findsNothing);
    await t.tap(find.text('Filter'));
    await t.pumpAndSettle();
    await t.tap(find.byType(AppDropdown<String>).first);
    await t.pumpAndSettle();
    await t.tap(
      find.descendant(
        of: find.byType(MenuItemButton),
        matching: find.text('Remote job'),
      ),
    );
    await t.pumpAndSettle();
    expect(ids(), ['job-5']);
    // Filters in use cannot be hidden.
    expect(find.text('Filter'), findsNothing);

    t.view.physicalSize = const Size(360, 800);
    await t.pumpAndSettle();
    expect(t.takeException(), isNull);
  });
}
