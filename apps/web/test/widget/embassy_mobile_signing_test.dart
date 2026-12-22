// Compact mobile report summary & WalletConnect EIP-712 signing tests
// (EPIC 9, F-MOB-03, SCN-10, FR-H6, FR-W3, SDD Fig 24):
// - Pure-Dart CAIP-10 parsing + shared EIP-712 ReportApproval/ReportDecision
//   local digest verification without raw report content
// - SCN-10 <= 3 actions Approve & Sign flow on 360px Turkish phone viewport:
//     1) Tap pending report -> compact summary (`?view=summary`, zero raw body)
//     2) Tap "Onayla ve İmzala" -> SignSummarySheet with local digest + device_id
//     3) Confirm sign -> WalletConnect eth_signTypedData_v4 + POST with device_id
// - Tampered EIP-712 digest blocks WalletConnect signing before sheet opens
// - Reject with reason & device_id
// - Risk #6 (K-08): unconfigured Reown project ID degrades gracefully to web
//   dashboard fallback notice with signing buttons disabled.
import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:get/get.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _pin = '0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef';
const _nodeAddr = '0x1111111111111111111111111111111111111111';
const _officerWallet = '0x4444444444444444444444444444444444444444';
const _agreementId =
    '0xab00000000000000000000000000000000000000000000000000000000000001';
const _templateHash =
    '0x4e6c82865307f639fa83d3ca7f353cfb1a05ba4d64a7b2b195fd4cca99d5d502';
const _reportHash =
    '0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa';
const _deviceId = 'dev_mob01';
final _fakeSig = '0x${'ab' * 64}1b';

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

Map<String, dynamic> _challengeJson({
  required String reportId,
  required String contentHash,
  String decision = 'approve',
  String reason = '',
  int deadline = 1799000000,
  bool tamperDigest = false,
}) {
  final rid32 = embassyReportId32(reportId);
  final cleanReason = normalizeApprovalReason(reason);
  final td = decision == 'approve'
      ? _buildTypedData('ReportApproval', _reportApprovalFields, {
          'agreementId': _agreementId,
          'reportId': rid32,
          'contentHash': contentHash,
          'deadline': '$deadline',
        })
      : _buildTypedData('ReportDecision', _reportDecisionFields, {
          'agreementId': _agreementId,
          'reportId': rid32,
          'contentHash': contentHash,
          'decision': '2',
          'reasonHash': embassyReasonHash(cleanReason),
          'deadline': '$deadline',
        });
  final digest = tamperDigest
      ? '0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff'
      : td['digest'];
  if (tamperDigest) td['digest'] = digest;

  return {
    'reportId': reportId,
    'needsSignature': true,
    'toSign': {
      'report_id': reportId,
      'agreement_id': _agreementId,
      'onchain_report_id': rid32,
      'content_hash': contentHash,
      'decision': decision,
      if (cleanReason.isNotEmpty) 'reason': cleanReason,
      'digest': digest,
      'deadline': deadline,
      'typed_data': td,
    },
  };
}

class _FakeMobileWallet implements MobileSigningWallet {
  _FakeMobileWallet({
    this.isConfigured = true,
    this.connectedAddress = _officerWallet,
    String? signatureResult,
  }) : _signatureResult = signatureResult ?? _fakeSig;

  @override
  final bool isConfigured;

  @override
  String? connectedAddress;

  final String? _signatureResult;
  final List<({String json, String? signer})> signTypedDataCalls = [];
  int disconnectCalls = 0;

  @override
  Future<String?> connect() async => connectedAddress;

  @override
  Future<String?> personalSign(String message) async => _signatureResult;

  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    signTypedDataCalls.add((json: json, signer: signer));
    return _signatureResult;
  }

  @override
  Future<int?> chainId() async => kMonadTestnetChainId;

  @override
  Future<void> switchToMonad() async {}

  @override
  Future<void> disconnect() async {
    disconnectCalls++;
    connectedAddress = null;
  }
}

class _MobileSigningBackend {
  _MobileSigningBackend({this.tamperDigest = false});

  final bool tamperDigest;
  final List<Uri> requestedUris = [];
  final List<Map<String, dynamic>> decisionPayloads = [];
  String reportState = 'pending_approval';
  final List<StreamController<List<int>>> _sseControllers = [];

