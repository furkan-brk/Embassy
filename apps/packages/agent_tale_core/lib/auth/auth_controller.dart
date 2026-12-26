// Real wallet auth for Agent-Tale — MetaMask (via WalletService JS interop)
// + backend nonce → personal_sign → JWT flow. Public surface is unchanged from
// the demo pass (isConnected/isConnecting/error/username/shortWallet/credits/
// isBuyingCredits + connect/disconnect/topUp/loadCredits) so call sites stay
// as-is; only the method bodies talk to the real WalletService + ApiService.

import 'dart:async';

import 'package:agent_tale_core/auth/google_auth_service.dart';
import 'package:agent_tale_core/auth/wallet_service.dart';
import 'package:agent_tale_core/network/api_constants.dart';
import 'package:agent_tale_core/network/api_service.dart';
import 'package:agent_tale_core/storage/local_kv_store.dart';
import 'package:agent_tale_core/utils/snack_bar_service.dart';
import 'package:agent_tale_core/utils/wallet_format.dart';
import 'package:flutter/foundation.dart';
import 'package:get/get.dart';
import 'package:google_sign_in/google_sign_in.dart';

/// Non-sensitive marker for which sign-in method produced the current JWT
/// ("wallet", "google" or "email"). Lives in LocalKvStore (not flutter_secure_storage
/// — the JWT itself is the sensitive part) purely so `_restoreSession` knows
/// whether to expect a connected wallet on startup.
const _kAuthProviderKey = 'auth_provider';

class AuthController extends GetxController {
  static AuthController get to => Get.find();

  static final List<VoidCallback> _disconnectListeners = [];

  /// Registers a teardown hook run synchronously on [disconnect] (used by
  /// deferred embedded apps such as Embassy to wipe their own session state
  /// without adding a core -> feature package dependency).
  static void addDisconnectListener(VoidCallback listener) {
    if (!_disconnectListeners.contains(listener)) {
      _disconnectListeners.add(listener);
    }
  }

  static void removeDisconnectListener(VoidCallback listener) {
    _disconnectListeners.remove(listener);
  }

  /// Google Cloud OAuth 2.0 Web client ID — same value the backend checks
  /// as GOOGLE_CLIENT_ID. Passed at build time via `--dart-define-from-file`
  /// pointed at the repo-root `.env` (auto-injected by the PowerShell
  /// `flutter` profile function for plain `flutter run`). Google sign-in is
  /// skipped entirely (no init, no button wired up) when this is empty.
  static const String googleClientId = String.fromEnvironment(
    'GOOGLE_CLIENT_ID',
  );

  final isConnected = false.obs;
  final isConnecting = false.obs;
  final isBuyingCredits = false.obs;
  final credits = 0.obs;
  final username = ''.obs;
  final wallet = Rxn<String>();
  final error = Rxn<String>();

  /// True after a successful login when the account has no real username yet
  /// (backend returned an empty username). The auth UI must show the
  /// "Set username" step and block completion until [saveUsername] succeeds —
  /// the raw `0x…` address is never used or stored as a display name.
  final needsUsername = false.obs;

  /// Circle-provisioned identity wallet address for Google-only accounts
  /// (see auth-service GetOrCreateGoogleUser / services/shared/pkg/circle).
  /// Separate from [wallet] on purpose — [wallet] is read elsewhere as a
  /// live-MetaMask signal (e.g. wrong-network checks), and a Circle wallet
  /// has no signer on this client. Null until Circle provisioning succeeds
  /// (best-effort on the backend — may stay null if Circle isn't configured
  /// or a create call is still failing).
  final circleWallet = Rxn<String>();

  StreamSubscription<GoogleSignInAuthenticationEvent>? _googleAuthEventsSub;

  String get shortWallet => shortWalletLabel(wallet.value);

  @override
  void onInit() {
    super.onInit();
    if (googleClientId.isNotEmpty) {
      _googleAuthEventsSub =
          GoogleAuthService.instance.authenticationEvents.listen(
        _handleGoogleAuthenticationEvent,
        onError: (Object e, StackTrace st) =>
            SnackBarService.log('GoogleAuth.eventError: $e'),
      );
      unawaited(GoogleAuthService.instance.initialize(googleClientId));
    }
    _restoreSession();
  }

  @override
  void onClose() {
    _googleAuthEventsSub?.cancel();
    super.onClose();
  }

