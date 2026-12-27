// Live events outside the browser: none.

typedef InvalidationCallback = void Function(String namespace, int generation);
typedef SigilStatusCallback = void Function(int agentId, String status);

/// A private, wallet-scoped event (`notification`, `notification_read`,
/// `notification_resolved`) with
/// its decoded JSON object payload.
typedef PrivateEventCallback = void Function(
  String event,
  Map<String, dynamic> data,
);

class SseInvalidationConnection {
  void close() {}
}

SseInvalidationConnection connectSse(
  String url,
  InvalidationCallback onInvalidation,
  void Function(Map<String, dynamic>) onSnapshot,
  SigilStatusCallback onSigilStatus,
  PrivateEventCallback onPrivateEvent,
  void Function() onError,
) =>
    SseInvalidationConnection();
