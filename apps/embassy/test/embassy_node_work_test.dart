// What waits for the signed-in wallet, how far a report has come, and the way
// from starting a run to approving its report.
import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

http.Response _j(Object o) => http.Response.bytes(
      utf8.encode(jsonEncode(o)),
      200,
      headers: {'content-type': 'application/json'},
    );

Map<String, Object?> _run(String id, String state, {String tx = ''}) => {
      'reportId': id,
      'assignmentId': 7,
      'agreementId': '0x${'ab' * 32}',
      'state': state,
      'startedAt': DateTime.now()
          .subtract(const Duration(seconds: 75))
          .toUtc()
          .toIso8601String(),
      if (state != 'running')
        'finishedAt': DateTime.now().toUtc().toIso8601String(),
      'anchorTx': tx,
    };

class _Node {
  _Node(this.answers);

  /// Path → answer. A missing path is 404.
  final Map<String, Object> answers;
  final calls = <String>[];
  final sse = StreamController<List<int>>();
  late final GoRouter router;

  void event(String type, Map<String, String> refs) => sse.add(
        utf8.encode(
          'id: ${calls.length}\nevent: $type\n'
          'data: ${jsonEncode({'refs': refs})}\n\n',
        ),
      );
}

Future<_Node> _pump(
  WidgetTester t,
  Map<String, Object> answers, {
  required String at,
  Set<NodeRole> roles = const {NodeRole.operator, NodeRole.officer},
  Size size = const Size(1440, 1400),
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final node = _Node(answers);
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) async {
      node.calls.add('${r.method} ${r.url.path}');
      final body = node.answers[r.url.path];
      return body == null
          ? http.Response('{"code":"NOT_FOUND"}', 404)
          : _j(body);
    }),
  )..token = 'tok';
  final session = NodeSession(api: api)
    ..roles = roles
    ..address = '0x${'11' * 20}';
  final events = NodeEventStream(
    api: api,
    opener: (_, __) => node.sse.stream,
    delay: (_) async {},
  );
  Widget page(Widget child) => Scaffold(body: child);
  node.router = GoRouter(
    initialLocation: at,
    routes: [
      GoRoute(
        path: '/dashboard',
        builder: (_, __) => page(const NodeDashboardScreen()),
      ),
      GoRoute(
        path: '/runs',
        builder: (_, __) => page(const NodeRunsScreen()),
      ),
      GoRoute(
        path: '/jobs/:id',
        builder: (_, s) =>
            page(NodeRunDetailScreen(id: s.pathParameters['id']!)),
      ),
      GoRoute(
        path: '/approvals/:id',
        builder: (_, s) => page(Text('approval ${s.pathParameters['id']}')),
      ),
      GoRoute(
        path: '/approvals',
        builder: (_, __) => page(const Text('approval queue')),
      ),
    ],
  );
  addTearDown(() {
    events.dispose();
    session.dispose();
    node.router.dispose();
    node.sse.close();
  });
  events.start();
  if (roles.contains(NodeRole.officer)) {
    await session.refreshPendingApprovals();
  }
  await t.pumpWidget(
    NodeScope(
      session: session,
      events: events,
      child: MaterialApp.router(
        locale: const Locale('en'),
        theme: AppTheme.midnightTheme,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        routerConfig: node.router,
      ),
    ),
  );
  await _frames(t);
  return node;
}

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

const _healthy = {
  'status': 'ok',
  'db': 'ok',
  'rpc': 'ok',
  'llm': 'disabled',
  'peers': 'ok',
  'chain_worker': 'ok',
  'listener_lag': 'ok',
};

