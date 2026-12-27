// Approval queue & report review (F-UI-13, F-DLV-01..03, NFR-U1, SCN-03, Fig 22):
// - Paginated Officer queue + live counter + SSE refresh
// - Report review: paginated Officer-only content, template coverage diff,
//   schema/egress/reportHash badges, digest trace, hashes
// - Approve / Reject / Reject & rerun via EIP-712 SignSummarySheet in <= 3 actions
// - Tamper & challenge-mismatch blocking, Officer-only enforcement, 360/768/1440px.
import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _agreementId =
    '0xab00000000000000000000000000000000000000000000000000000000000001';
const _officerWallet = '0x9999999999999999999999999999999999999999';
const _templateHash =
    '0x4e6c82865307f639fa83d3ca7f353cfb1a05ba4d64a7b2b195fd4cca99d5d502';

const _domain = {
  'name': 'EmbassyAgreements',
  'version': '1',
  'chainId': 10143,
  'verifyingContract': '0x2222222222222222222222222222222222222222',
};

const _reportApprovalFields = [
  ['agreementId', 'bytes32'],
  ['reportId', 'bytes32'],
  ['contentHash', 'bytes32'],
  ['deadline', 'uint256'],
];

const _reportDecisionFields = [
  ['agreementId', 'bytes32'],
  ['reportId', 'bytes32'],
  ['contentHash', 'bytes32'],
  ['decision', 'uint8'],
  ['reasonHash', 'bytes32'],
  ['deadline', 'uint256'],
];

Map<String, dynamic> _buildTypedData(
  String primary,
  List<List<String>> fields,
  Map<String, Object> message,
) {
  final raw = <String, dynamic>{
    'primaryType': primary,
    'domain': _domain,
    'types': {
      primary: [
        for (final f in fields) {'name': f[0], 'type': f[1]},
      ],
    },
    'message': message,
  };
  raw['digest'] = NodeTypedData.fromJson(raw)!.localDigest();
  return raw;
}

Map<String, dynamic> _approvalChallengeJson({
  required String reportId,
  required String contentHash,
  String decision = 'approve',
  bool rerun = false,
  String reason = '',
  String agreementId = _agreementId,
  int deadline = 1799000000,
}) {
  final rid32 = embassyReportId32(reportId);
  final cleanReason = normalizeApprovalReason(reason);
  final Map<String, dynamic> td;
  if (decision == 'approve') {
    td = _buildTypedData('ReportApproval', _reportApprovalFields, {
      'agreementId': agreementId,
      'reportId': rid32,
      'contentHash': contentHash,
      'deadline': '$deadline',
    });
  } else {
    td = _buildTypedData('ReportDecision', _reportDecisionFields, {
      'agreementId': agreementId,
      'reportId': rid32,
      'contentHash': contentHash,
      'decision': rerun ? '3' : '2',
      'reasonHash': embassyReasonHash(cleanReason),
      'deadline': '$deadline',
    });
  }
  return {
    'reportId': reportId,
    'needsSignature': true,
    'toSign': {
      'report_id': reportId,
      'agreement_id': agreementId,
      'onchain_report_id': rid32,
      'content_hash': contentHash,
      'decision': rerun ? 'reject_rerun' : decision,
      if (cleanReason.isNotEmpty) 'reason': cleanReason,
      'digest': td['digest'],
      'deadline': deadline,
      'typed_data': td,
    },
  };
}

const _jsonTemplatePayload = {
  'templateId': 'stock',
  'version': 2,
  'name': 'Weekly Stock',
  'format': 'json',
  'maxBytes': 4096,
  'templateHash':
      '4e6c82865307f639fa83d3ca7f353cfb1a05ba4d64a7b2b195fd4cca99d5d502',
  'schema': {
    'type': 'object',
    'required': ['sku', 'qty'],
    'properties': {
      'sku': {'type': 'string'},
      'qty': {'type': 'integer'},
      'warehouse': {'type': 'string'},
    },
  },
};