  /// Restores a saved session. Both ApiService.init() and WalletService.init()
  /// were awaited in main() before AuthController is created, so their state
  /// is already populated.
  Future<void> _restoreSession() async {
    final hasToken = ApiService.instance.isAuthenticated;
    final hasWallet = WalletService.instance.isConnected;
    final provider = await LocalKvStore.instance.getString(_kAuthProviderKey);

    if (hasToken && (provider == 'google' || provider == 'email')) {
      // Google and email sessions have no wallet to reconnect — the JWT
      // alone is the session. loadCredits() restores username and credits
      // from the profile, the same values the sign-in response carried.
      isConnected.value = true;
      await loadCredits();
    } else if (hasToken && hasWallet) {
      wallet.value = WalletService.instance.connectedWallet;
      isConnected.value = true;
      await loadCredits();
    } else if (!hasToken && hasWallet) {
      // MetaMask is still connected but JWT was lost (e.g. storage cleared).
      // Silently re-authenticate to restore the session.
      await connect();
    }
    // Token without wallet (or neither): user must reconnect explicitly.
  }

  // ── Google sign-in flow ─────────────────────────────────────────────────
  // The SDK button emits sign-in events here. Existing app sessions are
  // restored from our backend JWT in _restoreSession, without One Tap.
  void _handleGoogleAuthenticationEvent(GoogleSignInAuthenticationEvent event) {
    if (event is GoogleSignInAuthenticationEventSignIn) {
      unawaited(_completeGoogleSignIn(event.user));
    }
  }

  Future<void> _completeGoogleSignIn(GoogleSignInAccount account) async {
    if (isConnecting.value || isConnected.value) return;
    error.value = null;
    isConnecting.value = true;
    try {
      final idToken = GoogleAuthService.instance.idTokenFor(account);
      if (idToken == null) {
        error.value = 'Google sign-in did not return an ID token.';
        return;
      }

      final result = await ApiService.instance.signInWithGoogle(idToken);
      if (result == null) {
        error.value = 'Authentication failed.';
        return;
      }

      final token = result['access_token'] as String?;
      final sessionUser = result['user'] as Map<String, dynamic>?;
      if (token == null || sessionUser == null) {
        error.value = 'Invalid server response.';
        return;
      }

      ApiService.instance.setToken(token);
      await LocalKvStore.instance.setString(_kAuthProviderKey, 'google');
      final name = sessionUser['name'] as String? ?? account.displayName ?? '';
      // Same guard as connect()/loadCredits(): never store an empty or
      // 0x-address-shaped value as the display name.
      if (name.isNotEmpty && !_isAddressLike(name)) {
        username.value = name;
        needsUsername.value = false;
      } else {
        username.value = '';
        needsUsername.value = true;
      }
      credits.value = (sessionUser['credits'] as num?)?.toInt() ?? 0;
      circleWallet.value = sessionUser['circle_wallet_address'] as String?;
      isConnected.value = true;
    } finally {
      isConnecting.value = false;
    }
  }

  // ── Email/password auth flow ────────────────────────────────────────────
  // Deliberately does NOT touch isConnecting — that flag drives the
  // full-screen "Connecting..." card, which would replace the email form
  // mid-submit. HybridAuthFlow already shows its own inline spinner while
  // awaiting these calls.

  /// Attempts email/password sign-in. Returns null on success (session is
  /// applied and [isConnected] flips true) or a human-readable error string
  /// for [HybridAuthFlow] to show inline.
  Future<String?> signInWithEmail(String email, String password) async {
    try {
      final result = await ApiService.instance
          .signInWithEmail(email: email, password: password);
      return _applyEmailSession(result, provider: 'email');
    } on AuthHttpException catch (e) {
      if (e.statusCode == 401) return 'Invalid email or password.';
      if (e.statusCode == 429) {
        return 'Too many attempts. Please wait a moment and try again.';
      }
      return 'Sign-in failed. Please try again.';
    } catch (e) {
      SnackBarService.log('signInWithEmail: $e');
      return 'Could not reach the server. Please try again.';
    }
  }

