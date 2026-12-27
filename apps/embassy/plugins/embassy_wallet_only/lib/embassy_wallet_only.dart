// Replaces the Google sign-in plugin with an empty one, so the panel never
// contacts Google.
import 'package:flutter_web_plugins/flutter_web_plugins.dart';

/// The default web implementation downloads Google Identity at registration,
/// even if login is never requested. Only the standalone node opts out.
/// Leave the platform interface unregistered so unsupported calls fail closed.
class EmbassyWalletOnly {
  static void registerWith(Registrar registrar) {}
}
