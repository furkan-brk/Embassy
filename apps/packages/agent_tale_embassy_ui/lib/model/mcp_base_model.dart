// Pure-Dart parsers for the MCP Base ("elçilik") API surface
// (services/mcpbase-service — GET/POST /api/v1/mcp-bases). Kept free of
// Flutter imports so unit tests run without a widget harness.
//
// Backend contract (services/shared/pkg/models/mcp_base.go): id, name,
// mcp_url, base_url, auth_header, last_status (online/offline/unknown),
// last_checked_at, created_at. AuthTokenEnc/ProfileJSON never leave the
// server (json:"-").

enum McpBaseStatus { online, offline, unknown }

/// Liveness of the operator's local runner, derived from [McpBaseModel.lastSyncAt].
/// The runner syncs every 300s server-side; 2x that is a reasonable stale edge.
enum RunnerState { live, stale, off }

McpBaseStatus mcpBaseStatusFrom(String? raw) => switch (raw?.toLowerCase()) {
      'online' => McpBaseStatus.online,
      'offline' => McpBaseStatus.offline,
      _ => McpBaseStatus.unknown,
    };

class McpBaseModel {
  final int id;
  final String name;
  final String mcpUrl;
  final String baseUrl;
  final String authHeader;
  final McpBaseStatus status;
  final DateTime? lastCheckedAt;
  final DateTime? createdAt;

  /// Last heartbeat from the operator's local runner (embassy sync).
  final DateTime? lastSyncAt;
  final String runnerVersion;

  const McpBaseModel({
    required this.id,
    required this.name,
    required this.mcpUrl,
    this.baseUrl = '',
    this.authHeader = '',
    this.status = McpBaseStatus.unknown,
    this.lastCheckedAt,
    this.createdAt,
    this.lastSyncAt,
    this.runnerVersion = '',
  });

  /// `off` when the runner never synced, `live` within 10 minutes of the last
  /// sync (2x the server's 300s interval), `stale` beyond that.
  RunnerState get runnerState {
    final at = lastSyncAt;
    if (at == null) return RunnerState.off;
    return DateTime.now().difference(at) < const Duration(minutes: 10)
        ? RunnerState.live
        : RunnerState.stale;
  }

  /// Tolerant parser — returns null when the payload lacks the identity
  /// fields (id + name) so a malformed row never breaks a list render.
  static McpBaseModel? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final id = (json['id'] as num?)?.toInt();
    final name = (json['name'] as String?)?.trim();
    if (id == null || id <= 0 || name == null || name.isEmpty) return null;
    return McpBaseModel(
      id: id,
      name: name,
      mcpUrl: (json['mcp_url'] as String?)?.trim() ?? '',
      baseUrl: (json['base_url'] as String?)?.trim() ?? '',
      authHeader: (json['auth_header'] as String?)?.trim() ?? '',
      status: mcpBaseStatusFrom(json['last_status'] as String?),
      lastCheckedAt: _date(json['last_checked_at']),
      createdAt: _date(json['created_at']),
      lastSyncAt: _date(json['last_sync_at']),
      runnerVersion: (json['runner_version'] as String?)?.trim() ?? '',
    );
  }

  /// Parses {bases: [...]} from GET /mcp-bases, skipping malformed rows.
  static List<McpBaseModel> listFromJson(Map<String, dynamic>? json) => [
        for (final raw
            in (json?['bases'] as List<dynamic>?) ?? const <dynamic>[])
          if (raw is Map<String, dynamic> && fromJson(raw) != null)
            fromJson(raw)!,
      ];

  static DateTime? _date(dynamic raw) =>
      raw is String ? DateTime.tryParse(raw) : null;
}
