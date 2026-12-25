// Node Links & Jobs tests (F-UI-16, F-FED-12..15, K-14):
// - Pure-Dart JobDecision EIP-712 verifier, SSE matchers & RBAC route guards
// - Adım 1: Links list/propose/accept + Remote Jobs submit/result + SSE refresh
// - Adım 2: K-14 Officer EIP-712 signed approve & reject + Operator block
// - Responsive zero-overflow checks at 360px TR, 768px TR, and 1440px EN.
import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _selfWallet = '0x1111111111111111111111111111111111111111';
const _peerWallet = '0x2222222222222222222222222222222222222222';
const _officerWallet = '0x9999999999999999999999999999999999999999';
const _operatorWallet = '0x8888888888888888888888888888888888888888';

const _jobsDomain = {
  'name': 'AgentTaleEmbassy',
  'version': '1',
  'chainId': '10143',
  'verifyingContract': '0x4444444444444444444444444444444444444444',
};

const _jobDecisionFields = [
  {'name': 'recipient', 'type': 'address'},
  {'name': 'jobId', 'type': 'uint256'},
  {'name': 'approve', 'type': 'bool'},
  {'name': 'reasonCode', 'type': 'uint8'},
  {'name': 'reasonHash', 'type': 'bytes32'},
  {'name': 'deadline', 'type': 'uint256'},
];

Map<String, dynamic> _jobChallengeJson({
  required String jobId,
  required bool approve,
  int reasonCode = 0,
  String note = '',
  int deadline = 1799000000,
  String? digestOverride,
  bool? approveOverride,
  int? reasonCodeOverride,
}) {
  final effReason =
      approve ? 0 : (reasonCode > 0 ? reasonCode : defaultRejectReason);
  final msg = <String, Object>{
    'recipient': _selfWallet,
    'jobId': jobId,
    'approve': approveOverride ?? approve,
    'reasonCode': reasonCodeOverride ?? effReason,
    'reasonHash': embassyReasonHash(normalizeApprovalReason(note)),
    'deadline': deadline,
  };
  final rawTd = <String, dynamic>{
    'primaryType': 'JobDecision',
    'domain': _jobsDomain,
    'types': {'JobDecision': _jobDecisionFields},
    'message': msg,
  };
  final digest =
      digestOverride ?? NodeTypedData.fromJson(rawTd)!.localDigest()!;
  return {
    'digest': digest,
    'deadline': deadline,
    'typed_data': rawTd,
  };
}

Map<String, dynamic> _outboundActiveLink() => {
      'id': 1,
      'from': _selfWallet,
      'to': _peerWallet,
      'direction': 'out',
      'peer': _peerWallet,
      'peer_name': 'Warehouse B',
      'state': 'active',
      'pending': 'none',
      'version': 2,
      'agreed_tools': ['wms/stock_read'],
      'effective_tools': ['wms/stock_read'],
    };

Map<String, dynamic> _inboundProposedLink() => {
      'id': 2,
      'from': _peerWallet,
      'to': _selfWallet,
      'direction': 'in',
      'peer': _peerWallet,
      'peer_name': 'Warehouse B',
      'state': 'none',
      'pending': 'proposed',
      'offered_by': _peerWallet,
      'version': 0,
      'pending_tools': ['erp/sku_lookup'],
    };

Map<String, dynamic> _inboundWaitingJob({int id = 11}) => {
      'id': id,
      'direction': 'in',
      'job_id': '9001',
      'peer': _peerWallet,
      'peer_name': 'Warehouse B',
      'state': 'waiting_approval',
      'tool': 'erp/sku_lookup',
      'call': {
        'tool': 'erp/sku_lookup',
        'args': {'sku': 'BEV-12'},
      },
    };

Map<String, dynamic> _outboundCompletedJob({int id = 12}) => {
      'id': id,
      'direction': 'out',
      'job_id': '9002',
      'peer': _peerWallet,
      'peer_name': 'Warehouse B',
      'state': 'completed',
      'tool': 'wms/stock_read',
      'result': {
        'ok': true,
        'output': {'qty': 42},
      },
    };

class _FakeWallet implements NodeWallet {
  final signedPayloads = <String>[];

  @override
  Future<String?> connect() async => _officerWallet;
  @override
  Future<String?> personalSign(String message) async => '0xpersonal';
  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    signedPayloads.add(json);
    return '0xjob_officer_sig';
  }

  @override
  Future<int?> chainId() async => kMonadTestnetChainId;
  @override
  Future<void> switchToMonad() async {}
}

http.Response _j(Object o, [int status = 200]) =>
    http.Response(jsonEncode(o), status);

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 60));
  }
}

