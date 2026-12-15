// Secure persistence for the paired mobile approver binding (node URL, pinned
// certificate SHA-256, device_id, and short-lived Officer JWT; F-MOB-01).
import 'dart:convert';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../../model/node/node_mobile_models.dart';

abstract class MobilePairingStorage {
  Future<NodeMobileBinding?> read();
  Future<void> write(NodeMobileBinding binding);
  Future<void> clear();
}

/// Hardware-backed keystore persistence via `flutter_secure_storage`.
class SecureMobilePairingStorage implements MobilePairingStorage {
  const SecureMobilePairingStorage({
    FlutterSecureStorage storage = const FlutterSecureStorage(),
  }) : _storage = storage;

  static const _bindingKey = 'embassy.mobile.pairing.v1';

  final FlutterSecureStorage _storage;

  @override
  Future<NodeMobileBinding?> read() async {
    try {
      final raw = await _storage.read(key: _bindingKey);
      if (raw == null || raw.isEmpty) return null;
      final decoded = jsonDecode(raw);
      if (decoded is! Map<String, dynamic>) return null;
      return NodeMobileBinding.fromJson(decoded);
    } catch (_) {
      return null;
    }
  }

  @override
  Future<void> write(NodeMobileBinding binding) => _storage.write(
        key: _bindingKey,
        value: jsonEncode(binding.toJson()),
      );

  @override
  Future<void> clear() => _storage.delete(key: _bindingKey);
}

/// In-memory [MobilePairingStorage] for deterministic unit and widget tests.
class MemoryMobilePairingStorage implements MobilePairingStorage {
  MemoryMobilePairingStorage([this._current]);

  NodeMobileBinding? _current;

  @override
  Future<NodeMobileBinding?> read() async => _current;

  @override
  Future<void> write(NodeMobileBinding binding) async {
    _current = binding;
  }

  @override
  Future<void> clear() async {
    _current = null;
  }
}
