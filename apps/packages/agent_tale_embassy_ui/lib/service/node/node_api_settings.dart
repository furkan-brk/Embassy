// Node API calls for Settings, LLM probe, Officer listing, and Node identity
// (F-UI-17).
import '../../model/node/node_models.dart';
import '../../model/node/node_settings_models.dart';
import 'node_api.dart';

extension NodeSettingsApi on NodeApi {
  Future<NodeResult<String>> registryWrite(
    String action,
    Map<String, dynamic> fields,
  ) =>
      send(
        'POST',
        '/api/v1/node/$action',
        body: fields,
        timeout: NodeApi.chainTimeout,
        parse: (j) => NodeApi.map(j)['status'] as String,
      );

  Future<NodeResult<NodeSettingsSnapshot>> settings() => send(
        'GET',
        '/api/v1/settings',
        parse: (j) => NodeSettingsSnapshot.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<NodeSettingsSnapshot>> updateSettings({
    String? provider,
    String? baseUrl,
    String? model,
    bool? cloudEnabled,
    String? defaultDataClass,
    bool? pushEnabled,
    List<String>? cidrs,
  }) {
    final llm = <String, dynamic>{
      if (provider != null && provider.isNotEmpty) 'provider': provider,
      if (baseUrl != null && baseUrl.isNotEmpty) 'baseUrl': baseUrl,
      if (model != null && model.isNotEmpty) 'model': model,
      if (cloudEnabled != null) 'cloudEnabled': cloudEnabled,
    };
    final notifications = <String, dynamic>{
      if (pushEnabled != null) 'pushEnabled': pushEnabled,
    };
    return send(
      'PUT',
      '/api/v1/settings',
      body: <String, dynamic>{
        if (llm.isNotEmpty) 'llm': llm,
        if (defaultDataClass != null && defaultDataClass.isNotEmpty)
          'defaultDataClass': defaultDataClass,
        if (notifications.isNotEmpty) 'notifications': notifications,
        if (cidrs != null) 'cidrs': cidrs,
      },
      parse: (j) => NodeSettingsSnapshot.fromJson(NodeApi.map(j)),
    );
  }

  /// Probes the candidate LLM endpoint (`POST /api/v1/settings/llm/test`).
  /// Falls back to reading `GET /api/v1/health` if the node predates the test
  /// route (HTTP 404/405).
  Future<NodeResult<NodeLlmTestResult>> testLlmConnection({
    String? provider,
    String? baseUrl,
    String? model,
    bool? cloudEnabled,
  }) async {
    final res = await send(
      'POST',
      '/api/v1/settings/llm/test',
      body: <String, dynamic>{
        if (provider != null && provider.isNotEmpty) 'provider': provider,
        if (baseUrl != null && baseUrl.isNotEmpty) 'baseUrl': baseUrl,
        if (model != null && model.isNotEmpty) 'model': model,
        if (cloudEnabled != null) 'cloudEnabled': cloudEnabled,
      },
      parse: (j) => NodeLlmTestResult.fromJson(NodeApi.map(j)),
    );
    if (!res.ok && (res.statusCode == 404 || res.statusCode == 405)) {
      final h = await health();
      if (!h.ok) return NodeResult.fail(h.error!);
      final st = h.data!.components['llm'] ?? NodeHealthState.unknown;
      return NodeResult.ok(
        NodeLlmTestResult(
          ok: st == NodeHealthState.ok,
          status: st.name,
          healthOnly: true,
          provider: provider ?? '',
          endpoint: baseUrl ?? '',
          model: model ?? '',
          modelFound: st == NodeHealthState.ok,
        ),
      );
    }
    return res;
  }

  Future<NodeResult<List<NodeOfficerEntry>>> officers() => send(
        'GET',
        '/api/v1/officers',
        parse: (j) => [
          for (final row in NodeApi.list(j, 'officers'))
            NodeOfficerEntry.fromJson(row),
        ],
      );

  Future<NodeResult<NodeIdentitySummary>> nodeIdentity() => send(
        'GET',
        '/api/v1/node',
        parse: (j) => NodeIdentitySummary.fromJson(NodeApi.map(j)),
      );
}
