// Approval-only Embassy Mobile Approver app & controller (EPIC 9, F-MOB-01..03).
//
// Shares the same Flutter codebase (`agent_tale_embassy_ui` + `agent_tale_core`)
// as the web dashboard, but mounts ONLY the mobile pairing & approval flow:
//   /pair           -> QR pairing + TLS cert SHA-256 pinning
//   /approvals      -> Officer approval queue (live SSE + zero-data FCM push)
//   /approvals/:id  -> Compact summary + badges + reportHash + WalletConnect
//                      EIP-712 Approve & Sign in <= 3 actions (no raw body)
//
// Protected on every app launch & background resume by [EmbassyMobileLockGate]
// (`local_auth` biometrics with automatic device PIN fallback).
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:get/get.dart';
import 'package:go_router/go_router.dart';

import '../model/node/node_mobile_models.dart';
import '../model/node/node_models.dart';
import '../model/node/node_push_models.dart';
import '../service/node/mobile_biometric_lock.dart';
import '../service/node/mobile_pairing_storage.dart';
import '../service/node/mobile_push_service.dart';
import '../service/node/mobile_walletconnect_wallet.dart';
import '../service/node/node_api.dart';
import '../service/node/node_api_devices.dart';
import '../service/node/node_event_stream.dart';
import '../service/node/node_session.dart';
import '../service/node/node_wallet.dart';
import '../service/node/pinned_http_client.dart';
import 'node_app.dart';
import 'screen/node/node_approvals_screen.dart';
import 'screen/node/node_mobile_approval_detail_screen.dart';
import 'screen/node/node_mobile_pair_screen.dart';
import 'widget/node/node_devices_widgets.dart';
import 'widget/node/node_mobile_lock_gate.dart';
import 'widget/node/node_scope.dart';

/// Factory for creating a certificate-pinned [NodeApi] (injectable for tests).
typedef MobileNodeApiFactory = NodeApi Function(
  String nodeUrl,
  String certSha256,
);

/// Factory for creating a certificate-pinned [SseOpener] (injectable for tests).
typedef MobileSseOpenerFactory = SseOpener Function(
  String nodeUrl,
  String certSha256,
);

/// Coordinates persisted mobile device binding, certificate-pinned [NodeApi]
/// creation, Officer [NodeSession], live approval SSE stream, zero-data FCM
/// push registration/handling (with GMS-less SSE fallback), and automatic
/// unpair when the node returns `401 DEVICE_REVOKED`.
class EmbassyMobileController extends ChangeNotifier {
  EmbassyMobileController({
    required this.storage,
    MobileNodeApiFactory? apiFactory,
    MobileSseOpenerFactory? sseOpenerFactory,
    MobilePushClient? pushClient,
    MobileLockController? lockController,
    NodeWallet? wallet,
  })  : _apiFactory = apiFactory ?? _defaultPinnedApiFactory,
        _sseOpenerFactory = sseOpenerFactory ?? _defaultPinnedSseFactory,
        _pushClient = pushClient,
        _wallet = wallet ?? createDefaultMobileWallet(),
        lockController = lockController ?? MobileLockController();

  final MobilePairingStorage storage;
  final MobileNodeApiFactory _apiFactory;
  final MobileSseOpenerFactory _sseOpenerFactory;
  final MobilePushClient? _pushClient;
  final NodeWallet _wallet;

  /// WalletConnect v2 / injected [NodeWallet] used for Officer EIP-712 signing.
  NodeWallet get wallet => _wallet;

  /// Biometric / device-PIN lock state guarding this mobile approver instance.
  final MobileLockController lockController;

  /// Incremented whenever a zero-data FCM push arrives or is tapped so the
  /// approval queue immediately fetches fresh summaries using its JWT.
  final ValueNotifier<int> approvalsRefreshTrigger = ValueNotifier<int>(0);

  /// Emits when the Officer taps a zero-data notification so the router focuses
  /// `/approvals` and loads fresh reports from the node.
  final StreamController<MobilePushSignal> _notificationTaps =
      StreamController<MobilePushSignal>.broadcast();

  bool _restored = false;
  bool _pushInitialized = false;
  bool _disposed = false;
  NodeMobileBinding? _binding;
  NodeSession? _session;
  NodeEventStream? _events;
  String? _statusBannerCode;
  bool? _revocationConfirmed;
  bool? get revocationConfirmed => _revocationConfirmed;
  bool _revoking = false;
  String? _fcmToken;
  String _language = 'en';
  MobilePushStatus _pushStatus = const MobilePushStatus(
    state: MobilePushTransportState.unsupportedPlatform,
  );

