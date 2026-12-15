// Signed-in state of the node dashboard (F-UI-02): wallet login against the
// node's own `/auth/*` (nonce → personal_sign → verify), the 30-minute JWT
// refreshed before it lapses, and the wallet's roles for routing. The token
// lives in memory only — a reload asks for a fresh signature.
import 'dart:async';
import 'dart:convert';

import 'package:agent_tale_core/auth/embassy_login_message.dart';
import 'package:flutter/foundation.dart';

import '../../model/node/node_models.dart';
import 'node_api.dart';
import 'node_wallet.dart';

/// Client-side failure codes (no HTTP round trip); EmbassyErrorNote has copy
/// for each.
abstract final class NodeLocalError {
  static const walletUnavailable = 'WALLET_UNAVAILABLE';
  static const signCancelled = 'SIGN_CANCELLED';
  static const messageMismatch = 'LOGIN_MESSAGE_MISMATCH';
  static const roleMissing = 'ROLE_MISSING';
  static const digestMismatch = 'DIGEST_MISMATCH';
}

/// True when [message] is exactly the node login text for [wallet] and
/// [nonce] (walletauth.go) — the wallet never signs anything else here.
/// Returns the node address it names, or null.
String? checkNodeLoginMessage(
  String message, {
  required String wallet,
  required NodeNonce nonce,
}) {
  final lines = message.split('\n');
  if (lines.length != 5 || !lines[1].startsWith('Node: ')) return null;
  final node = lines[1].substring('Node: '.length);
  if (!RegExp(r'^0x[0-9a-fA-F]{40}$').hasMatch(node)) return null;
  final expected = formatEmbassyLoginMessage(
    nodeAddr: node,
    walletAddr: wallet,
    nonce: nonce.nonce,
    issuedIso8601: nonce.issuedAt,
  );
  return expected == message ? node : null;
}

/// The `role` claim of a node JWT, without verifying it (the node does).
String? nodeTokenRole(String token) {
  final parts = token.split('.');
  if (parts.length != 3) return null;
  try {
    final claims = jsonDecode(
      utf8.decode(base64Url.decode(base64Url.normalize(parts[1]))),
    );
    return claims is Map && claims['role'] is String
        ? claims['role'] as String
        : null;
  } catch (_) {
    return null;
  }
}

class NodeSession extends ChangeNotifier {
  NodeSession({
    required this.api,
    this.wallet = const BrowserNodeWallet(),
    DateTime Function()? clock,
  }) : _now = clock ?? DateTime.now {
    api.onUnauthorizedError = (err) {
      lastSignOutErrorCode = err.code;
    };
    api.onUnauthorized = () {
      if (signedIn) signOut();
    };
  }

  final NodeApi api;
  final NodeWallet wallet;
  final DateTime Function() _now;

  String? address;
  String? nodeAddress;
  String? deviceId;
  String? lastSignOutErrorCode;
  Set<NodeRole> roles = const {};
  DateTime? expiresAt;
  bool busy = false;

  Timer? _refreshTimer;
  // Closing the host or changing accounts can race a wallet prompt, an
  // in-flight verification, or a refresh. Old results must stay discarded.
  int _generation = 0;
  bool _disposed = false;

  bool get signedIn => api.token != null && roles.isNotEmpty;

  bool has(NodeRole r) => roles.contains(r);

  /// Wallet login. Returns null on success, else the error to show.
  Future<NodeError?> signIn() async {
    if (busy || _disposed) return null;
    final generation = _generation;
    busy = true;
    notifyListeners();
    try {
      final addr = (await wallet.connect())?.trim();
      if (generation != _generation) return null;
      if (addr == null || addr.isEmpty) {
        return const NodeError(
          status: 0,
          code: NodeLocalError.walletUnavailable,
        );
      }
      final nonce = await api.nonce(addr);
      if (generation != _generation) return null;
      if (!nonce.ok) return nonce.error;
      final n = nonce.data!;
      final node = checkNodeLoginMessage(n.message, wallet: addr, nonce: n);
      if (node == null) {
        return const NodeError(status: 0, code: NodeLocalError.messageMismatch);
      }
      final sig = await wallet.personalSign(n.message);
      if (generation != _generation) return null;
      if (sig == null || sig.isEmpty) {
        return const NodeError(status: 0, code: NodeLocalError.signCancelled);
      }
      final verified = await api.verify(wallet: addr, nonce: n, signature: sig);
      if (generation != _generation) return null;
      if (!verified.ok) return verified.error;
      final t = verified.data!;
      final r = parseNodeRoles(t.role ?? nodeTokenRole(t.token));
      if (r.isEmpty || t.token.isEmpty) {
        return const NodeError(status: 403, code: NodeLocalError.roleMissing);
      }
      api.token = t.token;
      address = addr.toLowerCase();
      nodeAddress = node;
      deviceId = null;
      lastSignOutErrorCode = null;
      roles = r;
      _setExpiry(t.expiresAt);
      return null;
    } finally {
      if (generation == _generation) {
        busy = false;
        notifyListeners();
      }
    }
  }

  /// Hydrates an Officer session from a QR-paired mobile approver device
  /// binding (`POST /api/v1/devices/pair/redeem`, EPIC 9 F-MOB-01).
  void bindPairedDevice({
    required String token,
    required String wallet,
    required String nodeAddr,
    required String deviceId,
    required DateTime expiresAt,
  }) {
    if (_disposed) return;
    _generation++;
    busy = false;
    lastSignOutErrorCode = null;
    api.token = token;
    address = wallet.trim().toLowerCase();
    nodeAddress = nodeAddr.trim().toLowerCase();
    this.deviceId = deviceId.trim();
    roles = const {NodeRole.officer};
    _setExpiry(expiresAt);
    notifyListeners();
  }

  void signOut() {
    if (_disposed) return;
    _clear();
    notifyListeners();
  }

  void _clear() {
    _generation++;
    busy = false;
    _refreshTimer?.cancel();
    _refreshTimer = null;
    api.token = null;
    address = null;
    nodeAddress = null;
    deviceId = null;
    roles = const {};
    expiresAt = null;
  }

  /// Renews the token now; signs out when the node refuses (8 h cap).
  Future<bool> refresh() async {
    if (_disposed || api.token == null) return false;
    final generation = _generation;
    final res = await api.refresh();
    if (generation != _generation) return false;
    if (!res.ok || res.data!.token.isEmpty) {
      if (res.error?.isTransport ?? false) {
        // Offline: try again shortly while the old token still holds.
        _schedule(const Duration(seconds: 30));
        return false;
      }
      signOut();
      return false;
    }
    api.token = res.data!.token;
    final role = nodeTokenRole(res.data!.token);
    if (role != null) {
      final r = parseNodeRoles(role);
      if (r.isNotEmpty) roles = r;
    }
    _setExpiry(res.data!.expiresAt);
    notifyListeners();
    return true;
  }

  void _setExpiry(DateTime at) {
    expiresAt = at;
    final lead = at.difference(_now()) - const Duration(minutes: 2);
    _schedule(lead.isNegative ? Duration.zero : lead);
  }

  void _schedule(Duration d) {
    _refreshTimer?.cancel();
    _refreshTimer = Timer(d, refresh);
  }

  @override
  void dispose() {
    _disposed = true;
    api.onUnauthorized = null;
    api.onUnauthorizedError = null;
    _clear();
    super.dispose();
  }
}
