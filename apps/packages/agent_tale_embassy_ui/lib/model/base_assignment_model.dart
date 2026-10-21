// Pure-Dart parser for MCP Base assignments ("elçilik" agent atamaları) —
// services/mcpbase-service/mcpbase/assignment.go. Kept free of Flutter
// imports so unit tests run without a widget harness.
//
// An assignment binds an owned agent to a base; the local runner pulls the
// synced prompt and reports back. The web client is read/write for the
// assignment itself but never approves reports (approval is TUI-only).

class BaseAssignmentModel {
  final int id;
  final int baseId;
  final int agentId;
  final int promptVersion;
  final int maxTurns;
  final String ownerWallet;
  final String agentTitle;
  final String prompt;
  final String schedule;
  final bool enabled;
  final DateTime? lastSyncedAt;
  final DateTime? createdAt;
  final DateTime? updatedAt;

  const BaseAssignmentModel({
    required this.id,
    required this.baseId,
    required this.agentId,
    required this.agentTitle,
    this.promptVersion = 0,
    this.maxTurns = 0,
    this.ownerWallet = '',
    this.prompt = '',
    this.schedule = '',
    this.enabled = true,
    this.lastSyncedAt,
    this.createdAt,
    this.updatedAt,
  });

  /// Tolerant parser — returns null when the payload lacks identity fields
  /// (id + agent_title) so a malformed row never breaks a list render.
  static BaseAssignmentModel? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final id = (json['id'] as num?)?.toInt();
    final agentTitle = (json['agent_title'] as String?)?.trim();
    if (id == null || id <= 0 || agentTitle == null || agentTitle.isEmpty) {
      return null;
    }
    return BaseAssignmentModel(
      id: id,
      baseId: (json['base_id'] as num?)?.toInt() ?? 0,
      agentId: (json['agent_id'] as num?)?.toInt() ?? 0,
      agentTitle: agentTitle,
      promptVersion: (json['prompt_version'] as num?)?.toInt() ?? 0,
      maxTurns: (json['max_turns'] as num?)?.toInt() ?? 0,
      ownerWallet: (json['owner_wallet'] as String?)?.trim() ?? '',
      prompt: (json['prompt'] as String?) ?? '',
      schedule: (json['schedule'] as String?)?.trim() ?? '',
      enabled: json['enabled'] as bool? ?? false,
      lastSyncedAt: _date(json['last_synced_at']),
      createdAt: _date(json['created_at']),
      updatedAt: _date(json['updated_at']),
    );
  }

  /// Parses {assignments: [...]} from GET /mcp-bases/:id/assignments,
  /// skipping malformed rows.
  static List<BaseAssignmentModel> listFromJson(Map<String, dynamic>? json) => [
        for (final raw
            in (json?['assignments'] as List<dynamic>?) ?? const <dynamic>[])
          if (raw is Map<String, dynamic> && fromJson(raw) != null)
            fromJson(raw)!,
      ];

  static DateTime? _date(dynamic raw) =>
      raw is String && raw.isNotEmpty ? DateTime.tryParse(raw) : null;
}
