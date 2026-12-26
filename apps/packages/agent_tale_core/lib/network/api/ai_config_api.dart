// lib/service/api/ai_config_api.dart — ApiService domain surface for the
// platform-wide admin AI provider configuration (v3.80). Generalized from
// v3.77's Lore-only `getLoreAiConfig`/`saveLoreAiConfig`/`testLoreAiConfig`
// (formerly in lore_api.dart) — the backend now covers every AI usage
// platform-wide (Lore, Assistant, Legend, AI Pipeline, MCP Bridge, MCP Base),
// returning one row ("slot") per usage point instead of two fixed Lore slots.
// Part of the api_service.dart library.

part of '../api_service.dart';

mixin _AiConfigApi on _ApiBase {
  /// GET /ai-config — admin-only. Returns null for a denied or failed request so
  /// the caller can hide the whole section; returns every registered slot
  /// (masked config, or a "no override yet" placeholder) on success.
  Future<List<Map<String, dynamic>>?> getAiConfig() async {
    try {
      final res = await _http
          .get(Uri.parse(ApiConstants.aiConfig), headers: _headers)
          .timeout(const Duration(seconds: 10));
      if (res.statusCode == 200) {
        final data = jsonDecode(res.body) as Map<String, dynamic>;
        return ((data['slots'] as List<dynamic>?) ?? const [])
            .whereType<Map<String, dynamic>>()
            .toList();
      }
      if (res.statusCode == 403) return null;
      SnackBarService.log('getAiConfig: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('getAiConfig: $e');
    }
    return null;
  }

  /// POST /ai-config — admin-only. body must include `slot`. Returns the
  /// saved masked slot view on success, null otherwise.
  Future<Map<String, dynamic>?> saveAiConfig(Map<String, dynamic> body) async {
    try {
      final res = await _http
          .post(
            Uri.parse(ApiConstants.aiConfig),
            headers: _headers,
            body: jsonEncode(body),
          )
          .timeout(const Duration(seconds: 15));
      if (res.statusCode == 200) {
        return jsonDecode(res.body) as Map<String, dynamic>;
      }
      SnackBarService.log(
        'saveAiConfig: HTTP ${res.statusCode}',
        detail: res.body,
      );
    } catch (e) {
      SnackBarService.log('saveAiConfig: $e');
    }
    return null;
  }

  /// POST /ai-config/test — admin-only live connectivity ping.
  /// Returns `{success, message, latency_ms}` or null on transport failure.
  Future<Map<String, dynamic>?> testAiConfig(Map<String, dynamic> body) async {
    try {
      final res = await _http
          .post(
            Uri.parse('${ApiConstants.aiConfig}/test'),
            headers: _headers,
            body: jsonEncode(body),
          )
          .timeout(const Duration(seconds: 20));
      if (res.statusCode == 200) {
        return jsonDecode(res.body) as Map<String, dynamic>;
      }
      SnackBarService.log('testAiConfig: HTTP ${res.statusCode}');
    } catch (e) {
      SnackBarService.log('testAiConfig: $e');
    }
    return null;
  }
}