  NodeApi createApi(String nodeUrl, String certSha256) =>
      NodeApi(baseUrl: nodeUrl, client: MockClient(_handle));

  Stream<List<int>> openSse(Uri _, Map<String, String> __) {
    final c = StreamController<List<int>>();
    _sseControllers.add(c);
    return c.stream;
  }

  void closeSse() {
    for (final c in _sseControllers) {
      if (!c.isClosed) c.close();
    }
    _sseControllers.clear();
  }

  bool failSummary = false;
  Future<http.Response> _handle(http.Request req) async {
    requestedUris.add(req.url);
    final key = '${req.method} ${req.url.path}';

    if (key == 'GET /api/v1/approvals') {
      return http.Response(
        jsonEncode({
          'items': [
            {
              'reportId': 'rep-01',
              'agreementId': _agreementId,
              'assignmentId': 7,
              'state': reportState,
              'format': 'json',
              'templateHash': _templateHash,
              'contentHash': _reportHash,
              'toolCalls': 3,
              'startedAt': '2026-12-15T10:00:00Z',
              'finishedAt': '2026-12-15T10:01:00Z',
            },
          ],
          'total': 1,
          'page': 1,
          'size': 20,
          'hasMore': false,
        }),
        200,
      );
    }

    if (key == 'GET /api/v1/approvals/rep-01') {
      if (failSummary) return http.Response('{}', 503);
      // Mirrors gateway mobile privacy enforcement: raw content omitted on wire
      // whenever mobile requests ?view=summary.
      final summaryOnly = req.url.queryParameters['view'] == 'summary';
      return http.Response(
        jsonEncode({
          'reportId': 'rep-01',
          'agreementId': _agreementId,
          'assignmentId': 7,
          'state': reportState,
          'format': 'json',
          'templateHash': _templateHash,
          'contentHash': _reportHash,
          'toolCalls': 3,
          'startedAt': '2026-12-15T10:00:00Z',
          'finishedAt': '2026-12-15T10:01:00Z',
          'contentOmitted': summaryOnly,
          if (!summaryOnly)
            'outputJson': '{"secret":"RAW_BODY_MUST_NEVER_REACH_MOBILE"}',
        }),
        200,
      );
    }

    if (key == 'POST /api/v1/approvals/rep-01/decision') {
      final body = jsonDecode(req.body) as Map<String, dynamic>;
      decisionPayloads.add(body);
      final decision = '${body['decision'] ?? ''}';
      final reason = '${body['reason'] ?? ''}';
      final sig = '${body['signature'] ?? ''}';
      final devId = '${body['device_id'] ?? ''}';

      if (sig.isEmpty) {
        return http.Response(
          jsonEncode(
            _challengeJson(
              reportId: 'rep-01',
              contentHash: _reportHash,
              decision: decision,
              reason: reason,
              tamperDigest: tamperDigest,
            ),
          ),
          200,
        );
      }

      if (devId != _deviceId) {
        return http.Response(
          jsonEncode({
            'code': 'DEVICE_MISMATCH',
            'message': 'Submitted device_id does not match the paired session.',
          }),
          403,
        );
      }

      reportState = decision == 'approve' ? 'approved' : 'rejected';
      return http.Response(
        jsonEncode({
          'reportId': 'rep-01',
          'decision': decision,
          'device_id': devId,
          'report': {
            'reportId': 'rep-01',
            'agreementId': _agreementId,
            'state': reportState,
            'contentHash': _reportHash,
          },
        }),
        200,
      );
    }

    return http.Response('', 404);
  }
}

NodeMobileBinding _pairedBinding() => NodeMobileBinding(
      nodeUrl: 'https://embassy.corp.local:8443',
      certSha256: _pin,
      deviceId: _deviceId,
      wallet: _officerWallet,
      nodeAddr: _nodeAddr,
      token: 'mobile-officer-jwt',
      expiresAt: DateTime.now().toUtc().add(const Duration(minutes: 25)),
      pairedAt: DateTime.now().toUtc(),
    );

