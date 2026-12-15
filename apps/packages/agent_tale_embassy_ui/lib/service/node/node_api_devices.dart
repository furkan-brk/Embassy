// Paired mobile approver device endpoints on the Embassy node gateway
// (EPIC 9, F-MOB-01):
//   POST   /api/v1/devices/pair/code   (Officer: create 5-min QR pairing code)
//   POST   /api/v1/devices/pair/redeem (Public: redeem code -> device_id + JWT)
//   GET    /api/v1/devices             (Officer own / Owner+Operator all)
//   DELETE /api/v1/devices/{id}        (Revoke device_id + invalidate JWT)
import '../../model/node/node_mobile_models.dart';
import '../../model/node/node_models.dart';
import 'node_api.dart';

extension NodeDevicesApi on NodeApi {
  Future<NodeResult<NodePairingCodeBundle>> createDevicePairCode({
    String? nodeUrl,
    String? label,
  }) =>
      send(
        'POST',
        '/api/v1/devices/pair/code',
        body: {
          if (nodeUrl != null && nodeUrl.trim().isNotEmpty)
            'node_url': nodeUrl.trim(),
          if (label != null && label.trim().isNotEmpty) 'label': label.trim(),
        },
        parse: (j) => NodePairingCodeBundle.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<NodeMobileBinding>> redeemDevicePairCode({
    required String code,
    required String nodeUrl,
    String certSha256 = '',
    String? deviceId,
    String? deviceName,
    String platform = 'android',
    String? fcmToken,
  }) =>
      send(
        'POST',
        '/api/v1/devices/pair/redeem',
        body: {
          'code': code.trim(),
          if (deviceId != null && deviceId.trim().isNotEmpty)
            'device_id': deviceId.trim(),
          if (deviceName != null && deviceName.trim().isNotEmpty)
            'device_name': deviceName.trim(),
          'platform': platform,
          if (fcmToken != null && fcmToken.trim().isNotEmpty)
            'fcm_token': fcmToken.trim(),
        },
        parse: (j) {
          final m = NodeApi.map(j);
          final serverPin = normalizeCertSha256('${m['cert_sha256'] ?? ''}');
          final effectivePin = certSha256.isNotEmpty
              ? normalizeCertSha256(certSha256)
              : serverPin;
          final binding = NodeMobileBinding.fromJson({
            ...m,
            'node_url': nodeUrl,
            'cert_sha256': effectivePin,
            'paired_at': DateTime.now().toUtc().millisecondsSinceEpoch,
          });
          if (binding == null) {
            throw const FormatException('Incomplete device pairing response');
          }
          return binding;
        },
      );

  Future<NodeResult<NodeDeviceListPage>> listDevices() => send(
        'GET',
        '/api/v1/devices',
        parse: (j) => NodeDeviceListPage.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<void>> revokeDevice(String deviceId) => send(
        'DELETE',
        '/api/v1/devices/${Uri.encodeComponent(deviceId)}',
      );

  /// Registers or refreshes the device's FCM registration token on the Embassy
  /// node (`POST /api/v1/devices/register`, F-GW-10 / F-MOB-02).
  Future<NodeResult<void>> registerDevicePush({
    required String deviceId,
    required String fcmToken,
  }) =>
      send(
        'POST',
        '/api/v1/devices/register',
        body: {
          'device_id': deviceId.trim(),
          'fcm_token': fcmToken.trim(),
        },
      );

  /// Triggers a single zero-data `{type:"approval_pending", count:1}` test push
  /// to an active paired device (`POST /api/v1/devices/{id}/test-push`, F-MOB-02).
  Future<NodeResult<void>> sendTestPush(String deviceId) => send(
        'POST',
        '/api/v1/devices/${Uri.encodeComponent(deviceId)}/test-push',
      );
}
