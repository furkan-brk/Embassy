// Approval-only Embassy Mobile Approver app & controller (EPIC 9, F-MOB-01).
//
// Shares the same Flutter codebase (`agent_tale_embassy_ui` + `agent_tale_core`)
// as the web dashboard, but mounts ONLY the mobile pairing & approval flow:
//   /pair           -> QR pairing + TLS cert SHA-256 pinning
//   /approvals      -> Officer approval queue (live SSE over pinned TLS)
//   /approvals/:id  -> Compact summary + badges + reportHash (no raw body)
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:get/get.dart';
import 'package:go_router/go_router.dart';

import '../model/node/node_mobile_models.dart';
import '../model/node/node_models.dart';
import '../service/node/mobile_pairing_storage.dart';
import '../service/node/node_api.dart';
import '../service/node/node_api_devices.dart';
import '../service/node/node_event_stream.dart';
import '../service/node/node_session.dart';
import '../service/node/pinned_http_client.dart';
import 'node_app.dart';
import 'screen/node/node_approvals_screen.dart';
import 'screen/node/node_mobile_approval_detail_screen.dart';
import 'screen/node/node_mobile_pair_screen.dart';
import 'widget/node/node_devices_widgets.dart';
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
/// creation, Officer [NodeSession], live approval SSE stream, and automatic
/// unpair when the node returns `401 DEVICE_REVOKED`.
class EmbassyMobileController extends ChangeNotifier {
  EmbassyMobileController({
    required this.storage,
    MobileNodeApiFactory? apiFactory,
    MobileSseOpenerFactory? sseOpenerFactory,
  })  : _apiFactory = apiFactory ?? _defaultPinnedApiFactory,
        _sseOpenerFactory = sseOpenerFactory ?? _defaultPinnedSseFactory;

  final MobilePairingStorage storage;
  final MobileNodeApiFactory _apiFactory;
  final MobileSseOpenerFactory _sseOpenerFactory;

  bool _restored = false;
  bool _disposed = false;
  NodeMobileBinding? _binding;
  NodeSession? _session;
  NodeEventStream? _events;
  String? _statusBannerCode;
  String _language = 'en';

  bool get restored => _restored;
  NodeMobileBinding? get binding => _binding;
  NodeSession? get session => _session;
  NodeEventStream? get events => _events;
  String? get statusBannerCode => _statusBannerCode;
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

  /// Loads any previously persisted device binding from secure storage.
  Future<void> restore() async {
    if (_restored || _disposed) return;
    final saved = await storage.read();
    if (_disposed) return;
    if (saved != null) {
      _activateBinding(saved);
    }
    _restored = true;
    notifyListeners();
  }

  /// Redeems a scanned/pasted QR payload over a certificate-pinned HTTP client,
  /// persists the resulting device binding, and opens the Officer approval flow.
  Future<NodeError?> pairWithPayload(
    EmbassyPairingPayload payload, {
    String? deviceName,
    String? deviceId,
    String? fcmToken,
  }) async {
    final api = _apiFactory(payload.nodeUrl, payload.certSha256)
      ..language = _language;
    final res = await api.redeemDevicePairCode(
      code: payload.code,
      nodeUrl: payload.nodeUrl,
      certSha256: payload.certSha256,
      deviceId: deviceId,
      deviceName: deviceName,
      fcmToken: fcmToken,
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
    _activateBinding(binding, existingApi: api);
    _restored = true;
    notifyListeners();
    return null;
  }

  /// Revokes the paired `device_id` on the node (best-effort if online), clears
  /// local keystore credentials, and returns the app to `/pair`.
  Future<void> revokeAndUnpair() async {
    final current = _binding;
    final api = _session?.api;
    if (current != null && api != null) {
      await api.revokeDevice(current.deviceId);
    }
    await storage.clear();
    _statusBannerCode = null;
    _teardownSession();
    notifyListeners();
  }

  void _activateBinding(NodeMobileBinding binding, {NodeApi? existingApi}) {
    _teardownSession();
    final api = existingApi ?? _apiFactory(binding.nodeUrl, binding.certSha256);
    api.language = _language;

    final session = NodeSession(api: api);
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

/// Builds the approval-only [GoRouter] for `main_mobile.dart` (F-MOB-01).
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
            return NodeScope(
              session: session,
              events: events,
              child: NodeMobileShell(
                binding: binding,
                onRevokeAndUnpair: controller.revokeAndUnpair,
                child: child,
              ),
            );
          },
          routes: [
            GoRoute(
              path: '/approvals',
              pageBuilder: (_, state) => AppTransitions.page(
                state,
                const NodeApprovalsScreen(showPairDeviceAction: false),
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
  });

  final EmbassyMobileController controller;
  final Locale? locale;
  final QrScannerBuilder? scannerBuilder;

  @override
  State<EmbassyMobileApp> createState() => _EmbassyMobileAppState();
}

class _EmbassyMobileAppState extends State<EmbassyMobileApp> {
  late final GoRouter _router = buildMobileApproverRouter(
    widget.controller,
    scannerBuilder: widget.scannerBuilder,
  );

  @override
  void dispose() {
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
          return Scaffold(body: SafeArea(child: child!));
        },
      ),
    );
  }
}
