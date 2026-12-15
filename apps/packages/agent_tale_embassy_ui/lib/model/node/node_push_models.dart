// Zero-data FCM push signal models and strict payload validators (EPIC 9,
// F-MOB-02, F-GW-10, FR-H4):
//
// Push bodies carry ONLY {type, count} (e.g. {"type":"approval_pending","count":1}).
// No report content, agreement title, counterparty, or hash ever crosses FCM.
// Tapping the notification opens the app and fetches real summaries from the
// node over TLS using the paired Officer device's JWT.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';

enum MobilePushSignalType {
  approvalPending('approval_pending'),
  healthAlarm('health_alarm');

  const MobilePushSignalType(this.wireName);
  final String wireName;

  static MobilePushSignalType? tryParse(String? raw) {
    final s = (raw ?? '').trim().toLowerCase();
    for (final v in values) {
      if (v.wireName == s) return v;
    }
    return null;
  }
}

/// Strictly zero-data notification signal parsed from FCM `message.data`.
/// Any unexpected keys present in the raw transport map are discarded and never
/// stored or displayed.
class MobilePushSignal {
  const MobilePushSignal({
    required this.type,
    required this.count,
    required this.receivedAt,
  });

  final MobilePushSignalType type;
  final int count;
  final DateTime receivedAt;

  /// Returns `true` ONLY when [data] contains strictly `type` and `count` (no
  /// extra report/metadata keys) with valid values matching Go
  /// `notify.ValidateZeroDataBody`.
  static bool isStrictZeroDataMap(Map<String, dynamic> data) {
    if (data.length != 2 ||
        !data.containsKey('type') ||
        !data.containsKey('count')) {
      return false;
    }
    return tryParseZeroData(data) != null;
  }

  /// Extracts ONLY `{type, count}` from an incoming push payload map. Returns
  /// `null` if `type` is unknown or `count < 1`.
  static MobilePushSignal? tryParseZeroData(
    Map<String, dynamic> data, {
    DateTime? receivedAt,
  }) {
    final rawType = data['type'];
    final type =
        rawType is String ? MobilePushSignalType.tryParse(rawType) : null;
    if (type == null) return null;

    final rawCount = data['count'];
    int? count;
    if (rawCount is int) {
      count = rawCount;
    } else if (rawCount is num && rawCount == rawCount.toInt()) {
      count = rawCount.toInt();
    } else if (rawCount is String) {
      count = int.tryParse(rawCount.trim());
    }
    if (count == null || count < 1) return null;

    return MobilePushSignal(
      type: type,
      count: count,
      receivedAt: (receivedAt ?? DateTime.now()).toUtc(),
    );
  }

  static MobilePushSignal? tryParseJson(String? raw, {DateTime? receivedAt}) {
    if (raw == null || raw.trim().isEmpty) return null;
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! Map<String, dynamic>) return null;
      return tryParseZeroData(decoded, receivedAt: receivedAt);
    } catch (_) {
      return null;
    }
  }

  Map<String, String> toZeroDataMap() => {
        'type': type.wireName,
        'count': '$count',
      };

  String toZeroDataJson() => jsonEncode({
        'type': type.wireName,
        'count': count,
      });
}

enum MobilePushTransportState {
  initializing,
  activeFcm,
  unavailableNoPlayServices,
  permissionDenied,
  notConfigured,
  unsupportedPlatform,
}

class MobilePushStatus {
  const MobilePushStatus({
    this.state = MobilePushTransportState.initializing,
    this.tokenRegistered = false,
    this.lastSignal,
  });

  final MobilePushTransportState state;
  final bool tokenRegistered;
  final MobilePushSignal? lastSignal;

  bool get isGmsFallback =>
      state == MobilePushTransportState.unavailableNoPlayServices;

  MobilePushStatus copyWith({
    MobilePushTransportState? state,
    bool? tokenRegistered,
    MobilePushSignal? lastSignal,
  }) =>
      MobilePushStatus(
        state: state ?? this.state,
        tokenRegistered: tokenRegistered ?? this.tokenRegistered,
        lastSignal: lastSignal ?? this.lastSignal,
      );
}

/// Formats the zero-data notification copy displayed locally on the phone
/// (e.g. `"1 rapor onay bekliyor"` / `"1 report awaiting approval"`).
String formatZeroDataPushHeadline(
  AppLocalizations l,
  MobilePushSignal signal,
) =>
    switch (signal.type) {
      MobilePushSignalType.approvalPending =>
        l.embassyMobPushApprovalPending(signal.count),
      MobilePushSignalType.healthAlarm =>
        l.embassyMobPushHealthAlarm(signal.count),
    };

/// Locale-aware zero-data notification copy used inside background isolates
/// where a `BuildContext` is unavailable.
(String title, String body) formatZeroDataBackgroundCopy(
  MobilePushSignal signal, {
  required String languageCode,
}) {
  final isTr = languageCode.toLowerCase().startsWith('tr');
  final title = isTr ? 'Embassy Onaylayıcı' : 'Embassy Approver';
  final body = switch (signal.type) {
    MobilePushSignalType.approvalPending => isTr
        ? '${signal.count} rapor onay bekliyor'
        : (signal.count == 1
            ? '1 report awaiting approval'
            : '${signal.count} reports awaiting approval'),
    MobilePushSignalType.healthAlarm => isTr
        ? '${signal.count} düğüm sağlık uyarısı'
        : (signal.count == 1
            ? '1 node health alert'
            : '${signal.count} node health alerts'),
  };
  return (title, body);
}