  /// Attempts email/password account creation. Returns null on success or a
  /// human-readable error string for [HybridAuthFlow] to show inline.
  Future<String?> signUpWithEmail(
    String name,
    String email,
    String password,
  ) async {
    try {
      final result = await ApiService.instance
          .signUpWithEmail(name: name, email: email, password: password);
      return _applyEmailSession(result, provider: 'email');
    } on AuthHttpException catch (e) {
      if (e.statusCode == 409) return 'That email is already in use.';
      if (e.statusCode == 429) {
        return 'Too many attempts. Please wait a moment and try again.';
      }
      return 'Account creation failed. Please try again.';
    } catch (e) {
      SnackBarService.log('signUpWithEmail: $e');
      return 'Could not reach the server. Please try again.';
    }
  }

  /// Requests a password-reset email. Always resolves without throwing to
  /// the caller — errors are logged only, since the UI shows a generic
  /// "check your inbox" confirmation either way (avoids leaking whether an
  /// email is registered).
  Future<void> requestPasswordReset(String email) async {
    try {
      await ApiService.instance.requestPasswordReset(email);
    } catch (e) {
      SnackBarService.log('requestPasswordReset: $e');
    }
  }

  /// Shared session-apply for the email sign-in/sign-up responses — same
  /// shape and rules as [_completeGoogleSignIn] (never trust an address-like
  /// name as a real username).
  String? _applyEmailSession(
    Map<String, dynamic>? result, {
    required String provider,
  }) {
    if (result == null) return 'Authentication failed.';
    final token = result['access_token'] as String?;
    final sessionUser = result['user'] as Map<String, dynamic>?;
    if (token == null || sessionUser == null) return 'Invalid server response.';

    ApiService.instance.setToken(token);
    unawaited(LocalKvStore.instance.setString(_kAuthProviderKey, provider));
    final name = sessionUser['username'] as String? ??
        sessionUser['name'] as String? ??
        '';
    if (name.isNotEmpty && !_isAddressLike(name)) {
      username.value = name;
      needsUsername.value = false;
    } else {
      username.value = '';
      needsUsername.value = true;
    }
    credits.value = (sessionUser['credits'] as num?)?.toInt() ?? 0;
    circleWallet.value = sessionUser['circle_wallet_address'] as String?;
    error.value = null;
    isConnected.value = true;
    return null;
  }

  Future<void> loadCredits() async {
    final results = await Future.wait([
      ApiService.instance.getCredits(),
      ApiService.instance.getUserProfile(),
    ]);
    credits.value = results[0] as int? ?? 0;
    final profile = results[1] as Map<String, dynamic>?;
    final name = profile?['username'] as String? ?? '';
    // Only accept a real username from the profile; never store the raw
    // address. If none, keep [username] empty and flag [needsUsername].
    if (name.isNotEmpty && !_isAddressLike(name)) {
      username.value = name;
      needsUsername.value = false;
    } else {
      username.value = '';
      needsUsername.value = true;
    }
    final circleAddr = profile?['circle_wallet_address'] as String?;
    if (circleAddr != null && circleAddr.isNotEmpty) {
      circleWallet.value = circleAddr;
    }
  }

  // ── Wallet connect flow ────────────────────────────────────────────────────
  Future<void> connect() async {
    if (isConnecting.value || isConnected.value) return;
    error.value = null;
    isConnecting.value = true;

    if (!WalletService.instance.isMetaMaskAvailable) {
      error.value =
          'MetaMask not detected. Install the MetaMask extension to continue.';
      isConnecting.value = false;
      return;
    }

    final walletAddr = await WalletService.instance.connectWallet();
    if (walletAddr == null) {
      error.value = 'Connection failed. Check MetaMask and try again.';
      isConnecting.value = false;
      return;
    }

    final nonce = await ApiService.instance.getNonce(walletAddr);
    if (nonce == null) {
      error.value = 'Server error: could not get sign-in challenge.';
      isConnecting.value = false;
      return;
    }

    // Must match the backend's expected message byte-for-byte
    // (auth/service.go — "Sign in to Agent Tale\n\nNonce: {nonce}").
    final message = 'Sign in to Agent Tale\n\nNonce: $nonce';
    final sig = await WalletService.instance.signMessage(message);
    if (sig == null) {
      // Nonce reuse protection: tell the backend to rotate the outstanding
      // nonce so a leaked one can't be replayed before the user retries.
      await ApiService.instance.abandonSignature(walletAddr);
      error.value = 'Signature rejected.';
      isConnecting.value = false;
      return;
    }

    final result = await ApiService.instance.verifySignature(
      wallet: walletAddr,
      nonce: nonce,
      signature: sig,
    );
    if (result == null) {
      await ApiService.instance.abandonSignature(walletAddr);
      error.value = 'Authentication failed.';
      isConnecting.value = false;
      return;
    }

    final token = result['token'] as String?;
    if (token == null) {
      error.value = 'Invalid server response.';
      isConnecting.value = false;
      return;
    }

    ApiService.instance.setToken(token);
    unawaited(LocalKvStore.instance.setString(_kAuthProviderKey, 'wallet'));
    wallet.value = walletAddr;
    final user = result['user'];
    final name =
        user is Map<String, dynamic> ? user['username'] as String? : null;
    // Never fall back to the raw address as a display name — if the backend
    // has no real username, flag it so the auth UI shows the "Set username"
    // step before the flow completes.
    if (name != null && name.isNotEmpty && !_isAddressLike(name)) {
      username.value = name;
      needsUsername.value = false;
    } else {
      username.value = '';
      needsUsername.value = true;
    }
    isConnected.value = true;
    isConnecting.value = false;

    await loadCredits();
  }

