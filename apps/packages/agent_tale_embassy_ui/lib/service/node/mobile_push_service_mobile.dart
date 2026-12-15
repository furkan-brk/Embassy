import 'dart:async';
import 'dart:io';

import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter_local_notifications/flutter_local_notifications.dart';

import '../../model/node/node_push_models.dart';
import 'mobile_push_service.dart';

const _kApprovalChannelId = 'embassy_approvals';
const _kApprovalChannelName = 'Embassy Approvals';
const _kApprovalChannelDesc =
    'Zero-data notifications when Embassy reports await Officer approval.';
const _kApprovalNotificationId = 9001;

const _kFcmAppId = String.fromEnvironment('EMBASSY_FCM_APP_ID');
const _kFcmApiKey = String.fromEnvironment('EMBASSY_FCM_API_KEY');
const _kFcmSenderId = String.fromEnvironment('EMBASSY_FCM_SENDER_ID');
const _kFcmProjectId = String.fromEnvironment('EMBASSY_FCM_PROJECT_ID');

/// Top-level background FCM handler invoked by Android when a data-only
/// `{type, count}` push arrives while the app is backgrounded or terminated.
/// Displays ONLY generic localized copy (e.g. `"1 rapor onay bekliyor"`).
@pragma('vm:entry-point')
Future<void> embassyFcmBackgroundHandler(RemoteMessage message) async {
  final signal = MobilePushSignal.tryParseZeroData(message.data);
  if (signal == null) return;
  final lang = PlatformDispatcher.instance.locale.languageCode;
  final (title, body) =
      formatZeroDataBackgroundCopy(signal, languageCode: lang);
  final plugin = FlutterLocalNotificationsPlugin();
  await plugin.initialize(
    const InitializationSettings(
      android: AndroidInitializationSettings('@mipmap/ic_launcher'),
    ),
  );
  await _showAndroidLocalZeroData(
    plugin,
    title: title,
    body: body,
    signal: signal,
  );
}

Future<void> _showAndroidLocalZeroData(
  FlutterLocalNotificationsPlugin plugin, {
  required String title,
  required String body,
  required MobilePushSignal signal,
}) =>
    plugin.show(
      _kApprovalNotificationId,
      title,
      body,
      const NotificationDetails(
        android: AndroidNotificationDetails(
          _kApprovalChannelId,
          _kApprovalChannelName,
          channelDescription: _kApprovalChannelDesc,
          importance: Importance.high,
          priority: Priority.high,
          visibility: NotificationVisibility.private,
        ),
      ),
      payload: signal.toZeroDataJson(),
    );

MobilePushClient createPlatformMobilePushClient() =>
    _AndroidIosMobilePushClient();

class _AndroidIosMobilePushClient implements MobilePushClient {
  final FlutterLocalNotificationsPlugin _local =
      FlutterLocalNotificationsPlugin();
  final List<StreamSubscription<Object?>> _subs = [];
  bool _localReady = false;

  bool get _isMobileOs => !kIsWeb && (Platform.isAndroid || Platform.isIOS);

