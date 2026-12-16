// Models and QR payload parser for the Embassy Mobile Approver (EPIC 9,
// F-MOB-01..04): 5-minute single-use pairing codes, TLS certificate SHA-256
// pinning metadata, paired device records, persisted mobile binding, and
// node-aligned app version metadata.
import 'dart:convert';

/// Canonical Embassy node version mirrored from `services/mcpbase-service/VERSION`
/// so the mobile APK's `versionName` stays locked to the node release (F-MOB-04).
const kEmbassyNodeVersion = '0.1.0';

/// Runtime mobile app version injected at release build time via
/// `--dart-define=EMBASSY_APP_VERSION=...` (defaults to [kEmbassyNodeVersion]).
const kEmbassyMobileAppVersion = String.fromEnvironment(
  'EMBASSY_APP_VERSION',
  defaultValue: kEmbassyNodeVersion,
);

/// Normalizes a SHA-256 certificate fingerprint (stripping optional `sha256:`
/// prefix and `:` / `-` / whitespace separators) into a lowercase 64-character
/// hex string, or returns `''` if invalid.
String normalizeCertSha256(String? raw) {
  if (raw == null) return '';
  var s = raw.trim().toLowerCase();
  if (s.startsWith('sha256:')) {
    s = s.substring('sha256:'.length);
  } else if (s.startsWith('sha-256:')) {
    s = s.substring('sha-256:'.length);
  }
  final cleaned = s.replaceAll(RegExp(r'[:\-\s]'), '');
  if (!RegExp(r'^[0-9a-f]{64}$').hasMatch(cleaned)) return '';
  return cleaned;
}

/// Formats a normalized 64-char SHA-256 fingerprint for compact human reading
/// (e.g. `AB12:CD34:EF56 … 7890:1234:5678`).
String formatCertSha256Preview(String raw) {
  final pin = normalizeCertSha256(raw);
  if (pin.isEmpty) return '';
  final upper = pin.toUpperCase();
  String group(String s) => [
        for (var i = 0; i < s.length; i += 4)
          s.substring(i, (i + 4).clamp(0, s.length)),
      ].join(':');
  return '${group(upper.substring(0, 12))} … ${group(upper.substring(upper.length - 12))}';
}

/// Returns true for HTTPS origins and loopback HTTP endpoints used in local
/// development or automated tests.
bool isAllowedMobileNodeUri(Uri uri) {
  if (uri.host.isEmpty || uri.userInfo.isNotEmpty) return false;
  if (uri.scheme == 'https') return true;
  if (uri.scheme == 'http') {
    final host = uri.host.toLowerCase();
    return host == 'localhost' || host == '127.0.0.1' || host == '10.0.2.2';
  }
  return false;
}

/// Normalizes a mobile node base URL (trims trailing slash and strips query /
/// fragment), returning `null` if invalid or disallowed.
String? normalizeMobileNodeUrl(String raw) {
  final trimmed = raw.trim();
  if (trimmed.isEmpty || RegExp(r'[\s\\@]').hasMatch(trimmed)) return null;
  final uri = Uri.tryParse(trimmed);
  if (uri == null || !isAllowedMobileNodeUri(uri)) return null;
  final cleanPath = uri.path.replaceAll(RegExp(r'/+$'), '');
  final rebuilt = Uri(
    scheme: uri.scheme,
    host: uri.host,
    port: uri.hasPort ? uri.port : null,
    path: cleanPath,
  );
  return rebuilt.toString();
}

/// Decoded QR payload emitted by `POST /api/v1/devices/pair/code`
/// (`embassy://pair?v=1&url=...&code=...&pin=...&node=...&exp=...`).
class EmbassyPairingPayload {
  const EmbassyPairingPayload({
    required this.nodeUrl,
    required this.code,
    this.certSha256 = '',
    this.nodeAddress = '',
    this.expiresAt,
  });

  final String nodeUrl;
  final String code;

  /// Lowercase 64-hex SHA-256 fingerprint of the node's TLS leaf certificate.
  final String certSha256;
  final String nodeAddress;
  final DateTime? expiresAt;

  bool get hasCertPin => certSha256.isNotEmpty;

  String get host => Uri.tryParse(nodeUrl)?.host ?? '';

  bool isExpired([DateTime? now]) {
    final exp = expiresAt;
    if (exp == null) return false;
    return !(now ?? DateTime.now().toUtc()).isBefore(exp);
  }

  String toQrUri() {
    final params = <String, String>{
      'v': '1',
      'url': nodeUrl,
      'code': code,
      if (certSha256.isNotEmpty) 'pin': certSha256,
      if (nodeAddress.isNotEmpty) 'node': nodeAddress,
      if (expiresAt != null) 'exp': '${expiresAt!.millisecondsSinceEpoch}',
    };
    return Uri(scheme: 'embassy', host: 'pair', queryParameters: params)
        .toString();
  }