  /// True when [name] is just the wallet address (some backends default the
  /// username to the `0x…` address). Such a value is not a real display name.
  bool _isAddressLike(String name) {
    final v = name.trim().toLowerCase();
    return v.startsWith('0x') && v.length >= 40;
  }

  /// Backend username shape (`services/agent-service/agent/username.go`):
  /// 3-32 chars, lowercase letters/digits/underscore/hyphen, must start with
  /// a letter. Mirrored here so obviously-invalid input (e.g. a full name
  /// with a space) gets a friendly, actionable message instead of the raw
  /// 422 body.
  static final RegExp _usernameFormat = RegExp(r'^[a-z][a-z0-9_-]{2,31}$');

  /// Persists a chosen [name] as the username. Returns null on success or a
  /// human-readable error. Clears [needsUsername] and updates [username] on
  /// success so the auth flow can complete.
  Future<String?> saveUsername(String name) async {
    final trimmed = name.trim();
    if (trimmed.isEmpty) return 'Please enter a username.';
    if (!_usernameFormat.hasMatch(trimmed.toLowerCase())) {
      final suggestion = trimmed
          .toLowerCase()
          .replaceAll(RegExp(r'[^a-z0-9]+'), '_')
          .replaceAll(RegExp(r'^_+|_+$'), '');
      final hint =
          suggestion.length >= 3 && RegExp(r'^[a-z]').hasMatch(suggestion)
              ? ' Try "$suggestion" instead?'
              : '';
      return 'Usernames can only use lowercase letters, numbers, "_" and '
          '"-", must start with a letter, and be 3-32 characters.$hint';
    }
    final err = await ApiService.instance.updateProfile(username: trimmed);
    if (err != null) return err;
    username.value = trimmed;
    needsUsername.value = false;
    return null;
  }

  void disconnect() {
    for (final listener in List<VoidCallback>.of(_disconnectListeners)) {
      try {
        listener();
      } catch (e, st) {
        SnackBarService.log('AuthController.disconnectListener error: $e\n$st');
      }
    }
    WalletService.instance.disconnect();
    if (googleClientId.isNotEmpty) {
      unawaited(GoogleAuthService.instance.signOut());
    }
    ApiService.instance.clearToken();
    unawaited(LocalKvStore.instance.remove(_kAuthProviderKey));
    isConnected.value = false;
    username.value = '';
    wallet.value = null;
    circleWallet.value = null;
    credits.value = 0;
  }

  /// Sends [amountMon] MON to the platform treasury via MetaMask, then reports
  /// the tx hash so the backend verifies it and credits the balance
  /// (1 MON = 100 credits). Returns true when the balance was updated.
  Future<bool> topUp(double amountMon) async {
    if (isBuyingCredits.value) return false;
    isBuyingCredits.value = true;
    try {
      final txHash = await WalletService.instance
          .sendTransaction(ApiConstants.treasuryWallet, amountMon);
      if (txHash == null) return false;
      final result = await ApiService.instance.topUpCredits(txHash, amountMon);
      if (result == null) return false;
      credits.value = result['new_balance'] as int? ?? credits.value;
      return true;
    } finally {
      isBuyingCredits.value = false;
    }
  }
}