  @override
  Future<MobilePushInitResult> init({
    required ValueChanged<MobilePushSignal> onForegroundSignal,
    required ValueChanged<MobilePushSignal> onNotificationTap,
    required ValueChanged<String> onTokenRefresh,
  }) async {
    if (!_isMobileOs) {
      return const MobilePushInitResult(
        state: MobilePushTransportState.unsupportedPlatform,
      );
    }

    MobilePushSignal? initialTap;
    try {
      await _local.initialize(
        const InitializationSettings(
          android: AndroidInitializationSettings('@mipmap/ic_launcher'),
        ),
        onDidReceiveNotificationResponse: (resp) {
          final signal = MobilePushSignal.tryParseJson(resp.payload);
          if (signal != null) onNotificationTap(signal);
        },
      );
      _localReady = true;
      final launch = await _local.getNotificationAppLaunchDetails();
      if (launch?.didNotificationLaunchApp == true) {
        initialTap = MobilePushSignal.tryParseJson(
          launch?.notificationResponse?.payload,
        );
      }
      final androidImpl = _local.resolvePlatformSpecificImplementation<
          AndroidFlutterLocalNotificationsPlugin>();
      await androidImpl?.createNotificationChannel(
        const AndroidNotificationChannel(
          _kApprovalChannelId,
          _kApprovalChannelName,
          description: _kApprovalChannelDesc,
          importance: Importance.high,
        ),
      );
      await androidImpl?.requestNotificationsPermission();
    } catch (_) {
      // Local notifications remain optional if platform setup is absent.
    }

    try {
      await _ensureFirebaseApp();
    } catch (e) {
      return MobilePushInitResult(
        state: classifyPushInitFailure(e),
        initialTapSignal: initialTap,
      );
    }

    try {
      final messaging = FirebaseMessaging.instance;
      FirebaseMessaging.onBackgroundMessage(embassyFcmBackgroundHandler);

      final settings = await messaging.requestPermission();
      if (settings.authorizationStatus == AuthorizationStatus.denied) {
        return MobilePushInitResult(
          state: MobilePushTransportState.permissionDenied,
          initialTapSignal: initialTap,
        );
      }

      final initialMsg = await messaging.getInitialMessage();
      if (initialMsg != null) {
        final sig = MobilePushSignal.tryParseZeroData(initialMsg.data);
        if (sig != null) initialTap = sig;
      }

      _subs.add(
        FirebaseMessaging.onMessage.listen((msg) {
          final sig = MobilePushSignal.tryParseZeroData(msg.data);
          if (sig != null) onForegroundSignal(sig);
        }),
      );
      _subs.add(
        FirebaseMessaging.onMessageOpenedApp.listen((msg) {
          final sig = MobilePushSignal.tryParseZeroData(msg.data);
          if (sig != null) onNotificationTap(sig);
        }),
      );
      _subs.add(
        messaging.onTokenRefresh.listen((tok) {
          final trimmed = tok.trim();
          if (trimmed.isNotEmpty) onTokenRefresh(trimmed);
        }),
      );

      final token = (await messaging.getToken())?.trim();
      if (token == null || token.isEmpty) {
        return MobilePushInitResult(
          state: MobilePushTransportState.unavailableNoPlayServices,
          initialTapSignal: initialTap,
        );
      }
      return MobilePushInitResult(
        state: MobilePushTransportState.activeFcm,
        fcmToken: token,
        initialTapSignal: initialTap,
      );
    } catch (e) {
      return MobilePushInitResult(
        state: classifyPushInitFailure(e),
        initialTapSignal: initialTap,
      );
    }
  }

  Future<void> _ensureFirebaseApp() async {
    if (Firebase.apps.isNotEmpty) return;
    if (_kFcmAppId.isNotEmpty &&
        _kFcmApiKey.isNotEmpty &&
        _kFcmSenderId.isNotEmpty &&
        _kFcmProjectId.isNotEmpty) {
      await Firebase.initializeApp(
        options: const FirebaseOptions(
          apiKey: _kFcmApiKey,
          appId: _kFcmAppId,
          messagingSenderId: _kFcmSenderId,
          projectId: _kFcmProjectId,
        ),
      );
      return;
    }
    // Falls back to native google-services.json when bundled at release time.
    await Firebase.initializeApp();
  }

  @override
  Future<void> showLocalZeroDataNotification({
    required String title,
    required String body,
    required MobilePushSignal signal,
  }) async {
    if (!_localReady) return;
    await _showAndroidLocalZeroData(
      _local,
      title: title,
      body: body,
      signal: signal,
    );
  }

  @override
  Future<void> dispose() async {
    for (final s in _subs) {
      await s.cancel();
    }
    _subs.clear();
  }
}
