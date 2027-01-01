// Browser push outside the browser: none.
import 'push_logic.dart';

/// Non-web stub: push is never supported.
class BrowserPush {
  static BrowserPush instance = BrowserPush();

  BrowserPushPermission get permission => BrowserPushPermission.unsupported;

  Future<String> currentEndpoint() async => '';

  Future<Map<String, dynamic>> subscribe(String vapidKey) async =>
      throw const BrowserPushException('unsupported');

  Future<String> unsubscribe() async => '';

  Future<void> close(int from, int to) async {}
}
