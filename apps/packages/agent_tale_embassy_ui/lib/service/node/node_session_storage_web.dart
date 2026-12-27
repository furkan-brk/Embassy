// Session storage in the browser tab.
import 'package:web/web.dart' as web;

import 'node_session_storage.dart';

class _WebSessionKvBackend implements RawSessionKvBackend {
  web.Storage? get _storage {
    try {
      return web.window.sessionStorage;
    } catch (_) {
      return null;
    }
  }

  @override
  String? getItem(String key) {
    try {
      return _storage?.getItem(key);
    } catch (_) {
      return null;
    }
  }

  @override
  void setItem(String key, String value) {
    try {
      _storage?.setItem(key, value);
    } catch (_) {
      // Private browsing / quota errors degrade safely to in-memory only.
    }
  }

  @override
  void removeItem(String key) {
    try {
      _storage?.removeItem(key);
    } catch (_) {}
  }

  @override
  List<String> keysWithPrefix(String prefix) {
    final s = _storage;
    if (s == null) return const [];
    final out = <String>[];
    try {
      final len = s.length;
      for (var i = 0; i < len; i++) {
        final key = s.key(i);
        if (key != null && key.startsWith(prefix)) {
          out.add(key);
        }
      }
    } catch (_) {}
    return out;
  }
}

NodeSessionStorage createBrowserNodeSessionStorage() =>
    KvNodeSessionStorage(_WebSessionKvBackend());
