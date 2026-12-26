// Platform roles (RBAC, auth-service /api/v1/roles). The server resolves
// roles from ADMIN_WALLETS plus granted rows; the client only reads them to
// decide which settings to show and to manage grants as an admin.
// Part of the api_service.dart library.

part of '../api_service.dart';

mixin _RolesApi on _ApiBase {
  /// GET /roles/me — the signed-in wallet's roles; empty when none or when
  /// the request fails (the UI then hides admin-only sections).
  Future<List<String>> getMyRoles() async {
    try {
      final res = await _http
          .get(Uri.parse('${ApiConstants.roles}/me'), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        return ((data['roles'] as List<dynamic>?) ?? const [])
            .whereType<String>()
            .toList();
      }
    } catch (e) {
      SnackBarService.log('getMyRoles: $e');
    }
    return const [];
  }

  /// GET /roles — every role holder (admin). Null when denied or failed.
  Future<List<Map<String, dynamic>>?> listRoles() async {
    try {
      final res = await _http
          .get(Uri.parse(ApiConstants.roles), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        return ((data['members'] as List<dynamic>?) ?? const [])
            .whereType<Map<String, dynamic>>()
            .toList();
      }
      SnackBarService.log('listRoles: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('listRoles: $e');
    }
    return null;
  }

  /// POST /roles — grant. Returns null on success, else the server's
  /// message (or a transport error string).
  Future<String?> grantRole(String wallet, String role) async {
    try {
      final res = await _http
          .post(
            Uri.parse(ApiConstants.roles),
            headers: _headers,
            body: jsonEncode({'wallet': wallet, 'role': role}),
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) return null;
      return _roleError(res.body);
    } catch (e) {
      return '$e';
    }
  }

  /// DELETE /roles/:wallet/:role — revoke. Null on success, else a message.
  Future<String?> revokeRole(String wallet, String role) async {
    try {
      final res = await _http
          .delete(
            Uri.parse(
              '${ApiConstants.roles}/${Uri.encodeComponent(wallet)}/'
              '${Uri.encodeComponent(role)}',
            ),
            headers: _headers,
          )
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) return null;
      return _roleError(res.body);
    } catch (e) {
      return '$e';
    }
  }

  String _roleError(String body) {
    try {
      final data = jsonDecode(body) as Map<String, dynamic>;
      return (data['error'] as String?) ?? body;
    } catch (_) {
      return body;
    }
  }
}
