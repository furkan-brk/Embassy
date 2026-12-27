// Google sign-in.
import 'package:flutter/foundation.dart';
import 'package:google_sign_in/google_sign_in.dart';

/// Thin wrapper around `GoogleSignIn.instance` (package:google_sign_in 7.x).
///
/// 7.x splits *authentication* (who the user is — synchronous, gives an
/// ID token) from *authorization* (what the app can do on the user's
/// behalf — async, OAuth scopes/access tokens). We only need the ID token
/// to hand to the backend, so nothing here touches `authorizationClient`.
///
/// On the web, Google requires its own SDK-rendered button (FedCM/GIS
/// policy) — `GoogleSignIn.instance.authenticate()` throws there. This
/// project targets Flutter Web exclusively (see local_kv_store.dart /
/// wallet_service.dart), so the button widget always renders
/// `google_sign_in_web`'s SDK button — see google_sign_in_button.dart.
class GoogleAuthService {
  GoogleAuthService._() : _signIn = GoogleSignIn.instance;

  @visibleForTesting
  GoogleAuthService.forTesting(GoogleSignIn signIn) : _signIn = signIn;

  static final GoogleAuthService instance = GoogleAuthService._();

  final GoogleSignIn _signIn;
  bool _initialized = false;
  Future<void>? _initializeFuture;

  /// Fires on sign-in via the web-rendered button and on sign-out.
  Stream<GoogleSignInAuthenticationEvent> get authenticationEvents =>
      _signIn.authenticationEvents;

  /// Must be called once (and awaited) before the web button will work.
  /// [clientId] is the Google Cloud OAuth 2.0 Web client ID (same value the
  /// backend validates as `GOOGLE_CLIENT_ID`).
  /// This only prepares the SDK. Signing in requires the user to click the
  /// Google button; existing app sessions are restored from our backend JWT
  /// by AuthController, without a One Tap/FedCM request at page load.
  ///
  /// `serverClientId` is deliberately NOT passed here: on web the plugin
  /// asserts it must be null (the web client ID already is the token
  /// audience) — passing it throws in debug builds and leaves
  /// `renderButton()` stuck forever on "Getting ready" since the plugin's
  /// internal ready-future never completes.
  ///
  /// On web, `web/gis_guard.js` (in `apps/web` and `apps/finter`) wraps
  /// `google.accounts.id` to defer `google_sign_in_web`'s debug-mode
  /// `setLogLevel('debug')` until after `initialize()` and deduplicate
  /// Hot Restart re-initializations for the same client ID.
  Future<void> initialize(String clientId) {
    if (_initialized) return Future.value();
    if (_initializeFuture != null) return _initializeFuture!;

    // Google only serves the button/popup to origins listed under the
    // client's "Authorized JavaScript origins"; anything else fails inside
    // Google's popup with "Error 400: origin_mismatch", which the app never
    // sees. Logging the exact origin makes that mismatch obvious in dev
    // (plain `flutter run -d chrome` picks a random port — use
    // dev/web-run.ps1 / dev/web-run.sh, fixed at http://localhost:3000).
    if (kDebugMode && kIsWeb) {
      debugPrint('GoogleAuth setup (info): origin=${Uri.base.origin}, '
          'client=$clientId');
    }

    _initializeFuture = _signIn
        .initialize(clientId: clientId.isEmpty ? null : clientId)
        .then((_) {
      _initialized = true;
    });

    return _initializeFuture!;
  }

  /// The ID token to send to the backend as `POST /auth/google {id_token}`.
  String? idTokenFor(GoogleSignInAccount account) =>
      account.authentication.idToken;

  Future<void> signOut() async {
    if (!_initialized) return;
    await _signIn.signOut();
  }
}
