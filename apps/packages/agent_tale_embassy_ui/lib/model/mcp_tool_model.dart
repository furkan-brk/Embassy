// Pure-Dart parser for the MCP Base server-side tool proxy
// (services/mcpbase-service/mcpbase/proxy.go — GET /mcp-bases/:id/tools).
// Kept free of Flutter imports so unit tests run without a widget harness.
//
// [inputSchema] drives the argument form in
// view/widget/general/mcp_tool_call_form.dart, which turns it into fields and
// back into a JSON arguments map for the call endpoint.

class McpToolInfo {
  final String name;
  final String description;

  /// Raw JSON Schema, kept untyped — its shape is tool-defined.
  final dynamic inputSchema;

  const McpToolInfo({
    required this.name,
    this.description = '',
    this.inputSchema,
  });

  /// Tolerant parser — returns null when the payload lacks a name so a
  /// malformed row never breaks a list render.
  static McpToolInfo? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final name = (json['name'] as String?)?.trim();
    if (name == null || name.isEmpty) return null;
    return McpToolInfo(
      name: name,
      description: (json['description'] as String?)?.trim() ?? '',
      inputSchema: json['inputSchema'],
    );
  }

  /// Parses {tools: [...]} from GET /mcp-bases/:id/tools, skipping
  /// malformed rows.
  static List<McpToolInfo> listFromJson(Map<String, dynamic>? json) => [
        for (final raw
            in (json?['tools'] as List<dynamic>?) ?? const <dynamic>[])
          if (raw is Map<String, dynamic> && fromJson(raw) != null)
            fromJson(raw)!,
      ];
}
