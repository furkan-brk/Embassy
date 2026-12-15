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
const _officer = '0x4444444444444444444444444444444444444444';

class _FakePushClient implements MobilePushClient {
  _FakePushClient({
    this.initState = MobilePushTransportState.activeFcm,
    this.initialToken = 'fcm-token-initial-01',
  });

  final MobilePushTransportState initState;
  final String? initialToken;

  ValueChanged<MobilePushSignal>? _onForeground;
  ValueChanged<MobilePushSignal>? _onTap;
  ValueChanged<String>? _onTokenRefresh;

  final List<({String title, String body, MobilePushSignal signal})>
      shownNotifications = [];

  @override
  Future<MobilePushInitResult> init({
    required ValueChanged<MobilePushSignal> onForegroundSignal,
    required ValueChanged<MobilePushSignal> onNotificationTap,
    required ValueChanged<String> onTokenRefresh,
  }) async {
    _onForeground = onForegroundSignal;
    _onTap = onNotificationTap;
    _onTokenRefresh = onTokenRefresh;
    return MobilePushInitResult(
      state: initState,
      fcmToken: initialToken,
    );
  }

  void emitForeground(MobilePushSignal signal) => _onForeground?.call(signal);
  void emitTap(MobilePushSignal signal) => _onTap?.call(signal);
  void emitTokenRefresh(String token) => _onTokenRefresh?.call(token);

  @override
  Future<void> showLocalZeroDataNotification({
    required String title,
    required String body,
    required MobilePushSignal signal,
  }) async {
    shownNotifications.add((title: title, body: body, signal: signal));
  }

  @override
  Future<void> dispose() async {}
}

class _FakeBiometricAuth implements MobileBiometricAuthenticator {
  _FakeBiometricAuth({
    this.availability = BiometricAvailability.biometricAndDeviceCredential,
    List<BiometricAuthResult>? results,
  }) : _results = List<BiometricAuthResult>.from(
          results ?? const [BiometricAuthResult.authenticated],
        );

  BiometricAvailability availability;
  final List<BiometricAuthResult> _results;
  int calls = 0;
  String? lastReason;

  @override
  bool get requiresLockOnThisPlatform => true;

  @override
  Future<BiometricAvailability> checkAvailability() async => availability;

  @override
  Future<BiometricAuthResult> authenticate({
    required String localizedReason,
  }) async {
    calls++;
    lastReason = localizedReason;
    if (_results.isEmpty) return BiometricAuthResult.failed;
    if (_results.length == 1) return _results.first;
    return _results.removeAt(0);
  }
}

class _PushTestBackend {
  final List<String> requests = [];
  final List<Map<String, dynamic>> registerBodies = [];
  int approvalsFetches = 0;
  final List<StreamController<List<int>>> _sse = [];

  NodeApi createApi(String url, String _) =>
      NodeApi(baseUrl: url, client: MockClient(_handle));

  Stream<List<int>> openSse(Uri _, Map<String, String> __) {
    final c = StreamController<List<int>>();
    _sse.add(c);
    return c.stream;
  }

  void close() {
    for (final c in _sse) {
      if (!c.isClosed) c.close();
    }
    _sse.clear();
  }

