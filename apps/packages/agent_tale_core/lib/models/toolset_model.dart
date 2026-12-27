// MCP Bridge ToolSet DTO (pure Dart — no Flutter imports so parsing stays
// unit-testable). Mirrors services/shared/pkg/models/toolset.go's JSON shape
// as returned by GET /api/v1/toolsets and POST /api/v1/toolsets.

import 'dart:convert';

class ToolSetModel {
  final int id;
  final String slug;
  final String name;
  final String description;
  final String baseUrl;
  final String specUrl;
  final String visibility; // private|published
  final String status; // active|degraded|broken
  final String authType; // none|bearer|api_key|basic|oauth2_refresh
  final String authLocation; // header|query
  final String authParamName; // e.g. Authorization, x-api-key

  /// Admin-curated (v3.85) — usable by every agent without an explicit grant.
  /// Always implies [isPublished]; see embassy-service's authority.go resolver.
  final bool isDefault;
  final int spendCost;
  final int dailyCreditQuota; // 0 = unlimited
  final int monthlyCreditQuota; // 0 = unlimited

  /// `openapi` (tools generated from a spec) | `native_mcp` (tools taken
  /// verbatim from a remote MCP server's `tools/list`).
  final String kind;

  /// JSON-RPC endpoint of the upstream MCP server — empty for `openapi` sets.
  final String mcpUrl;

  /// Allow-list of tool names; empty means every tool of the set is callable.
  final List<String> enabledTools;

  const ToolSetModel({
    required this.id,
    required this.slug,
    required this.name,
    required this.description,
    required this.baseUrl,
    this.specUrl = '',
    required this.visibility,
    this.status = 'active',
    this.authType = 'none',
    this.authLocation = 'header',
    this.authParamName = '',
    this.isDefault = false,
    required this.spendCost,
    required this.dailyCreditQuota,
    this.monthlyCreditQuota = 0,
    this.kind = 'openapi',
    this.mcpUrl = '',
    this.enabledTools = const [],
  });

  factory ToolSetModel.fromJson(Map<String, dynamic> j) => ToolSetModel(
        id: (j['id'] as num?)?.toInt() ?? 0,
        slug: (j['slug'] as String?) ?? '',
        name: (j['name'] as String?) ?? '',
        description: (j['description'] as String?) ?? '',
        baseUrl: (j['base_url'] as String?) ?? '',
        specUrl: (j['spec_url'] as String?) ?? '',
        visibility: (j['visibility'] as String?) ?? 'private',
        status: (j['status'] as String?) ?? 'active',
        authType: (j['auth_type'] as String?) ?? 'none',
        authLocation: (j['auth_location'] as String?) ?? 'header',
        authParamName: (j['auth_param_name'] as String?) ?? '',
        isDefault: (j['is_default'] as bool?) ?? false,
        spendCost: (j['spend_cost'] as num?)?.toInt() ?? 1,
        dailyCreditQuota: (j['daily_credit_quota'] as num?)?.toInt() ?? 0,
        monthlyCreditQuota: (j['monthly_credit_quota'] as num?)?.toInt() ?? 0,
        kind: (j['kind'] as String?)?.isNotEmpty == true
            ? j['kind'] as String
            : 'openapi',
        mcpUrl: (j['mcp_url'] as String?) ?? '',
        enabledTools: _enabledTools(j['enabled_tools']),
      );

  /// The backend stores the allow-list as `json.RawMessage`, so it arrives as
  /// a JSON array, as a JSON-encoded string, or absent — all mean "a list, or
  /// nothing at all".
  static List<String> _enabledTools(Object? raw) {
    Object? v = raw;
    if (v is String) {
      if (v.trim().isEmpty) return const [];
      try {
        v = jsonDecode(v);
      } catch (_) {
        return const [];
      }
    }
    if (v is List) {
      return v.whereType<String>().where((s) => s.isNotEmpty).toList();
    }
    return const [];
  }

  bool get isPublished => visibility == 'published';

  bool get isNativeMcp => kind == 'native_mcp';

  /// A toolset mirrored from a registered on-prem embassy node (E9 #13). It is
  /// spoken to like a native MCP server, so its source is the node's MCP URL.
  bool get isEmbassy => kind == 'embassy';