Future<({List<http.Request> requests, _FakeWallet wallet, NodeSession session})>
    _pumpLinksJobs(
  WidgetTester t,
  Future<http.Response> Function(http.Request) handler, {
  Widget? screen,
  bool withShell = false,
  Set<NodeRole> roles = const {NodeRole.operator},
  Size size = const Size(1440, 1400),
  Locale locale = const Locale('en'),
  Stream<List<int>> Function(Uri, Map<String, String>)? sseOpener,
}) async {
  t.view.physicalSize = size;
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);

  final requests = <http.Request>[];
  final wallet = _FakeWallet();
  final api = NodeApi(
    baseUrl: 'https://node.test',
    client: MockClient((r) {
      requests.add(r);
      return handler(r);
    }),
  )..token = 'tok';
  final session = NodeSession(api: api, wallet: wallet)
    ..roles = roles
    ..address =
        roles.contains(NodeRole.officer) ? _officerWallet : _operatorWallet;
  final events = NodeEventStream(
    api: api,
    opener: sseOpener ?? (_, __) => const Stream.empty(),
  );
  if (sseOpener != null) events.start();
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
          child: withShell
              ? NodeShell(
                  location: '/approvals',
                  child: screen ?? const NodeApprovalsScreen(initialTab: 1),
                )
              : screen ?? const NodeApprovalsScreen(initialTab: 1),
        ),
      ),
    ),
  );
  await _frames(t);
  return (requests: requests, wallet: wallet, session: session);
}

