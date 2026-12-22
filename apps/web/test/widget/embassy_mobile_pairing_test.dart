import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:get/get.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

const _samplePin =
    '0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef';
const _sampleNodeAddr = '0x1111111111111111111111111111111111111111';
const _sampleOfficer = '0x4444444444444444444444444444444444444444';
const _sampleReportHash =
    '0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa';

class _MobileTestBackend {
  bool failRevoke = false;
  bool failCode = false;
  final List<String> requests = [];
  final List<String> pinnedFingerprintsSeen = [];
  bool deviceRevoked = false;

  final List<Map<String, dynamic>> devices = [
    {
      'device_id': 'dev_existing01',
      'wallet': _sampleOfficer,
      'name': 'Pixel 8 Officer',
      'platform': 'android',
      'paired_at': DateTime.utc(2026, 12, 15, 9).millisecondsSinceEpoch,
      'revoked': false,
      'has_fcm_token': false,
      'cert_sha256': _samplePin,
    },
  ];

  NodeApi createApi(String nodeUrl, String certSha256) {
    pinnedFingerprintsSeen.add(certSha256);
    return NodeApi(baseUrl: nodeUrl, client: MockClient(_handle));
  }

  final List<StreamController<List<int>>> _sseControllers = [];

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

  Future<http.Response> _handle(http.Request req) async {
    final key = '${req.method} ${req.url.path}';
    requests.add(key);

    if (key == 'POST /api/v1/devices/pair/code') {
      if (failCode) return http.Response('{}', 503);
      final exp = DateTime.now().toUtc().add(const Duration(minutes: 5));
      final payload = EmbassyPairingPayload(
        nodeUrl: 'https://embassy.corp.local:8443',
        code: 'aabbccddeeff00112233445566778899',
        certSha256: _samplePin,
        nodeAddress: _sampleNodeAddr,
        expiresAt: exp,
      );
      return http.Response(
        jsonEncode({
          'code': payload.code,
          'expires_at': exp.millisecondsSinceEpoch,
          'ttl_seconds': 300,
          'node_url': payload.nodeUrl,
          'cert_sha256': payload.certSha256,
          'node_addr': payload.nodeAddress,
          'wallet': _sampleOfficer,
          'qr_uri': payload.toQrUri(),
        }),
        200,
      );
    }

    if (key == 'POST /api/v1/devices/pair/redeem') {
      final body = jsonDecode(req.body) as Map<String, dynamic>;
      final code = '${body['code'] ?? ''}';
      if (code == 'expired-or-used') {
        return http.Response(
          jsonEncode({
            'code': 'PAIR_CODE_INVALID',
            'message': 'Pairing code is invalid, expired, or already used.',
            'next_step':
                'Generate a new QR pairing code from the Embassy dashboard.',
            'request_id': 'req-pair-401',
          }),
          401,
        );
      }
      final id = (body['device_id'] as String?)?.isNotEmpty == true
          ? body['device_id'] as String
          : 'dev_pixel9pro';
      final exp = DateTime.now().toUtc().add(const Duration(minutes: 30));
      devices.insert(0, {
        'device_id': id,
        'wallet': _sampleOfficer,
        'name': body['device_name'] ?? 'Android Approver',
        'platform': body['platform'] ?? 'android',
        'paired_at': DateTime.now().toUtc().millisecondsSinceEpoch,
        'revoked': false,
        'has_fcm_token': false,
        'cert_sha256': _samplePin,
      });
      return http.Response(
        jsonEncode({
          'device_id': id,
          'wallet': _sampleOfficer,
          'role': 'officer',
          'node_addr': _sampleNodeAddr,
          'token': 'mobile-jwt-token-v1',
          'expires_at': exp.millisecondsSinceEpoch,
          'cert_sha256': _samplePin,
          'status': 'paired',
        }),
        200,
      );
    }

    if (deviceRevoked) {
      return http.Response(
        jsonEncode({
          'code': 'DEVICE_REVOKED',
          'message': 'This paired device has been revoked.',
          'next_step':
              'Pair the device again from the Embassy dashboard using a new QR code.',
          'request_id': 'req-revoked-01',
        }),
        401,
      );
    }

    if (key == 'GET /api/v1/devices') {
      final active = devices.where((d) => d['revoked'] != true).length;
      final revoked = devices.where((d) => d['revoked'] == true).length;
      return http.Response(
        jsonEncode({
          'devices': devices,
          'active_count': active,
          'revoked_count': revoked,
        }),
        200,
      );
    }

    if (req.method == 'DELETE' && req.url.path.startsWith('/api/v1/devices/')) {
      if (failRevoke) return http.Response('{}', 503);
      final id = Uri.decodeComponent(
        req.url.path.substring('/api/v1/devices/'.length),
      );
      for (final d in devices) {
        if (d['device_id'] == id) {
          d['revoked'] = true;
        }
      }
      return http.Response(
        jsonEncode({'device_id': id, 'status': 'revoked'}),
        200,
      );
    }

    if (key == 'GET /api/v1/approvals') {
      return http.Response(
        jsonEncode({
          'items': [
            {
              'reportId': 'rep-01',
              'agreementId': 'agr-wms-daily',
              'assignmentId': 7,
              'state': 'pending_approval',
              'format': 'json',
              'contentHash': _sampleReportHash,
              'toolCalls': 3,
              'startedAt': '2026-12-15T10:00:00Z',
              'finishedAt': '2026-12-15T10:01:00Z',
            },
          ],
          'total': 1,
          'page': 1,
          'size': 20,
          'has_more': false,
        }),
        200,
      );
    }

    if (key == 'GET /api/v1/approvals/rep-01') {
      return http.Response(
        jsonEncode({
          'reportId': 'rep-01',
          'agreementId': 'agr-wms-daily',
          'assignmentId': 7,
          'state': 'pending_approval',
          'format': 'json',
          'contentHash': _sampleReportHash,
          'outputJson': '{"secret":"CONFIDENTIAL_RAW_PAYLOAD_MUST_NOT_APPEAR"}',
          'toolCalls': 3,
          'startedAt': '2026-12-15T10:00:00Z',
          'finishedAt': '2026-12-15T10:01:00Z',
        }),
        200,
      );
    }

    return http.Response('', 404);
  }
}