  bool get restored => _restored;
  NodeMobileBinding? get binding => _binding;
  NodeSession? get session => _session;
  NodeEventStream? get events => _events;
  String? get statusBannerCode => _statusBannerCode;
  String? get fcmToken => _fcmToken;
  MobilePushStatus get pushStatus => _pushStatus;
  Stream<MobilePushSignal> get notificationTaps => _notificationTaps.stream;
  bool get isPaired =>
      _binding != null && _session != null && _session!.signedIn;

  static NodeApi _defaultPinnedApiFactory(String nodeUrl, String certSha256) {
    final host = Uri.tryParse(nodeUrl)?.host ?? '';
    return NodeApi(
      baseUrl: nodeUrl,
      client: createPinnedHttpClient(host: host, certSha256: certSha256),
    );
  }

  static SseOpener _defaultPinnedSseFactory(String nodeUrl, String certSha256) {
    final host = Uri.tryParse(nodeUrl)?.host ?? '';
    return createPinnedSseOpener(host: host, certSha256: certSha256);
  }

  void setLanguage(String lang) {
    _language = lang;
    _session?.api.language = lang;
  }

  /// Loads any previously persisted device binding from secure storage and
  /// initializes the optional zero-data FCM push receiver.
  Future<void> restore() async {
    if (_restored || _disposed) return;
    final saved = await storage.read();
    if (_disposed) return;
    if (saved != null) {
      _activateBinding(saved);
    }
    _restored = true;
    notifyListeners();
    await initPush();
  }

  /// Initializes the zero-data FCM push client (gracefully handling devices
  /// without Google Play Services) and syncs any obtained token to the node.
  Future<void> initPush() async {
    final client = _pushClient;
    if (client == null || _pushInitialized || _disposed) return;
    _pushInitialized = true;
    _pushStatus = _pushStatus.copyWith(
      state: MobilePushTransportState.initializing,
    );
    notifyListeners();

    final res = await client.init(
      onForegroundSignal: _handleForegroundPush,
      onNotificationTap: _handleNotificationTap,
      onTokenRefresh: _handleTokenRefresh,
    );
    if (_disposed) return;

    _fcmToken = res.fcmToken;
    _pushStatus = _pushStatus.copyWith(state: res.state);
    notifyListeners();

    if (res.fcmToken != null && res.fcmToken!.isNotEmpty) {
      await _syncFcmTokenToNode(res.fcmToken!);
    }
    if (res.initialTapSignal != null) {
      _handleNotificationTap(res.initialTapSignal!);
    }
  }

  Future<void> _handleForegroundPush(MobilePushSignal signal) async {
    if (_disposed) return;
    _pushStatus = _pushStatus.copyWith(lastSignal: signal);
    final (title, body) = formatZeroDataBackgroundCopy(
      signal,
      languageCode: _language,
    );
    await _pushClient?.showLocalZeroDataNotification(
      title: title,
      body: body,
      signal: signal,
    );
    approvalsRefreshTrigger.value++;
    notifyListeners();
  }

  void _handleNotificationTap(MobilePushSignal signal) {
    if (_disposed) return;
    _pushStatus = _pushStatus.copyWith(lastSignal: signal);
    approvalsRefreshTrigger.value++;
    if (!_notificationTaps.isClosed) {
      _notificationTaps.add(signal);
    }
    notifyListeners();
  }

  Future<void> _handleTokenRefresh(String token) async {
    if (_disposed) return;
    _fcmToken = token;
    await _syncFcmTokenToNode(token);
  }

  Future<void> _syncFcmTokenToNode(String token) async {
    final current = _binding;
    final api = _session?.api;
    if (_disposed || current == null || api == null || token.trim().isEmpty) {
      return;
    }
    final res = await api.registerDevicePush(
      deviceId: current.deviceId,
      fcmToken: token,
    );
    if (_disposed) return;
    if (res.ok) {
      _pushStatus = _pushStatus.copyWith(tokenRegistered: true);
      notifyListeners();
    }
  }