  /// Parses either a canonical `embassy://pair?v=1&...` URI or a JSON object
  /// containing `{url|node_url, code, pin|cert_sha256, node|node_addr, exp|expires_at}`.
  static EmbassyPairingPayload? tryParse(String raw) {
    final trimmed = raw.trim();
    if (trimmed.isEmpty) return null;

    if (trimmed.startsWith('{')) {
      try {
        final decoded = jsonDecode(trimmed);
        if (decoded is! Map<String, dynamic>) return null;
        return _fromFields(
          rawUrl: '${decoded['url'] ?? decoded['node_url'] ?? ''}',
          rawCode: '${decoded['code'] ?? ''}',
          rawPin: '${decoded['pin'] ?? decoded['cert_sha256'] ?? ''}',
          rawNode: '${decoded['node'] ?? decoded['node_addr'] ?? ''}',
          rawExp: decoded['exp'] ?? decoded['expires_at'],
        );
      } catch (_) {
        return null;
      }
    }

    final uri = Uri.tryParse(trimmed);
    if (uri == null ||
        uri.scheme.toLowerCase() != 'embassy' ||
        uri.host.toLowerCase() != 'pair') {
      return null;
    }
    final q = uri.queryParameters;
    return _fromFields(
      rawUrl: q['url'] ?? '',
      rawCode: q['code'] ?? '',
      rawPin: q['pin'] ?? q['cert_sha256'] ?? '',
      rawNode: q['node'] ?? q['node_addr'] ?? '',
      rawExp: q['exp'] ?? q['expires_at'],
    );
  }

  static EmbassyPairingPayload? _fromFields({
    required String rawUrl,
    required String rawCode,
    required String rawPin,
    required String rawNode,
    Object? rawExp,
  }) {
    final url = normalizeMobileNodeUrl(rawUrl);
    final code = rawCode.trim();
    if (url == null || code.isEmpty || code.length > 256) return null;

    final pinTrimmed = rawPin.trim();
    final pin = normalizeCertSha256(pinTrimmed);
    if (pinTrimmed.isNotEmpty && pin.isEmpty) {
      // Reject malformed certificate pins rather than silently dropping pinning.
      return null;
    }

    DateTime? expiresAt;
    if (rawExp is int && rawExp > 0) {
      expiresAt = DateTime.fromMillisecondsSinceEpoch(rawExp, isUtc: true);
    } else if (rawExp is String && rawExp.trim().isNotEmpty) {
      final ms = int.tryParse(rawExp.trim());
      if (ms != null && ms > 0) {
        expiresAt = DateTime.fromMillisecondsSinceEpoch(ms, isUtc: true);
      } else {
        expiresAt = DateTime.tryParse(rawExp.trim())?.toUtc();
      }
    }

    return EmbassyPairingPayload(
      nodeUrl: url,
      code: code,
      certSha256: pin,
      nodeAddress: rawNode.trim().toLowerCase(),
      expiresAt: expiresAt,
    );
  }
}

/// Response of `POST /api/v1/devices/pair/code` shown as a QR code on the Web
/// dashboard for the Officer to scan with the Android approver app.
class NodePairingCodeBundle {
  const NodePairingCodeBundle({
    required this.code,
    required this.expiresAt,
    required this.ttlSeconds,
    required this.nodeUrl,
    required this.certSha256,
    required this.nodeAddr,
    required this.wallet,
    required this.qrUri,
  });

  final String code;
  final DateTime expiresAt;
  final int ttlSeconds;
  final String nodeUrl;
  final String certSha256;
  final String nodeAddr;
  final String wallet;
  final String qrUri;

  factory NodePairingCodeBundle.fromJson(Map<String, dynamic> j) {
    final expMs = (j['expires_at'] as num?)?.toInt() ?? 0;
    final exp = expMs > 0
        ? DateTime.fromMillisecondsSinceEpoch(expMs, isUtc: true)
        : DateTime.tryParse('${j['expires_at_iso'] ?? ''}')?.toUtc() ??
            DateTime.now().toUtc().add(const Duration(minutes: 5));
    return NodePairingCodeBundle(
      code: '${j['code'] ?? ''}',
      expiresAt: exp,
      ttlSeconds: (j['ttl_seconds'] as num?)?.toInt() ?? 300,
      nodeUrl: '${j['node_url'] ?? ''}',
      certSha256: normalizeCertSha256('${j['cert_sha256'] ?? ''}'),
      nodeAddr: '${j['node_addr'] ?? ''}',
      wallet: '${j['wallet'] ?? ''}',
      qrUri: '${j['qr_uri'] ?? ''}',
    );
  }
}

/// One paired mobile approver device returned by `GET /api/v1/devices`.
class NodePairedDevice {
  const NodePairedDevice({
    required this.deviceId,
    required this.wallet,
    required this.name,
    required this.platform,
    required this.pairedAt,
    this.lastSeenAt,
    required this.revoked,
    this.revokedAt,
    this.revokedBy = '',
    this.hasFcmToken = false,
    this.certSha256 = '',
  });

