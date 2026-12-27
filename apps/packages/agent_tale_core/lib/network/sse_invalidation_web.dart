// Live events in the browser.
import 'dart:convert';
import 'dart:js_interop';

import 'package:web/web.dart' as web;

typedef InvalidationCallback = void Function(String namespace, int generation);
typedef SigilStatusCallback = void Function(int agentId, String status);

/// A private, wallet-scoped event (`notification`, `notification_read`,
/// `notification_resolved`) with
/// its decoded JSON object payload.
typedef PrivateEventCallback = void Function(
  String event,
  Map<String, dynamic> data,
);

/// Private event names forwarded to [PrivateEventCallback] as-is.
const _privateEvents = [
  'notification',
  'notification_read',
  'notification_resolved',
];

class SseInvalidationConnection {
  final web.EventSource _source;

  SseInvalidationConnection(this._source);

  void close() => _source.close();
}

SseInvalidationConnection connectSse(
  String url,
  InvalidationCallback onInvalidation,
  void Function(Map<String, dynamic>) onSnapshot,
  SigilStatusCallback onSigilStatus,
  PrivateEventCallback onPrivateEvent,
  void Function() onError,
) {
  final source = web.EventSource(url);

  void handle(web.Event event) {
    final message = event as web.MessageEvent;
    final raw = message.data;
    if (raw is! JSString) return;
    try {
      final decoded = jsonDecode(raw.toDart);
      if (decoded is! Map) return;
      final data = Map<String, dynamic>.from(decoded);
      if (event.type == 'snapshot') {
        onSnapshot(data);
      } else if (event.type == 'invalidate') {
        final namespace = data['namespace'];
        final generation = data['generation'];
        if (namespace is String && generation is num) {
          onInvalidation(namespace, generation.toInt());
        }
      } else if (event.type == 'sigil_status') {
        final agentId = data['agent_id'];
        final status = data['status'];
        if (agentId is num && status is String) {
          onSigilStatus(agentId.toInt(), status);
        }
      } else if (_privateEvents.contains(event.type)) {
        onPrivateEvent(event.type, data);
      }
    } catch (_) {
      // Malformed optional events must never affect normal API/TTL behavior.
    }
  }

  source.addEventListener('snapshot', handle.toJS);
  source.addEventListener('invalidate', handle.toJS);
  source.addEventListener('sigil_status', handle.toJS);
  for (final name in _privateEvents) {
    source.addEventListener(name, handle.toJS);
  }
  source.onerror = ((web.Event _) => onError()).toJS;
  return SseInvalidationConnection(source);
}
