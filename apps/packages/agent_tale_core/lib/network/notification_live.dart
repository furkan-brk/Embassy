/// Live notification events from the private SSE stream
/// (core-service `GET /api/v1/events`, Redis channel
/// `sse:private:notification:v1`). Pure Dart — no web/auth imports — so the
/// parsing and the badge arithmetic are unit-tested on the VM.
///
/// The stream is a hint, not the source of truth: the inbox rows and
/// `GET /user/notifications/unread-count` are. A missed event costs a stale
/// badge until the next refetch (stream reconnect, app focus, panel close).
library;

/// SSE event name for one inserted inbox row (inbox JSON shape).
const kSseNotification = 'notification';

/// SSE event name for a read-state change: `{"ids":[..]}` or `{"all":true}`.
const kSseNotificationRead = 'notification_read';

/// SSE event name for resolved actionable notifications (an approval was
/// decided, from the panel or anywhere else): `{"ids":[..],"resolution":
/// "approved"}`. Resolved rows are also read.
const kSseNotificationResolved = 'notification_resolved';

/// One live notification event.
sealed class NotificationLiveEvent {
  const NotificationLiveEvent();
}

/// A new row landed in this wallet's inbox. [row] has the same shape as a
/// `GET /user/notifications/inbox` event.
class NotificationArrived extends NotificationLiveEvent {
  final Map<String, dynamic> row;
  const NotificationArrived(this.row);

  int get id => (row['id'] as num).toInt();
  bool get unread => row['read_at'] == null;
}

/// Some rows were marked read, possibly from another tab or device.
class NotificationsRead extends NotificationLiveEvent {
  final List<int> ids;
  final bool all;
  const NotificationsRead({this.ids = const [], this.all = false});
}

/// Some rows were resolved ([resolution]: `approved`, `rejected`, `expired`)
/// and therefore also marked read; their action buttons must go.
class NotificationsResolved extends NotificationLiveEvent {
  final List<int> ids;
  final String resolution;
  const NotificationsResolved({required this.ids, required this.resolution});
}

/// Resync signal: the SSE stream (re)connected, or the session ended. Events
/// sent while the stream was down are lost, so listeners refetch whatever
/// they display.
class NotificationStreamReconnected extends NotificationLiveEvent {
  const NotificationStreamReconnected();
}

typedef NotificationLiveCallback = void Function(NotificationLiveEvent event);

/// Parses one private SSE event. Returns null for anything that is not a
/// well-formed notification event, so a malformed frame is simply ignored.
NotificationLiveEvent? parseNotificationLiveEvent(
  String event,
  Map<String, dynamic> data,
) {
  switch (event) {
    case kSseNotification:
      final id = data['id'];
      if (id is! num || id <= 0) return null;
      return NotificationArrived(data);
    case kSseNotificationRead:
      final all = data['all'] == true;
      final ids = (data['ids'] is List)
          ? (data['ids'] as List)
              .whereType<num>()
              .map((n) => n.toInt())
              .toList()
          : const <int>[];
      if (!all && ids.isEmpty) return null;
      return NotificationsRead(ids: ids, all: all);
    case kSseNotificationResolved:
      final ids = _intList(data['ids']);
      final resolution = data['resolution'];
      if (ids.isEmpty || resolution is! String || resolution.isEmpty) {
        return null;
      }
      return NotificationsResolved(ids: ids, resolution: resolution);
  }
  return null;
}

/// How a panel action (`POST …/inbox/:id/actions/:action`) ended.
enum NotificationActionOutcomeKind {
  /// Done; [NotificationActionOutcome.resolution] says how.
  done,

  /// Already decided (here, on the Legend page, or by the API); the row is
  /// resolved with [NotificationActionOutcome.resolution].
  alreadyResolved,

  /// The wallet turned "approve from the panel" off (403).
  panelActionsOff,

  /// Anything else: network, target down, conflict that left the request
  /// open (e.g. the workflow was edited while it waited).
  failed,
}

class NotificationActionOutcome {
  final NotificationActionOutcomeKind kind;
  final String? resolution;
  final String? error;
  const NotificationActionOutcome({
    required this.kind,
    this.resolution,
    this.error,
  });

  factory NotificationActionOutcome.fromResponse(
    int status,
    Map<String, dynamic> body,
  ) {
    final resolution =
        body['resolution'] is String ? body['resolution'] as String : null;
    final error = body['error'] is String ? body['error'] as String : null;
    if (status == 200) {
      return NotificationActionOutcome(
        kind: NotificationActionOutcomeKind.done,
        resolution: resolution,
      );
    }
    if (status == 409 && body['code'] == 'already_resolved') {
      return NotificationActionOutcome(
        kind: NotificationActionOutcomeKind.alreadyResolved,
        resolution: resolution,
        error: error,
      );
    }
    if (status == 403) {
      return NotificationActionOutcome(
        kind: NotificationActionOutcomeKind.panelActionsOff,
        error: error,
      );
    }
    return NotificationActionOutcome(
      kind: NotificationActionOutcomeKind.failed,
      error: error,
    );
  }
}

/// Preference channel of "approve from the panel" (not a delivery channel).
const kNotifPanelActionsChannel = 'panel_actions';

/// "Approve from the panel" from GET /user/notifications/prefs rows: the
/// `panel_actions` × `approvals` row; missing = on (the server default).
bool panelActionsFromPrefs(List<Map<String, dynamic>> prefs) {
  for (final p in prefs) {
    if (p['channel'] == kNotifPanelActionsChannel && p['type'] == 'approvals') {
      return (p['enabled'] as bool?) ?? true;
    }
  }
  return true;
}

List<int> _intList(Object? raw) => raw is List
    ? raw.whereType<num>().map((n) => n.toInt()).toList()
    : const <int>[];

/// Largest count the bell shows as a number; above it the badge reads
/// "[kUnreadBadgeCap]+".
const kUnreadBadgeCap = 9;
