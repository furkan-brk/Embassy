// Pure-Dart parsers for MCP Base run reports ("elçilik" rapor teslimi) —
// services/mcpbase-service/mcpbase/report.go. Kept free of Flutter imports
// so unit tests run without a widget harness.
//
// READ-ONLY on web: approval happens exclusively in the operator's TUI, so
// there is no approve/reject surface here. The list endpoint omits
// output_json/tool_calls; the detail endpoint fills them in, with tool_calls
// expanded into a real JSON array.

enum BaseReportStatus { success, failed }

BaseReportStatus baseReportStatusFrom(String? raw) =>
    switch (raw?.toLowerCase()) {
      'success' => BaseReportStatus.success,
      _ => BaseReportStatus.failed,
    };

class ToolCallView {
  final String name;
  final String result;

  /// Raw JSON arguments as delivered by the runner — shape is tool-defined.
  final dynamic args;
  final bool isError;

  const ToolCallView({
    required this.name,
    this.result = '',
    this.args,
    this.isError = false,
  });

  static ToolCallView? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final name = (json['name'] as String?)?.trim();
    if (name == null || name.isEmpty) return null;
    return ToolCallView(
      name: name,
      result: (json['result'] as String?) ?? '',
      args: json['args'],
      isError: json['is_error'] as bool? ?? false,
    );
  }
}

class BaseReportModel {
  final int id;
  final int baseId;
  final int assignmentId;
  final int agentId;
  final int promptVersion;
  final String reportId;
  final String ownerWallet;
  final String summary;
  final String outputJson;
  final String provider;
  final String model;
  final String approvedBy;
  final BaseReportStatus status;

  /// Empty on the list endpoint; populated on the detail endpoint.
  final List<ToolCallView> toolCalls;
  final DateTime? approvedAt;
  final DateTime? startedAt;
  final DateTime? finishedAt;
  final DateTime? receivedAt;
  final DateTime? createdAt;

  const BaseReportModel({
    required this.id,
    required this.reportId,
    this.baseId = 0,
    this.assignmentId = 0,
    this.agentId = 0,
    this.promptVersion = 0,
    this.ownerWallet = '',
    this.summary = '',
    this.outputJson = '',
    this.provider = '',
    this.model = '',
    this.approvedBy = '',
    this.status = BaseReportStatus.failed,
    this.toolCalls = const [],
    this.approvedAt,
    this.startedAt,
    this.finishedAt,
    this.receivedAt,
    this.createdAt,
  });

  bool get isApproved => approvedBy.isNotEmpty;

  /// Tolerant parser — returns null when the payload lacks identity fields
  /// (id + report_id) so a malformed row never breaks a list render.
  static BaseReportModel? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final id = (json['id'] as num?)?.toInt();
    final reportId = (json['report_id'] as String?)?.trim();
    if (id == null || id <= 0 || reportId == null || reportId.isEmpty) {
      return null;
    }
    return BaseReportModel(
      id: id,
      reportId: reportId,
      baseId: (json['base_id'] as num?)?.toInt() ?? 0,
      assignmentId: (json['assignment_id'] as num?)?.toInt() ?? 0,
      agentId: (json['agent_id'] as num?)?.toInt() ?? 0,
      promptVersion: (json['prompt_version'] as num?)?.toInt() ?? 0,
      ownerWallet: (json['owner_wallet'] as String?)?.trim() ?? '',
      summary: (json['summary'] as String?) ?? '',
      outputJson: (json['output_json'] as String?) ?? '',
      provider: (json['provider'] as String?)?.trim() ?? '',
      model: (json['model'] as String?)?.trim() ?? '',
      approvedBy: (json['approved_by'] as String?)?.trim() ?? '',
      status: baseReportStatusFrom(json['status'] as String?),
      toolCalls: _toolCalls(json['tool_calls']),
      approvedAt: _date(json['approved_at']),
      startedAt: _date(json['started_at']),
      finishedAt: _date(json['finished_at']),
      receivedAt: _date(json['received_at']),
      createdAt: _date(json['created_at']),
    );
  }

  /// Parses {reports: [...], total: N} from GET /mcp-bases/:id/reports,
  /// skipping malformed rows. [total] falls back to the parsed row count.
  static ({List<BaseReportModel> reports, int total}) listFromJson(
    Map<String, dynamic>? json,
  ) {
    final reports = <BaseReportModel>[
      for (final raw
          in (json?['reports'] as List<dynamic>?) ?? const <dynamic>[])
        if (raw is Map<String, dynamic> && fromJson(raw) != null)
          fromJson(raw)!,
    ];
    final total = (json?['total'] as num?)?.toInt();
    return (reports: reports, total: total ?? reports.length);
  }

  static List<ToolCallView> _toolCalls(dynamic raw) => [
        for (final item in raw is List<dynamic> ? raw : const <dynamic>[])
          if (item is Map<String, dynamic> &&
              ToolCallView.fromJson(item) != null)
            ToolCallView.fromJson(item)!,
      ];

  static DateTime? _date(dynamic raw) =>
      raw is String && raw.isNotEmpty ? DateTime.tryParse(raw) : null;
}
