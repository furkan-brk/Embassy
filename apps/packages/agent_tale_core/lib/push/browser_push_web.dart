// Turns browser push on and off.
import 'dart:convert';
import 'dart:js_interop';

import 'package:agent_tale_core/utils/snack_bar_service.dart';

import 'push_logic.dart';

// window.agentTalePush.* from web/push_bridge.js.
@JS('agentTalePush')
external JSObject? get _bridge;

@JS('agentTalePush.state')
external JSString _state();

@JS('agentTalePush.endpoint')
external JSPromise<JSString> _endpoint();

@JS('agentTalePush.subscribe')
external JSPromise<JSString> _subscribe(JSString vapidKey);

@JS('agentTalePush.unsubscribe')
external JSPromise<JSString> _unsubscribe();

@JS('agentTalePush.close')
external JSPromise<JSAny?> _close(JSNumber from, JSNumber to);

/// Browser side of push notifications: permission, the service worker and
/// the PushManager subscription. Permission is only requested by [subscribe].
class BrowserPush {
  static BrowserPush instance = BrowserPush();

  bool get _loaded => _bridge != null;

  BrowserPushPermission get permission {
    if (!_loaded) return BrowserPushPermission.unsupported;
    return browserPushPermissionFrom(_state().toDart);
  }

  /// This browser's subscription endpoint, '' when none.
  Future<String> currentEndpoint() async {
    if (!_loaded) return '';
    try {
      return (await _endpoint().toDart).toDart;
    } catch (e) {
      SnackBarService.log('BrowserPush.currentEndpoint: $e');
      return '';
    }
  }

  /// Asks permission (call from a click), subscribes with [vapidKey] and
  /// returns PushSubscription.toJSON().
  Future<Map<String, dynamic>> subscribe(String vapidKey) async {
    if (!_loaded) throw const BrowserPushException('unsupported');
    try {
      final raw = (await _subscribe(vapidKey.toJS).toDart).toDart;
      return jsonDecode(raw) as Map<String, dynamic>;
    } catch (e) {
      final msg = e.toString();
      if (msg.contains('denied')) throw const BrowserPushException('denied');
      if (msg.contains('unsupported')) {
        throw const BrowserPushException('unsupported');
      }
      SnackBarService.log('BrowserPush.subscribe: $e');
      throw const BrowserPushException('failed');
    }
  }

  /// Unsubscribes this browser; returns the removed endpoint or ''.
  Future<String> unsubscribe() async {
    if (!_loaded) return '';
    try {
      return (await _unsubscribe().toDart).toDart;
    } catch (e) {
      SnackBarService.log('BrowserPush.unsubscribe: $e');
      return '';
    }
  }

  /// Takes the system notifications of inbox rows [from]..[to] off this
  /// computer.
  Future<void> close(int from, int to) async {
    if (!_loaded) return;
    try {
      await _close(from.toJS, to.toJS).toDart;
    } catch (e) {
      SnackBarService.log('BrowserPush.close: $e');
    }
  }
}
