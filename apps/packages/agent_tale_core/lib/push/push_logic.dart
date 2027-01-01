// push_logic.dart — the pure half of browser push notifications (v3.183):
// what the Settings control shows and how a category's push mode maps to the
// `push` preference rows. No dart:js_interop here, so VM tests import it.

/// Notification.permission as the bridge reports it, plus "unsupported"
/// (no service worker / PushManager, or not a secure context).
enum BrowserPushPermission { unsupported, prompt, granted, denied }

BrowserPushPermission browserPushPermissionFrom(String raw) => switch (raw) {
      'granted' => BrowserPushPermission.granted,
      'denied' => BrowserPushPermission.denied,
      'default' => BrowserPushPermission.prompt,
      _ => BrowserPushPermission.unsupported,
    };

/// Thrown by [BrowserPush.subscribe]: `code` is 'unsupported', 'denied' or
/// 'failed'.
class BrowserPushException implements Exception {
  final String code;
  const BrowserPushException(this.code);
  @override
  String toString() => 'BrowserPushException($code)';
}

/// What the "Browser notifications" row shows.
enum PushDeviceState {
  /// Still asking the server / the browser.
  loading,

  /// The deployment has no VAPID keys: the control is hidden.
  serverOff,

  /// This browser cannot do push (or the page is not a secure context).
  unsupported,

  /// The user blocked notifications for the site; only the browser's own
  /// site settings can undo that.
  blocked,

  /// Supported, not subscribed on this device.
  off,

  /// Subscribed, and the server has this device for the signed-in wallet.
  on,
}

/// Derives the row state. [vapidKey] null = still loading, '' = server off.
PushDeviceState pushDeviceState({
  required String? vapidKey,
  required BrowserPushPermission permission,
  required bool subscribedHere,
}) {
  if (vapidKey == null) return PushDeviceState.loading;
  if (vapidKey.isEmpty) return PushDeviceState.serverOff;
  return switch (permission) {
    BrowserPushPermission.unsupported => PushDeviceState.unsupported,
    BrowserPushPermission.denied => PushDeviceState.blocked,
    BrowserPushPermission.granted =>
      subscribedHere ? PushDeviceState.on : PushDeviceState.off,
    BrowserPushPermission.prompt => PushDeviceState.off,
  };
}

/// Preference channel for browser push per category (notify.ChannelPush).
const kNotifPushChannel = 'push';

/// A category's push setting. The server stores [all] as an enabled `push`
/// row, [off] as a disabled one, and [urgent] as no row (its default: only
/// priority=high notifications are pushed).
enum PushCategoryMode { urgent, all, off }

/// Reads [category]'s mode from GET /user/notifications/prefs rows.
PushCategoryMode pushModeFromPrefs(
  List<Map<String, dynamic>> prefs,
  String category,
) {
  for (final p in prefs) {
    if (p['channel'] == kNotifPushChannel && p['type'] == category) {
      return (p['enabled'] as bool?) ?? true
          ? PushCategoryMode.all
          : PushCategoryMode.off;
    }
  }
  return PushCategoryMode.urgent;
}
