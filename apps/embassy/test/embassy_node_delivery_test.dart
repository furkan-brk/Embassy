// Outbox & Inbound Reports tests (F-UI-14, F-DLV-06..09, F-EXE-10, UC-15,
// UC-25):
// - Pure-Dart normalization, ManualDispute EIP-712 verifier, download helper
//   and RBAC route checks
// - Adım 1: Outbox status, attempts, next retry, and Operator retry for dead
// - Adım 2: Inbound verification badges, verified download, local Lore toggle
//   ("data stays on this node"), local Lore search, and signed ManualDispute
// - Responsive zero-overflow checks at 360px TR, 768px TR, and 1440px EN.
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/common/node_detail_row.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/common/node_list_card.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/delivery/node_delivery_path.dart';
import 'package:agent_tale_embassy_ui/view/widget/node/delivery/node_outbox_detail.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _officerWallet = '0x9999999999999999999999999999999999999999';
const _operatorWallet = '0x8888888888888888888888888888888888888888';
const _providerWallet = '0x2222222222222222222222222222222222222222';
const _agreementId =
    '0xab00000000000000000000000000000000000000000000000000000000000001';
const _reportIdOk =
    '0xcd00000000000000000000000000000000000000000000000000000000000001';
const _reportIdBad =
    '0xcd00000000000000000000000000000000000000000000000000000000000002';
const _hashOk =
    '0x4444444444444444444444444444444444444444444444444444444444444444';

const _domain = {
  'name': 'EmbassyAgreements',
  'version': '1',
  'chainId': '10143',
  'verifyingContract': '0x3333333333333333333333333333333333333333',
};

const _manualDisputeFields = [
  {'name': 'agreementId', 'type': 'bytes32'},
  {'name': 'reportId', 'type': 'bytes32'},
  {'name': 'reasonHash', 'type': 'bytes32'},
  {'name': 'deadline', 'type': 'uint256'},
];

Map<String, dynamic> _disputeChallengeJson({
  required String agreementId,
  required String reportId,
  required String reason,
  int deadline = 1799000000,
  String? digestOverride,
  String? reasonHashOverride,
}) {
  final msg = <String, Object>{
    'agreementId': agreementId,
    'reportId': reportId,
    'reasonHash': reasonHashOverride ??
        embassyReasonHash(normalizeApprovalReason(reason)),
    'deadline': '$deadline',
  };
  final rawTd = <String, dynamic>{
    'primaryType': 'ManualDispute',
    'domain': _domain,
    'types': {'ManualDispute': _manualDisputeFields},
    'message': msg,
  };
  final digest =
      digestOverride ?? NodeTypedData.fromJson(rawTd)!.localDigest()!;
  return {
    'needsSignature': true,
    'digest': digest,
    'deadline': deadline,
    'typedData': rawTd,
  };
}

Map<String, dynamic> _inboundJson({
  String reportId = _reportIdOk,
  String status = 'verified',
  bool schemaOk = true,
  String loreStatus = '',
  String receiptTx = '0xreceipt1111111111111111111111111111111111',
  String disputeTx = '',
  String manualDisputeTx = '',
  List<Map<String, dynamic>> violations = const [],
}) =>
    {
      'reportId': reportId,
      'agreementId': _agreementId,
      'sender': _providerWallet,
      'status': status,
      'receivedHash': _hashOk,
      'recomputedHash': _hashOk,
      'anchoredHash': _hashOk,
      'schemaOk': schemaOk,
      'violations': violations,
      'format': 'json',
      'receiptTx': receiptTx,
      'disputeTx': disputeTx,
      if (manualDisputeTx.isNotEmpty) 'manualDisputeTx': manualDisputeTx,
      'loreStatus': loreStatus,
      'receivedAt': 1796000000000,
    };

Map<String, dynamic> _agreementJson({required bool loreEnabled}) => {
      'agreement_id': _agreementId,
      'local_role': 'requester',
      'counterparty_wallet': _providerWallet,
      'requester_wallet': _officerWallet,
      'provider_wallet': _providerWallet,
      'status': 'active',
      'chain_status': 'Active',
      'lore_enabled': loreEnabled,
    };

/// Writing the PDF takes real time.
Future<void> _savePdf(WidgetTester t, Finder button, List<Object> saved) async {
  await t.ensureVisible(button);
  await t.pump();
  await t.runAsync(() async {
    await t.tap(button);
    for (var i = 0; i < 100 && saved.isEmpty; i++) {
      await Future<void>.delayed(const Duration(milliseconds: 50));
    }
  });
  await _frames(t);
}

class _FakeWallet implements NodeWallet {
  final signedPayloads = <String>[];

  @override
  Future<String?> connect() async => _officerWallet;

  @override
  Future<String?> personalSign(String message) async => '0xpersonal';

  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    signedPayloads.add(json);
    return '0xdispute_officer_sig';
  }

  @override
  Future<int?> chainId() async => kMonadTestnetChainId;

  @override
  Future<void> switchToMonad() async {}
}

http.Response _j(Object o, [int status = 200]) =>
    http.Response(jsonEncode(o), status);

/// The panel's own fonts: the test font is far wider and wraps every label.
Future<void> _loadPanelFonts() async {
  for (final name in ['Hanken', 'HankenExt', 'JetBrains']) {
    final bytes = await File(
      '../packages/agent_tale_embassy_ui/assets/fonts/$name.ttf',
    ).readAsBytes();
    await (FontLoader('packages/agent_tale_embassy_ui/$name')
          ..addFont(Future.value(ByteData.view(bytes.buffer))))
        .load();
  }
}

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 60));
  }
}

Future<({List<http.Request> requests, _FakeWallet wallet, NodeSession session})>
    _pumpWidget(
  WidgetTester t,
  Widget child,
  Future<http.Response> Function(http.Request) handler, {
  Set<NodeRole> roles = const {NodeRole.officer},
  Size size = const Size(1440, 1400),
  Locale locale = const Locale('en'),
  ThemeData? theme,
  bool panelFonts = false,
}) async {
  if (panelFonts) await t.runAsync(_loadPanelFonts);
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
    opener: (_, __) => const Stream.empty(),
  );
  addTearDown(events.stop);

  await t.pumpWidget(
    MaterialApp(
      locale: locale,
      theme: theme ?? AppTheme.midnightTheme,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(
        body: NodeScope(
          session: session,
          events: events,
          child: panelFonts ? NodeDesign(child: child) : child,
        ),
      ),
    ),
  );
  await _frames(t);
  return (requests: requests, wallet: wallet, session: session);
}

