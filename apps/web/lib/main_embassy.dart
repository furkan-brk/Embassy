// Embassy-only entry point (F-FND-01, plan §3.4, ADR-K13).
//
//   flutter build web -t lib/main_embassy.dart
//
// Boots the same services as main.dart but mounts only the Embassy console
// (agent_tale_embassy_ui's EmbassyPanel: node, links, send, inbox, policies,
// audit) — no marketplace, credits or Agent Tale shell. The session is the
// one the platform app stored for this origin; until the node dashboard API
// (:8443) takes over login (F-UI-02/03), sign in through the main app.
import 'package:flutter/material.dart';
import 'package:get/get.dart';
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/agent_tale_embassy_ui.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  installErrorHandlers();
  usePathUrlStrategy();

  try {
    await Future.wait([
      ApiService.instance.init(),
      WalletService.instance.init(),
    ]);
  } catch (e, st) {
    FlutterError.reportError(
        FlutterErrorDetails(exception: e, stack: st, library: 'embassy boot'));
  }
  Get.put(ThemeController(), permanent: true);
  Get.put(AuthController(), permanent: true);
  ApiService.onSessionExpired = () => AuthController.to.disconnect();

  runApp(const EmbassyApp());
}

class EmbassyApp extends StatelessWidget {
  const EmbassyApp({super.key});

  @override
  Widget build(BuildContext context) {
    final themeCtrl = ThemeController.to;
    return Obx(() => MaterialApp(
          title: 'Agent Tale Embassy',
          theme: themeCtrl.lightSlotTheme,
          darkTheme: AppTheme.darkTheme,
          themeMode: themeCtrl.materialMode,
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: const Scaffold(
            body: SafeArea(child: EmbassyPanel()),
          ),
        ));
  }
}
