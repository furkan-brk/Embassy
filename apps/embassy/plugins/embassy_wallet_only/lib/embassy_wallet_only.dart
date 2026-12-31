// Loads the Google sign-in plugin only in panels built with a client id, so a
// wallet-only panel never contacts Google.
import 'package:flutter_web_plugins/flutter_web_plugins.dart';
import 'package:google_sign_in_web/google_sign_in_web.dart';

/// The default web implementation downloads Google Identity at registration,
/// even if login is never requested. Without GOOGLE_CLIENT_ID the platform
/// interface stays unregistered, so calls fail closed.
class EmbassyWalletOnly {
  static void registerWith(Registrar registrar) {
    if (const bool.hasEnvironment('GOOGLE_CLIENT_ID') &&
        const String.fromEnvironment('GOOGLE_CLIENT_ID') != '') {
      GoogleSignInPlugin.registerWith(registrar);
    }
  }
}