  /// Redeems a scanned/pasted QR payload over a certificate-pinned HTTP client,
  /// attaches any active FCM token, persists the resulting device binding, and
  /// opens the Officer approval flow.
  Future<NodeError?> pairWithPayload(
    EmbassyPairingPayload payload, {
    String? deviceName,
    String? deviceId,
    String? fcmToken,
  }) async {
    final effectiveFcm = (fcmToken ?? _fcmToken ?? '').trim();
    final api = _apiFactory(payload.nodeUrl, payload.certSha256)
      ..language = _language;
    final res = await api.redeemDevicePairCode(
      code: payload.code,
      nodeUrl: payload.nodeUrl,
      certSha256: payload.certSha256,
      deviceId: deviceId,
      deviceName: deviceName,
      fcmToken: effectiveFcm.isEmpty ? null : effectiveFcm,
    );
    if (!res.ok || res.data == null) {
      api.close();
      return res.error ?? const NodeError(status: 0);
    }
    final binding = res.data!;
    await storage.write(binding);
    if (_disposed) {
      api.close();
      return null;
    }
    _statusBannerCode = null;
    _revocationConfirmed = null;
    if (effectiveFcm.isNotEmpty) {
      _pushStatus = _pushStatus.copyWith(tokenRegistered: true);
    }
    _activateBinding(binding, existingApi: api);
    _restored = true;
    notifyListeners();
    return null;
  }

  /// Keep the session available for retry unless the user opts out locally.
  Future<NodeError?> revokeAndUnpair() async {
    final current = _binding;
    final session = _session;
    if (_revoking || current == null || session == null) return null;
    _revoking = true;
    try {
      final result = await session.api.revokeDevice(current.deviceId);
      // A 401 can independently end the session while DELETE is in flight.
      if (_disposed || session != _session) return null;
      if (!result.ok) return result.error;
      await _clearPairing(revoked: true);
      return null;
    } finally {
      _revoking = false;
    }
  }

  Future<void> _clearPairing({required bool revoked}) async {
    final w = _wallet;
    if (w is MobileSigningWallet) {
      await w.disconnect();
    }
    await storage.clear();
    if (_disposed) return;
    _revocationConfirmed = revoked;
    _statusBannerCode = null;
    _pushStatus = _pushStatus.copyWith(tokenRegistered: false);
    _teardownSession();
    notifyListeners();
  }

  void _activateBinding(NodeMobileBinding binding, {NodeApi? existingApi}) {
    _teardownSession();
    final api = existingApi ?? _apiFactory(binding.nodeUrl, binding.certSha256);
    api.language = _language;

    final session = NodeSession(api: api, wallet: _wallet);
    session.bindPairedDevice(
      token: binding.token,
      wallet: binding.wallet,
      nodeAddr: binding.nodeAddr,
      deviceId: binding.deviceId,
      expiresAt: binding.expiresAt,
    );

    final events = NodeEventStream(
      api: api,
      types: const {'report.pending', 'report.decided', 'run.finished'},
      opener: _sseOpenerFactory(binding.nodeUrl, binding.certSha256),
    );
    bindNodeEvents(session, events);

    _binding = binding;
    _session = session;
    _events = events;

    session.addListener(_onSessionChanged);
  }

  void _onSessionChanged() {
    final session = _session;
    final binding = _binding;
    if (_disposed || session == null || binding == null) return;
    if (!session.signedIn) {
      _statusBannerCode = session.lastSignOutErrorCode;
      _pushStatus = _pushStatus.copyWith(tokenRegistered: false);
      final w = _wallet;
      if (w is MobileSigningWallet) {
        unawaited(w.disconnect());
      }
      storage.clear();
      _teardownSession(deferSessionDispose: true);
      notifyListeners();
      return;
    }
    // Persist refreshed short-lived Officer JWT back into secure storage.
    final tok = session.api.token;
    final exp = session.expiresAt;
    if (tok != null && tok.isNotEmpty && tok != binding.token && exp != null) {
      final updated = binding.copyWith(token: tok, expiresAt: exp);
      _binding = updated;
      storage.write(updated);
    }
  }

  void _teardownSession({bool deferSessionDispose = false}) {
    final session = _session;
    final events = _events;
    _session = null;
    _events = null;
    _binding = null;
    if (session != null) {
      session.removeListener(_onSessionChanged);
      session.api.close();
      if (deferSessionDispose) {
        Future<void>.microtask(session.dispose);
      } else {
        session.dispose();
      }
    }
    events?.dispose();
  }

  @override
  void dispose() {
    _disposed = true;
    _teardownSession();
    _pushClient?.dispose();
    approvalsRefreshTrigger.dispose();
    _notificationTaps.close();
    lockController.dispose();
    super.dispose();
  }
}

/// Redirect rule enforcing approval-only mobile routing:
/// - Unpaired -> strictly `/pair`
/// - Paired   -> strictly `/approvals` or `/approvals/:id`
String? mobileApproverRedirect(
  EmbassyMobileController controller,
  String location,
) {
  if (!controller.isPaired) {
    return location == '/pair' ? null : '/pair';
  }
  if (location == '/approvals' || location.startsWith('/approvals/')) {
    return null;
  }
  return '/approvals';
}

