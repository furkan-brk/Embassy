// "Notifications on this device": whether this browser gets system
// notifications, and turning that on and off. Settings and the notifications
// panel show the same [PushDevice], so a change in one is seen in the other.
import 'package:agent_tale_core/network/network.dart';
import 'package:flutter/foundation.dart';

import 'browser_push.dart';
import 'push_logic.dart';

/// The server that stores subscriptions: agent-service or an Embassy node.
abstract class PushBackend {
  const PushBackend();

  /// The VAPID key; '' = push is off on the server, null = request failed.
  Future<String?> key();

  /// Whether [endpoint] is stored for the signed-in wallet.
  Future<bool> stored(String endpoint);

  /// Stores PushSubscription.toJSON(); [lang] is the panel's language.
  Future<bool> save(Map<String, dynamic> subscription, String lang);
  Future<bool> remove(String endpoint);
}

class PushDevice extends ChangeNotifier {
  PushDevice(this._backend);

  /// The signed-in Agent Tale account on this browser.
  static final account = PushDevice(const ApiPushBackend());

  final PushBackend _backend;

  String? _key;
  BrowserPushPermission _permission = BrowserPushPermission.unsupported;
  bool _here = false;
  bool _busy = false;
  bool _failed = false;

  bool get busy => _busy;

  /// The last attempt to turn it on failed (not: was denied).
  bool get failed => _failed;

  PushDeviceState get state => pushDeviceState(
        vapidKey: _key,
        permission: _permission,
        subscribedHere: _here,
      );

  /// Reads the state. Never asks for permission.
  Future<void> load() async {
    final key = await _backend.key();
    final push = BrowserPush.instance;
    final permission = push.permission;
    var here = false;
    if (key != null &&
        key.isNotEmpty &&
        permission == BrowserPushPermission.granted) {
      final endpoint = await push.currentEndpoint();
      here = endpoint.isNotEmpty && await _backend.stored(endpoint);
    }
    if (_busy) return; // enable/disable decides the state
    // A failed read hides the control rather than offering a dead button.
    _key = key ?? '';
    _permission = permission;
    _here = here;
    notifyListeners();
  }

  /// Asks for permission (call it from a click) and subscribes.
  Future<void> enable(String lang) async {
    final key = _key;
    if (key == null || key.isEmpty || _busy) return;
    _start();
    final push = BrowserPush.instance;
    try {
      _here = await _backend.save(await push.subscribe(key), lang);
      _failed = !_here;
    } on BrowserPushException catch (e) {
      // 'denied' shows as the blocked state; anything else is a failure.
      _failed = e.code != 'denied';
    } finally {
      _permission = push.permission;
      _busy = false;
      notifyListeners();
    }
  }

  Future<void> disable() async {
    if (_busy) return;
    _start();
    try {
      final push = BrowserPush.instance;
      final endpoint = await push.currentEndpoint();
      await push.unsubscribe();
      if (endpoint.isNotEmpty) await _backend.remove(endpoint);
      _here = false;
    } finally {
      _busy = false;
      notifyListeners();
    }
  }

  void _start() {
    _busy = true;
    _failed = false;
    notifyListeners();
  }
}

class ApiPushBackend extends PushBackend {
  const ApiPushBackend();

  ApiService get _api => ApiService.instance;

  @override
  Future<String?> key() => _api.getPushVapidKey();

  @override
  Future<bool> stored(String endpoint) =>
      _api.isPushSubscriptionStored(endpoint);

  @override
  Future<bool> remove(String endpoint) => _api.deletePushSubscription(endpoint);

  /// The first time a wallet turns push on, every category is pushed. Without
  /// a `push` row the server sends urgent notifications only, which looks
  /// broken to someone who just asked for notifications. A wallet that already
  /// chose in Settings keeps its choice.
  @override
  Future<bool> save(Map<String, dynamic> subscription, String lang) async {
    if (!await _api.savePushSubscription(subscription)) return false;
    final prefs = await _api.getNotificationPrefs();
    if (prefs.any((p) => p['channel'] == kNotifPushChannel)) return true;
    for (final type in {for (final p in prefs) p['type']}.whereType<String>()) {
      await _api.updateNotificationPref(kNotifPushChannel, type, true);
    }
    return true;
  }
}