  /// Host of the tool source — the MCP endpoint for native sets, otherwise the
  /// OpenAPI spec (fallback: the base URL) — the detail header's
  /// "imported from <host>" copy.
  String get sourceHost {
    final src = (isNativeMcp || isEmbassy) && mcpUrl.isNotEmpty
        ? mcpUrl
        : (specUrl.isNotEmpty ? specUrl : baseUrl);
    final u = Uri.tryParse(src);
    return (u != null && u.host.isNotEmpty) ? u.host : baseUrl;
  }
}

/// One MCP tool definition of a ToolSet (shared/pkg/models/tooldef.go JSON),
/// as returned in the `tools` array of GET /api/v1/toolsets/:slug.
class ToolDefModel {
  final int id;
  final String name;
  final String description;
  final String httpMethod; // GET|POST|...
  final String pathTemplate; // /users/{id}
  final String status; // active|pending|broken

  const ToolDefModel({
    required this.id,
    required this.name,
    required this.description,
    required this.httpMethod,
    required this.pathTemplate,
    required this.status,
  });

  factory ToolDefModel.fromJson(Map<String, dynamic> j) => ToolDefModel(
        id: (j['id'] as num?)?.toInt() ?? 0,
        name: (j['name'] as String?) ?? '',
        description: (j['description'] as String?) ?? '',
        httpMethod: ((j['http_method'] as String?) ?? 'GET').toUpperCase(),
        pathTemplate: (j['path_template'] as String?) ?? '',
        status: (j['status'] as String?) ?? 'active',
      );
}

/// One tool as reported by a `dry_run: true` MCP import — the upstream
/// server's own `tools/list` entry, before anything is written to the
/// registry. `inputSchema` is kept as raw JSON: the preview only needs to show
/// name + description, and re-shaping the schema here would lose fidelity.
class McpPreviewTool {
  final String name;
  final String description;
  final Map<String, dynamic> inputSchema;

  const McpPreviewTool({
    required this.name,
    this.description = '',
    this.inputSchema = const {},
  });

  factory McpPreviewTool.fromJson(Map<String, dynamic> j) => McpPreviewTool(
        name: (j['name'] as String?) ?? '',
        description: (j['description'] as String?) ?? '',
        inputSchema: _schema(j['input_schema'] ?? j['inputSchema']),
      );

  static Map<String, dynamic> _schema(Object? raw) {
    Object? v = raw;
    if (v is String) {
      if (v.trim().isEmpty) return const {};
      try {
        v = jsonDecode(v);
      } catch (_) {
        return const {};
      }
    }
    return v is Map<String, dynamic> ? v : const {};
  }
}

/// Result of `POST /toolsets/import-mcp` with `dry_run: true` — nothing has
/// been persisted; this is only what the upstream server would contribute.
class McpPreviewModel {
  final String name;

  /// Transport the backend resolved for the endpoint: `http` or `sse`.
  /// Surfaced in the UI so a silently-different transport is never invisible.
  final String transport;
  final List<McpPreviewTool> tools;

  const McpPreviewModel({
    required this.name,
    required this.transport,
    required this.tools,
  });

  factory McpPreviewModel.fromJson(Map<String, dynamic> j) => McpPreviewModel(
        name: (j['name'] as String?) ?? '',
        transport: (j['transport'] as String?) ?? '',
        tools: ((j['tools'] as List<dynamic>?) ?? const [])
            .whereType<Map<String, dynamic>>()
            .map(McpPreviewTool.fromJson)
            .where((t) => t.name.isNotEmpty)
            .toList(),
      );
}

/// Derives the ImportRequest fields the backend requires from a bare OpenAPI
/// spec URL ("Import & generate tools" only asks for the URL). Returns null
/// when [specUrl] isn't an absolute http(s) URL.
({String name, String baseUrl})? toolSetImportDefaults(String specUrl) {
  final uri = Uri.tryParse(specUrl.trim());
  if (uri == null ||
      !uri.hasScheme ||
      !(uri.scheme == 'http' || uri.scheme == 'https') ||
      uri.host.isEmpty) {
    return null;
  }
  return (name: uri.host, baseUrl: uri.origin);
}