Map<String, Object?> _reportJson(
  String id, {
  String state = 'pending_approval',
  String format = 'json',
  String body = '{"sku":"BEV-12","qty":42,"extra_note":"ok"}',
  String? contentHashOverride,
  String templateHash = _templateHash,
  List<Map<String, Object?>> violations = const [],
  bool includeDetail = true,
}) {
  final hash =
      contentHashOverride ?? embassyReportContentHash(format, body) ?? '';
  return {
    'reportId': id,
    'assignmentId': 7,
    'agreementId': _agreementId,
    'state': state,
    'status': 'success',
    'provider': 'ollama',
    'model': 'qwen2.5:1.5b',
    'format': format,
    'templateHash': templateHash,
    'startedAt': '2026-12-01T06:00:00Z',
    'finishedAt': '2026-12-01T06:00:04Z',
    'toolCalls': 1,
    if (includeDetail) ...{
      'summary': body,
      'outputJson': body,
      'contentHash': hash,
      'traceDigest': '0x${'ee' * 32}',
      'promptHash': '0x${'dd' * 32}',
      'violations': violations,
      'toolCallLog': [
        {
          'name': 'get_stock_levels',
          'seq': 1,
          'args_bytes': 24,
          'result_bytes': 512,
          'args_sha256': '11' * 32,
          'result_sha256': '22' * 32,
          'ms': 140,
        },
      ],
    },
  };
}

class _FakeWallet implements NodeWallet {
  final List<String> signedPayloads = [];
  String? returnSig = '0xofficer_signed_sig';

