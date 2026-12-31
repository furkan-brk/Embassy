// The wallet behind "Continue with Google". Agent Tale's server holds the
// key and signs node logins and approvals for the signed-in Google account;
// while no Google account is signed in, every call goes to the browser wallet.
import 'dart:convert';

import 'package:http/http.dart' as http;

import '../../model/node/node_models.dart';
import 'node_session.dart';
import 'node_session_storage.dart';
import 'node_wallet.dart';

const _kSessionKey = '${kNodeSessionStoragePrefix}google-wallet';

class GoogleNodeWallet implements NodeWallet {
  GoogleNodeWallet({
    required String apiUrl,
    this.browser = const BrowserNodeWallet(),
    this.googleClientId = '',
    this.platformToken,
    RawSessionKvBackend? storage,
    http.Client? client,
    DateTime Function()? clock,
  })  : _api = apiUrl.replaceFirst(RegExp(r'/+$'), ''),
        _kv = storage ?? createBrowserSessionKv(),
        _client = client ?? http.Client(),
        _now = clock ?? DateTime.now {
    _restore();
  }

  final String _api;
  final NodeWallet browser;

  /// Google's web client id when this page shows Google's own button; empty
  /// inside Agent Tale, where [platformToken] is already a Google session.
  final String googleClientId;
  final String? Function()? platformToken;
  final RawSessionKvBackend _kv;
  final http.Client _client;
  final DateTime Function() _now;

  String? _token;
  String? _address;
  DateTime? _expiresAt;

  /// The Google account's wallet address; null while the browser wallet is
  /// in use.
  String? get address =>
      (_expiresAt?.isAfter(_now()) ?? false) ? _address : null;

  bool get active => address != null;

  /// Inside Agent Tale: the signed-in account is a Google one.
  bool get hasPlatformAccount {
    final token = platformToken?.call();
    return token != null &&
        (jwtClaimString(token, 'wallet') ?? '').startsWith('google:');
  }

  /// Opens the account's wallet with a Google [idToken], or with the Agent
  /// Tale session when it is null. Returns what went wrong, or null.
  Future<NodeError?> open([String? idToken]) async {
    clear();
    final platform = idToken == null ? platformToken?.call() : null;
    final r = await _post(
      'session',
      {if (idToken != null) 'id_token': idToken},
      bearer: platform,
    );
    final token = r?['token'], address = r?['address'];
    final seconds = r?['expires_in'];
    if (token is! String || address is! String || seconds is! num) {
      return const NodeError(status: 0, code: NodeLocalError.googleWallet);
    }
    _token = token;
    _address = address.toLowerCase();
    _expiresAt = _now().add(Duration(seconds: seconds.toInt()));
    _kv.setItem(
      _kSessionKey,
      jsonEncode({
        'token': _token,
        'address': _address,
        'expiresAtMs': _expiresAt!.millisecondsSinceEpoch,
      }),
    );
    return null;
  }

  /// Back to the browser wallet.
  void clear() {
    _token = _address = _expiresAt = null;
    _kv.removeItem(_kSessionKey);
  }

  /// Keeps signing possible after a page reload, for this tab only.
  void _restore() {
    try {
      final j = jsonDecode(_kv.getItem(_kSessionKey) ?? '');
      if (j is! Map) return;
      _token = j['token'] as String;
      _address = j['address'] as String;
      _expiresAt = DateTime.fromMillisecondsSinceEpoch(j['expiresAtMs'] as int);
    } catch (_) {
      clear();
    }
  }

  @override
  Future<String?> connect() async => address ?? await browser.connect();

  @override
  Future<String?> personalSign(String message) async => active
      ? _signature(
          await _post('sign-login', {'token': _token, 'message': message}),
        )
      : await browser.personalSign(message);

  @override
  Future<String?> signTypedData(String json, {String? signer}) async {
    if (!active) return browser.signTypedData(json, signer: signer);
    if (signer != null && signer.toLowerCase() != address) return null;
    return _signature(
      await _post('sign-typed', {
        'token': _token,
        'typed_data': jsonDecode(json),
      }),
    );
  }

  String? _signature(Map<String, dynamic>? r) => r?['signature'] as String?;

  @override
  Future<int?> chainId() async =>
      active ? kMonadTestnetChainId : await browser.chainId();

  @override
  Future<void> switchToMonad() async {
    if (!active) await browser.switchToMonad();
  }

  Future<Map<String, dynamic>?> _post(
    String path,
    Map<String, Object?> body, {
    String? bearer,
  }) async {
    try {
      final r = await _client
          .post(
            Uri.parse('$_api/api/v1/auth/embassy/$path'),
            headers: {
              'Content-Type': 'application/json',
              if (bearer != null) 'Authorization': 'Bearer $bearer',
            },
            body: jsonEncode(body),
          )
          .timeout(const Duration(seconds: 30));
      if (r.statusCode != 200) return null;
      final j = jsonDecode(r.body);
      return j is Map<String, dynamic> ? j : null;
    } catch (_) {
      return null;
    }
  }
}

/// Why [wallet] gave no signature: the user closed MetaMask, or the Google
/// wallet's server did not sign.
NodeError missingSignature(NodeWallet wallet) => NodeError(
      status: 0,
      code: wallet is GoogleNodeWallet && wallet.address != null
          ? NodeLocalError.googleSignature
          : NodeLocalError.signCancelled,
    );
