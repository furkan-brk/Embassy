// Agent ↔ ToolSet authorisation grant DTO (pure Dart — no Flutter imports so
// parsing stays unit-testable). Mirrors the JSON returned by
// GET/POST/PATCH /api/v1/agents/:id/toolsets.

import 'dart:convert';

class AgentToolGrantModel {
  final int id;
  final int agentId;
  final int toolSetId;
  final String toolSetSlug;

  /// Subset of the toolset's own allow-list this agent may call. Empty means
  /// "every tool the toolset itself enables".
  final List<String> enabledTools;

  /// A grant can exist but be switched off — the row is kept so the tool
  /// selection survives a toggle round-trip.
  final bool enabled;

  const AgentToolGrantModel({
    required this.id,
    required this.agentId,
    required this.toolSetId,
    required this.toolSetSlug,
    this.enabledTools = const [],
    this.enabled = true,
  });

  factory AgentToolGrantModel.fromJson(Map<String, dynamic> j) =>
      AgentToolGrantModel(
        id: (j['id'] as num?)?.toInt() ?? 0,
        agentId: (j['agent_id'] as num?)?.toInt() ?? 0,
        toolSetId: (j['tool_set_id'] as num?)?.toInt() ?? 0,
        toolSetSlug: (j['tool_set_slug'] as String?) ?? '',
        enabledTools: parseStringList(j['enabled_tools']),
        enabled: j['enabled'] is bool ? j['enabled'] as bool : true,
      );

  /// The backend stores allow-lists as `json.RawMessage`, so a list arrives as
  /// a JSON array, as a JSON-encoded string, or absent.
  static List<String> parseStringList(Object? raw) {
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
}
