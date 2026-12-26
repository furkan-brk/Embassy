// lib/service/api/auth_api.dart — ApiService domain surface.
// Same library as api_service.dart (part of) so the private cache/token
// plumbing in _ApiBase stays accessible. Ported from apps/web (git history).

part of '../api_service.dart';

/// Raised by the email/password auth calls below so the caller can branch on
/// [statusCode] (e.g. 401 → "invalid credentials", 409 → "email already in
/// use") instead of a generic failure message.
class AuthHttpException implements Exception {
  final int statusCode;
  final String body;
  const AuthHttpException(this.statusCode, this.body);
}

mixin _AuthApi on _ApiBase {
  // ── Auth ──────────────────────────────────────────────────────────────────

  Future<String?> getNonce(String wallet) async {
    try {
      // Public endpoint: keep request simple to avoid browser preflight issues.
      final res =
          await _http.get(Uri.parse('${ApiConstants.authNonce}/$wallet'));
      if (res.statusCode == 200) {
        return (jsonDecode(res.body) as Map<String, dynamic>)['nonce']
            as String?;
      }
    } catch (e) {
      SnackBarService.log('getNonce: $e');
    }
    return null;
  }

  /// Exchanges a verified Google ID token for a backend session. Returns
  /// `{access_token, expires_in, user}` on success (see
  /// `services/auth-service/auth/handler.go` VerifyGoogle) or null on
  /// failure — the caller decides how to surface that to the user.
  Future<Map<String, dynamic>?> signInWithGoogle(String idToken) async {
    try {
      final res = await _http.post(
        Uri.parse(ApiConstants.authGoogle),
        headers: _headers,
        body: jsonEncode({'id_token': idToken}),
      );
      if (res.statusCode == 200) {
        return jsonDecode(res.body) as Map<String, dynamic>;
      }
      SnackBarService.log(
        'signInWithGoogle: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('signInWithGoogle: $e');
    }
    return null;
  }

  /// Exchanges email/password credentials for a backend session. Returns
  /// `{access_token, user}` on success or null on failure (bad credentials,
  /// network error, or the endpoint not being deployed yet) — the caller
  /// decides how to surface that to the user.
  Future<Map<String, dynamic>?> signInWithEmail({
    required String email,
    required String password,
  }) async {
    final res = await _http.post(
      Uri.parse(ApiConstants.authLogin),
      headers: _headers,
      body: jsonEncode({'email': email, 'password': password}),
    );
    if (res.statusCode == 200) {
      return jsonDecode(res.body) as Map<String, dynamic>;
    }
    throw AuthHttpException(res.statusCode, res.body);
  }

  /// Registers a new email/password account. Returns `{access_token, user}`
  /// on success or throws [AuthHttpException] on failure (e.g. email already
  /// in use).
  Future<Map<String, dynamic>?> signUpWithEmail({
    required String name,
    required String email,
    required String password,
  }) async {
    final res = await _http.post(
      Uri.parse(ApiConstants.authRegister),
      headers: _headers,
      body: jsonEncode({'name': name, 'email': email, 'password': password}),
    );
    if (res.statusCode == 200 || res.statusCode == 201) {
      return jsonDecode(res.body) as Map<String, dynamic>;
    }
    throw AuthHttpException(res.statusCode, res.body);
  }

  /// Requests a password-reset email for [email]. Throws [AuthHttpException]
  /// on failure — the caller treats this as best-effort and shows a generic
  /// confirmation regardless (so the endpoint can't be used to enumerate
  /// registered emails).
  Future<void> requestPasswordReset(String email) async {
    final res = await _http.post(
      Uri.parse(ApiConstants.authPasswordReset),
      headers: _headers,
      body: jsonEncode({'email': email}),
    );
    if (res.statusCode != 200 && res.statusCode != 202) {
      throw AuthHttpException(res.statusCode, res.body);
    }
  }

  Future<Map<String, dynamic>?> verifySignature({
    required String wallet,
    required String nonce,
    required String signature,
  }) async {
    try {
      final res = await _http.post(
        Uri.parse(ApiConstants.authVerify),
        headers: _headers,
        body: jsonEncode(
          {'wallet': wallet, 'nonce': nonce, 'signature': signature},
        ),
      );
      if (res.statusCode == 200) {
        return jsonDecode(res.body) as Map<String, dynamic>;
      }
    } catch (e) {
      SnackBarService.log('verifySignature: $e');
    }
    return null;
  }

  /// Notifies the backend that the user dropped a signing request (rejected
  /// the MetaMask popup, closed the tab, or otherwise abandoned the flow)
  /// so the stored nonce can be rotated. Best-effort fire-and-forget — a
  /// failure here is not user-facing because the next /auth/nonce call will
  /// rotate the value anyway. Pre-empting that race closes the small window
  /// where a leaked nonce could be replayed before the user retries.
  Future<void> abandonSignature(String wallet) async {
    try {
      await _http.post(
        Uri.parse(ApiConstants.authAbandon),
        headers: _headers,
        body: jsonEncode({'wallet': wallet}),
      );
    } catch (e) {
      SnackBarService.log('abandonSignature: $e');
    }
  }
}