  final String deviceId;
  final String wallet;
  final String name;
  final String platform;
  final DateTime pairedAt;
  final DateTime? lastSeenAt;
  final bool revoked;
  final DateTime? revokedAt;
  final String revokedBy;
  final bool hasFcmToken;
  final String certSha256;

  factory NodePairedDevice.fromJson(Map<String, dynamic> j) => NodePairedDevice(
        deviceId: '${j['device_id'] ?? ''}',
        wallet: '${j['wallet'] ?? ''}',
        name: '${j['name'] ?? ''}',
        platform: '${j['platform'] ?? 'android'}',
        pairedAt: _parseMs(j['paired_at']) ?? DateTime.now().toUtc(),
        lastSeenAt: _parseMs(j['last_seen_at']),
        revoked: j['revoked'] == true,
        revokedAt: _parseMs(j['revoked_at']),
        revokedBy: '${j['revoked_by'] ?? ''}',
        hasFcmToken: j['has_fcm_token'] == true,
        certSha256: normalizeCertSha256('${j['cert_sha256'] ?? ''}'),
      );

  static DateTime? _parseMs(Object? raw) {
    final ms = (raw as num?)?.toInt() ?? 0;
    if (ms <= 0) return null;
    return DateTime.fromMillisecondsSinceEpoch(ms, isUtc: true);
  }
}

/// Response of `GET /api/v1/devices`.
class NodeDeviceListPage {
  const NodeDeviceListPage({
    required this.devices,
    required this.activeCount,
    required this.revokedCount,
  });

  final List<NodePairedDevice> devices;
  final int activeCount;
  final int revokedCount;

  factory NodeDeviceListPage.fromJson(Map<String, dynamic> j) {
    final rawList = (j['devices'] as List?) ?? const [];
    final items = [
      for (final item in rawList)
        if (item is Map<String, dynamic>) NodePairedDevice.fromJson(item),
    ];
    final active = (j['active_count'] as num?)?.toInt() ??
        items.where((d) => !d.revoked).length;
    final revoked = (j['revoked_count'] as num?)?.toInt() ??
        items.where((d) => d.revoked).length;
    return NodeDeviceListPage(
      devices: items,
      activeCount: active,
      revokedCount: revoked,
    );
  }
}

/// Response of `POST /api/v1/devices/pair/redeem` and persisted mobile binding.
class NodeMobileBinding {
  const NodeMobileBinding({
    required this.nodeUrl,
    required this.certSha256,
    required this.deviceId,
    required this.wallet,
    required this.nodeAddr,
    required this.token,
    required this.expiresAt,
    required this.pairedAt,
  });

  final String nodeUrl;
  final String certSha256;
  final String deviceId;
  final String wallet;
  final String nodeAddr;
  final String token;
  final DateTime expiresAt;
  final DateTime pairedAt;

  String get host => Uri.tryParse(nodeUrl)?.host ?? '';

  NodeMobileBinding copyWith({String? token, DateTime? expiresAt}) =>
      NodeMobileBinding(
        nodeUrl: nodeUrl,
        certSha256: certSha256,
        deviceId: deviceId,
        wallet: wallet,
        nodeAddr: nodeAddr,
        token: token ?? this.token,
        expiresAt: expiresAt ?? this.expiresAt,
        pairedAt: pairedAt,
      );

  Map<String, dynamic> toJson() => {
        'node_url': nodeUrl,
        'cert_sha256': certSha256,
        'device_id': deviceId,
        'wallet': wallet,
        'node_addr': nodeAddr,
        'token': token,
        'expires_at': expiresAt.millisecondsSinceEpoch,
        'paired_at': pairedAt.millisecondsSinceEpoch,
      };

  static NodeMobileBinding? fromJson(Map<String, dynamic> j) {
    final nodeUrl = normalizeMobileNodeUrl('${j['node_url'] ?? ''}');
    final deviceId = '${j['device_id'] ?? ''}'.trim();
    final wallet = '${j['wallet'] ?? ''}'.trim().toLowerCase();
    final token = '${j['token'] ?? ''}'.trim();
    if (nodeUrl == null ||
        deviceId.isEmpty ||
        wallet.isEmpty ||
        token.isEmpty) {
      return null;
    }
    final expMs = (j['expires_at'] as num?)?.toInt() ?? 0;
    final pairedMs = (j['paired_at'] as num?)?.toInt() ?? 0;
    return NodeMobileBinding(
      nodeUrl: nodeUrl,
      certSha256: normalizeCertSha256('${j['cert_sha256'] ?? ''}'),
      deviceId: deviceId,
      wallet: wallet,
      nodeAddr: '${j['node_addr'] ?? ''}'.trim().toLowerCase(),
      token: token,
      expiresAt: expMs > 0
          ? DateTime.fromMillisecondsSinceEpoch(expMs, isUtc: true)
          : DateTime.now().toUtc().add(const Duration(minutes: 30)),
      pairedAt: pairedMs > 0
          ? DateTime.fromMillisecondsSinceEpoch(pairedMs, isUtc: true)
          : DateTime.now().toUtc(),
    );
  }
}