  @override
  Future<String?> connect() async => _officerWallet;
  @override
  Future<String?> personalSign(String m) async => null;
  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    signedPayloads.add(json);
    return returnSig;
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

/// Opens the last folded "Technical details" section on screen.
Future<void> _openTechnical(WidgetTester t) async {
  final toggle = find.byWidgetPredicate(
    (w) => w is Tooltip && (w.message ?? '').contains('Technical details'),
  );
  await t.ensureVisible(toggle.last);
  await t.tap(toggle.last);
  await _frames(t);
}

Future<({List<http.Request> requests, _FakeWallet wallet, NodeSession session})>
    _pumpWidget(
  WidgetTester t,
  Widget child,
  Future<http.Response> Function(http.Request) handler, {
  Set<NodeRole> roles = const {NodeRole.officer},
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
    ..address = _officerWallet;
  final events = NodeEventStream(
    api: api,
    opener: sseOpener ?? (_, __) => const Stream.empty(),
  );
  addTearDown(events.stop);

  await t.pumpWidget(
    MaterialApp(
      locale: locale,
      theme: AppTheme.midnightTheme,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(
        body: NodeScope(session: session, events: events, child: child),
      ),
    ),
  );
  await t.pumpAndSettle();
  return (requests: requests, wallet: wallet, session: session);
}

void main() {
  // ── 1. Pure-Dart Hash, Coverage Diff, Pagination & Challenge Verification ───

  group('Pure-Dart approval verifiers, coverage diff & content pagination', () {
    test('embassyReportContentHash normalises JSON and CSV identically to Go',
        () {
      final h1 = embassyReportContentHash('json', '{"b":2, "a": 1}');
      final h2 = embassyReportContentHash('json', '{"a":1,"b":2}');
      expect(h1, isNotNull);
      expect(h1, h2);
      expect(h1, matches(RegExp(r'^0x[0-9a-f]{64}$')));
      expect(embassyReportContentHash('json', '{bad json'), isNull);

      final c1 =
          embassyReportContentHash('csv', '\uFEFFsku,qty\r\nA,1\r\n\r\n');
      final c2 = embassyReportContentHash('csv', 'sku,qty\nA,1');
      expect(c1, c2);
    });

    test('computeTemplateCoverage classifies covered, missing and extra fields',
        () {
      final jsonTpl = NodeTemplate.fromJson(
        Map<String, dynamic>.from(_jsonTemplatePayload),
      );
      final diff = computeTemplateCoverage(
        jsonTpl,
        '{"sku":"BEV-1","extra_col":99}',
      );
      expect(diff.parseFailed, isFalse);
      expect(diff.expectedCount, 3);
      expect(diff.coveredCount, 1);
      expect(diff.missingRequiredCount, 1); // qty
      expect(diff.extraCount, 1); // extra_col
      expect(
        diff.items.firstWhere((i) => i.name == 'sku').status,
        TemplateCoverageStatus.covered,
      );
      expect(
        diff.items.firstWhere((i) => i.name == 'qty').status,
        TemplateCoverageStatus.missingRequired,
      );
      expect(
        diff.items.firstWhere((i) => i.name == 'warehouse').status,
        TemplateCoverageStatus.missingOptional,
      );
      expect(
        diff.items.firstWhere((i) => i.name == 'extra_col').status,
        TemplateCoverageStatus.extra,
      );

      final csvTpl = NodeTemplate.fromJson({
        'templateId': 'sales',
        'version': 1,
        'name': 'Sales CSV',
        'format': 'csv',
        'maxBytes': 2048,
        'templateHash': '0x${'11' * 32}',
        'csv': {
          'delimiter': ';',
          'columns': [
            {'name': 'day', 'type': 'date', 'required': true},
            {'name': 'total', 'type': 'decimal', 'required': true},
          ],
        },
      });
      final csvDiff =
          computeTemplateCoverage(csvTpl, 'day;notes\n2026-12-01;x');
      expect(csvDiff.coveredCount, 1);
      expect(csvDiff.missingRequiredCount, 1); // total
      expect(csvDiff.extraCount, 1); // notes
    });

    test(
        'paginateReportContent slices large CSV while keeping header on every page',
        () {
      final buf = StringBuffer('sku,qty\n');
      for (var i = 1; i <= 55; i++) {
        buf.writeln('SKU-$i,$i');
      }
      final p1 = paginateReportContent(
        buf.toString().trimRight(),
        format: 'csv',
        pageSize: 20,
      );
      expect(p1.totalPages, 3);
      expect(p1.hasPrev, isFalse);
      expect(p1.hasNext, isTrue);
      expect(p1.text.split('\n').first, 'sku,qty');
      expect(p1.text, contains('SKU-1,1'));
      expect(p1.text, isNot(contains('SKU-21,21')));

      final p2 = paginateReportContent(
        buf.toString().trimRight(),
        format: 'csv',
        page: 2,
        pageSize: 20,
      );
      expect(p2.text.split('\n').first, 'sku,qty');
      expect(p2.text, contains('SKU-21,21'));
      expect(p2.hasPrev, isTrue);
      expect(p2.hasNext, isTrue);
    });

    test('verifyApprovalChallenge accepts valid payloads and blocks tampering',
        () {
      final report = NodeRun.fromJson(_reportJson('rep-01'));
      final okApprove = NodeApprovalSigningRequest.fromJson(
        _approvalChallengeJson(
          reportId: 'rep-01',
          contentHash: report.contentHash,
        )['toSign'] as Map<String, dynamic>,
      );
      expect(
        verifyApprovalChallenge(
          report: report,
          challenge: okApprove,
          decision: 'approve',
        ),
        isTrue,
      );

      // Wrong reportId in challenge must be rejected.
      final wrongReport = NodeApprovalSigningRequest.fromJson(
        _approvalChallengeJson(
          reportId: 'rep-OTHER',
          contentHash: report.contentHash,
        )['toSign'] as Map<String, dynamic>,
      );
      expect(
        verifyApprovalChallenge(
          report: report,
          challenge: wrongReport,
          decision: 'approve',
        ),
        isFalse,
      );

      // Reject & rerun checks decision code 3 + reasonHash.
      final okRerun = NodeApprovalSigningRequest.fromJson(
        _approvalChallengeJson(
          reportId: 'rep-01',
          contentHash: report.contentHash,
          decision: 'reject',
          rerun: true,
          reason: 'missing warehouse',
        )['toSign'] as Map<String, dynamic>,
      );
      expect(
        verifyApprovalChallenge(
          report: report,
          challenge: okRerun,
          decision: 'reject',
          rerun: true,
          reason: 'missing warehouse',
        ),
        isTrue,
      );
      expect(
        verifyApprovalChallenge(
          report: report,
          challenge: okRerun,
          decision: 'reject',
          rerun: true,
          reason: 'different reason',
        ),
        isFalse,
      );
    });

    test('RBAC route guard restricts /approvals strictly to Officer', () {
      NodeSession signed(Set<NodeRole> roles) {
        final s = NodeSession(
          api: NodeApi(baseUrl: 'https://node.test'),
          wallet: _FakeWallet(),
        )
          ..roles = roles
          ..address = _officerWallet;
        s.api.token = 'tok';
        return s;
      }

      expect(nodeRedirect(signed({NodeRole.officer}), '/approvals'), isNull);
      expect(
        nodeRedirect(signed({NodeRole.officer}), '/approvals/rep-1'),
        isNull,
      );
      expect(
        nodeRedirect(signed({NodeRole.operator}), '/approvals'),
        isNull,
      );
      expect(
        nodeRedirect(signed({NodeRole.operator}), '/approvals/rep-1'),
        '/dashboard',
      );
      expect(
        nodeRedirect(signed({NodeRole.owner}), '/approvals'),
        '/dashboard',
      );
      expect(
        nodeRedirect(signed({NodeRole.auditor}), '/approvals'),
        '/audit',
      );
    });
  });

  // ── 2. Widget & SCN-03 E2E UI Tests ───────────────────────────────────────

  group('NodeApprovalsScreen & NodeApprovalDetailScreen (F-UI-13, Fig 22)', () {
    testWidgets('history counts follow the selected status', (t) async {
      await _pumpWidget(
        t,
        const NodeApprovalsScreen(),
        (r) async => _j({'items': [], 'total': 2, 'page': 1, 'size': 20}),
      );
      for (final tab in ['Approved', 'Rejected']) {
        await t.tap(find.text(tab));
        await _frames(t);
        expect(find.text('$tab reports · 2'), findsOneWidget);
        expect(find.textContaining('waiting for approval'), findsNothing);
      }
    });
    testWidgets(
        'Adım 1: paginated queue lists pending items with counter & paging',
        (t) async {
      final res = await _pumpWidget(
        t,
        const NodeApprovalsScreen(pageSize: 2),
        (r) async {
          if (r.url.path == '/api/v1/approvals') {
            final page =
                int.tryParse(r.url.queryParameters['page'] ?? '1') ?? 1;
            if (page == 1) {
              return _j({
                'items': [
                  _reportJson('rep-001', includeDetail: false),
                  _reportJson('rep-002', includeDetail: false),
                ],
                'total': 3,
                'page': 1,
                'size': 2,
                'hasMore': true,
              });
            }
            return _j({
              'items': [_reportJson('rep-003', includeDetail: false)],
              'total': 3,
              'page': 2,
              'size': 2,
              'hasMore': false,
            });
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
      );

      expect(find.text('3 reports waiting for approval'), findsOneWidget);
      expect(find.text('Page 1 of 2 (3 total)'), findsOneWidget);
      expect(find.text('rep-001'), findsOneWidget);
      expect(find.text('rep-002'), findsOneWidget);
      expect(find.text('rep-003'), findsNothing);

      await t.tap(find.text('Next'));
      await _frames(t);
      expect(find.text('Page 2 of 2 (3 total)'), findsOneWidget);
      expect(find.text('rep-003'), findsOneWidget);
      expect(
        res.requests.last.url.queryParameters,
        {'page': '2', 'size': '2'},
      );
    });

    testWidgets(
        'Adım 2 / SCN-03: Officer approves a report in <= 3 actions via EIP-712',
        (t) async {
      t.view.physicalSize = const Size(1440, 1600);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final detail = _reportJson('rep-scn03');
      final contentHash = detail['contentHash'] as String;
      final wallet = _FakeWallet();
      final requests = <http.Request>[];

      final api = NodeApi(
        baseUrl: 'https://node.test',
        client: MockClient((r) async {
          requests.add(r);
          if (r.url.path == '/api/v1/approvals') {
            return _j({
              'items': [_reportJson('rep-scn03', includeDetail: false)],
              'total': 1,
              'page': 1,
              'size': 20,
              'hasMore': false,
            });
          }
          if (r.url.path == '/api/v1/approvals/rep-scn03') {
            return _j(detail);
          }
          if (r.url.path == '/api/v1/templates') {
            return _j({
              'templates': [_jsonTemplatePayload],
            });
          }
          if (r.url.path == '/api/v1/approvals/rep-scn03/decision') {
            final body = jsonDecode(r.body) as Map<String, dynamic>;
            if ((body['signature'] ?? '').toString().isEmpty) {
              return _j(
                _approvalChallengeJson(
                  reportId: 'rep-scn03',
                  contentHash: contentHash,
                ),
              );
            }
            return _j({
              'reportId': 'rep-scn03',
              'decision': 'approve',
              'report': _reportJson('rep-scn03', state: 'anchoring'),
            });
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        }),
      )..token = 'tok';

      final session = NodeSession(api: api, wallet: wallet)
        ..roles = const {NodeRole.officer}
        ..address = _officerWallet;
      final events = NodeEventStream(
        api: api,
        opener: (_, __) => const Stream.empty(),
      );
      addTearDown(events.stop);

      final router = buildNodeRouter(session);
      addTearDown(router.dispose);
      router.go('/approvals');

      await t.pumpWidget(
        MaterialApp.router(
          theme: AppTheme.midnightTheme,
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          routerConfig: router,
          builder: (context, child) => NodeScope(
            session: session,
            events: events,
            child: Scaffold(body: child!),
          ),
        ),
      );
      await t.pumpAndSettle();

      // Action 1: open report from queue
      expect(find.textContaining('rep-scn03'), findsOneWidget);
      await t.tap(find.textContaining('rep-scn03'));
      await t.pumpAndSettle();

      // Verification labels, content, coverage diff, reportHash & trace all visible
      expect(find.text('Schema valid'), findsOneWidget);
      expect(find.text('Egress clean'), findsOneWidget);
      expect(find.text('Report hash checked'), findsOneWidget);
      expect(find.textContaining('BEV-12'), findsOneWidget);
      expect(find.textContaining('Weekly Stock v2'), findsOneWidget);
      // Once in the report, once as a field the template does not name.
      expect(find.text('extra_note'), findsNWidgets(2));
      expect(find.text(contentHash), findsNothing);
      await _openTechnical(t);
      expect(find.text(contentHash), findsOneWidget);
      expect(find.text('get_stock_levels'), findsOneWidget);

      // Action 2: tap Approve → opens SignSummarySheet with local digest OK
      await t.ensureVisible(find.widgetWithText(PrimaryButton, 'Approve'));
      await t.tap(find.widgetWithText(PrimaryButton, 'Approve'));
      await _frames(t);
      expect(find.text('Digest matches the node'), findsOneWidget);
      expect(find.text('You are signing: Approve'), findsOneWidget);
      expect(find.text('ReportApproval'), findsNothing);
      await _openTechnical(t);
      expect(find.text('ReportApproval'), findsOneWidget);

      // Action 3: sign with wallet (<= 3 actions total!)
      await t.tap(find.widgetWithText(PrimaryButton, 'Sign with wallet'));
      await _frames(t);

      expect(wallet.signedPayloads, hasLength(1));
      final signedJson = jsonDecode(wallet.signedPayloads.single) as Map;
      expect(signedJson['primaryType'], 'ReportApproval');
      expect(find.textContaining('Approval signed'), findsOneWidget);
      expect(find.text('Writing to chain'), findsOneWidget);

      final submitBody = jsonDecode(requests.last.body) as Map;
      expect(submitBody['decision'], 'approve');
      expect(submitBody['signature'], '0xofficer_signed_sig');
      expect(submitBody['deadline'], 1799000000);
    });

    testWidgets(
        'Reject & rerun requires reason, signs ReportDecision(3), shows rerun link',
        (t) async {
      final detail = _reportJson('rep-rr');
      final contentHash = detail['contentHash'] as String;

      final res = await _pumpWidget(
        t,
        const NodeApprovalDetailScreen(id: 'rep-rr'),
        (r) async {
          if (r.url.path == '/api/v1/approvals/rep-rr') return _j(detail);
          if (r.url.path == '/api/v1/templates') return _j({'templates': []});
          if (r.url.path == '/api/v1/approvals/rep-rr/decision') {
            final body = jsonDecode(r.body) as Map<String, dynamic>;
            if ((body['signature'] ?? '').toString().isEmpty) {
              return _j(
                _approvalChallengeJson(
                  reportId: 'rep-rr',
                  contentHash: contentHash,
                  decision: 'reject',
                  rerun: true,
                  reason: '${body['reason'] ?? ''}',
                ),
              );
            }
            return _j({
              'reportId': 'rep-rr',
              'decision': 'reject_rerun',
              'report': _reportJson('rep-rr', state: 'rejected'),
              'rerun': _reportJson('rep-rr-2', state: 'running'),
            });
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
      );

      // Without reason, clicking Reject & rerun shows inline prompt & sends no POST
      expect(find.byType(TextField), findsNothing);
      await t.tap(find.text('Reject'));
      await t.pumpAndSettle();
      await t.tap(find.text('Reject & rerun'));
      await t.pumpAndSettle();
      expect(
        find.text(
          'Enter a short reason before rejecting or requesting a rerun.',
        ),
        findsOneWidget,
      );
      expect(res.wallet.signedPayloads, isEmpty);

      // Enter reason → sign ReportDecision(3) → rerun confirmation shown
      await t.enterText(find.byType(TextField), 'warehouse breakdown missing');
      await t.tap(find.text('Reject & rerun'));
      await _frames(t);
      await _openTechnical(t);
      expect(find.text('ReportDecision'), findsOneWidget);

      await t.tap(find.widgetWithText(PrimaryButton, 'Sign with wallet'));
      await _frames(t);

      expect(res.wallet.signedPayloads, hasLength(1));
      final lastBody = jsonDecode(res.requests.last.body) as Map;
      expect(lastBody['decision'], 'reject');
      expect(lastBody['rerun'], isTrue);
      expect(lastBody['reason'], 'warehouse breakdown missing');
      expect(find.textContaining('new run was queued'), findsOneWidget);
      expect(find.text('Open new run'), findsOneWidget);
    });

    testWidgets(
        'Tampered report hash blocks signing; non-Officer makes zero calls',
        (t) async {
      // 1. Tampered contentHash disables Approve / Reject buttons
      final tampered = _reportJson(
        'rep-bad',
        contentHashOverride: '0x${'00' * 32}',
      );
      await _pumpWidget(
        t,
        const NodeApprovalDetailScreen(id: 'rep-bad'),
        (r) async {
          if (r.url.path == '/api/v1/approvals/rep-bad') return _j(tampered);
          return _j({'templates': []});
        },
      );
      expect(find.text('Report hash mismatch'), findsOneWidget);
      expect(find.textContaining('Signing is blocked'), findsOneWidget);
      final approveBtn = t.widget<PrimaryButton>(
        find.widgetWithText(PrimaryButton, 'Approve'),
      );
      expect(approveBtn.onPressed, isNull);

      // 2. Non-Officer (Operator) sees Officer-only warning and makes ZERO requests
      final opRes = await _pumpWidget(
        t,
        const NodeApprovalDetailScreen(id: 'rep-secret'),
        (r) async => _j({'code': 'FORBIDDEN_ROUTE'}, 403),
        roles: const {NodeRole.operator},
      );
      expect(find.textContaining('Only an Officer'), findsOneWidget);
      expect(opRes.requests, isEmpty);
    });

    testWidgets('Large CSV report opens as a table that grows on request',
        (t) async {
      final csv = StringBuffer('sku,qty\n');
      for (var i = 1; i <= 50; i++) {
        csv.writeln('ITEM-$i,$i');
      }
      final body = csv.toString().trimRight();
      await _pumpWidget(
        t,
        const NodeApprovalDetailScreen(id: 'rep-csv', contentPageSize: 15),
        (r) async {
          if (r.url.path == '/api/v1/approvals/rep-csv') {
            return _j(_reportJson('rep-csv', format: 'csv', body: body));
          }
          return _j({'templates': []});
        },
      );

      expect(find.text('ITEM-15'), findsOneWidget);
      expect(find.text('ITEM-16'), findsNothing);
      await t.ensureVisible(find.text('Show more rows (15/50)'));
      await t.tap(find.text('Show more rows (15/50)'));
      await t.pumpAndSettle();
      expect(find.text('sku'), findsOneWidget);
      expect(find.text('ITEM-16'), findsOneWidget);
    });

    for (final spec in <(String, Size, Locale)>[
      ('360px TR', const Size(360, 820), const Locale('tr')),
      ('768px TR', const Size(768, 1024), const Locale('tr')),
      ('1440px EN', const Size(1440, 1000), const Locale('en')),
    ]) {
      testWidgets('Zero RenderFlex overflow on ${spec.$1} (Queue + Review)',
          (t) async {
        await _pumpWidget(
          t,
          const NodeApprovalsScreen(),
          (r) async => _j({
            'items': [_reportJson('rep-r1', includeDetail: false)],
            'total': 1,
            'page': 1,
            'size': 20,
            'hasMore': false,
          }),
          size: spec.$2,
          locale: spec.$3,
        );
        expect(t.takeException(), isNull);

        await _pumpWidget(
          t,
          const NodeApprovalDetailScreen(id: 'rep-r1'),
          (r) async {
            if (r.url.path == '/api/v1/approvals/rep-r1') {
              return _j(_reportJson('rep-r1'));
            }
            return _j({
              'templates': [_jsonTemplatePayload],
            });
          },
          size: spec.$2,
          locale: spec.$3,
        );
        expect(t.takeException(), isNull);
      });
    }
  });
}
