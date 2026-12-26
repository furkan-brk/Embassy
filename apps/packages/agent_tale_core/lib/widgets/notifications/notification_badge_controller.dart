// Unread count behind the top-bar bell. The server count
// (GET /user/notifications/unread-count) is the truth; live SSE events nudge
// it in between so a new notification shows without a reload:
//
//   notification       → +1 (once per id, only if the row is unread)
//   notification_read  → refetch (ids may or may not have been unread here)
//   notification_resolved → refetch (resolving an approval also reads it)
//   stream reconnect   → refetch (events sent while it was down are lost)
//
// The bell also refetches on app focus and when the panel closes.

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/foundation.dart';

class NotificationBadgeController extends ChangeNotifier {
  NotificationBadgeController({
    required Future<int?> Function() fetchCount,
    required bool Function() isAuthenticated,
  })  : _fetchCount = fetchCount,
        _isAuthenticated = isAuthenticated;

  final Future<int?> Function() _fetchCount;
  final bool Function() _isAuthenticated;

  int _count = 0;
  int get count => _count;

  // Ids already counted from the stream, so a duplicate delivery (two
  // core-service replicas, a reconnect replay) does not count twice.
  // Kept across refetches (a late duplicate of an already-counted row must
  // still be ignored), bounded so a long session does not grow it forever.
  final Set<int> _seen = {};
  static const _maxSeen = 256;

  // A refetch that starts while another is in flight runs once more after
  // it, so the last answer always reflects the newest server state.
  bool _fetching = false;
  bool _again = false;
  bool _disposed = false;

  Future<void> refresh() async {
    if (!_isAuthenticated()) {
      _seen.clear();
      _set(0);
      return;
    }
    if (_fetching) {
      _again = true;
      return;
    }
    _fetching = true;
    try {
      do {
        _again = false;
        final fresh = await _fetchCount();
        if (_disposed) return;
        // Null = request failed: keep what we show instead of a false zero.
        if (fresh != null) _set(fresh);
      } while (_again);
    } finally {
      _fetching = false;
    }
  }

  void handle(NotificationLiveEvent event) {
    switch (event) {
      case NotificationArrived():
        if (!event.unread || !_seen.add(event.id)) return;
        if (_seen.length > _maxSeen) _seen.remove(_seen.first);
        if (_fetching) {
          // The in-flight count may predate this row; recount after it.
          _again = true;
          return;
        }
        _set(_count + 1);
      case NotificationsRead():
        refresh();
      // Resolving also marks the rows read (they may or may not have been
      // unread here), so recount.
      case NotificationsResolved():
        refresh();
      case NotificationStreamReconnected():
        refresh();
    }
  }

  void _set(int value) {
    final next = value < 0 ? 0 : value;
    if (next == _count) return;
    _count = next;
    notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}

/// The badge text for [count]: the number up to [kUnreadBadgeCap], then
/// [overflow] (the localized "9+"). Null when there is nothing to show.
String? unreadBadgeText(int count, {required String overflow}) {
  if (count <= 0) return null;
  return count > kUnreadBadgeCap ? overflow : '$count';
}
