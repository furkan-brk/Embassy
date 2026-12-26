// lib/service/api/user_ai_provider_api.dart — ApiService domain surface for
// "bring your own key": the signed-in user's own AI provider that their agent
// chats run on (`/api/v1/user/ai-provider`). Unlike `_AiConfigApi` (admin,
// platform-wide slots) this is per-user and open to every signed-in wallet.
// Nothing here is cached, so save/delete have no cache to invalidate.
// Part of the api_service.dart library.

part of '../api_service.dart';

mixin _UserAiProviderApi on _ApiBase {
  /// GET /user/ai-provider — the caller's masked config plus the provider
  /// catalog. `null` on any failure (signed out, network, non-200).
  Future<UserAiProviderModel?> getUserAiProvider() async {
    try {
      final res = await _http
          .get(Uri.parse(ApiConstants.userAiProvider), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        return UserAiProviderModel.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log('getUserAiProvider: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('getUserAiProvider: $e');
    }
    return null;
  }

  /// PUT /user/ai-provider. An empty [apiKey] on the stored provider keeps
  /// the stored key. Returns the saved view, or the backend's `error` text
  /// (400) / `''` (transport failure) in `error`.
  Future<({UserAiProviderModel? model, String? error})> saveUserAiProvider({
    required String provider,
    String apiKey = '',
    String baseUrl = '',
    String model = '',
    List<String> availableModels = const [],
    bool enabled = true,
  }) async {
    try {
      final res = await _http
          .put(
            Uri.parse(ApiConstants.userAiProvider),
            headers: _headers,
            body: jsonEncode({
              'provider': provider,
              'api_key': apiKey,
              'base_url': baseUrl,
              'model': model,
              'available_models': availableModels,
              'enabled': enabled,
            }),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200) {
        return (
          model: UserAiProviderModel.fromJson(
            jsonDecode(res.body) as Map<String, dynamic>,
          ),
          error: null,
        );
      }
      SnackBarService.log('saveUserAiProvider: HTTP ${res.statusCode}');
      return (model: null, error: _userAiErrorText(res.body));
    } catch (e) {
      SnackBarService.log('saveUserAiProvider: $e');
      return (model: null, error: '');
    }
  }

  /// DELETE /user/ai-provider → 204. True on success.
  Future<bool> deleteUserAiProvider() async {
    try {
      final res = await _http
          .delete(Uri.parse(ApiConstants.userAiProvider), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 204 || res.statusCode == 200) return true;
      SnackBarService.log('deleteUserAiProvider: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('deleteUserAiProvider: $e');
    }
    return false;
  }

  /// POST /user/ai-provider/test — live ping. An empty [apiKey] tests the
  /// stored key. `null` on transport failure / non-200.
  Future<ProviderTestResult?> testUserAiProvider({
    required String provider,
    String apiKey = '',
    String baseUrl = '',
  }) async {
    try {
      final res = await _http
          .post(
            Uri.parse('${ApiConstants.userAiProvider}/test'),
            headers: _headers,
            body: jsonEncode({
              'provider': provider,
              'api_key': apiKey,
              'base_url': baseUrl,
            }),
          )
          .timeout(const Duration(seconds: 20));
      if (res.statusCode == 200) {
        return ProviderTestResult.fromJson(
          jsonDecode(res.body) as Map<String, dynamic>,
        );
      }
      SnackBarService.log('testUserAiProvider: HTTP ${res.statusCode}');
      final err = _userAiErrorText(res.body);
      if (err.isNotEmpty) {
        return ProviderTestResult(success: false, message: err);
      }
    } catch (e) {
      SnackBarService.log('testUserAiProvider: $e');
    }
    return null;
  }

  /// The `error` field of a JSON error body, or `''`.
  String _userAiErrorText(String body) {
    try {
      final data = jsonDecode(body);
      if (data is Map && data['error'] is String) {
        return data['error'] as String;
      }
    } catch (_) {}
    return '';
  }
}