void main() {
  setUp(() {
    Get.reset();
    Get.put(ThemeController(), permanent: true);
  });

  tearDown(Get.reset);

  group('F-MOB-01 QR payload & TLS cert pinning helpers', () {
    test('parses canonical embassy://pair URI and normalizes cert SHA-256', () {
      final exp = DateTime.utc(2026, 12, 15, 12, 5);
      final uri =
          'embassy://pair?v=1&url=https%3A%2F%2Fnode.corp.local%3A8443&code=abc123&pin=SHA256%3A${_samplePin.toUpperCase()}&node=$_sampleNodeAddr&exp=${exp.millisecondsSinceEpoch}';
      final parsed = EmbassyPairingPayload.tryParse(uri);
      expect(parsed, isNotNull);
      expect(parsed!.nodeUrl, 'https://node.corp.local:8443');
      expect(parsed.code, 'abc123');
      expect(parsed.certSha256, _samplePin);
      expect(parsed.nodeAddress, _sampleNodeAddr);
      expect(parsed.expiresAt, exp);
      expect(parsed.hasCertPin, isTrue);
      expect(parsed.isExpired(DateTime.utc(2026, 12, 15, 12, 4)), isFalse);
      expect(parsed.isExpired(DateTime.utc(2026, 12, 15, 12, 6)), isTrue);
    });

    test('rejects malformed certificate pins and non-HTTPS remote URLs', () {
      expect(
        EmbassyPairingPayload.tryParse(
          'embassy://pair?v=1&url=https://node.corp.local:8443&code=abc&pin=not-a-sha256',
        ),
        isNull,
      );
      expect(
        EmbassyPairingPayload.tryParse(
          'embassy://pair?v=1&url=http://public.example.com:8443&code=abc',
        ),
        isNull,
      );
      expect(
        EmbassyPairingPayload.tryParse(
          'embassy://pair?v=1&url=http://10.0.2.2:8443&code=abc',
        ),
        isNotNull,
      );
    });

    test('verifies TLS leaf certificate DER SHA-256 pin on Dart IO', () {
      expect(supportsTlsPinning, isTrue);
      // Canonical NIST FIPS 180-4 SHA-256("abc") test vector.
      final fakeCertDer = Uint8List.fromList(utf8.encode('abc'));
      const expectedPin =
          'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad';
      const wrongPin =
          'aa7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad';
      expect(
        verifyPinnedCertificateDer(fakeCertDer, expectedSha256: expectedPin),
        isTrue,
      );
      expect(
        verifyPinnedCertificateDer(fakeCertDer, expectedSha256: wrongPin),
        isFalse,
      );
      expect(
        verifyPinnedCertificateDer(const [], expectedSha256: expectedPin),
        isFalse,
      );
      final client = createPinnedHttpClient(
        host: 'node.corp.local',
        certSha256: expectedPin,
      );
      client.close();
    });
  });

  group('F-MOB-01 EmbassyMobileApp approval-only QR pairing & revocation', () {
    testWidgets(
      'scans QR, previews cert pin, pairs into approval-only flow, hides raw report body, and handles DEVICE_REVOKED',
      (t) async {
        t.view.physicalSize = const Size(360, 780);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final backend = _MobileTestBackend();
        final storage = MemoryMobilePairingStorage();
        final controller = EmbassyMobileController(
          storage: storage,
          apiFactory: backend.createApi,
          sseOpenerFactory: (_, __) => backend.openSse,
        );
        await controller.restore();

        final freshPayload = EmbassyPairingPayload(
          nodeUrl: 'https://embassy.corp.local:8443',
          code: 'fresh-single-use-code',
          certSha256: _samplePin,
          nodeAddress: _sampleNodeAddr,
          expiresAt: DateTime.now().toUtc().add(const Duration(minutes: 5)),
        );

        await t.pumpWidget(
          EmbassyMobileApp(
            controller: controller,
            locale: const Locale('tr'),
            scannerBuilder: (_, onScanned) => PrimaryButton(
              label: 'SIMULATE_QR_SCAN',
              onPressed: () => onScanned(freshPayload.toQrUri()),
            ),
          ),
        );
        await t.pumpAndSettle();

        // 1. Unpaired mobile app starts on QR pairing screen (Turkish 360px).
        expect(find.byType(NodeMobilePairScreen), findsOneWidget);
        expect(mobileApproverRedirect(controller, '/tools'), '/pair');
        expect(mobileApproverRedirect(controller, '/settings'), '/pair');

        // 2. Open camera scanner and simulate QR detection.
        await t.tap(find.text('QR kodu tara'));
        await t.pumpAndSettle();
        await t.tap(find.text('SIMULATE_QR_SCAN'));
        await t.pumpAndSettle();

        // 3. Preview displays node URL and pinned TLS certificate fingerprint.
        expect(find.byType(NodeMobilePairPreviewCard), findsOneWidget);
        expect(find.text('https://embassy.corp.local:8443'), findsOneWidget);
        expect(find.text(formatCertSha256Preview(_samplePin)), findsOneWidget);
        expect(
          find.byWidgetPredicate(
            (w) => w is NodeStatusLabel && w.label == 'Sertifika pinlendi',
          ),
          findsOneWidget,
        );

        // 4. Confirm pairing -> redeems code with pinned cert, persists binding,
        //    and lands directly in approval-only mobile shell.
        await t.ensureVisible(find.text('Bu cihazı eşleştir'));
        await t.tap(find.text('Bu cihazı eşleştir'));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));
        await t.pump(const Duration(milliseconds: 300));

        expect(backend.pinnedFingerprintsSeen, contains(_samplePin));
        expect(controller.isPaired, isTrue);
        expect(await storage.read(), isNotNull);
        expect(find.byType(NodeMobileShell), findsOneWidget);
        expect(find.byType(NodeApprovalsScreen), findsOneWidget);
        expect(find.text('dev_pixel9pro'), findsOneWidget);
        // Desktop navigation tabs must never exist in mobile approver.
        expect(mobileApproverRedirect(controller, '/tools'), '/approvals');
        expect(mobileApproverRedirect(controller, '/settings'), '/approvals');
        expect(mobileApproverRedirect(controller, '/approvals/rep-01'), isNull);

        // 5. Tap approval row -> compact summary review shows reportHash &
        //    badges, NEVER raw report body.
        await t.tap(find.byType(NodeApprovalRow));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));
        await t.pump(const Duration(milliseconds: 300));
        expect(find.byType(NodeMobileApprovalDetailScreen), findsOneWidget);
        expect(find.text(_sampleReportHash), findsOneWidget);
        expect(
          find.textContaining('CONFIDENTIAL_RAW_PAYLOAD_MUST_NOT_APPEAR'),
          findsNothing,
        );

        // 6. Revoke the device on the node, return to queue, and trigger a
        //    refresh -> 401 DEVICE_REVOKED immediately unpairs device with a
        //    clear revoked banner.
        backend.deviceRevoked = true;
        await t.tap(find.text('Kuyruğa dön'));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));
        await t.tap(find.text('Yenile'));
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));
        await t.pump(const Duration(milliseconds: 300));

        expect(controller.isPaired, isFalse);
        expect(await storage.read(), isNull);
        expect(find.byType(NodeMobilePairScreen), findsOneWidget);
        expect(
          find.textContaining('iptal edildi'),
          findsOneWidget,
        );

        backend.closeSse();
        controller.dispose();
      },
    );

    for (final (failFirst, localOnly) in [
      (false, false),
      (true, false),
      (true, true),
    ]) {
      testWidgets(
        'unpair restored device, fail first = $failFirst, local only = $localOnly',
        (t) async {
          t.view.physicalSize = const Size(390, 844);
          t.view.devicePixelRatio = 1;
          addTearDown(t.view.reset);

          final backend = _MobileTestBackend()..failRevoke = failFirst;
          final saved = NodeMobileBinding(
            nodeUrl: 'https://embassy.corp.local:8443',
            certSha256: _samplePin,
            deviceId: 'dev_existing01',
            wallet: _sampleOfficer,
            nodeAddr: _sampleNodeAddr,
            token: 'restored-jwt',
            expiresAt: DateTime.now().toUtc().add(const Duration(minutes: 25)),
            pairedAt: DateTime.now().toUtc(),
          );
          final storage = MemoryMobilePairingStorage(saved);
          final controller = EmbassyMobileController(
            storage: storage,
            apiFactory: backend.createApi,
            sseOpenerFactory: (_, __) => backend.openSse,
          );
          await controller.restore();

          await t.pumpWidget(
            EmbassyMobileApp(
              controller: controller,
              locale: const Locale('en'),
            ),
          );
          await t.pump();
          await t.pump(const Duration(milliseconds: 300));

          expect(find.byType(NodeApprovalsScreen), findsOneWidget);
          expect(find.text('dev_existing01'), findsOneWidget);

          // Open device info dialog -> Revoke & unpair -> confirm.
          await t.tap(find.byTooltip('Paired device'));
          await t.pump();
          await t.pump(const Duration(milliseconds: 300));
          await t.tap(find.text('Revoke & unpair device'));
          await t.pump();
          await t.pump(const Duration(milliseconds: 300));
          await t.tap(find.text('Revoke & unpair device').last);
          await t.pump();
          await t.pump(const Duration(milliseconds: 300));

          expect(
            backend.requests,
            contains('DELETE /api/v1/devices/dev_existing01'),
          );
          if (failFirst) {
            expect(controller.isPaired, isTrue);
            expect(await storage.read(), isNotNull);
            expect(find.textContaining('did not confirm'), findsOneWidget);
            backend.failRevoke = false;
            await t.tap(
              find.text(localOnly ? 'Sign out on this phone only' : 'Retry'),
            );
            await t.pump();
            await t.pump(const Duration(milliseconds: 400));
            await t.pump(const Duration(milliseconds: 400));
          }
          expect(controller.isPaired, isFalse);
          expect(controller.revocationConfirmed, !localOnly);
          expect(
            find.textContaining(
              localOnly
                  ? 'Signed out locally'
                  : 'Device revoked and signed out',
            ),
            findsOneWidget,
          );
          expect(
            backend.requests.where((r) => r.startsWith('DELETE ')),
            hasLength(failFirst && !localOnly ? 2 : 1),
          );
          expect(await storage.read(), isNull);
          expect(find.byType(NodeMobilePairScreen), findsOneWidget);

          backend.closeSse();
          controller.dispose();
        },
      );
    }
  });

  group('F-MOB-01 Web Officer QR dialog & device revocation', () {
    testWidgets(
      'generates QR pairing code, lists paired devices, and revokes device_id',
      (t) async {
        t.view.physicalSize = const Size(1280, 900);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final backend = _MobileTestBackend();
        final api = backend.createApi('https://embassy.corp.local:8443', '');
        final session = NodeSession(api: api)
          ..bindPairedDevice(
            token: 'officer-web-jwt',
            wallet: _sampleOfficer,
            nodeAddr: _sampleNodeAddr,
            deviceId: '',
            expiresAt: DateTime.now().toUtc().add(const Duration(minutes: 25)),
          );
        final events = NodeEventStream(api: api, opener: backend.openSse);

        await t.pumpWidget(
          MaterialApp(
            locale: const Locale('en'),
            theme: AppTheme.lightTheme,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: NodeScope(
              session: session,
              events: events,
              child: const Scaffold(body: NodeApprovalsScreen()),
            ),
          ),
        );
        await t.pumpAndSettle();

        // "Pair mobile device" sits cleanly in the page header action bar.
        final pairButton = find.descendant(
          of: find.byType(ModulePageHeader),
          matching: find.text('Pair mobile device'),
        );
        expect(pairButton, findsOneWidget);
        backend.failCode = true;
        await t.tap(pairButton);
        await t.pumpAndSettle();
        expect(find.byType(NodeQrCodePlate), findsNothing);
        backend.failCode = false;
        await t.tap(find.text('Retry'));
        await t.pumpAndSettle();

        expect(backend.requests, contains('POST /api/v1/devices/pair/code'));
        expect(backend.requests, contains('GET /api/v1/devices'));
        expect(find.byType(NodeQrCodePlate), findsOneWidget);
        expect(find.text('Pixel 8 Officer'), findsOneWidget);
        // QR code, paired devices, and Close fit completely inside viewport
        // on desktop without scrolling.
        final qrRect = t.getRect(find.byType(NodeQrCodePlate));
        final closeRect = t.getRect(find.text('Close'));
        expect(qrRect.top, greaterThanOrEqualTo(0));
        expect(closeRect.bottom, lessThanOrEqualTo(900));
        expect(
          find.byWidgetPredicate(
            (w) => w is NodeStatusLabel && w.label == 'Active',
          ),
          findsOneWidget,
        );

        // Revoke existing paired device and confirm.
        await t.ensureVisible(find.text('Revoke'));
        await t.tap(find.text('Revoke'));
        await t.pumpAndSettle();
        await t.tap(find.text('Revoke').last);
        await t.pumpAndSettle();

        expect(
          backend.requests,
          contains('DELETE /api/v1/devices/dev_existing01'),
        );
        expect(
          find.byWidgetPredicate(
            (w) => w is NodeStatusLabel && w.label == 'Revoked',
          ),
          findsOneWidget,
        );

        await t.pump(const Duration(minutes: 5));
        await t.pump();
        expect(find.byType(NodeQrCodePlate), findsNothing);
        expect(find.textContaining('Code expired'), findsOneWidget);
        await t.tap(find.text('Generate new QR'));
        await t.pumpAndSettle();
        expect(find.byType(NodeQrCodePlate), findsOneWidget);
        await t.tap(find.text('Close'));
        await t.pumpAndSettle();

        backend.closeSse();
        events.dispose();
        session.dispose();
      },
    );
  });
}
