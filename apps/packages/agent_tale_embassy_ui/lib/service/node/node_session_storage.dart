// Tab-scoped persistence for the Embassy node address and bearer session.
// On web this uses window.sessionStorage (cleared automatically when the tab
// closes and isolated per tab). On non-web/VM targets it falls back to an
// in-memory map for deterministic testing.
import 'dart:convert';

import 'package:crypto/crypto.dart';

import '../../model/node/node_models.dart';
import 'node_api.dart';
import 'node_session_storage_stub.dart'
    if (dart.library.js_interop) 'node_session_storage_web.dart' as impl;

const kNodeSessionStoragePrefix = 'embassy.node.v1.';

final _kHexAddress = RegExp(r'^0x[0-9a-f]{40}$');

/// Extracts a string claim from an unverified JWT payload, or null.
String? jwtClaimString(String token, String claim) {
  final parts = token.split('.');
  if (parts.length != 3) return null;
  try {
    final claims = jsonDecode(
      utf8.decode(base64Url.decode(base64Url.normalize(parts[1]))),
    );
    return claims is Map && claims[claim] is String
        ? claims[claim] as String
        : null;
  } catch (_) {
    return null;
  }
}

/// Deterministic, non-secret storage scope key derived from an arbitrary
/// account identifier (never stores raw addresses or JWTs in storage keys).
String nodeStorageScopeKey(String rawScope) {
  final trimmed = rawScope.trim();
  if (trimmed.isEmpty) return 'standalone';
  return sha256.convert(utf8.encode(trimmed)).toString().substring(0, 16);
}

class PersistedNodeSession {
  const PersistedNodeSession({
    required this.origin,
    required this.token,
    required this.address,
    required this.nodeAddress,
    required this.roles,
    required this.expiresAt,
  });

  final String origin;
  final String token;
  final String address;
  final String nodeAddress;
  final Set<NodeRole> roles;
  final DateTime expiresAt;

  Map<String, dynamic> toJson() => {
        'v': 1,
        'origin': origin,
        'token': token,
        'address': address,
        'nodeAddress': nodeAddress,
        'roles': [for (final r in roles) r.name],
        'expiresAtMs': expiresAt.toUtc().millisecondsSinceEpoch,
      };

  static PersistedNodeSession? tryDecode(String? raw) {
    if (raw == null || raw.isEmpty) return null;
    try {
      final j = jsonDecode(raw);
      if (j is! Map<String, dynamic> || j['v'] != 1) return null;
      final origin = nodeOrigin('${j['origin'] ?? ''}');
      final token = '${j['token'] ?? ''}'.trim();
      final address = '${j['address'] ?? ''}'.trim().toLowerCase();
      final nodeAddress = '${j['nodeAddress'] ?? ''}'.trim().toLowerCase();
      final expMs = (j['expiresAtMs'] as num?)?.toInt();
      if (origin == null || token.isEmpty || expMs == null) return null;
      if (!_kHexAddress.hasMatch(address) ||
          !_kHexAddress.hasMatch(nodeAddress)) {
        return null;
      }
      final rawRoles =
          (j['roles'] as List?)?.whereType<String>().join(',') ?? '';
      final roles = parseNodeRoles(rawRoles);
      if (roles.isEmpty) return null;
      return PersistedNodeSession(
        origin: origin,
        token: token,
        address: address,
        nodeAddress: nodeAddress,
        roles: roles,
        expiresAt: DateTime.fromMillisecondsSinceEpoch(expMs, isUtc: true),
      );
    } catch (_) {
      return null;
    }
  }
}

abstract class NodeSessionStorage {
  String? readOrigin(String scope);
  void writeOrigin(String scope, String origin);
  void clearOrigin(String scope);

  PersistedNodeSession? readSession(String scope);
  void writeSession(String scope, PersistedNodeSession session);
  void clearSession(String scope);

  /// Clears origin and session for [scope], or every Embassy key when null.
  void clearAll([String? scope]);
}

/// Low-level synchronous KV backend shared by web sessionStorage and VM stub.
abstract class RawSessionKvBackend {
  String? getItem(String key);
  void setItem(String key, String value);
  void removeItem(String key);
  List<String> keysWithPrefix(String prefix);
}

class KvNodeSessionStorage implements NodeSessionStorage {
  KvNodeSessionStorage(this._kv);

  final RawSessionKvBackend _kv;

  String _scopePart(String scope) =>
      scope.trim().isEmpty ? 'standalone' : scope.trim();

  String _originKey(String scope) =>
      '$kNodeSessionStoragePrefix${_scopePart(scope)}.origin';

  String _sessionKey(String scope) =>
      '$kNodeSessionStoragePrefix${_scopePart(scope)}.session';

  @override
  String? readOrigin(String scope) {
    final key = _originKey(scope);
    final raw = _kv.getItem(key);
    if (raw == null) return null;
    final normalized = nodeOrigin(raw);
    if (normalized == null) {
      _kv.removeItem(key);
      return null;
    }
    return normalized;
  }

  @override
  void writeOrigin(String scope, String origin) {
    final normalized = nodeOrigin(origin);
    if (normalized == null) return;
    _kv.setItem(_originKey(scope), normalized);
  }

  @override
  void clearOrigin(String scope) => _kv.removeItem(_originKey(scope));

  @override
  PersistedNodeSession? readSession(String scope) {
    final key = _sessionKey(scope);
    final raw = _kv.getItem(key);
    if (raw == null) return null;
    final parsed = PersistedNodeSession.tryDecode(raw);
    if (parsed == null) {
      _kv.removeItem(key);
      return null;
    }
    return parsed;
  }

  @override
  void writeSession(String scope, PersistedNodeSession session) {
    final normalized = nodeOrigin(session.origin);
    if (normalized == null) return;
    final clean = PersistedNodeSession(
      origin: normalized,
      token: session.token,
      address: session.address.trim().toLowerCase(),
      nodeAddress: session.nodeAddress.trim().toLowerCase(),
      roles: session.roles,
      expiresAt: session.expiresAt,
    );
    _kv.setItem(_sessionKey(scope), jsonEncode(clean.toJson()));
  }

  @override
  void clearSession(String scope) => _kv.removeItem(_sessionKey(scope));

  @override
  void clearAll([String? scope]) {
    if (scope != null) {
      clearOrigin(scope);
      clearSession(scope);
      return;
    }
    for (final key in _kv.keysWithPrefix(kNodeSessionStoragePrefix)) {
      _kv.removeItem(key);
    }
  }
}

class MemoryKvBackend implements RawSessionKvBackend {
  final Map<String, String> _data = {};

  @override
  String? getItem(String key) => _data[key];

  @override
  void setItem(String key, String value) => _data[key] = value;

  @override
  void removeItem(String key) => _data.remove(key);

  @override
  List<String> keysWithPrefix(String prefix) => [
        for (final k in _data.keys)
          if (k.startsWith(prefix)) k,
      ];
}

/// Deterministic in-memory storage for unit and widget tests.
class MemoryNodeSessionStorage extends KvNodeSessionStorage {
  MemoryNodeSessionStorage() : super(MemoryKvBackend());
}

/// Returns browser `sessionStorage` on web, or an in-memory map on VM/mobile.
NodeSessionStorage createBrowserNodeSessionStorage() =>
    KvNodeSessionStorage(createBrowserSessionKv());

RawSessionKvBackend createBrowserSessionKv() => impl.createBrowserSessionKv();
