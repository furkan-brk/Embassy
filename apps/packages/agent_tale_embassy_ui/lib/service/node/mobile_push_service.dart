// Zero-data FCM push client abstraction & conditional factory (EPIC 9,
// F-MOB-02). On Android/iOS it initializes Firebase Messaging + local zero-data
// notifications and falls back gracefully when Google Play Services is absent.
import 'package:flutter/foundation.dart';

import '../../model/node/node_push_models.dart';
import 'mobile_push_service_stub.dart'
    if (dart.library.io) 'mobile_push_service_mobile.dart' as impl;

class MobilePushInitResult {
  const MobilePushInitResult({
    required this.state,
    this.fcmToken,
    this.initialTapSignal,
  });

  final MobilePushTransportState state;
  final String? fcmToken;
  final MobilePushSignal? initialTapSignal;
}

/// Platform-agnostic interface for receiving zero-data `{type, count}` pushes,
/// registering/refreshing FCM device tokens, and displaying local notifications
/// without ever sending report content over third-party push relays.
abstract class MobilePushClient {
  Future<MobilePushInitResult> init({
    required ValueChanged<MobilePushSignal> onForegroundSignal,
    required ValueChanged<MobilePushSignal> onNotificationTap,
    required ValueChanged<String> onTokenRefresh,
  });

  Future<void> showLocalZeroDataNotification({
    required String title,
    required String body,
    required MobilePushSignal signal,
  });

  Future<void> dispose();
}

/// Returns the platform-appropriate [MobilePushClient] (FCM + local
/// notifications on Android/iOS; safe no-op stub on Web/desktop).
MobilePushClient createDefaultMobilePushClient() =>
    impl.createPlatformMobilePushClient();

/// Classifies a Firebase/FCM exception string into Google Play Services absence
/// (`unavailableNoPlayServices`) vs missing Firebase project config
/// (`notConfigured`) so de-Googled devices fall back to TLS SSE cleanly.
MobilePushTransportState classifyPushInitFailure(Object error) {
  final msg = error.toString().toLowerCase();
  if (msg.contains('service_missing') ||
      msg.contains('play_services') ||
      msg.contains('play services') ||
      msg.contains('missing_instanceid_service') ||
      msg.contains('gms') ||
      msg.contains('fis_auth_error')) {
    return MobilePushTransportState.unavailableNoPlayServices;
  }
  return MobilePushTransportState.notConfigured;
}
