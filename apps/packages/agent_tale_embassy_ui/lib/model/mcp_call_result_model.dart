// Pure-Dart parser for the MCP tool-call response returned by the MCP Base
// server-side proxy (services/mcpbase-service/mcpbase/proxy.go —
// POST /mcp-bases/:id/tools/:name/call). The body is a raw mcp.CallResult:
// {"content":[{"type":"text","text":"..."}],"isError":bool}.
// Kept free of Flutter imports so unit tests run without a widget harness.

class McpContentBlock {
  final String type;
  final String text;

  const McpContentBlock({required this.type, this.text = ''});

  /// Tolerant parser — returns null for a block without a type so a single
  /// malformed entry never breaks the result render.
  static McpContentBlock? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final type = (json['type'] as String?)?.trim();
    if (type == null || type.isEmpty) return null;
    return McpContentBlock(
      type: type,
      text: (json['text'] as String?) ?? '',
    );
  }
}

class McpCallResult {
  final List<McpContentBlock> content;
  final bool isError;

  const McpCallResult({this.content = const [], this.isError = false});

  /// Tolerant parser — a missing/!list `content` yields an empty result rather
  /// than an error, and malformed blocks are skipped.
  static McpCallResult? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    return McpCallResult(
      content: [
        for (final raw
            in (json['content'] as List<dynamic>?) ?? const <dynamic>[])
          if (raw is Map<String, dynamic> &&
              McpContentBlock.fromJson(raw) != null)
            McpContentBlock.fromJson(raw)!,
      ],
      isError: json['isError'] == true,
    );
  }
}
