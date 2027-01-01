// Where the bell and the notifications panel read from. Agent Tale uses the
// account inbox ([ApiNotificationSource]); an Embassy node passes its own
// source, so node events never leave the node.
import 'package:agent_tale_core/l10n/gen/app_localizations.dart';
import 'package:agent_tale_core/network/network.dart';
import 'package:agent_tale_core/push/push.dart';

import 'notifications_panel.dart';

/// One loaded inbox page. [panelActions]: whether action buttons may show.
typedef NotificationInbox = ({
  List<NotificationItem> items,
  bool panelActions,
});

abstract class NotificationSource {
  const NotificationSource();

  bool get isAuthenticated;

  /// Null = the request failed; the bell keeps the count it shows.
  Future<int?> unreadCount();

  /// Null = the request failed; the panel offers a retry.
  Future<NotificationInbox?> inbox(AppLocalizations l);
  Future<bool> markRead(int id);
  Future<bool> markAllRead();

  /// Clears one notification from the list, for good.
  Future<bool> dismiss(int id);

  /// Clears every notification up to and including id [through].
  Future<bool> dismissThrough(int through);

  /// System notifications of this inbox on this browser.
  PushDevice get push;

  /// Only reached for rows that carry actions.
  Future<NotificationActionOutcome> act(int id, String action) async =>
      const NotificationActionOutcome(
        kind: NotificationActionOutcomeKind.failed,
      );

  void addListener(NotificationLiveCallback listener);
  void removeListener(NotificationLiveCallback listener);
}

/// The signed-in Agent Tale account's inbox.
class ApiNotificationSource extends NotificationSource {
  const ApiNotificationSource();

  ApiService get _api => ApiService.instance;

  @override
  bool get isAuthenticated => _api.isAuthenticated;

  @override
  Future<int?> unreadCount() => _api.getNotificationUnreadCount();

  @override
  Future<NotificationInbox?> inbox(AppLocalizations l) async {
    // Neither call throws: both return [] on failure. An empty inbox is the
    // caught-up state, and missing prefs mean the default (on); the server
    // refuses with 403 anyway when the switch is off.
    final results = await Future.wait(
      [_api.getNotificationInbox(limit: 30), _api.getNotificationPrefs()],
    );
    return (
      items: results[0].map(NotificationItem.fromJson).toList(),
      panelActions: panelActionsFromPrefs(results[1]),
    );
  }

  @override
  Future<bool> markRead(int id) => _api.markNotificationRead(id);

  @override
  Future<bool> markAllRead() => _api.markAllNotificationsRead();

  @override
  Future<bool> dismiss(int id) => _api.dismissNotification(id);

  @override
  Future<bool> dismissThrough(int through) =>
      _api.dismissNotificationsThrough(through);

  @override
  PushDevice get push => PushDevice.account;

  @override
  Future<NotificationActionOutcome> act(int id, String action) =>
      _api.performNotificationAction(id, action);

  @override
  void addListener(NotificationLiveCallback listener) =>
      _api.addNotificationListener(listener);

  @override
  void removeListener(NotificationLiveCallback listener) =>
      _api.removeNotificationListener(listener);
}
