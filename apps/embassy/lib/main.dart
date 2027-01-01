// Embassy node dashboard — standalone app (F-FND-01, F-UI-01..03, ADR-K13
// amendment 2026-12-17). A thin shell over agent_tale_embassy_ui; Agent Tale
// mounts the same screens at /embassy. The node image serves this build.
//
//   cd apps/embassy && flutter build web \
//       --dart-define=EMBASSY_NODE_URL=https://node.example:8443
//
// Talks to the node's own dashboard API (gateway :8443), not to the Agent
// Tale platform: wallet login on the node (nonce → personal_sign → verify),
// the node's JWT and roles, its live event stream. Without EMBASSY_NODE_URL
// the page's own origin is the node (the node serves the dashboard). From
// another origin the node must list it in EMBASSY_CORS_ORIGINS.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';
import 'package:flutter/material.dart';
import 'package:get/get.dart';
import 'package:google_fonts/google_fonts.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  // Strict CSP + on-prem privacy (F-UI-19, NFR-K4): never fetch Google Fonts
  // over the public internet at runtime; rely on bundled/system fonts.
  GoogleFonts.config.allowRuntimeFetching = false;
  installErrorHandlers();
  usePathUrlStrategy();
  await Get.put(LocaleController(), permanent: true).restore();

  try {
    await WalletService.instance.init();
  } catch (e, st) {
    FlutterError.reportError(
      FlutterErrorDetails(exception: e, stack: st, library: 'embassy boot'),
    );
  }
  Get.put(ThemeController(), permanent: true);

  final storage = createBrowserNodeSessionStorage();
  // Session restoration sends a refresh before MaterialApp mounts.
  final locale = LocaleController.to.selected.value ??
      basicLocaleListResolution(
        WidgetsBinding.instance.platformDispatcher.locales,
        AppLocalizations.supportedLocales,
      );
  final api = NodeApi(
    baseUrl: defaultNodeBaseUrl(),
    language: locale.languageCode,
  );
  final session = NodeSession(
    api: api,
    storage: storage,
    wallet: _nodeWallet(),
  )..restore();
  final events = NodeEventStream(api: api);
  bindNodeEvents(session, events);

  runApp(EmbassyNodeApp(session: session, events: events));
}

/// With Google sign-in when the node image is built with both values.
NodeWallet _nodeWallet() {
  const googleClientId = String.fromEnvironment('GOOGLE_CLIENT_ID');
  const walletApi = String.fromEnvironment('EMBASSY_WALLET_API_URL');
  if (googleClientId == '' || walletApi == '') {
    return const BrowserNodeWallet();
  }
  // The analyzer sees both values empty.
  // ignore: avoid_redundant_argument_values
  return GoogleNodeWallet(apiUrl: walletApi, googleClientId: googleClientId);
}

class EmbassyNodeApp extends StatefulWidget {
  const EmbassyNodeApp({
    super.key,
    required this.session,
    required this.events,
  });

  final NodeSession session;
  final NodeEventStream events;

  @override
  State<EmbassyNodeApp> createState() => _EmbassyNodeAppState();
}

class _EmbassyNodeAppState extends State<EmbassyNodeApp> {
  late final _router = buildNodeRouter(widget.session);

  @override
  Widget build(BuildContext context) {
    final themeCtrl = ThemeController.to;
    return Obx(
      () => MaterialApp.router(
        scaffoldMessengerKey: SnackBarService.messengerKey,
        onGenerateTitle: (context) =>
            LocaleController.documentTitle(context, embassy: true),
        theme: NodeDesign.themeFor(
          themeCtrl.variant.value.usesParchmentShell
              ? AppColors.light
              : AppColors.midnight,
        ),
        darkTheme: NodeDesign.themeFor(AppColors.dark),
        themeMode: themeCtrl.materialMode,
        locale: Get.isRegistered<LocaleController>()
            ? LocaleController.to.selected.value
            : null,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        routerConfig: _router,
        builder: (context, child) {
          // Node error copy follows the UI language (Accept-Language).
          widget.session.api.language = Localizations.localeOf(
            context,
          ).languageCode;
          return NodeScope(
            session: widget.session,
            events: widget.events,
            // NodeDesign above the navigator: dialogs and sheets open on the
            // root route, outside the screens' own NodeDesign, and would ask for
            // the core theme's Inter — not bundled here, runtime fetching is off
            // (CSP), so their text rendered blank.
            child: NodeDesign(
              child: SnackBarHost(
                resizeForKeyboard: true,
                child: SafeArea(child: child!),
              ),
            ),
          );
        },
      ),
    );
  }
}
