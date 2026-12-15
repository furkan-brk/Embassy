import 'package:flutter/foundation.dart';

import '../../model/node/node_push_models.dart';
import 'mobile_push_service.dart';

MobilePushClient createPlatformMobilePushClient() => const _StubPushClient();

class _StubPushClient implements MobilePushClient {
  const _StubPushClient();

  @override
  Future<MobilePushInitResult> init({
    required ValueChanged<MobilePushSignal> onForegroundSignal,
    required ValueChanged<MobilePushSignal> onNotificationTap,
    required ValueChanged<String> onTokenRefresh,
  }) async =>
      const MobilePushInitResult(
        state: MobilePushTransportState.unsupportedPlatform,
      );

  @override
  Future<void> showLocalZeroDataNotification({
    required String title,
    required String body,
    required MobilePushSignal signal,
  }) async {}

  @override
  Future<void> dispose() async {}
}