void main() {
  setUp(() {
    Get.reset();
    Get.put(ThemeController(), permanent: true);
  });

  tearDown(Get.reset);

  group('F-MOB-03 WalletConnect CAIP-10 & shared EIP-712 verification', () {
    test('parses valid CAIP-10 accounts and rejects malformed inputs', () {
      final monad = parseWalletConnectCaip10(
        'eip155:10143:0x4444444444444444444444444444444444444444',
      );
      expect(monad, isNotNull);
      expect(monad!.chainId, 10143);
      expect(monad.address, _officerWallet);

      final upper = parseWalletConnectCaip10(
        'EIP155:1:0xAbCdEf0123456789AbCdEf0123456789AbCdEf01',
      );
      expect(upper, isNotNull);
      expect(upper!.chainId, 1);
      expect(upper.address, '0xabcdef0123456789abcdef0123456789abcdef01');

      expect(parseWalletConnectCaip10('solana:101:abc'), isNull);
      expect(parseWalletConnectCaip10('eip155:0:$_officerWallet'), isNull);
      expect(parseWalletConnectCaip10('eip155:10143:0x1234'), isNull);
      expect(parseWalletConnectCaip10('not-caip10'), isNull);
    });

    test(
      'verifies shared ReportApproval & ReportDecision EIP-712 challenges without raw content',
      () {
        const summaryOnlyReport = NodeRun(
          id: 'rep-01',
          state: 'pending_approval',
          agreementId: _agreementId,
          format: 'json',
          templateHash: _templateHash,
          contentHash: _reportHash,
        );
        expect(summaryOnlyReport.rawContent, isEmpty);

        final approvePayload = _challengeJson(
          reportId: 'rep-01',
          contentHash: _reportHash,
        );
        final approveCh = NodeApprovalSigningRequest.fromJson(
          approvePayload['toSign'] as Map<String, dynamic>,
        );
        expect(
          verifyApprovalChallenge(
            report: summaryOnlyReport,
            challenge: approveCh,
            decision: 'approve',
          ),
          isTrue,
        );

        final tamperedPayload = _challengeJson(
          reportId: 'rep-01',
          contentHash: _reportHash,
          tamperDigest: true,
        );
        final tamperedCh = NodeApprovalSigningRequest.fromJson(
          tamperedPayload['toSign'] as Map<String, dynamic>,
        );
        expect(
          verifyApprovalChallenge(
            report: summaryOnlyReport,
            challenge: tamperedCh,
            decision: 'approve',
          ),
          isFalse,
        );

        final rejectPayload = _challengeJson(
          reportId: 'rep-01',
          contentHash: _reportHash,
          decision: 'reject',
          reason: 'Outdated numbers',
        );
        final rejectCh = NodeApprovalSigningRequest.fromJson(
          rejectPayload['toSign'] as Map<String, dynamic>,
        );
        expect(
          verifyApprovalChallenge(
            report: summaryOnlyReport,
            challenge: rejectCh,
            decision: 'reject',
            reason: 'Outdated numbers',
          ),
          isTrue,
        );
        expect(
          verifyApprovalChallenge(
            report: summaryOnlyReport,
            challenge: rejectCh,
            decision: 'reject',
            reason: 'Different reason',
          ),
          isFalse,
        );
      },
    );
  });

  group('F-MOB-03 SCN-10 Mobile compact summary & WalletConnect signing', () {
    testWidgets(
      'SCN-10: Officer approves & signs from mobile in <= 3 actions with device_id and zero raw content (TR 360px)',
      (t) async {
        t.view.physicalSize = const Size(360, 780);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final backend = _MobileSigningBackend();
        final wallet = _FakeMobileWallet();
        final controller = EmbassyMobileController(
          storage: MemoryMobilePairingStorage(_pairedBinding()),
          apiFactory: backend.createApi,
          sseOpenerFactory: (_, __) => backend.openSse,
          wallet: wallet,
          lockController: MobileLockController(enforceLock: false),
        );
        await controller.restore();

        await t.pumpWidget(
          EmbassyMobileApp(
            controller: controller,
            locale: const Locale('tr'),
            autoPromptLock: false,
          ),
        );
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));

        expect(find.byType(NodeApprovalsScreen), findsOneWidget);
        final initialRefreshCount = controller.approvalsRefreshTrigger.value;

        // Action 1: Tap pending report row in queue -> Fig 24 compact summary.
        await t.tap(find.byType(NodeApprovalRow));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));

        expect(find.byType(NodeMobileApprovalDetailScreen), findsOneWidget);
        // Must request ?view=summary and display NO raw report body.
        expect(
          backend.requestedUris.any(
            (u) =>
                u.path == '/api/v1/approvals/rep-01' &&
                u.queryParameters['view'] == 'summary',
          ),
          isTrue,
        );
        expect(find.text(_agreementId), findsOneWidget);
        expect(find.text(_reportHash), findsOneWidget);
        expect(
          find.textContaining('RAW_BODY_MUST_NEVER_REACH_MOBILE'),
          findsNothing,
        );
        expect(
          find.byWidgetPredicate(
            (w) =>
                w is NodeStatusLabel && w.label == 'Ham içerik düğümde kalır',
          ),
          findsOneWidget,
        );

        // Action 2: Tap "Onayla ve İmzala" -> verifies EIP-712 locally & opens
        // SignSummarySheet displaying plain-language fields + device_id.
        await t.ensureVisible(find.text('Onayla ve İmzala'));
        await t.tap(find.text('Onayla ve İmzala'));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));

        expect(find.byType(SignSummarySheet), findsOneWidget);
        expect(
          find.descendant(
            of: find.byType(SignSummarySheet),
            matching: find.text(_deviceId),
          ),
          findsOneWidget,
        );

        // Action 3: Confirm signing inside SignSummarySheet -> WalletConnect
        // eth_signTypedData_v4 + POST /decision with signature & device_id.
        final signCta = find.descendant(
          of: find.byType(SignSummarySheet),
          matching: find.byType(PrimaryButton),
        );
        await t.ensureVisible(signCta);
        await t.tap(signCta);
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));
        await t.pump(const Duration(milliseconds: 300));

        expect(find.byType(SignSummarySheet), findsNothing);
        expect(wallet.signTypedDataCalls, hasLength(1));
        expect(wallet.signTypedDataCalls.single.signer, _officerWallet);
        final signedTypedJson = jsonDecode(
          wallet.signTypedDataCalls.single.json,
        ) as Map<String, dynamic>;
        expect(signedTypedJson['primaryType'], 'ReportApproval');

        expect(backend.decisionPayloads, hasLength(2));
        expect(backend.decisionPayloads[0]['device_id'], _deviceId);
        expect(backend.decisionPayloads[1]['decision'], 'approve');
        expect(backend.decisionPayloads[1]['signature'], _fakeSig);
        expect(backend.decisionPayloads[1]['device_id'], _deviceId);

        expect(find.textContaining(_deviceId), findsWidgets);
        expect(
          controller.approvalsRefreshTrigger.value,
          greaterThan(initialRefreshCount),
        );

        backend.closeSse();
        controller.dispose();
      },
    );

    testWidgets(
      'blocks WalletConnect signing before opening sheet when server digest is tampered',
      (t) async {
        t.view.physicalSize = const Size(390, 844);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final backend = _MobileSigningBackend(tamperDigest: true);
        final wallet = _FakeMobileWallet();
        final controller = EmbassyMobileController(
          storage: MemoryMobilePairingStorage(_pairedBinding()),
          apiFactory: backend.createApi,
          sseOpenerFactory: (_, __) => backend.openSse,
          wallet: wallet,
          lockController: MobileLockController(enforceLock: false),
        );
        await controller.restore();

        await t.pumpWidget(
          EmbassyMobileApp(
            controller: controller,
            locale: const Locale('en'),
            autoPromptLock: false,
          ),
        );
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));

        await t.tap(find.byType(NodeApprovalRow));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));

        await t.ensureVisible(find.text('Approve & Sign'));
        await t.tap(find.text('Approve & Sign'));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));

        // Sheet MUST NOT open and wallet MUST NOT be invoked.
        expect(find.byType(SignSummarySheet), findsNothing);
        expect(wallet.signTypedDataCalls, isEmpty);
        expect(find.byType(EmbassyErrorNote), findsOneWidget);

        backend.closeSse();
        controller.dispose();
      },
    );

    testWidgets(
      'rejects with reason via ReportDecision EIP-712 signature and device_id',
      (t) async {
        t.view.physicalSize = const Size(390, 844);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final backend = _MobileSigningBackend();
        final wallet = _FakeMobileWallet();
        final controller = EmbassyMobileController(
          storage: MemoryMobilePairingStorage(_pairedBinding()),
          apiFactory: backend.createApi,
          sseOpenerFactory: (_, __) => backend.openSse,
          wallet: wallet,
          lockController: MobileLockController(enforceLock: false),
        );
        await controller.restore();

        await t.pumpWidget(
          EmbassyMobileApp(
            controller: controller,
            locale: const Locale('en'),
            autoPromptLock: false,
          ),
        );
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));

        backend.failSummary = true;
        await t.tap(find.byType(NodeApprovalRow));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));
        backend.failSummary = false;
        await t.tap(find.text('Retry'));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));
        expect(backend.decisionPayloads, isEmpty);

        // First tap opens compact rejection reason field.
        await t.ensureVisible(find.text('Reject'));
        await t.tap(find.text('Reject'));
        await t.pump();

        // Empty submission warns locally without hitting node.
        await t.ensureVisible(find.text('Reject'));
        await t.tap(find.text('Reject'));
        await t.pump();
        expect(
          find.text('Enter a rejection reason before signing.'),
          findsOneWidget,
        );
        expect(backend.decisionPayloads, isEmpty);

        await t.enterText(find.byType(AppTextField), 'Discard me');
        expect(find.text('Approve & Sign'), findsNothing);
        await t.ensureVisible(find.text('Cancel rejection'));
        await t.tap(find.text('Cancel rejection'));
        await t.pump();
        expect(find.text('Approve & Sign'), findsOneWidget);
        await t.ensureVisible(find.text('Reject'));
        await t.tap(find.text('Reject'));
        await t.pump();
        expect(find.text('Discard me'), findsNothing);

        // Enter reason and sign ReportDecision.
        await t.ensureVisible(find.byType(AppTextField));
        await t.enterText(
          find.byType(AppTextField),
          'Outdated inventory figures',
        );
        await t.ensureVisible(find.text('Reject'));
        await t.tap(find.text('Reject'));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));

        expect(find.byType(SignSummarySheet), findsOneWidget);
        final signCta = find.descendant(
          of: find.byType(SignSummarySheet),
          matching: find.byType(PrimaryButton),
        );
        await t.ensureVisible(signCta);
        await t.tap(signCta);
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));
        await t.pump(const Duration(milliseconds: 300));

        expect(wallet.signTypedDataCalls, hasLength(1));
        final signedTypedJson = jsonDecode(
          wallet.signTypedDataCalls.single.json,
        ) as Map<String, dynamic>;
        expect(signedTypedJson['primaryType'], 'ReportDecision');

        expect(backend.decisionPayloads, hasLength(2));
        expect(backend.decisionPayloads[1]['decision'], 'reject');
        expect(
          backend.decisionPayloads[1]['reason'],
          'Outdated inventory figures',
        );
        expect(backend.decisionPayloads[1]['device_id'], _deviceId);
        expect(backend.decisionPayloads[1]['signature'], _fakeSig);
        expect(
          find.text('Report rejected and signed with device $_deviceId.'),
          findsOneWidget,
        );

        backend.closeSse();
        controller.dispose();
      },
    );

    testWidgets(
      'Risk #6 (K-08): unconfigured Reown project ID shows web fallback notice and disables signing',
      (t) async {
        t.view.physicalSize = const Size(390, 844);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final backend = _MobileSigningBackend();
        final wallet = _FakeMobileWallet(
          isConfigured: false,
          connectedAddress: null,
        );
        final controller = EmbassyMobileController(
          storage: MemoryMobilePairingStorage(_pairedBinding()),
          apiFactory: backend.createApi,
          sseOpenerFactory: (_, __) => backend.openSse,
          wallet: wallet,
          lockController: MobileLockController(enforceLock: false),
        );
        await controller.restore();

        await t.pumpWidget(
          EmbassyMobileApp(
            controller: controller,
            locale: const Locale('en'),
            autoPromptLock: false,
          ),
        );
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));

        await t.tap(find.byType(NodeApprovalRow));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));

        expect(
          find.textContaining('WalletConnect (Reown) project ID'),
          findsOneWidget,
        );
        final approveBtn = t.widget<PrimaryButton>(
          find.widgetWithText(PrimaryButton, 'Approve & Sign'),
        );
        expect(approveBtn.onPressed, isNull);
        final rejectBtn = t.widget<SecondaryButton>(
          find.widgetWithText(SecondaryButton, 'Reject'),
        );
        expect(rejectBtn.onPressed, isNull);

        backend.closeSse();
        controller.dispose();
      },
    );
  });
}