void main() {
  // ── 1. Pure-Dart Unit Tests ───────────────────────────────────────────────

  group('Pure-Dart JobDecision EIP-712 verifier, SSE matchers & RBAC', () {
    test(
        'verifyJobDecisionChallenge accepts valid approve/reject & blocks tamper',
        () {
      final job = EmbassyJob.fromJson(_inboundWaitingJob());

      final okApprove = NodeJobDecisionChallenge.fromJson(
        _jobChallengeJson(jobId: '9001', approve: true, note: 'looks good'),
      )!;
      expect(
        verifyJobDecisionChallenge(
          job: job,
          challenge: okApprove,
          approve: true,
          note: 'looks good',
          expectedRecipient: _selfWallet,
        ),
        isTrue,
      );

      final okReject = NodeJobDecisionChallenge.fromJson(
        _jobChallengeJson(
          jobId: '9001',
          approve: false,
          reasonCode: 3,
          note: 'out of policy',
        ),
      )!;
      expect(
        verifyJobDecisionChallenge(
          job: job,
          challenge: okReject,
          approve: false,
          reasonCode: 3,
          note: 'out of policy',
        ),
        isTrue,
      );

      final flippedApprove = NodeJobDecisionChallenge.fromJson(
        _jobChallengeJson(
          jobId: '9001',
          approve: true,
          approveOverride: false,
        ),
      )!;
      expect(
        verifyJobDecisionChallenge(
          job: job,
          challenge: flippedApprove,
          approve: true,
        ),
        isFalse,
      );

      final badDigest = NodeJobDecisionChallenge.fromJson(
        _jobChallengeJson(
          jobId: '9001',
          approve: true,
          digestOverride: '0x${'ee' * 32}',
        ),
      )!;
      expect(
        verifyJobDecisionChallenge(
          job: job,
          challenge: badDigest,
          approve: true,
        ),
        isFalse,
      );
    });

    test('SSE matchers & RBAC guards for /links-jobs, /links, /jobs', () {
      expect(
        isLinkEvent(const NodeEvent(id: '1', type: 'link.status')),
        isTrue,
      );
      expect(
        isJobEvent(const NodeEvent(id: '2', type: 'job.status')),
        isTrue,
      );
      expect(
        isLinkEvent(const NodeEvent(id: '3', type: 'job.status')),
        isFalse,
      );

      // Tools (catalogue + tool links) opens read-only to the Officer.
      expect(nodeRouteAllowed('/tools', const {NodeRole.officer}), isTrue);
      expect(nodeRouteAllowed('/tools', const {NodeRole.auditor}), isFalse);
      for (final path in ['/approvals', '/links-jobs', '/links']) {
        expect(nodeRouteAllowed(path, const {NodeRole.operator}), isTrue);
        expect(nodeRouteAllowed(path, const {NodeRole.officer}), isTrue);
        expect(nodeRouteAllowed(path, const {NodeRole.owner}), isFalse);
        expect(nodeRouteAllowed(path, const {NodeRole.auditor}), isFalse);
      }
      // Report approval details stay strictly Officer-only.
      expect(
        nodeRouteAllowed('/approvals/rep-1', const {NodeRole.officer}),
        isTrue,
      );
      expect(
        nodeRouteAllowed('/approvals/rep-1', const {NodeRole.operator}),
        isFalse,
      );
      // Policies is a dedicated Operator-only page.
      expect(nodeRouteAllowed('/policies', const {NodeRole.operator}), isTrue);
      expect(nodeRouteAllowed('/policies', const {NodeRole.officer}), isFalse);
      expect(nodeRouteAllowed('/policies', const {NodeRole.owner}), isFalse);
      expect(nodeRouteAllowed('/policies', const {NodeRole.auditor}), isFalse);
      // Jobs (local runs + sent remote jobs) is also open to the Auditor.
      for (final path in ['/jobs', '/runs', '/runs/report-1']) {
        expect(nodeRouteAllowed(path, const {NodeRole.auditor}), isTrue);
        expect(nodeRouteAllowed(path, const {NodeRole.owner}), isFalse);
      }
    });

    testWidgets('old link addresses open the Tools links tab', (t) async {
      for (final (from, to) in [
        ('/links', 'tools?tab=links'),
        ('/links-jobs', 'tools?tab=links'),
        ('/links-jobs?tab=links', 'tools?tab=links'),
        ('/links-jobs?tab=jobs', 'jobs?'),
        ('/links-jobs?tab=inbox', 'approvals?tab=jobs'),
        ('/links-jobs?tab=policies', 'policies?'),
        ('/policies', 'policies?'),
      ]) {
        final router = GoRouter(
          initialLocation: from,
          routes: nodeRoutes(
            screen: (d, s) => Text('${d.name}?${s.uri.query}'),
          ),
        );
        addTearDown(router.dispose);
        await t.pumpWidget(MaterialApp.router(routerConfig: router));
        await t.pumpAndSettle();
        expect(find.text(to), findsOneWidget, reason: from);
      }
    });

    testWidgets(
        'unified Approvals sidebar item hosts Report and Job approvals while Policies stays standalone',
        (t) async {
      t.view.physicalSize = const Size(1440, 900);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final api = NodeApi(
        baseUrl: 'https://node.test',
        client: MockClient((r) async => _j({})),
      )..token = 'tok';
      final session = NodeSession(api: api, wallet: _FakeWallet())
        ..roles = const {NodeRole.operator, NodeRole.officer}
        ..address = _selfWallet;
      final events = NodeEventStream(
        api: api,
        opener: (_, __) => const Stream.empty(),
      );
      final router = buildNodeRouter(session);
      addTearDown(() {
        router.dispose();
        events.dispose();
        session.dispose();
        api.close();
      });
      router.go('/dashboard');

      await t.pumpWidget(
        MaterialApp.router(
          theme: AppTheme.lightTheme,
          locale: const Locale('tr'),
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          routerConfig: router,
          builder: (context, child) => NodeScope(
            session: session,
            events: events,
            child: child!,
          ),
        ),
      );
      await _frames(t);

      // Job approvals no longer has a separate sidebar entry; it lives under Approvals.
      expect(find.widgetWithText(ShellControl, 'İş onayları'), findsNothing);
      final navTile = find.widgetWithText(ShellControl, 'Onaylar');
      expect(navTile, findsOneWidget);
      await t.tap(navTile);
      await _frames(t);

      expect(
        router.routeInformationProvider.value.uri.toString(),
        '/approvals',
      );
      expect(find.byType(NodeApprovalsScreen), findsOneWidget);
      expect(t.widget<ShellControl>(navTile).selected, isTrue);
      expect(
        t
            .widget<ShellControl>(find.widgetWithText(ShellControl, 'Araçlar'))
            .selected,
        isFalse,
      );

      // Switching to the Job approvals tab inside Approvals updates the URL & mounts the inbox.
      await t.tap(find.text('İş onayları'));
      await _frames(t);
      expect(
        router.routeInformationProvider.value.uri.toString(),
        '/approvals?tab=jobs',
      );
      expect(find.byType(NodeJobApprovalsView), findsOneWidget);
      expect(t.widget<ShellControl>(navTile).selected, isTrue);

      final policiesTile = find.widgetWithText(ShellControl, 'Politikalar');
      expect(policiesTile, findsOneWidget);
      await t.tap(policiesTile);
      await _frames(t);
      expect(
        router.routeInformationProvider.value.uri.toString(),
        '/policies',
      );
      expect(find.byType(NodePoliciesScreen), findsOneWidget);
      expect(t.widget<ShellControl>(policiesTile).selected, isTrue);
      expect(t.widget<ShellControl>(navTile).selected, isFalse);

      // Clicking the top-left Embassy logo/brand returns to Overview (/dashboard).
      await t.tap(find.byType(BrandWordmark));
      await _frames(t);
      expect(
        router.routeInformationProvider.value.uri.toString(),
        '/dashboard',
      );
      expect(find.byType(NodeDashboardScreen), findsOneWidget);
      expect(
        t
            .widget<ShellControl>(
              find.widgetWithText(ShellControl, 'Genel bakış'),
            )
            .selected,
        isTrue,
      );
    });

    testWidgets('Officer sees tool links and the catalogue read-only',
        (t) async {
      final res = await _pumpLinksJobs(
        t,
        (r) async {
          if (r.url.path == '/api/v1/links') {
            return _j({
              'self': _selfWallet,
              'links': [_outboundActiveLink(), _inboundProposedLink()],
            });
          }
          if (r.url.path == '/api/v1/mcp/tools') {
            return _j({
              'tools': [
                {
                  'id': 't1',
                  'name': 'stock_read',
                  'service': 'wms',
                  'method': 'GET',
                  'path': '/stock',
                  'data_class': 'internal',
                  'agent_enabled': true,
                },
              ],
            });
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
        roles: const {NodeRole.officer},
        screen: const NodeToolsScreen(initialTab: 1),
      );
      expect(find.textContaining('Warehouse B'), findsWidgets);
      expect(find.widgetWithText(PrimaryButton, 'Accept'), findsNothing);
      expect(find.text('Propose link'), findsNothing);

      await t.tap(find.text('Catalogue'));
      await _frames(t);
      expect(find.text('stock_read'), findsOneWidget);
      expect(find.text('Test'), findsNothing);
      expect(find.text('Import OpenAPI'), findsNothing);
      expect(find.text('Preview import'), findsNothing);
      expect(
        res.requests.where((r) => r.method != 'GET'),
        isEmpty,
      );
    });

    testWidgets(
        'auditor cannot access partner data from an agreements deep link',
        (t) async {
      final app = await _pumpLinksJobs(
        t,
        (_) async => _j({'items': []}),
        roles: {NodeRole.auditor},
        size: const Size(390, 844),
        screen: const NodeAgreementsScreen(initialTab: 1),
      );
      expect(find.text('Partners'), findsNothing);
      expect(find.text('Templates'), findsOneWidget);
      expect(
        app.requests.map((r) => r.url.path),
        unorderedEquals(['/api/v1/agreements', '/api/v1/templates']),
      );
    });

    testWidgets(
        'desktop sidebar omits Partners for an auditor but keeps Templates',
        (t) async {
      await _pumpLinksJobs(
        t,
        (_) async => _j({'items': []}),
        roles: {NodeRole.auditor},
        screen: const NodeShell(
          location: '/agreements',
          partnersSelected: true,
          child: NodeAgreementsScreen(initialTab: 1),
        ),
      );
      expect(find.widgetWithText(ShellControl, 'Partners'), findsNothing);
      expect(find.widgetWithText(ShellControl, 'Templates'), findsOneWidget);
    });

    testWidgets('filters keep keyboard focus and spoken labels at 200% text',
        (t) async {
      final handle = t.ensureSemantics();
      try {
        final query = TextEditingController();
        addTearDown(query.dispose);
        t.view.physicalSize = const Size(360, 800);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);
        await t.pumpWidget(
          MaterialApp(
            theme: AppTheme.lightTheme,
            home: Scaffold(
              body: MediaQuery(
                data: const MediaQueryData(
                  size: Size(360, 800),
                  textScaler: TextScaler.linear(2),
                ),
                child: NodeDesign(
                  child: NodeFilterBar(
                    search: NodeSearchField(
                      controller: query,
                      semanticLabel: 'Search',
                    ),
                    selects: [
                      NodeFilterSelect(
                        label: 'Class',
                        value: '',
                        options: const {'a': 'A'},
                        allLabel: 'All',
                        onChanged: (_) {},
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        );
        final fieldContext = t.element(find.byType(EditableText));
        final theme = Theme.of(fieldContext);
        final line = theme.inputDecorationTheme.enabledBorder!.borderSide.color;
        final background = theme.scaffoldBackgroundColor;
        expect(
          (background.computeLuminance() + .05) /
              (line.computeLuminance() + .05),
          greaterThanOrEqualTo(3),
        );
        await t.sendKeyEvent(LogicalKeyboardKey.tab);
        await t.pump();
        expect(
          t.widget<EditableText>(find.byType(EditableText)).focusNode.hasFocus,
          isTrue,
        );
        expect(
          t.getSemantics(find.byType(EditableText)).label,
          contains('Search'),
        );
        expect(find.bySemanticsLabel('Class: All'), findsOneWidget);
        await t.sendKeyEvent(LogicalKeyboardKey.tab);
        await t.pump();
        await t.sendKeyEvent(LogicalKeyboardKey.enter);
        await t.pumpAndSettle();
        expect(find.text('A'), findsOneWidget);
      } finally {
        handle.dispose();
      }
    });

    testWidgets('search and select fields share one height, also at 360px',
        (t) async {
      for (final width in [1200.0, 360.0]) {
        t.view.physicalSize = Size(width, 800);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);
        final errors = <FlutterErrorDetails>[];
        final prev = FlutterError.onError;
        FlutterError.onError = errors.add;
        final search = TextEditingController();
        addTearDown(search.dispose);
        await t.pumpWidget(
          MaterialApp(
            theme: AppTheme.midnightTheme,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(
              body: Padding(
                padding: const EdgeInsets.all(16),
                child: NodeFilterBar(
                  search: NodeSearchField(
                    controller: search,
                    semanticLabel: 'Search',
                    hint: 'Name or path',
                  ),
                  selects: [
                    for (final label in ['Service', 'Class'])
                      NodeFilterSelect(
                        label: label,
                        value: '',
                        options: const {'a': 'A'},
                        allLabel: 'All',
                        onChanged: (_) {},
                      ),
                  ],
                ),
              ),
            ),
          ),
        );
        await t.pump();
        FlutterError.onError = prev;
        final heights = {
          for (final e in find.byType(NodeFieldFrame).evaluate())
            t.getSize(find.byWidget(e.widget)).height,
        };
        expect(find.byType(NodeFieldFrame), findsNWidgets(3));
        expect(
          heights,
          {AppBreakpoints.isMobile(width) ? 48.0 : kNodeFieldHeight},
          reason: 'width $width',
        );
        final searchFrame = t.getRect(
          find.descendant(
            of: find.byType(NodeSearchField),
            matching: find.byType(NodeFieldFrame),
          ),
        );
        final searchIcon = t.getRect(
          find.descendant(
            of: find.byType(NodeSearchField),
            matching: find.byType(LineIcon),
          ),
        );
        final searchEditable = t.getRect(find.byType(EditableText));
        final searchHint = t.getRect(find.text('Name or path'));
        expect(
          searchEditable.center.dy,
          closeTo(searchFrame.center.dy, 1),
          reason: 'editable centered at width $width',
        );
        expect(
          searchHint.center.dy,
          closeTo(searchFrame.center.dy, 1),
          reason: 'hint centered at width $width',
        );
        expect(
          searchHint.center.dy,
          closeTo(searchIcon.center.dy, 1),
          reason: 'hint aligned with search icon at width $width',
        );
        expect(errors, isEmpty, reason: 'width $width: $errors');
      }
    });
  });

  // ── 2. Widget & E2E Flow Tests ────────────────────────────────────────────

  group('NodeLinksJobsScreen (F-UI-16, K-14)', () {
    testWidgets(
        'pending totals are shared, capped and independent from report approvals',
        (t) async {
      final sse = StreamController<List<int>>();
      addTearDown(sse.close);
      var count = 125;
      final result = await _pumpLinksJobs(
        t,
        (r) async {
          if (r.url.path == '/api/v1/jobs/approvals/pending') {
            if (r.url.queryParameters['summary'] == 'true') {
              return _j({'pending_count': count});
            }
            final more = r.url.queryParameters['before'] == '11';
            return _j({
              'pending_count': count,
              'jobs': [if (count > 0) _inboundWaitingJob(id: more ? 9 : 11)],
              'next_before': more || count == 0 ? 0 : 11,
            });
          }
          return _j({'links': []});
        },
        withShell: true,
        roles: const {NodeRole.officer},
        sseOpener: (_, __) => sse.stream,
      );
      expect(find.text('99+'), findsNWidgets(2));
      expect(
        result.requests.where((r) => r.url.path == '/api/v1/jobs'),
        isEmpty,
      );
      await t.tap(find.text('Load more'));
      await _frames(t);
      expect(find.text('erp/sku_lookup'), findsNWidgets(2));
      expect(find.text('99+'), findsNWidgets(2));
      count = 0;
      sse.add(
        utf8.encode('event: job.status\ndata: {"type":"job.status"}\n\n'),
      );
      await t.pump(const Duration(seconds: 2));
      await _frames(t);
      expect(find.text('99+'), findsNothing);
      expect(result.session.pendingJobCount.value, 0);
      expect(find.text('erp/sku_lookup'), findsNothing);
      result.session.signOut();
      expect(result.session.pendingJobCount.value, isNull);
    });

    testWidgets('legacy mixed pages never advertise a partial total',
        (t) async {
      final result = await _pumpLinksJobs(
        t,
        (r) async {
          if (r.url.path == '/api/v1/jobs/approvals/pending') {
            return _j({'code': 'FORBIDDEN_ROUTE'}, 403);
          }
          if (r.url.path == '/api/v1/jobs') {
            return r.url.queryParameters.containsKey('before')
                ? _j({
                    'jobs': [_inboundWaitingJob()],
                  })
                : _j({
                    'jobs': [
                      _outboundCompletedJob(),
                      _inboundWaitingJob()..['workflow_id'] = 'node-reject',
                    ],
                    'next_before': 12,
                  });
          }
          return _j({'links': []});
        },
      );
      expect(find.text('erp/sku_lookup'), findsNothing);
      await t.tap(find.text('Load more'));
      await _frames(t);
      expect(find.text('erp/sku_lookup'), findsOneWidget);
      expect(result.session.pendingJobCount.value, isNull);
      expect(result.requests.last.url.queryParameters['direction'], 'in');
    });

    testWidgets('Runs page remote jobs load details on demand, page and cancel',
        (t) async {
      final open = {..._outboundCompletedJob(id: 10), 'state': 'open'}
        ..remove('result');
      var cancelled = false;
      final app = await _pumpLinksJobs(
        t,
        (r) async {
          switch (r.url.path) {
            case '/api/v1/links':
              return _j({'links': []});
            case '/api/v1/jobs':
              if (r.url.queryParameters['before'] == '12') {
                return _j({
                  'jobs': [open],
                });
              }
              return _j({
                'jobs': [_outboundCompletedJob()..remove('result')],
                'next_before': 12,
              });
            case '/api/v1/jobs/12':
              return _j({'job': _outboundCompletedJob()});
            case '/api/v1/jobs/10':
              return _j({'job': open});
            case '/api/v1/jobs/10/cancel':
              cancelled = true;
              return _j({'status': 'open'});
            default:
              return _j({}, 404);
          }
        },
        screen: const NodeRunsScreen(openSendForm: true),
      );
      expect(app.requests.where((r) => r.url.path.endsWith('/12')), isEmpty);
      await t.tap(find.text('job-9002'));
      await _frames(t);
      final output = find.byTooltip('Expand · Job output');
      await t.ensureVisible(output);
      await t.tap(output);
      await _frames(t);
      expect(find.textContaining('42'), findsWidgets);
      await t.ensureVisible(find.text('Load more'));
      await t.tap(find.text('Load more'));
      await _frames(t);
      await t.tap(find.text('job-9002').last);
      await _frames(t);
      await t.tap(find.text('Cancel job'));
      await _frames(t);
      await t.tap(find.text('Cancel job').last);
      await _frames(t);
      expect(cancelled, isTrue);
    });

    testWidgets('a policy read failure can be retried without writing',
        (t) async {
      var reads = 0;
      final app = await _pumpLinksJobs(
        t,
        (r) async {
          if (r.url.path != '/api/v1/policies') return _j({'jobs': []});
          if (++reads == 1) return _j({'code': 'UNAVAILABLE'}, 503);
          return _j({'policies': []});
        },
        screen: const NodePoliciesScreen(),
      );
      await t.tap(find.text('Retry'));
      await _frames(t);
      expect(reads, 2);
      expect(find.text('Retry'), findsNothing);
      expect(app.requests.every((r) => r.method == 'GET'), isTrue);
    });

    testWidgets('Only Operator can save a deny rule and auto is absent',
        (t) async {
      final app = await _pumpLinksJobs(
        t,
        (r) async {
          if (r.url.path == '/api/v1/policies') {
            if (r.method == 'PUT') return _j({'policy': jsonDecode(r.body)});
            return _j({
              'policies': [
                {'id': 1, 'peer': '*', 'tool': 'tools/echo', 'mode': 'deny'},
              ],
            });
          }
          return _j({'links': [], 'jobs': []});
        },
        screen: const NodePoliciesScreen(),
      );
      expect(find.text('Run automatically'), findsNothing);
      final peerRect = t.getRect(find.byType(EmbassyField).at(0));
      final toolRect = t.getRect(find.byType(EmbassyField).at(1));
      final modeRect = t.getRect(find.byType(EmbassyDropdown<String>));
      expect(peerRect.width, lessThanOrEqualTo(220));
      expect(peerRect.width, closeTo(toolRect.width, 0.5));
      expect(toolRect.width, closeTo(modeRect.width, 0.5));
      expect(peerRect.center.dy, closeTo(toolRect.center.dy, 2));
      expect(peerRect.center.dy, closeTo(modeRect.center.dy, 2));
      final headerRefresh = find.descendant(
        of: find.byType(ModulePageHeader),
        matching: find.widgetWithText(TextLinkButton, 'Refresh'),
      );
      expect(headerRefresh, findsOneWidget);
      expect(
        t.widget<TextLinkButton>(headerRefresh).icon,
        LineIconGlyph.refresh,
      );
      final getsBefore = app.requests
          .where((r) => r.method == 'GET' && r.url.path == '/api/v1/policies')
          .length;
      await t.tap(headerRefresh);
      await _frames(t);
      expect(
        app.requests
            .where((r) => r.method == 'GET' && r.url.path == '/api/v1/policies')
            .length,
        getsBefore + 1,
      );
      await t.tap(find.text('tools/echo'));
      await _frames(t);
      await t.tap(find.text('Save rule'));
      await _frames(t);
      expect(find.text('Rule saved.'), findsOneWidget);
      final req = app.requests.singleWhere((r) => r.method == 'PUT');
      expect(
        jsonDecode(req.body),
        {'peer': '*', 'tool': 'tools/echo', 'mode': 'deny'},
      );
    });

    testWidgets('Adım 1: Operator lists, accepts & proposes tool links + SSE',
        (t) async {
      final sse = StreamController<List<int>>();
      addTearDown(sse.close);
      var linkLoads = 0;

      final res = await _pumpLinksJobs(
        t,
        (r) async {
          if (r.url.path == '/api/v1/links' && r.method == 'GET') {
            linkLoads++;
            return _j({
              'self': _selfWallet,
              'links': [_outboundActiveLink(), _inboundProposedLink()],
            });
          }
          if (r.url.path == '/api/v1/links/$_peerWallet/decision' &&
              r.method == 'POST') {
            return _j({
              'link': {'op': 'accept', 'peer': _peerWallet, 'pending': false},
            });
          }
          if (r.url.path == '/api/v1/links' && r.method == 'POST') {
            return _j({
              'link': {'op': 'propose', 'peer': _peerWallet, 'pending': true},
            });
          }
          if (r.url.path == '/api/v1/jobs') return _j({'jobs': []});
          return _j({'code': 'NOT_FOUND'}, 404);
        },
        sseOpener: (_, __) => sse.stream,
        screen: const NodeToolsScreen(initialTab: 1),
      );

      expect(find.textContaining('Warehouse B'), findsWidgets);
      expect(find.text('wms/stock_read'), findsOneWidget);
      expect(find.text('erp/sku_lookup'), findsOneWidget);

      // Refresh sits in the page header next to Propose a link with refresh icon.
      final headerRefresh = find.descendant(
        of: find.byType(ModulePageHeader),
        matching: find.widgetWithText(TextLinkButton, 'Refresh'),
      );
      expect(headerRefresh, findsOneWidget);
      expect(
        t.widget<TextLinkButton>(headerRefresh).icon,
        LineIconGlyph.refresh,
      );
      final linksCtaRect = t.getRect(
        find.descendant(
          of: find.byType(ModulePageHeader),
          matching: find.byType(PrimaryButton),
        ),
      );
      final linksRefreshRect = t.getRect(headerRefresh);
      final loadsBeforeRefresh = linkLoads;
      await t.tap(headerRefresh);
      await _frames(t);
      expect(linkLoads, loadsBeforeRefresh + 1);

      // Switching to Catalogue keeps the primary CTA the exact same size and
      // keeps Refresh at the same horizontal position.
      await t.tap(find.text('Catalogue'));
      await _frames(t);
      final catalogCtaRect = t.getRect(
        find.descendant(
          of: find.byType(ModulePageHeader),
          matching: find.byType(PrimaryButton),
        ),
      );
      final catalogRefreshRect = t.getRect(headerRefresh);
      expect(catalogCtaRect.width, closeTo(linksCtaRect.width, 0.5));
      expect(catalogCtaRect.height, closeTo(linksCtaRect.height, 0.5));
      expect(catalogRefreshRect.left, closeTo(linksRefreshRect.left, 0.5));
      await t.tap(find.text('Links'));
      await _frames(t);

      // Removing a link is a quiet action behind a confirmation.
      expect(find.widgetWithText(TextLinkButton, 'Revoke'), findsOneWidget);
      expect(find.widgetWithText(DestructiveButton, 'Revoke'), findsNothing);

      // The propose form opens from the page's button.
      expect(
        find.widgetWithText(PrimaryButton, 'Propose link'),
        findsNothing,
      );
      await t.tap(find.widgetWithText(PrimaryButton, 'Propose a link'));
      await _frames(t);
      expect(
        find.widgetWithText(PrimaryButton, 'Propose link'),
        findsOneWidget,
      );
      final peerRect = t.getRect(find.byType(EmbassyField));
      final scopeRect = t.getRect(find.byType(EmbassyScopeField));
      expect(peerRect.width, lessThanOrEqualTo(520));
      expect(scopeRect.width, lessThanOrEqualTo(720));
      await t.tap(find.text('Close'));
      await _frames(t);

      // Accept incoming link proposal (opens NodeLinkScopeDialog with prefilled tools)
      await t.tap(find.widgetWithText(PrimaryButton, 'Accept'));
      await _frames(t);
      await t.tap(find.widgetWithText(PrimaryButton, 'Accept').last);
      await _frames(t);

      final acceptReq = res.requests.firstWhere(
        (r) => r.url.path == '/api/v1/links/$_peerWallet/decision',
      );
      expect((jsonDecode(acceptReq.body) as Map)['decision'], 'accept');

      // Live SSE link.status triggers refresh
      final before = linkLoads;
      sse.add(
        utf8.encode(
          'event: link.status\ndata: {"type":"link.status","refs":{"peer":"$_peerWallet"}}\n\n',
        ),
      );
      await t.pump(const Duration(seconds: 2));
      await _frames(t);
      expect(linkLoads, greaterThan(before));
    });

    testWidgets(
        'Empty links table: the propose form opens and closes on demand',
        (t) async {
      await _pumpLinksJobs(
        t,
        (r) async {
          if (r.url.path == '/api/v1/links') {
            return _j({'self': _selfWallet, 'links': []});
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
        screen: const NodeToolsScreen(initialTab: 1),
      );

      expect(
        find.widgetWithText(PrimaryButton, 'Propose link'),
        findsNothing,
      );
      await t.tap(find.widgetWithText(PrimaryButton, 'Propose a link'));
      await _frames(t);
      expect(
        find.widgetWithText(PrimaryButton, 'Propose link'),
        findsOneWidget,
      );
      expect(find.text('No links yet.'), findsOneWidget);
      await t.tap(find.text('Close'));
      await _frames(t);
      expect(
        find.widgetWithText(PrimaryButton, 'Propose link'),
        findsNothing,
      );
    });

    testWidgets(
        'Adım 1: Operator dispatches a remote job from Runs and inspects output',
        (t) async {
      final res = await _pumpLinksJobs(
        t,
        (r) async {
          if (r.url.path == '/api/v1/links') {
            return _j({
              'self': _selfWallet,
              'links': [_outboundActiveLink()],
            });
          }
          if (r.url.path == '/api/v1/jobs' && r.method == 'GET') {
            return _j({
              'jobs': [_outboundCompletedJob()],
            });
          }
          if (r.url.path == '/api/v1/jobs' && r.method == 'POST') {
            return _j({'jobId': '9003', 'status': 'submitted'});
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
        screen: const NodeRunsScreen(openSendForm: true),
      );

      // Submit a remote job with JSON args
      await t.enterText(find.byType(TextField), '{"warehouse":"IST"}');
      await t.tap(find.widgetWithText(PrimaryButton, 'Send job'));
      await _frames(t);

      final createReq = res.requests.firstWhere(
        (r) => r.method == 'POST' && r.url.path == '/api/v1/jobs',
      );
      final body = jsonDecode(createReq.body) as Map;
      expect(body['peer'], _peerWallet);
      expect(body['tool'], 'wms/stock_read');
      expect((body['args'] as Map)['warehouse'], 'IST');

      // Expand completed job to inspect result output
      await t.ensureVisible(find.text('wms/stock_read').last);
      await t.tap(find.text('wms/stock_read').last);
      await _frames(t);
      expect(find.textContaining('"qty": 42'), findsNothing);
      final showOutput = find.byTooltip('Expand · Job output');
      await t.ensureVisible(showOutput);
      await t.tap(showOutput);
      await _frames(t);
      expect(find.textContaining('"qty": 42'), findsOneWidget);
    });

    testWidgets(
        'Adım 2 (K-14): Officer approves & rejects inbound jobs via EIP-712; Operator blocked',
        (t) async {
      var decided = false;
      final res = await _pumpLinksJobs(
        t,
        (r) async {
          if (r.url.path == '/api/v1/links') {
            return _j({'self': _selfWallet, 'links': []});
          }
          if (r.url.path == '/api/v1/jobs/approvals/pending' &&
              r.method == 'GET') {
            return _j({
              'pending_count': decided ? 0 : 1,
              'jobs': decided ? [] : [_inboundWaitingJob()],
            });
          }
          if (r.url.path == '/api/v1/jobs/11/decision' && r.method == 'POST') {
            final body = jsonDecode(r.body) as Map<String, dynamic>;
            if ((body['signature'] ?? '').toString().isEmpty) {
              return _j(
                _jobChallengeJson(
                  jobId: '9001',
                  approve: body['approve'] == true,
                  reasonCode: (body['reason_code'] as num?)?.toInt() ?? 0,
                  note: '${body['note'] ?? ''}',
                ),
              );
            }
            decided = true;
            return _j({'jobId': '11', 'status': 'accepted'});
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
        roles: const {NodeRole.officer},
      );

      expect(find.text('erp/sku_lookup'), findsOneWidget);
      expect(find.textContaining('BEV-12'), findsOneWidget);

      // Tap Approve → enter Officer note → confirm → SignSummarySheet (JobDecision) → Sign
      await t.tap(find.widgetWithText(PrimaryButton, 'Approve'));
      await _frames(t);
      await t.enterText(find.byType(TextField), 'verified sku lookup');
      await t.tap(find.widgetWithText(PrimaryButton, 'Approve').last);
      await _frames(t);

      expect(find.text('Digest matches the node'), findsOneWidget);
      expect(find.textContaining('You are signing: '), findsOneWidget);

      await t.tap(find.widgetWithText(PrimaryButton, 'Sign with wallet'));
      await _frames(t);

      expect(res.session.pendingJobCount.value, 0);
      expect(res.wallet.signedPayloads, hasLength(1));
      final signed = jsonDecode(res.wallet.signedPayloads.single) as Map;
      expect(signed['primaryType'], 'JobDecision');
      final decisionSubmit = jsonDecode(
        res.requests
            .lastWhere((r) => r.url.path == '/api/v1/jobs/11/decision')
            .body,
      ) as Map;
      expect(decisionSubmit['approve'], isTrue);
      expect(decisionSubmit['signature'], '0xjob_officer_sig');
      expect(decisionSubmit['deadline'], 1799000000);
      expect(
        find.textContaining('Signed job decision recorded'),
        findsOneWidget,
      );

      // Operator-only session sees K-14 guard and zero Approve/Reject buttons
      await _pumpLinksJobs(
        t,
        (r) async {
          if (r.url.path == '/api/v1/links') return _j({'links': []});
          if (r.url.path == '/api/v1/jobs') {
            return _j({
              'jobs': [_inboundWaitingJob()],
            });
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
      );
      expect(find.textContaining('Only an Officer can approve'), findsWidgets);
      expect(find.widgetWithText(PrimaryButton, 'Approve'), findsNothing);
    });

    for (final cfg in [
      (
        label: '360px TR',
        size: const Size(360, 820),
        locale: const Locale('tr'),
      ),
      (
        label: '768px TR',
        size: const Size(768, 900),
        locale: const Locale('tr'),
      ),
      (
        label: '1440px EN',
        size: const Size(1440, 960),
        locale: const Locale('en'),
      ),
    ]) {
      testWidgets('Zero RenderFlex overflow on ${cfg.label} (Links & Jobs)',
          (t) async {
        final errors = <FlutterErrorDetails>[];
        final prev = FlutterError.onError;
        FlutterError.onError = errors.add;
        addTearDown(() => FlutterError.onError = prev);

        await _pumpLinksJobs(
          t,
          (r) async {
            if (r.url.path == '/api/v1/links') {
              return _j({
                'self': _selfWallet,
                'links': [_outboundActiveLink(), _inboundProposedLink()],
              });
            }
            if (r.url.path == '/api/v1/jobs') {
              return _j({
                'jobs': [_outboundCompletedJob(), _inboundWaitingJob()],
              });
            }
            return _j({'code': 'NOT_FOUND'}, 404);
          },
          roles: const {NodeRole.operator, NodeRole.officer},
          size: cfg.size,
          locale: cfg.locale,
          screen: const NodeToolsScreen(initialTab: 1),
        );

        await _pumpLinksJobs(
          t,
          (r) async {
            if (r.url.path == '/api/v1/links') return _j({'links': []});
            if (r.url.path == '/api/v1/jobs') {
              return _j({
                'jobs': [_inboundWaitingJob()],
              });
            }
            return _j({'code': 'NOT_FOUND'}, 404);
          },
          roles: const {NodeRole.officer},
          size: cfg.size,
          locale: cfg.locale,
        );

        await _pumpLinksJobs(
          t,
          (r) async {
            if (r.url.path == '/api/v1/policies') {
              return _j({
                'policies': [
                  {'id': 1, 'peer': '*', 'tool': 'tools/echo', 'mode': 'deny'},
                ],
              });
            }
            return _j({'code': 'NOT_FOUND'}, 404);
          },
          screen: const NodePoliciesScreen(),
          size: cfg.size,
          locale: cfg.locale,
        );

        expect(errors, isEmpty, reason: 'Errors on ${cfg.label}: $errors');
      });
    }
  });
}