  Future<http.Response> _handle(http.Request req) async {
    final key = '${req.method} ${req.url.path}';
    requests.add(key);

    if (key == 'POST /api/v1/devices/register') {
      registerBodies.add(jsonDecode(req.body) as Map<String, dynamic>);
      return http.Response(
        jsonEncode({'device_id': 'dev_mob01', 'status': 'registered'}),
        200,
      );
    }

    if (key == 'GET /api/v1/devices') {
      return http.Response(
        jsonEncode({
          'devices': [
            {
              'device_id': 'dev_mob01',
              'wallet': _officer,
              'name': 'Pixel 9 Officer',
              'platform': 'android',
              'paired_at':
                  DateTime.utc(2026, 12, 15, 10).millisecondsSinceEpoch,
              'revoked': false,
              'has_fcm_token': true,
              'cert_sha256': _pin,
            },
          ],
          'active_count': 1,
          'revoked_count': 0,
        }),
        200,
      );
    }

    if (key == 'POST /api/v1/devices/dev_mob01/test-push') {
      return http.Response(
        jsonEncode({
          'device_id': 'dev_mob01',
          'status': 'sent',
          'payload': {'type': 'approval_pending', 'count': 1},
        }),
        200,
      );
    }

    if (key == 'GET /api/v1/approvals') {
      approvalsFetches++;
      return http.Response(
        jsonEncode({
          'items': [
            {
              'reportId': 'rep-push-01',
              'agreementId': 'agr-01',
              'assignmentId': 3,
              'state': 'pending_approval',
              'format': 'json',
              'contentHash':
                  '0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
              'toolCalls': 2,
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

    if (key == 'GET /api/v1/approvals/rep-push-01') {
      return http.Response(
        jsonEncode({
          'reportId': 'rep-push-01',
          'agreementId': 'agr-01',
          'assignmentId': 3,
          'state': 'pending_approval',
          'format': 'json',
          'contentHash':
              '0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb',
          'toolCalls': 2,
          'startedAt': '2026-12-15T10:00:00Z',
          'finishedAt': '2026-12-15T10:01:00Z',
        }),
        200,
      );
    }

    return http.Response('', 404);
  }
}

NodeMobileBinding _savedBinding() => NodeMobileBinding(
      nodeUrl: 'https://embassy.corp.local:8443',
      certSha256: _pin,
      deviceId: 'dev_mob01',
      wallet: _officer,
      nodeAddr: _nodeAddr,
      token: 'officer-device-jwt',
      expiresAt: DateTime.now().toUtc().add(const Duration(minutes: 25)),
      pairedAt: DateTime.now().toUtc(),
    );

void main() {
  setUp(() {
    Get.reset();
    Get.put(ThemeController(), permanent: true);
  });

  tearDown(Get.reset);

  group('F-MOB-02 Zero-data push payload invariants & GMS classification', () {
    test('enforces strict {type, count} payload and strips extra data', () {
      expect(
        MobilePushSignal.isStrictZeroDataMap(
          const {'type': 'approval_pending', 'count': 1},
        ),
        isTrue,
      );
      expect(
        MobilePushSignal.isStrictZeroDataMap(
          const {'type': 'approval_pending', 'count': '2'},
        ),
        isTrue,
      );
      expect(
        MobilePushSignal.isStrictZeroDataMap(
          const {
            'type': 'approval_pending',
            'count': 1,
            'summary': 'SECRET_REPORT_TEXT',
          },
        ),
        isFalse,
      );
      expect(
        MobilePushSignal.isStrictZeroDataMap(
          const {'type': 'report_ready', 'count': 1},
        ),
        isFalse,
      );
      expect(
        MobilePushSignal.isStrictZeroDataMap(
          const {'type': 'approval_pending', 'count': 0},
        ),
        isFalse,
      );

      final parsed = MobilePushSignal.tryParseZeroData(
        const {
          'type': 'approval_pending',
          'count': '1',
          'report_id': 'should-never-surface',
        },
      );
      expect(parsed, isNotNull);
      expect(
        parsed!.toZeroDataMap(),
        {'type': 'approval_pending', 'count': '1'},
      );
      expect(parsed.toZeroDataJson(), '{"type":"approval_pending","count":1}');

      final (titleTr, bodyTr) =
          formatZeroDataBackgroundCopy(parsed, languageCode: 'tr');
      expect(titleTr, 'Embassy Onaylayıcı');
      expect(bodyTr, '1 rapor onay bekliyor');
      expect(bodyTr.contains('should-never-surface'), isFalse);

      final (titleEn, bodyEn) =
          formatZeroDataBackgroundCopy(parsed, languageCode: 'en');
      expect(titleEn, 'Embassy Approver');
      expect(bodyEn, '1 report awaiting approval');
    });

    test('classifies missing Google Play Services cleanly (Risk #6)', () {
      expect(
        classifyPushInitFailure(Exception('SERVICE_MISSING: Play Services')),
        MobilePushTransportState.unavailableNoPlayServices,
      );
      expect(
        classifyPushInitFailure(Exception('MISSING_INSTANCEID_SERVICE')),
        MobilePushTransportState.unavailableNoPlayServices,
      );
      expect(
        classifyPushInitFailure(Exception('No Firebase App [DEFAULT] created')),
        MobilePushTransportState.notConfigured,
      );
    });
  });

  group('F-MOB-02 Zero-data FCM delivery, token sync & GMS fallback', () {
    testWidgets(
      'registers FCM token, handles zero-data push without leaking content, and refreshes queue on tap',
      (t) async {
        t.view.physicalSize = const Size(360, 780);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final backend = _PushTestBackend();
        final push = _FakePushClient();
        final lock = MobileLockController(enforceLock: false);
        final controller = EmbassyMobileController(
          storage: MemoryMobilePairingStorage(_savedBinding()),
          apiFactory: backend.createApi,
          sseOpenerFactory: (_, __) => backend.openSse,
          pushClient: push,
          lockController: lock,
        );
        await controller.restore();

        expect(backend.requests, contains('POST /api/v1/devices/register'));
        expect(
          backend.registerBodies.last['fcm_token'],
          'fcm-token-initial-01',
        );
        expect(controller.pushStatus.tokenRegistered, isTrue);

        // Token rotation syncs updated token to the node.
        push.emitTokenRefresh('fcm-token-rotated-02');
        await t.pump();
        expect(
          backend.registerBodies.last['fcm_token'],
          'fcm-token-rotated-02',
        );

        await t.pumpWidget(
          EmbassyMobileApp(
            controller: controller,
            locale: const Locale('tr'),
          ),
        );
        await t.pump();
        await t.pump(const Duration(milliseconds: 250));
        expect(backend.approvalsFetches, 1);

        // Foreground zero-data push arrives -> shows "1 rapor onay bekliyor"
        // locally and reloads pending approvals from node over JWT.
        push.emitForeground(
          MobilePushSignal(
            type: MobilePushSignalType.approvalPending,
            count: 1,
            receivedAt: DateTime.now().toUtc(),
          ),
        );
        await t.pump();
        await t.pump(const Duration(milliseconds: 250));

        expect(push.shownNotifications, hasLength(1));
        expect(push.shownNotifications.first.body, '1 rapor onay bekliyor');
        expect(backend.approvalsFetches, greaterThanOrEqualTo(2));

        // Open detail screen, then simulate tapping notification -> returns to
        // /approvals and refreshes queue over JWT.
        await t.tap(find.byType(NodeApprovalRow));
        await t.pump();
        await t.pump(const Duration(milliseconds: 250));
        expect(find.byType(NodeMobileApprovalDetailScreen), findsOneWidget);

        final beforeTapFetches = backend.approvalsFetches;
        push.emitTap(
          MobilePushSignal(
            type: MobilePushSignalType.approvalPending,
            count: 2,
            receivedAt: DateTime.now().toUtc(),
          ),
        );
        await t.pump();
        await t.pump(const Duration(milliseconds: 250));

        expect(find.byType(NodeApprovalsScreen), findsOneWidget);
        expect(backend.approvalsFetches, greaterThan(beforeTapFetches));

        backend.close();
        controller.dispose();
      },
    );

    testWidgets(
      'degrades cleanly to TLS SSE fallback on devices without Google Play Services',
      (t) async {
        t.view.physicalSize = const Size(360, 780);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final backend = _PushTestBackend();
        final push = _FakePushClient(
          initState: MobilePushTransportState.unavailableNoPlayServices,
          initialToken: null,
        );
        final controller = EmbassyMobileController(
          storage: MemoryMobilePairingStorage(_savedBinding()),
          apiFactory: backend.createApi,
          sseOpenerFactory: (_, __) => backend.openSse,
          pushClient: push,
          lockController: MobileLockController(enforceLock: false),
        );
        await controller.restore();

        await t.pumpWidget(
          EmbassyMobileApp(
            controller: controller,
            locale: const Locale('tr'),
          ),
        );
        await t.pump();
        await t.pump(const Duration(milliseconds: 250));

        expect(controller.pushStatus.isGmsFallback, isTrue);
        expect(find.textContaining('Google Play Services'), findsOneWidget);
        expect(find.byType(NodeApprovalsScreen), findsOneWidget);

        backend.close();
        controller.dispose();
      },
    );
  });

  group('F-MOB-02 Unbypassable biometric & device PIN lock gate', () {
    testWidgets(
      'blocks approval UI on launch, rejects failed/cancelled auth, unlocks with PIN fallback, and re-locks on background pause',
      (t) async {
        t.view.physicalSize = const Size(360, 780);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final backend = _PushTestBackend();
        final auth = _FakeBiometricAuth(
          availability: BiometricAvailability.deviceCredentialOnly,
          results: const [
            BiometricAuthResult.failed,
            BiometricAuthResult.cancelled,
            BiometricAuthResult.authenticated,
            BiometricAuthResult.failed,
            BiometricAuthResult.authenticated,
          ],
        );
        final lock = MobileLockController(
          authenticator: auth,
          enforceLock: true,
        );
        final controller = EmbassyMobileController(
          storage: MemoryMobilePairingStorage(_savedBinding()),
          apiFactory: backend.createApi,
          sseOpenerFactory: (_, __) => backend.openSse,
          lockController: lock,
        );
        await controller.restore();

        // Starts locked before first frame.
        expect(lock.isLocked, isTrue);

        await t.pumpWidget(
          EmbassyMobileApp(
            controller: controller,
            locale: const Locale('tr'),
          ),
        );
        await t.pump();
        await t.pump(const Duration(milliseconds: 200));

        // 1. Initial auto-prompt failed -> STILL LOCKED; protected approvals
        //    screen is NOT in the widget tree at all.
        expect(auth.calls, 1);
        expect(lock.isLocked, isTrue);
        expect(find.byType(NodeApprovalsScreen), findsNothing);
        expect(find.text('Embassy Onaylayıcı kilitli'), findsOneWidget);
        expect(find.textContaining('Doğrulama başarısız'), findsOneWidget);

        // 2. Retry cancelled -> STILL LOCKED (unbypassable).
        await t.tap(find.text('Biyometrik veya PIN ile aç'));
        await t.pump();
        await t.pump(const Duration(milliseconds: 200));
        expect(lock.isLocked, isTrue);
        expect(find.byType(NodeApprovalsScreen), findsNothing);
        expect(find.textContaining('iptal edildi'), findsOneWidget);

        // 3. Retry authenticated via device PIN fallback -> unlocks approvals!
        await t.tap(find.text('Biyometrik veya PIN ile aç'));
        await t.pump();
        await t.pump(const Duration(milliseconds: 250));
        expect(lock.isLocked, isFalse);
        expect(find.byType(NodeApprovalsScreen), findsOneWidget);

        // 4. App goes to background (paused) -> IMMEDIATELY re-locks and
        //    removes approval UI from tree!
        t.binding.handleAppLifecycleStateChanged(AppLifecycleState.paused);
        await t.pump();
        expect(lock.isLocked, isTrue);
        expect(find.byType(NodeApprovalsScreen), findsNothing);

        // 5. Returning to foreground (resumed) re-prompts; failed attempt keeps
        //    it locked until authenticated again.
        t.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
        await t.pump();
        await t.pump(const Duration(milliseconds: 200));
        expect(lock.isLocked, isTrue);
        expect(find.byType(NodeApprovalsScreen), findsNothing);

        await t.tap(find.text('Biyometrik veya PIN ile aç'));
        await t.pump();
        await t.pump(const Duration(milliseconds: 250));
        expect(lock.isLocked, isFalse);
        expect(find.byType(NodeApprovalsScreen), findsOneWidget);

        backend.close();
        controller.dispose();
      },
    );

    testWidgets(
      'stays unbypassably locked when device has neither biometrics nor PIN configured',
      (t) async {
        final auth = _FakeBiometricAuth(
          availability: BiometricAvailability.unavailable,
        );
        final lock = MobileLockController(
          authenticator: auth,
          enforceLock: true,
        );
        final ok = await lock.unlock(localizedReason: 'test');
        expect(ok, isFalse);
        expect(lock.isLocked, isTrue);
        expect(lock.lastResult, BiometricAuthResult.unavailable);
        expect(auth.calls, 0);
        lock.dispose();
      },
    );
  });

  group('F-MOB-02 Web dashboard test push button', () {
    testWidgets(
      'sends zero-data test push from NodePairedDevicesSection',
      (t) async {
        t.view.physicalSize = const Size(1280, 900);
        t.view.devicePixelRatio = 1;
        addTearDown(t.view.reset);

        final backend = _PushTestBackend();
        final api = backend.createApi('https://embassy.corp.local:8443', '');

        await t.pumpWidget(
          MaterialApp(
            locale: const Locale('en'),
            theme: AppTheme.lightTheme,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(
              body: SingleChildScrollView(
                child: NodePairedDevicesSection(api: api),
              ),
            ),
          ),
        );
        await t.pumpAndSettle();

        expect(find.text('Test push'), findsOneWidget);
        await t.tap(find.text('Test push'));
        await t.pumpAndSettle();

        expect(
          backend.requests,
          contains('POST /api/v1/devices/dev_mob01/test-push'),
        );
        expect(
          find.text('Zero-data test push sent (1 pending signal).'),
          findsOneWidget,
        );

        backend.close();
        api.close();
      },
    );
  });
}