void main() {
  for (final width in [375.0, 768.0, 1440.0]) {
    testWidgets('dashboard keeps to the node itself at $width', (t) async {
      final node = await _pump(
        t,
        {
          '/api/v1/health': {
            ..._healthy,
            'checked_at': '2026-12-25T10:00:00Z',
          },
          '/api/v1/setup/status': {
            'state': 'registered',
            'displayName': 'Merkez',
          },
          '/api/v1/node/overview': {
            'agreements': 2,
            'tools': 6,
            'delivered': 3,
            'received': 2,
            'disputes': 0,
          },
          '/api/v1/approvals': {
            'items': [_run('r-new', 'pending_approval')],
            'total': 2,
          },
          '/api/v1/audit': {
            'entries': [
              for (var i = 12; i > 0; i--)
                {
                  'idx': i,
                  'type': 'RUN_STARTED',
                  'ts': 1798000000000 + i * 1000,
                },
            ],
          },
        },
        at: '/dashboard',
        size: Size(width, 1800),
      );
      expect(find.byType(NodeHealthList), findsOneWidget);
      expect(find.text('Database'), findsOneWidget);
      expect(find.text('RPC'), findsOneWidget);
      expect(find.text('Show components'), findsNothing);
      expect(find.text('Every component is healthy'), findsNothing);
      expect(find.text('Embassy node'), findsNothing);
      expect(find.text('Active agreements'), findsOneWidget);
      // Waiting work is counted in the menu, pairing lives on Partners.
      expect(find.text('WAITING FOR YOU'), findsNothing);
      expect(find.text('LATEST REPORT'), findsNothing);
      expect(find.text('Pair with a node'), findsNothing);
      expect(
        t.widget<NodeAuditList>(find.byType(NodeAuditList)).entries,
        hasLength(8),
      );
      for (final path in ['runs', 'inbound', 'outbox']) {
        expect(node.calls, isNot(contains('GET /api/v1/$path')));
      }
      final identity = t.getTopLeft(find.byType(NodeIdentityList));
      final health = t.getTopLeft(find.byType(NodeHealthList));
      if (width == 1440) {
        expect(health.dx, greaterThan(identity.dx));
        expect((health.dy - identity.dy).abs(), lessThan(40));
      } else {
        expect(health.dy, greaterThan(identity.dy));
      }
      expect(find.text('Waiting for you'), findsNothing);
      expect(find.text('Latest report'), findsNothing);
      expect(find.text('2 reports to approve'), findsNothing);
      expect(find.text('Waiting for the Officer’s decision.'), findsNothing);
      expect(t.takeException(), isNull);
    });
  }

  testWidgets('an Owner dashboard asks only for what the role may read',
      (t) async {
    final node = await _pump(
      t,
      {'/api/v1/health': _healthy},
      at: '/dashboard',
      roles: const {NodeRole.owner},
    );
    expect(find.byType(NodeHealthList), findsOneWidget);
    expect(find.text('Database'), findsOneWidget);
    expect(find.text('Show components'), findsNothing);
    expect(find.text('Nothing is waiting for you.'), findsNothing);
    for (final path in ['runs', 'inbound', 'outbox', 'approvals']) {
      expect(node.calls, isNot(contains('GET /api/v1/$path')));
    }
  });

  testWidgets('a component problem shows in the component list', (t) async {
    await _pump(
      t,
      {
        '/api/v1/health': {..._healthy, 'rpc': 'down'},
      },
      at: '/dashboard',
      roles: const {NodeRole.owner},
    );
    expect(find.text('Database'), findsOneWidget);
  });

  testWidgets('dashboard re-reads health once after 4 s when peers are down',
      (t) async {
    final node = await _pump(
      t,
      {
        '/api/v1/health': {..._healthy, 'status': 'down', 'peers': 'down'},
      },
      at: '/dashboard',
      roles: const {NodeRole.owner},
    );
    expect(find.text('Down'), findsOneWidget);
    node.answers['/api/v1/health'] = _healthy;
    await t.pump(const Duration(seconds: 4));
    await _frames(t);
    expect(find.text('Down'), findsNothing);
    expect(
      node.calls.where((c) => c == 'GET /api/v1/health').length,
      2,
    );
  });

  testWidgets('Run now shows the live run in place and ends at the approval',
      (t) async {
    final node = await _pump(
      t,
      {
        '/api/v1/assignments': {
          'executionEnabled': true,
          'assignments': [
            {
              'id': 7,
              'agent_title': 'Stock agent',
              'enabled': true,
              'agreement_id': '0x${'ab' * 32}',
            },
          ],
        },
        '/api/v1/runs': {
          'executionEnabled': true,
          'runs': [_run('r-old', 'delivered')],
        },
        '/api/v1/assignments/7/trigger': <String, Object>{},
        '/api/v1/runs/r-1': _run('r-1', 'running'),
      },
      at: '/runs',
    );
    await t.tap(find.text('Run now').first);
    await _frames(t);
    await t.tap(find.text('Run now').last);
    await _frames(t);
    expect(node.calls, contains('POST /api/v1/assignments/7/trigger'));
    // The old run of the same assignment is not mistaken for the new one.
    expect(find.text('Report path'), findsNothing);

    node.answers['/api/v1/runs'] = {
      'executionEnabled': true,
      'runs': [_run('r-1', 'running'), _run('r-old', 'delivered')],
    };
    node.event('run.started', {'report_uid': 'r-1', 'assignment_id': '7'});
    await t.pump(const Duration(seconds: 3));
    await _frames(t);
    expect(find.byType(NodeRunDetailScreen), findsNothing);
    expect(find.text('Agent is working'), findsOneWidget);
    expect(find.textContaining(RegExp(r'^(.+ · )?1:\d\d$')), findsOneWidget);

    node.answers['/api/v1/runs'] = {
      'executionEnabled': true,
      'runs': [_run('r-1', 'pending_approval'), _run('r-old', 'delivered')],
    };
    node.event('run.finished', {'report_uid': 'r-1'});
    await t.pump(const Duration(seconds: 2));
    await _frames(t);
    expect(find.text('Agent is working'), findsNothing);
    await t.tap(find.text('Go to approval'));
    await _frames(t);
    expect(find.text('approval r-1'), findsOneWidget);
  });

  testWidgets('a running report updates without the live stream', (t) async {
    final node = await _pump(
      t,
      {'/api/v1/runs/r-1': _run('r-1', 'running')},
      at: '/jobs/r-1',
      roles: const {NodeRole.operator},
    );
    expect(find.text('Agent is working'), findsOneWidget);
    node.answers['/api/v1/runs/r-1'] = _run('r-1', 'pending_approval');
    await t.pump(const Duration(seconds: 5));
    await _frames(t);
    expect(find.text('Waiting for the Officer’s decision.'), findsOneWidget);
    // Only an Officer may open the approval.
    expect(find.text('Go to approval'), findsNothing);
  });
}