/// Builds the approval-only [GoRouter] for `main_mobile.dart` (F-MOB-01..02).
GoRouter buildMobileApproverRouter(
  EmbassyMobileController controller, {
  QrScannerBuilder? scannerBuilder,
}) =>
    GoRouter(
      initialLocation: controller.isPaired ? '/approvals' : '/pair',
      refreshListenable: controller,
      redirect: (_, state) =>
          mobileApproverRedirect(controller, state.matchedLocation),
      routes: [
        GoRoute(
          path: '/pair',
          pageBuilder: (_, state) => AppTransitions.page(
            state,
            NodeMobilePairScreen(
              controller: controller,
              scannerBuilder: scannerBuilder,
            ),
          ),
        ),
        ShellRoute(
          builder: (_, __, child) {
            final binding = controller.binding;
            final session = controller.session;
            final events = controller.events;
            if (binding == null || session == null || events == null) {
              return child;
            }
            return ListenableBuilder(
              listenable: controller,
              builder: (_, __) => NodeScope(
                session: session,
                events: events,
                child: NodeMobileShell(
                  binding: binding,
                  pushStatus: controller.pushStatus,
                  onLockNow: controller.lockController.enforceLock
                      ? () => controller.lockController.lockNow(force: true)
                      : null,
                  onRevokeAndUnpair: controller.revokeAndUnpair,
                  onLocalSignOut: () =>
                      controller._clearPairing(revoked: false),
                  child: child,
                ),
              ),
            );
          },
          routes: [
            GoRoute(
              path: '/approvals',
              pageBuilder: (_, state) => AppTransitions.page(
                state,
                NodeApprovalsScreen(
                  showPairDeviceAction: false,
                  refreshTrigger: controller.approvalsRefreshTrigger,
                ),
              ),
              routes: [
                GoRoute(
                  path: ':id',
                  pageBuilder: (_, state) {
                    final id = state.pathParameters['id'] ?? '';
                    return AppTransitions.page(
                      state,
                      NodeMobileApprovalDetailScreen(
                        key: ValueKey(id),
                        id: id,
                        onDecisionCompleted: () =>
                            controller.approvalsRefreshTrigger.value++,
                      ),
                    );
                  },
                ),
              ],
            ),
          ],
        ),
      ],
    );

/// Root widget for the Android/mobile Embassy Approver entry point
/// (`apps/web/lib/main_mobile.dart`).
class EmbassyMobileApp extends StatefulWidget {
  const EmbassyMobileApp({
    super.key,
    required this.controller,
    this.locale,
    this.scannerBuilder,
    this.autoPromptLock = true,
  });

  final EmbassyMobileController controller;
  final Locale? locale;
  final QrScannerBuilder? scannerBuilder;
  final bool autoPromptLock;

  @override
  State<EmbassyMobileApp> createState() => _EmbassyMobileAppState();
}

class _EmbassyMobileAppState extends State<EmbassyMobileApp> {
  late final GoRouter _router = buildMobileApproverRouter(
    widget.controller,
    scannerBuilder: widget.scannerBuilder,
  );
  StreamSubscription<MobilePushSignal>? _tapSub;

  @override
  void initState() {
    super.initState();
    _tapSub = widget.controller.notificationTaps.listen((_) {
      if (widget.controller.isPaired) {
        _router.go('/approvals');
      }
    });
  }

  @override
  void dispose() {
    _tapSub?.cancel();
    _router.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final themeCtrl = Get.isRegistered<ThemeController>()
        ? ThemeController.to
        : Get.put(ThemeController(), permanent: true);

    return Obx(
      () => MaterialApp.router(
        scaffoldMessengerKey: SnackBarService.messengerKey,
        onGenerateTitle: (context) => context.l10n.embassyMobAppTitle,
        locale: widget.locale,
        theme: themeCtrl.lightSlotTheme,
        darkTheme: AppTheme.darkTheme,
        themeMode: themeCtrl.materialMode,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        routerConfig: _router,
        builder: (context, child) {
          widget.controller
              .setLanguage(Localizations.localeOf(context).languageCode);
          return Scaffold(
            body: SafeArea(
              child: EmbassyMobileLockGate(
                controller: widget.controller.lockController,
                autoPromptOnLaunch: widget.autoPromptLock,
                child: child!,
              ),
            ),
          );
        },
      ),
    );
  }
}