void main() {
  // ── 1. Pure-Dart Unit Tests ───────────────────────────────────────────────

  group('Pure-Dart delivery models, ManualDispute verifier & RBAC', () {
    test('Outbox normalization & zero-time handling', () {
      expect(normalizeOutboxStatus('approved'), 'pending');
      expect(normalizeOutboxStatus('inflight'), 'delivering');
      expect(normalizeOutboxStatus('acked'), 'delivered');
      expect(normalizeOutboxStatus('dead'), 'dead');

      final env = NodeOutboxEnvelope.fromJson({
        'envelopeId': 'env-1',
        'status': 'approved',
        'attempts': 2,
        'nextAttemptAt': '0001-01-01T00:00:00Z',
      });
      expect(env.isPending, isTrue);
      expect(env.attempts, 2);
      expect(env.maxAttempts, 12);
      expect(env.nextAttemptAt, isNull);

      final envNext = NodeOutboxEnvelope.fromJson({
        'envelopeId': 'env-2',
        'status': 'dead',
        'attempts': 12,
        'nextAttemptAt': '2026-12-13T10:30:00Z',
        'lastError': 'peer unreachable',
      });
      expect(envNext.isDead, isTrue);
      expect(envNext.nextAttemptAt?.year, 2026);
      expect(envNext.lastError, 'peer unreachable');
    });

    test('Outbox delivery state takes precedence over the run outcome', () {
      for (final state in ['approved', 'delivering', 'delivered', 'dead']) {
        final envelope = NodeOutboxEnvelope.fromJson({
          'status': 'success',
          'state': state,
        });
        expect(envelope.status, state == 'approved' ? 'pending' : state);
      }
      expect(
        NodeOutboxEnvelope.fromJson({'state': ' ', 'status': 'acked'})
            .isDelivered,
        isTrue,
      );
    });

    test('Inbound eligibility & download formatting', () {
      final ok =
          NodeInboundReport.fromJson(_inboundJson(loreStatus: 'indexed'));
      expect(ok.isVerified, isTrue);
      expect(ok.hashesMatch, isTrue);
      expect(ok.inLore, isTrue);
      expect(ok.canDownload, isTrue);
      expect(ok.canToggleLore, isTrue);
      expect(ok.canManualDispute, isFalse);

      final bad = NodeInboundReport.fromJson(
        _inboundJson(
          reportId: _reportIdBad,
          status: 'verified_with_violations',
          schemaOk: false,
        ),
      );
      expect(bad.canDownload, isFalse);
      expect(bad.canToggleLore, isFalse);
      expect(bad.canManualDispute, isTrue);

      final dl = NodeInboundDownload.fromJson({
        'reportId': _reportIdOk,
        'format': 'json',
        'content': {'sku': 'BEV-12', 'qty': 42},
      });
      expect(dl.mimeType, 'application/json;charset=utf-8');
      expect(dl.suggestedFilename, 'embassy-report-cd00000000000000.json');
      expect(dl.formattedText, contains('"sku": "BEV-12"'));
    });

    test('verifyManualDisputeChallenge accepts valid and blocks tampering', () {
      final rep = NodeInboundReport.fromJson(
        _inboundJson(
          reportId: _reportIdBad,
          status: 'verified_with_violations',
          schemaOk: false,
        ),
      );
      const reason = 'quantity field broke schema';
      final valid = NodeDisputeChallenge.fromJson(
        _disputeChallengeJson(
          agreementId: _agreementId,
          reportId: _reportIdBad,
          reason: reason,
        ),
      )!;
      expect(
        verifyManualDisputeChallenge(
          report: rep,
          challenge: valid,
          reason: reason,
        ),
        isTrue,
      );

      final tamperedReason = NodeDisputeChallenge.fromJson(
        _disputeChallengeJson(
          agreementId: _agreementId,
          reportId: _reportIdBad,
          reason: reason,
          reasonHashOverride: embassyReasonHash('different reason'),
        ),
      )!;
      expect(
        verifyManualDisputeChallenge(
          report: rep,
          challenge: tamperedReason,
          reason: reason,
        ),
        isFalse,
      );

      final tamperedDigest = NodeDisputeChallenge.fromJson(
        _disputeChallengeJson(
          agreementId: _agreementId,
          reportId: _reportIdBad,
          reason: reason,
          digestOverride: '0x${'ff' * 32}',
        ),
      )!;
      expect(
        verifyManualDisputeChallenge(
          report: rep,
          challenge: tamperedDigest,
          reason: reason,
        ),
        isFalse,
      );
    });

    test('RBAC allows /delivery, /outbox, /inbound for Operator & Officer only',
        () {
      for (final path in ['/delivery', '/outbox', '/inbound', '/inbound/r1']) {
        expect(nodeRouteAllowed(path, const {NodeRole.operator}), isTrue);
        expect(nodeRouteAllowed(path, const {NodeRole.officer}), isTrue);
        expect(nodeRouteAllowed(path, const {NodeRole.owner}), isFalse);
        expect(nodeRouteAllowed(path, const {NodeRole.auditor}), isFalse);
      }
    });
  });

  // ── 2. Widget & E2E Flow Tests ────────────────────────────────────────────

  group('NodeDeliveryScreen & NodeInboundDetailScreen (F-UI-14)', () {
    testWidgets(
        'Inbox opens latest first, ignores stale previews and keeps selection on refresh',
        (t) async {
      final slow = Completer<http.Response>();
      final large = _inboundJson(reportId: _reportIdBad)
        ..['receivedAt'] = 1896000000000;
      final result =
          await _pumpWidget(t, const NodeDeliveryScreen(), (r) async {
        final path = r.url.path;
        if (path.endsWith('/outbox')) return _j({'envelopes': []});
        if (path.endsWith('/inbound')) {
          return _j({
            'reports': [_inboundJson(), large],
          });
        }
        if (path.endsWith('/$_reportIdBad/preview')) return slow.future;
        if (path.endsWith('/$_reportIdOk/preview')) {
          return _j({
            'reportId': _reportIdOk,
            'format': 'json',
            'content': {'visible': true},
          });
        }
        if (path.endsWith('/$_reportIdBad')) return _j(large);
        if (path.endsWith('/$_reportIdOk')) return _j(_inboundJson());
        return _j(_agreementJson(loreEnabled: true));
      });
      expect(
        t
            .widget<NodeInboundDetailScreen>(
              find.byType(NodeInboundDetailScreen),
            )
            .id,
        _reportIdBad,
      );
      expect(
        result.requests.where((q) => q.url.path.endsWith('/preview')),
        hasLength(1),
      );
      await t.tap(find.byKey(const ValueKey(_reportIdOk)));
      await _frames(t);
      slow.complete(
        _j({
          'reportId': _reportIdBad,
          'format': 'json',
          'content': {'stale': true},
        }),
      );
      await _frames(t);
      await t.tap(find.text('Refresh'));
      await _frames(t);
      expect(
        t.widget<NodeReportView>(find.byType(NodeReportView)).content,
        contains('visible'),
      );
      expect(
        result.requests.where((q) => q.url.path.endsWith('/preview')),
        hasLength(2),
      );
      expect(
        result.requests.any((q) => q.url.path.endsWith('/download')),
        isFalse,
      );
      await t.enterText(
        find.byKey(const ValueKey('delivery-query-1')),
        'missing',
      );
      await _frames(t);
      expect(find.byType(NodeInboundDetailScreen), findsNothing);
      expect(find.byType(NodeDeliveryRow), findsNothing);
    });

    testWidgets('Empty inbox keeps four metrics and tabs level with outbox',
        (t) async {
      await _pumpWidget(
        t,
        const NodeDeliveryScreen(),
        (r) async => r.url.path.endsWith('/inbound')
            ? _j({'reports': []})
            : _j({
                'envelopes': [
                  {
                    'envelopeId': 'peer:7',
                    'status': 'delivered',
                    'peerWallet': _providerWallet,
                  }
                ],
              }),
        size: const Size(2560, 1300),
      );
      final before = t.getTopLeft(find.byType(AppTabs));
      expect(
        t.getSize(find.byType(NodeMetrics)).width,
        lessThanOrEqualTo(AppSizing.pageMaxWide),
      );
      expect(
        t.getTopLeft(find.byType(NodeMetrics)).dx,
        closeTo(t.getTopLeft(find.byType(ModulePageHeader)).dx, 0.5),
      );
      expect(
        t.widget<NodeMetrics>(find.byType(NodeMetrics)).values.values,
        [0, 0, 0, 0],
      );
      await t.tap(find.text('Outbox'));
      await _frames(t);
      expect(t.getTopLeft(find.byType(AppTabs)), before);
      expect(
        t.widget<NodeMetrics>(find.byType(NodeMetrics)).values.values,
        [1, 0, 0, 0],
      );
      expect(find.byType(NodeOutboxDetail), findsOneWidget);
    });

    testWidgets(
      'Desktop split detail pane fits without vertical scroll and equal check rows',
      (t) async {
        final pending = _inboundJson(
          status: 'disputed',
          receiptTx: '',
          disputeTx: '0xdispute1111111111111111111111111111111111',
        )
          ..remove('receivedAt')
          ..remove('schemaOk');
        await _pumpWidget(
          t,
          const NodeDeliveryScreen(),
          (r) async {
            if (r.url.path.endsWith('/inbound')) {
              return _j({
                'reports': [pending],
              });
            }
            if (r.url.path.endsWith('/inbound/$_reportIdOk')) {
              return _j(pending);
            }
            if (r.url.path.endsWith('/agreements/$_agreementId')) {
              return _j(_agreementJson(loreEnabled: true));
            }
            return _j({'envelopes': []});
          },
          size: const Size(1440, 960),
          locale: const Locale('tr'),
          panelFonts: true,
        );
        final readerScroll =
            find.byKey(const ValueKey('reader-1-$_reportIdOk'));
        expect(readerScroll, findsOneWidget);
        final scrollable = find.descendant(
          of: readerScroll,
          matching: find.byType(Scrollable),
        );
        expect(
          t.state<ScrollableState>(scrollable.first).position.maxScrollExtent,
          0.0,
          reason: 'Delivery detail pane should fit cleanly without scroll',
        );
        final c0 = t.getRect(find.byKey(const ValueKey('delivery-step-0')));
        final c1 = t.getRect(find.byKey(const ValueKey('delivery-step-1')));
        final c2 = t.getRect(find.byKey(const ValueKey('delivery-step-2')));
        expect(c0.height, closeTo(c1.height, 0.5));
        expect(c1.height, closeTo(c2.height, 0.5));
        expect(c0.left, c1.left);
        expect(c1.left, c2.left);
        expect(c0.right, c1.right);
        expect(c1.top, greaterThanOrEqualTo(c0.bottom));
        expect(c2.top, greaterThanOrEqualTo(c1.bottom));
        // Something is still open, so the checks come before the report.
        expect(c2.bottom, lessThan(t.getTopLeft(find.text('Rapor')).dy));
        expect(find.text('Teknik ayrıntılar'), findsOneWidget);
      },
    );

    testWidgets('Mobile inbox and outbox start at the same height', (t) async {
      await _pumpWidget(
        t,
        const NodeDeliveryScreen(),
        (r) async => r.url.path.endsWith('/inbound')
            ? _j({
                'reports': [_inboundJson()],
              })
            : _j({
                'envelopes': [
                  {
                    'envelopeId': 'peer:7',
                    'peerWallet': _providerWallet,
                    'status': 'delivered',
                  },
                ],
              }),
        size: const Size(375, 812),
        locale: const Locale('tr'),
      );
      final first = t.getTopLeft(find.byType(NodeDeliveryRow));
      expect(find.byType(NodeInboundDetailScreen), findsNothing);
      await t.tap(find.text('Giden'));
      await _frames(t);
      expect(t.getTopLeft(find.byType(NodeDeliveryRow)), first);
    });

    testWidgets('Mobile opens an envelope then returns to the same query',
        (t) async {
      await _pumpWidget(
        t,
        const NodeDeliveryScreen(initialTab: 0),
        (r) async => r.url.path.endsWith('/inbound')
            ? _j({'reports': []})
            : _j({
                'envelopes': [
                  for (var i = 1; i <= 16; i++)
                    {
                      'envelopeId': 'peer:$i',
                      'status': 'delivered',
                      'peerWallet': _providerWallet,
                    },
                ],
              }),
        size: const Size(375, 812),
      );
      await t.enterText(find.byType(TextField), 'peer:16');
      await _frames(t);
      expect(find.byType(NodeOutboxDetail), findsNothing);
      await t.tap(find.text('Peer message #16'));
      await _frames(t);
      expect(find.byType(NodeOutboxDetail), findsOneWidget);
      await t.tap(find.text('Back to outbox'));
      await _frames(t);
      expect(find.byType(NodeOutboxDetail), findsNothing);
      expect(find.text('peer:16'), findsOneWidget);
      expect(find.byType(NodeDeliveryRow), findsOneWidget);
    });

    testWidgets('Outbox distinguishes an outage from a fresh empty queue',
        (t) async {
      var available = false;
      await _pumpWidget(
        t,
        const NodeDeliveryScreen(initialTab: 0),
        (r) async {
          if (r.url.path == '/api/v1/inbound') return _j({'reports': []});
          expect(r.url.path, '/api/v1/outbox');
          if (!available) return _j({'code': 'SERVICE_UNAVAILABLE'}, 503);
          return _j({'envelopes': [], 'total': 0});
        },
        locale: const Locale('tr'),
        roles: const {NodeRole.operator},
      );
      final empty = find.text('Giden kuyruğunda teslimat zarfı yok.');
      final error = find.textContaining('503');
      expect(error, findsOneWidget);
      expect(empty, findsNothing);

      available = true;
      await t.tap(find.widgetWithText(SecondaryButton, 'Yenile'));
      await _frames(t);
      expect(error, findsNothing);
      expect(empty, findsOneWidget);
    });

    testWidgets(
        'Adım 1: Outbox displays attempts/next retry and Operator retries dead',
        (t) async {
      var retried = false;
      final res = await _pumpWidget(
        t,
        const NodeDeliveryScreen(initialTab: 0),
        (r) async {
          if (r.url.path == '/api/v1/outbox') {
            return _j({
              'envelopes': [
                {
                  'envelopeId': 'env-dead-01',
                  'agreementId': _agreementId,
                  'status': 'success',
                  'state': retried ? 'approved' : 'dead',
                  'attempts': retried ? 0 : 12,
                  'nextAttemptAt': retried ? null : '2026-12-13T08:00:00Z',
                  'lastError': retried ? '' : 'peer dial timeout',
                },
                {
                  'envelopeId': 'env-ok-02',
                  'agreementId': _agreementId,
                  'status': 'success',
                  'state': 'delivered',
                  'attempts': 1,
                },
              ],
            });
          }
          if (r.url.path == '/api/v1/outbox/env-dead-01/retry' &&
              r.method == 'POST') {
            retried = true;
            return _j({'envelopeId': 'env-dead-01', 'status': 'approved'});
          }
          if (r.url.path == '/api/v1/inbound') return _j({'reports': []});
          return _j({'code': 'NOT_FOUND'}, 404);
        },
        roles: const {NodeRole.operator},
      );

      expect(find.text('1 dead envelope needs operator retry'), findsOneWidget);
      expect(find.textContaining('Attempts 12/12'), findsOneWidget);
      await t.tap(find.text('Report env-dead-01').first);
      await _frames(t);
      expect(find.text('peer dial timeout'), findsOneWidget);
      expect(find.widgetWithText(PrimaryButton, 'Retry'), findsOneWidget);

      await t.tap(find.widgetWithText(PrimaryButton, 'Retry'));
      await _frames(t);

      expect(find.text('Envelope re-queued for delivery.'), findsOneWidget);
      expect(
        res.requests.any(
          (r) =>
              r.method == 'POST' &&
              r.url.path == '/api/v1/outbox/env-dead-01/retry',
        ),
        isTrue,
      );
      expect(find.text('peer dial timeout'), findsNothing);
      expect(find.textContaining('Attempts 0/12'), findsOneWidget);
    });

    group('Sent items', () {
      Map<String, dynamic> sent({String state = 'delivered', int tries = 1}) =>
          {
            'envelopeId': 'rep-1',
            'reportId': 'rep-1',
            'agreementId': _agreementId,
            'status': 'success',
            'state': state,
            'attempts': tries,
            'format': 'json',
            'finishedAt': '2026-12-26T14:54:00Z',
          };
      Map<String, dynamic> run() => {
            'reportId': 'rep-1',
            'state': 'delivered',
            'agreementId': _agreementId,
            'format': 'json',
            'contentHash': _hashOk,
            'anchorTx': '0xanchor11111111111111111111111111111111111',
          };
      const body =
          '{"ozet":"54 birim","satirlar":[{"sku":"BEV-12","depo":"TUZLA-01"}]}';
      Future<http.Response> Function(http.Request) node(
        List<Map<String, dynamic>> envelopes, {
        http.Response Function()? approval,
      }) =>
          (r) async => switch (r.url.path) {
                '/api/v1/inbound' => _j({'reports': []}),
                '/api/v1/outbox' => _j({'envelopes': envelopes}),
                '/api/v1/runs/rep-1' => _j(run()),
                '/api/v1/approvals/rep-1' =>
                  approval?.call() ?? _j({...run(), 'summary': body}),
                _ => _j({'code': 'NOT_FOUND'}, 404),
              };

      for (final size in const [Size(375, 812), Size(1440, 1000)]) {
        testWidgets(
            'Officer reads a sent report like a received one at '
            '${size.width}', (t) async {
          final saved = <String>[];
          final pdf = <(String, List<int>, String)>[];
          final envelope = NodeOutboxEnvelope.fromJson(sent());
          await _pumpWidget(
            t,
            SingleChildScrollView(
              child: NodeOutboxDetail(
                item: DeliveryItem.sent(envelope),
                canRetry: false,
                retrying: false,
                onRetry: () {},
                onSaveFile: (name, text, _) => saved.addAll([name, text]),
                onSavePdf: (name, bytes, mime) => pdf.add((name, bytes, mime)),
              ),
            ),
            node([sent()]),
            size: size,
            locale: const Locale('tr'),
            panelFonts: true,
          );
          expect(find.byType(NodeReportTable), findsOneWidget);
          expect(find.text('54 birim'), findsOneWidget);
          expect(find.text('Özet zincire yazıldı'), findsOneWidget);
          double top(String text) => t.getTopLeft(find.text(text)).dy;
          expect(top('Rapor'), lessThan(top('Teslimat')));
          expect(top('Teslimat'), lessThan(top('Bilgiler')));
          // One card holds the named parts.
          expect(
            find.descendant(
              of: find.byType(NodeCardFrame),
              matching: find.byType(NodeCardSection),
            ),
            findsNWidgets(3),
          );
          final reader = t.widget<DeliveryReader>(find.byType(DeliveryReader));
          expect(
            reader.facts.map((f) => f.label),
            ['Anlaşma', 'Biçim', 'Deneme'],
          );
          await t.tap(find.text('Raporu indir'));
          await _frames(t);
          expect(saved.first, 'embassy-report-rep-1.json');
          expect(jsonDecode(saved.last), jsonDecode(body));
          await _savePdf(t, find.text('PDF indir'), pdf);
          expect(pdf.single.$1, endsWith('.pdf'));
          expect(utf8.decode(pdf.single.$2.take(5).toList()), '%PDF-');
          expect(pdf.single.$3, 'application/pdf');
          expect(t.takeException(), isNull);
        });
      }

      testWidgets('Operator gets the chain record without the content',
          (t) async {
        final res = await _pumpWidget(
          t,
          const NodeDeliveryScreen(initialTab: 0),
          node([sent()]),
          roles: const {NodeRole.operator},
        );
        expect(
          find.text('Only an Officer can see the report content.'),
          findsOneWidget,
        );
        expect(find.text('Download report'), findsNothing);
        expect(find.text('Hash written on chain'), findsOneWidget);
        expect(
          res.requests.any((r) => r.url.path.contains('/approvals/')),
          isFalse,
        );
        // A first try that arrived says its format, not its attempts.
        final row = find.byType(NodeDeliveryRow);
        expect(
          find.descendant(of: row, matching: find.text('JSON')),
          findsOneWidget,
        );
        expect(find.textContaining('Attempts 1/12'), findsNothing);
      });

      testWidgets('A report that cannot be read offers another try', (t) async {
        var up = false;
        await _pumpWidget(
          t,
          const NodeDeliveryScreen(initialTab: 0),
          node(
            [sent(tries: 3)],
            approval: () => up
                ? _j({...run(), 'summary': body})
                : _j({'code': 'SERVICE_UNAVAILABLE'}, 503),
          ),
        );
        expect(find.textContaining('Attempts 3/12'), findsOneWidget);
        expect(find.byType(EmbassyErrorNote), findsOneWidget);
        expect(find.byType(AppSpinner), findsNothing);
        up = true;
        t.widget<EmbassyErrorNote>(find.byType(EmbassyErrorNote)).onRetry!();
        await _frames(t);
        expect(find.byType(EmbassyErrorNote), findsNothing);
        expect(find.byType(NodeReportTable), findsOneWidget);
      });

      testWidgets('An undelivered report puts its steps first', (t) async {
        await _pumpWidget(
          t,
          const NodeDeliveryScreen(initialTab: 0),
          node([sent(state: 'dead', tries: 12)]),
          roles: const {NodeRole.officer, NodeRole.operator},
        );
        expect(find.byType(NodeReportTable), findsOneWidget);
        expect(
          t.getTopLeft(find.widgetWithText(PrimaryButton, 'Retry')).dy,
          lessThan(t.getTopLeft(find.text('Report')).dy),
        );
      });

      testWidgets('Peer messages say what they are', (t) async {
        const titles = {
          'agreement.terms': 'Anlaşma önerisi',
          'agreement.change_request': 'Değişiklik isteği',
          'agreement.terms_mismatch': 'Koşul uyuşmazlığı',
          'pair.request': 'Eşleşme isteği',
          'pair.accept': 'Eşleşme kabulü',
          'pair.reject': 'Eşleşme reddi',
          'pair.revoke': 'Eşleşme iptali',
          // An older node sends no kind, a newer one may send an unknown kind.
          '': 'Eş iletisi #8',
          'future.kind': 'Eş iletisi #9',
        };
        final res = await _pumpWidget(
          t,
          const NodeDeliveryScreen(initialTab: 0),
          node([
            for (final (i, kind) in titles.keys.indexed)
              {
                'envelopeId': 'peer:${i + 1}',
                'peerWallet': _providerWallet,
                'status': 'delivered',
                'attempts': 1,
                if (kind.isNotEmpty) 'kind': kind,
                if (kind.startsWith('agreement.')) 'agreementId': _agreementId,
              },
          ]),
          locale: const Locale('tr'),
        );
        for (final title in titles.values) {
          expect(
            find.descendant(
              of: find.byType(NodeDeliveryRow),
              matching: find.text(title),
            ),
            findsOneWidget,
          );
        }
        await t.tap(find.text('Anlaşma önerisi').first);
        await _frames(t);
        final reader = t.widget<DeliveryReader>(find.byType(DeliveryReader));
        expect(reader.report, isNull);
        expect(reader.facts.map((f) => f.label), ['Anlaşma', 'Deneme']);
        // There is no report behind a message to ask for.
        expect(
          res.requests.any(
            (r) =>
                r.url.path.contains('/approvals/') ||
                r.url.path.contains('/runs/'),
          ),
          isFalse,
        );
      });
    });

    testWidgets('Requester retries a peer message from the dead filter',
        (t) async {
      var retries = 0;
      await _pumpWidget(
        t,
        const NodeDeliveryScreen(initialTab: 0, initialStatus: 'dead'),
        (r) async {
          if (r.url.path == '/api/v1/inbound') return _j({'reports': []});
          if (r.method == 'POST') {
            expect(
              r.url.pathSegments,
              ['api', 'v1', 'outbox', 'peer:42', 'retry'],
            );
            retries++;
            return _j({'envelopeId': 'peer:42', 'status': 'pending'});
          }
          return _j({
            'envelopes': [
              {
                'envelopeId': 'peer:42',
                'peerWallet': _operatorWallet,
                'status': retries == 0 ? 'dead' : 'pending',
              },
              {
                'envelopeId': 'rep-ok',
                'status': 'success',
                'state': 'delivered',
              },
            ],
          });
        },
        roles: const {NodeRole.operator},
      );
      expect(find.text('Peer message #42'), findsNWidgets(2));
      expect(find.text('rep-ok'), findsNothing);
      await t.tap(find.widgetWithText(PrimaryButton, 'Retry'));
      await _frames(t);
      expect(retries, 1);
      expect(find.text('Peer message #42'), findsNothing);
    });

    testWidgets('Officer sees read-only notice on dead Outbox envelope',
        (t) async {
      await _pumpWidget(
        t,
        const NodeDeliveryScreen(initialTab: 0),
        (r) async {
          if (r.url.path == '/api/v1/outbox') {
            return _j({
              'envelopes': [
                {
                  'envelopeId': 'env-dead-99',
                  'status': 'dead',
                  'attempts': 12,
                },
              ],
            });
          }
          if (r.url.path == '/api/v1/inbound') return _j({'reports': []});
          return _j({'code': 'NOT_FOUND'}, 404);
        },
      );

      expect(
        find.text('Only an Operator can retry dead deliveries.'),
        findsOneWidget,
      );
      expect(find.widgetWithText(PrimaryButton, 'Retry'), findsNothing);
    });

    testWidgets(
        'Adım 2: Verified inbound downloads file & toggles local Lore with data-stays note',
        (t) async {
      String? savedName;
      String? savedBody;
      String? savedMime;
      final pdf = <(String, List<int>, String)>[];
      var agreementLore = false;

      final res = await _pumpWidget(
        t,
        NodeInboundDetailScreen(
          id: _reportIdOk,
          onSaveFile: (name, content, mime) {
            savedName = name;
            savedBody = content;
            savedMime = mime;
          },
          onSavePdf: (name, bytes, mime) => pdf.add((name, bytes, mime)),
        ),
        (r) async {
          if (r.url.path == '/api/v1/inbound/$_reportIdOk') {
            return _j(_inboundJson());
          }
          if (r.url.path == '/api/v1/agreements/$_agreementId' &&
              r.method == 'GET') {
            return _j(_agreementJson(loreEnabled: agreementLore));
          }
          if (r.url.path == '/api/v1/agreements/$_agreementId/lore' &&
              r.method == 'PATCH') {
            agreementLore = true;
            return _j({'agreementId': _agreementId, 'lore_enabled': true});
          }
          if (r.url.path == '/api/v1/inbound/$_reportIdOk/preview' ||
              r.url.path == '/api/v1/inbound/$_reportIdOk/download') {
            return _j({
              'reportId': _reportIdOk,
              'format': 'json',
              'content': {'sku': 'BEV-12', 'qty': 42},
            });
          }
          if (r.url.path == '/api/v1/inbound/$_reportIdOk/lore' &&
              r.method == 'POST') {
            return _j({
              'reportId': _reportIdOk,
              'loreStatus': 'InLore',
              'chunks': 3,
            });
          }
          if (r.url.path == '/api/v1/inbound/$_reportIdOk/lore' &&
              r.method == 'DELETE') {
            return _j({'reportId': _reportIdOk, 'loreStatus': 'Confirmed'});
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
      );

      // Verification labels + Risk #6 "Data stays on this node" note visible
      expect(find.text('On-chain record verified'), findsOneWidget);
      expect(find.text('Schema valid'), findsOneWidget);
      expect(find.textContaining('Receipt confirmed'), findsOneWidget);
      expect(find.text('Data stays on this node.'), findsOneWidget);

      expect(savedName, isNull);
      expect(find.byType(NodeReportView), findsOneWidget);
      expect(find.text('BEV-12'), findsOneWidget);
      expect(
        res.requests.any((r) => r.url.path.endsWith('/download')),
        isFalse,
      );
      // Download verified report
      await t.tap(find.widgetWithText(SecondaryButton, 'Download report'));
      await _frames(t);
      expect(savedName, 'embassy-report-cd00000000000000.json');
      expect(savedMime, 'application/json;charset=utf-8');
      expect(savedBody, contains('BEV-12'));
      expect(find.textContaining('Downloaded embassy-report-'), findsOneWidget);

      // The PDF takes the same audited way out of the node.
      int downloads() =>
          res.requests.where((r) => r.url.path.endsWith('/download')).length;
      expect(downloads(), 1);
      await _savePdf(
        t,
        find.widgetWithText(SecondaryButton, 'Download PDF'),
        pdf,
      );
      expect(downloads(), 2);
      expect(utf8.decode(pdf.single.$2.take(5).toList()), '%PDF-');
      expect(find.widgetWithText(SecondaryButton, 'Download PDF'), findsOne);

      // Agreement Lore initially off → enable agreement Lore, then toggle report Lore ON & OFF
      expect(find.text('Off for this agreement'), findsOneWidget);
      expect(find.text('Add to Lore'), findsNothing);
      // The Lore row sits under the report, not above it.
      expect(
        t.getTopLeft(find.text('Off for this agreement')).dy,
        greaterThan(t.getBottomLeft(find.byType(NodeReportView)).dy),
      );
      await t.ensureVisible(find.text('Enable local Lore for agreement'));
      await t.tap(find.text('Enable local Lore for agreement'));
      await _frames(t);
      expect(
        find.textContaining('Local Lore enabled for this agreement'),
        findsOneWidget,
      );

      await t.ensureVisible(find.text('Add to Lore'));
      await t.tap(find.text('Add to Lore'));
      await _frames(t);
      expect(
        find.textContaining(
          'Added to local Lore (3 chunks). Data stays on this node.',
        ),
        findsOneWidget,
      );
      expect(find.text('In local Lore'), findsOneWidget);

      await t.ensureVisible(find.text('Remove from Lore'));
      await t.tap(find.text('Remove from Lore'));
      await _frames(t);
      expect(
        find.textContaining('Removed from local Lore'),
        findsOneWidget,
      );
      expect(
        res.requests.any(
          (r) =>
              r.method == 'DELETE' &&
              r.url.path == '/api/v1/inbound/$_reportIdOk/lore',
        ),
        isTrue,
      );
    });

    testWidgets(
        'Adım 2: Violated inbound blocks download and submits signed ManualDispute',
        (t) async {
      final res = await _pumpWidget(
        t,
        const NodeInboundDetailScreen(id: _reportIdBad),
        (r) async {
          if (r.url.path == '/api/v1/inbound/$_reportIdBad') {
            return _j(
              _inboundJson(
                reportId: _reportIdBad,
                status: 'verified_with_violations',
                schemaOk: false,
                violations: const [
                  {'kind': 'type', 'path': r'$.qty'},
                ],
              ),
            );
          }
          if (r.url.path == '/api/v1/agreements/$_agreementId') {
            return _j(_agreementJson(loreEnabled: true));
          }
          if (r.url.path == '/api/v1/inbound/$_reportIdBad/dispute' &&
              r.method == 'POST') {
            final body = jsonDecode(r.body) as Map<String, dynamic>;
            if ((body['signature'] ?? '').toString().isEmpty) {
              return _j(
                _disputeChallengeJson(
                  agreementId: _agreementId,
                  reportId: _reportIdBad,
                  reason: '${body['reason'] ?? ''}',
                ),
              );
            }
            return _j({'status': 'pending', 'taskId': 'dispute-task-7'});
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
      );

      // Download disabled for non-verified report
      expect(find.text('Download report'), findsNothing);
      expect(find.text('Wrong type'), findsOneWidget);
      expect(find.text('Schema failed'), findsOneWidget);

      // Empty reason blocked inline
      await t.ensureVisible(find.text('Dispute report'));
      await t.tap(find.text('Dispute report'));
      await _frames(t);
      expect(
        find.text('Enter a short reason before submitting a dispute.'),
        findsOneWidget,
      );
      expect(res.wallet.signedPayloads, isEmpty);

      // Enter reason → SignSummarySheet (ManualDispute) → signed submit
      await t.enterText(find.byType(TextField), 'qty is not integer');
      await t.tap(find.text('Dispute report'));
      await _frames(t);
      expect(find.text('Digest matches the node'), findsOneWidget);
      expect(find.textContaining('You are signing: '), findsOneWidget);

      await t.tap(find.widgetWithText(PrimaryButton, 'Sign with wallet'));
      await _frames(t);

      expect(res.wallet.signedPayloads, hasLength(1));
      final signedJson = jsonDecode(res.wallet.signedPayloads.single) as Map;
      expect(signedJson['primaryType'], 'ManualDispute');
      expect(find.textContaining('dispute-task-7'), findsOneWidget);
      final submitBody = jsonDecode(res.requests.last.body) as Map;
      expect(submitBody['signature'], '0xdispute_officer_sig');
      expect(submitBody['deadline'], 1799000000);
    });

    for (final size in const [Size(375, 812), Size(1280, 900)]) {
      testWidgets('Clean report reads as a table at ${size.width}', (t) async {
        await _pumpWidget(
          t,
          const NodeInboundDetailScreen(id: _reportIdOk),
          (r) async {
            if (r.url.path.endsWith('/preview')) {
              return _j({
                'reportId': _reportIdOk,
                'format': 'json',
                'content': {
                  'ozet': '54 birim',
                  'satirlar': [
                    {'sku': 'BEV-12', 'depo': 'TUZLA-01', 'depo_stogu': 4},
                    {'sku': 'BEV-13', 'depo': 'BURSA-01', 'depo_stogu': 7},
                  ],
                },
              });
            }
            if (r.url.path == '/api/v1/inbound/$_reportIdOk') {
              return _j(_inboundJson());
            }
            return _j(_agreementJson(loreEnabled: true));
          },
          size: size,
          locale: const Locale('tr'),
          panelFonts: true,
        );
        expect(find.byType(NodeReportTable), findsOneWidget);
        expect(find.text('BEV-13'), findsOneWidget);
        expect(find.text('Depo stogu'), findsOneWidget);
        expect(find.text('depo_stogu'), findsNothing);
        // Sender and time are under the title, not repeated as facts.
        final reader = t.widget<DeliveryReader>(find.byType(DeliveryReader));
        expect(
          reader.facts.map((f) => f.label),
          ['Anlaşma', 'Biçim', 'Lore'],
        );
        // One grid: every section shares its edges and its value column.
        final rows = find.byType(NodeDetailRow);
        final edges = [
          for (final e in rows.evaluate()) t.getRect(find.byWidget(e.widget)),
          t.getRect(find.byType(NodeReportTable)),
        ];
        for (final rect in edges) {
          expect(rect.left, closeTo(edges.first.left, 0.5));
          expect(rect.right, closeTo(edges.first.right, 0.5));
        }
        if (size.width > 1000) {
          double x(String text) => t.getTopLeft(find.text(text)).dx;
          expect(x('54 birim'), closeTo(x('JSON'), 0.5));
          expect(x('Zincir kaydı doğrulandı'), closeTo(x('JSON'), 0.5));
          expect(x('TUZLA-01'), closeTo(x('JSON'), 0.5));
          final heights = {
            for (var i = 0; i < 4; i++)
              t
                  .getSize(find.byKey(ValueKey('delivery-step-$i')))
                  .height
                  .round(),
          };
          expect(heights, hasLength(1));
        }
        // A clean record of checks follows the report.
        expect(
          t.getTopLeft(find.text('Doğrulama')).dy,
          greaterThan(t.getBottomLeft(find.byType(NodeReportTable)).dy),
        );
        expect(find.text('Makbuz zincire yazıldı'), findsOneWidget);
        // Ids stay out of the way until asked for.
        expect(find.text(_reportIdOk), findsNothing);
        await t.ensureVisible(find.text('Teknik ayrıntılar'));
        await t.tap(find.text('Teknik ayrıntılar'));
        await _frames(t);
        for (final group in ['KİMLİKLER', 'ÖZETLER', 'ZİNCİR İŞLEMLERİ']) {
          expect(find.text(group), findsOneWidget);
        }
        expect(find.text('Özetler eşleşiyor'), findsOneWidget);
        expect(find.byTooltip(_reportIdOk), findsOneWidget);
        // Values are short on screen and whole on the clipboard.
        String? copied;
        t.binding.defaultBinaryMessenger.setMockMethodCallHandler(
          SystemChannels.platform,
          (call) async {
            if (call.method == 'Clipboard.setData') {
              copied = (call.arguments as Map)['text'] as String;
            }
            return null;
          },
        );
        addTearDown(
          () => t.binding.defaultBinaryMessenger
              .setMockMethodCallHandler(SystemChannels.platform, null),
        );
        final copy = find.byTooltip('Rapor bilgisini kopyala');
        await t.ensureVisible(copy);
        await t.tap(copy);
        await _frames(t);
        expect(copied, _reportIdOk);
        expect(t.takeException(), isNull);
      });
    }

    test('Report table keeps anything it cannot show faithfully as text', () {
      expect(ReportTable.parse('[{"a":1,"b":{"c":2}}]', 'json'), isNull);
      expect(
        ReportTable.parse('{"total":2,"rows":[{"a":1,"b":2}]}', 'json'),
        isNull,
      );
      expect(ReportTable.parse('not json', 'json'), isNull);
      expect(ReportTable.parse('a,b\n1\n', 'csv'), isNull);
      final wrapped = ReportTable.parse('{"rows":[{"a":1},{"b":2}]}', 'json')!;
      expect(wrapped.columns, ['a', 'b']);
      expect(wrapped.rows, [
        ['1', ''],
        ['', '2'],
      ]);
      final csv = ReportTable.parse('a,b\r\n"x, y","say ""hi"""\r\n', 'csv')!;
      expect(csv.rows.single, ['x, y', 'say "hi"']);
    });

    testWidgets(
        'Operator viewing Inbound detail sees badges but no Officer actions',
        (t) async {
      final res = await _pumpWidget(
        t,
        const NodeInboundDetailScreen(id: _reportIdOk),
        (r) async {
          if (r.url.path == '/api/v1/inbound/$_reportIdOk') {
            return _j(_inboundJson());
          }
          if (r.url.path == '/api/v1/agreements/$_agreementId') {
            return _j(_agreementJson(loreEnabled: true));
          }
          return _j({'code': 'FORBIDDEN_ROUTE'}, 403);
        },
        roles: const {NodeRole.operator},
      );

      expect(find.text('On-chain record verified'), findsOneWidget);
      expect(find.textContaining('Only an Officer'), findsOneWidget);
      expect(
        find.widgetWithText(SecondaryButton, 'Download report'),
        findsNothing,
      );
      expect(find.text('Add to Lore'), findsNothing);
      expect(find.text('Dispute report'), findsNothing);
      expect(
        res.requests.any(
          (r) =>
              r.url.path.endsWith('/download') ||
              r.url.path.endsWith('/preview'),
        ),
        isFalse,
      );
    });

    testWidgets('Inbound tab Local Lore search shows matched local chunks',
        (t) async {
      await _pumpWidget(
        t,
        const NodeDeliveryScreen(),
        (r) async {
          if (r.url.path == '/api/v1/outbox') return _j({'envelopes': []});
          if (r.url.path == '/api/v1/inbound') {
            return _j({
              'reports': [_inboundJson(loreStatus: 'indexed')],
            });
          }
          if (r.url.path == '/api/v1/inbound/lore/search') {
            return _j({
              'chunks': [
                {
                  'report_id': _reportIdOk,
                  'chunk_no': 0,
                  'agreement_id': _agreementId,
                  'content': '{"sku":"BEV-12","qty":42}',
                },
              ],
            });
          }
          return _j({'code': 'NOT_FOUND'}, 404);
        },
      );

      await t.tap(find.text('Search local Lore'));
      await _frames(t);
      await t.enterText(find.byType(TextField), 'BEV-12');
      await t.tap(find.widgetWithText(SecondaryButton, 'Search'));
      await _frames(t);

      expect(find.text('{"sku":"BEV-12","qty":42}'), findsOneWidget);
      expect(find.textContaining('chunk #0'), findsOneWidget);
    });

    for (final cfg in [
      (
        label: '360px TR',
        size: const Size(360, 820),
        locale: const Locale('tr')
      ),
      (
        label: '375px TR',
        size: const Size(375, 812),
        locale: const Locale('tr'),
      ),
      (
        label: '1024px EN',
        size: const Size(1024, 768),
        locale: const Locale('en'),
      ),
      (
        label: '768px TR',
        size: const Size(768, 900),
        locale: const Locale('tr')
      ),
      (
        label: '1440px EN',
        size: const Size(1440, 960),
        locale: const Locale('en')
      ),
    ]) {
      testWidgets('Zero RenderFlex overflow on ${cfg.label} (Outbox + Inbound)',
          (t) async {
        final errors = <FlutterErrorDetails>[];
        final prev = FlutterError.onError;
        FlutterError.onError = errors.add;
        addTearDown(() => FlutterError.onError = prev);

        await _pumpWidget(
          t,
          const NodeDeliveryScreen(initialTab: 0),
          (r) async {
            if (r.url.path == '/api/v1/outbox') {
              return _j({
                'envelopes': [
                  {
                    'envelopeId': 'env-dead-1',
                    'agreementId': _agreementId,
                    'status': 'dead',
                    'attempts': 12,
                    'nextAttemptAt': '2026-12-13T08:00:00Z',
                    'lastError': 'peer endpoint returned 503',
                  },
                ],
              });
            }
            if (r.url.path == '/api/v1/inbound') {
              return _j({
                'reports': [_inboundJson(loreStatus: 'indexed')],
              });
            }
            return _j({'code': 'NOT_FOUND'}, 404);
          },
          roles: const {NodeRole.operator, NodeRole.officer},
          size: cfg.size,
          locale: cfg.locale,
          theme: cfg.locale.languageCode == 'tr'
              ? AppTheme.lightTheme
              : AppTheme.darkTheme,
        );

        await t.tap(
          find.text(cfg.locale.languageCode == 'tr' ? 'Gelen' : 'Inbox'),
        );
        await _frames(t);
        expect(find.byType(NodeDeliveryRow), findsOneWidget);
        await _pumpWidget(
          t,
          const NodeInboundDetailScreen(id: _reportIdBad),
          (r) async {
            if (r.url.path == '/api/v1/inbound/$_reportIdBad') {
              return _j(
                _inboundJson(
                  reportId: _reportIdBad,
                  status: 'verified_with_violations',
                  schemaOk: false,
                  violations: const [
                    {'kind': 'type', 'path': r'$.qty'},
                  ],
                ),
              );
            }
            if (r.url.path == '/api/v1/agreements/$_agreementId') {
              return _j(_agreementJson(loreEnabled: false));
            }
            return _j({'code': 'NOT_FOUND'}, 404);
          },
          size: cfg.size,
          locale: cfg.locale,
          theme: cfg.locale.languageCode == 'tr'
              ? AppTheme.lightTheme
              : AppTheme.darkTheme,
        );

        expect(errors, isEmpty, reason: 'Errors on ${cfg.label}: $errors');
      });
    }
  });
}
