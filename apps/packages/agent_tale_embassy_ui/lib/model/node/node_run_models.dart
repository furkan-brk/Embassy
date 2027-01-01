// Assignments and runs of the node dashboard (F-UI-12): an agent bound to an
// agreement, its mandatory dry run, and each run's value-free trace.

String _s(Map j, String k) => j[k] is String ? j[k] as String : '';
int _i(Map j, String k) => (j[k] as num?)?.toInt() ?? 0;

DateTime? _t(Object? v) {
  if (v is! String || v.isEmpty || v.startsWith('0001-')) return null;
  return DateTime.tryParse(v);
}

/// One tool call by digest only (embassy ToolCall): no arguments, no result.
class NodeToolCall {
  const NodeToolCall({
    required this.name,
    this.seq = 0,
    this.argsSha256 = '',
    this.argsBytes = 0,
    this.resultSha256 = '',
    this.resultBytes = 0,
    this.isError = false,
    this.ms = 0,
    this.err = '',
  });
  final String name;
  final int seq;
  final String argsSha256;
  final int argsBytes;
  final String resultSha256;
  final int resultBytes;
  final bool isError;
  final int ms;
  final String err;

  factory NodeToolCall.fromJson(Map j) => NodeToolCall(
        name: _s(j, 'name'),
        seq: _i(j, 'seq'),
        argsSha256: _s(j, 'args_sha256'),
        argsBytes: _i(j, 'args_bytes'),
        resultSha256: _s(j, 'result_sha256'),
        resultBytes: _i(j, 'result_bytes'),
        isError: j['is_error'] == true,
        ms: _i(j, 'ms'),
        err: _s(j, 'err'),
      );
}

/// A template/egress finding: where and what kind, never the value.
class NodeViolation {
  const NodeViolation(this.path, this.kind);
  final String path;
  final String kind;

  /// True when this finding came from the egress policy checker (F-EXE-06)
  /// rather than template schema validation (F-EXE-05).
  bool get isEgress => isEgressViolationKind(kind);
}

/// Classifies a violation kind into egress policy vs template schema.
bool isEgressViolationKind(String kind) {
  final k = kind.trim().toLowerCase();
  return k.contains('egress') ||
      k.contains('pii') ||
      k.contains('forbidden') ||
      k.contains('min_group') ||
      k.contains('max_bytes') ||
      k.contains('confidential');
}

/// A run (report) — summary fields always, detail fields on `GET /runs/{id}`
/// (metadata + trace + hashes) and Officer-only raw content on
/// `GET /approvals/{reportId}` (`F-UI-12`, `F-UI-13`).
class NodeRun {
  const NodeRun({
    required this.id,
    required this.state,
    this.assignmentId = 0,
    this.agreementId = '',
    this.status = '',
    this.provider = '',
    this.model = '',
    this.startedAt,
    this.finishedAt,
    this.toolCallCount = 0,
    this.lastError = '',
    this.failureReason = '',
    this.dryRun = false,
    this.rerunCount = 0,
    this.format = '',
    this.templateHash = '',
    this.summary = '',
    this.outputJson = '',
    this.toolCalls = const [],
    this.violations = const [],
    this.contentHash = '',
    this.traceDigest = '',
    this.promptHash = '',
    this.rerunOf = '',
    this.rerunNote = '',
    this.approvedHash = '',
    this.decisionBy = '',
    this.anchorTx = '',
    this.voidReason = '',
    this.officeViewer = false,
  });
  final String id;

  /// running · pending_approval · approved · delivering · delivered ·
  /// rejected · failed · dead · dry_run · anchoring · void · tampered …
  final String state;
  final int assignmentId;
  final String agreementId;
  final String status;
  final String provider;
  final String model;
  final DateTime? startedAt;
  final DateTime? finishedAt;
  final int toolCallCount;
  final String lastError;
  final String failureReason;
  final bool dryRun;
  final int rerunCount;
  final String format;
  final String templateHash;
  final String summary;
  final String outputJson;
  final List<NodeToolCall> toolCalls;
  final List<NodeViolation> violations;
  final String contentHash;
  final String traceDigest;
  final String promptHash;
  final String rerunOf;
  final String rerunNote;
  final String approvedHash;
  final String decisionBy;
  final String anchorTx;
  final String voidReason;

  /// The node can open this report in an Excel viewer.
  final bool officeViewer;

  bool get failed => state == 'failed' || state == 'dead';
  bool get running => state == 'running';
  bool get pendingApproval => state == 'pending_approval';

  /// The local model did not fit in memory, so it never answered.
  bool get outOfMemory =>
      failureReason == 'model_error' &&
      lastError.toLowerCase().contains('out of memory');

  /// Officer-only raw report body: prefers structured [outputJson] when set,
  /// otherwise [summary] (which holds the canonical report text on agreement
  /// reports in `embassy.Report`).
  String get rawContent => outputJson.isNotEmpty ? outputJson : summary;

  bool get schemaPassed =>
      failureReason != 'output_schema' && !violations.any((v) => !v.isEgress);

  bool get egressPassed =>
      failureReason != 'egress' && !violations.any((v) => v.isEgress);

  factory NodeRun.fromJson(Map<String, dynamic> j) => NodeRun(
        id: _s(j, 'reportId'),
        state: _s(j, 'state'),
        assignmentId: _i(j, 'assignmentId'),
        agreementId: _s(j, 'agreementId'),
        status: _s(j, 'status'),
        provider: _s(j, 'provider'),
        model: _s(j, 'model'),
        startedAt: _t(j['startedAt']),
        finishedAt: _t(j['finishedAt']),
        toolCallCount: _i(j, 'toolCalls'),
        lastError: _s(j, 'lastError'),
        failureReason: _s(j, 'failureReason'),
        dryRun: j['dryRun'] == true,
        rerunCount: _i(j, 'rerunCount'),
        format: _s(j, 'format'),
        templateHash: _s(j, 'templateHash'),
        summary: _s(j, 'summary'),
        outputJson: _s(j, 'outputJson'),
        toolCalls: [
          for (final c in (j['toolCallLog'] as List?) ?? const [])
            if (c is Map) NodeToolCall.fromJson(c),
        ],
        violations: [
          for (final v in (j['violations'] as List?) ?? const [])
            if (v is Map) NodeViolation(_s(v, 'path'), _s(v, 'kind')),
        ],
        contentHash: _s(j, 'contentHash'),
        traceDigest: _s(j, 'traceDigest'),
        promptHash: _s(j, 'promptHash'),
        rerunOf: _s(j, 'rerunOf'),
        rerunNote: _s(j, 'rerunNote'),
        approvedHash: _s(j, 'approvedHash'),
        decisionBy: _s(j, 'decisionBy'),
        anchorTx: _s(j, 'anchorTx'),
        voidReason: _s(j, 'voidReason'),
        officeViewer: j['officeViewer'] == true,
      );
}

/// `POST /agreements/{id}/assignments` and a dry-run trigger: the bound
/// assignment, its dry run, and whether real runs are enabled (only after a
/// dry run that passed).
class NodeBindResult {
  const NodeBindResult({
    required this.assignmentId,
    required this.agreementId,
    required this.allowList,
    required this.maxTurns,
    required this.cron,
    required this.enabled,
    this.dryRun,
  });
  final int assignmentId;
  final String agreementId;
  final List<String> allowList;
  final int maxTurns;
  final String cron;
  final bool enabled;
  final NodeRun? dryRun;

  /// The same binding once its dry run moved on to [run].
  NodeBindResult withDryRun(NodeRun run) => NodeBindResult(
        assignmentId: assignmentId,
        agreementId: agreementId,
        allowList: allowList,
        maxTurns: maxTurns,
        cron: cron,
        enabled: run.state == 'dry_run',
        dryRun: run,
      );

  factory NodeBindResult.fromJson(Map<String, dynamic> j) => NodeBindResult(
        assignmentId: _i(j, 'assignmentId'),
        agreementId: _s(j, 'agreementId'),
        allowList: [
          for (final t in (j['allowList'] as List?) ?? const []) '$t',
        ],
        maxTurns: _i(j, 'maxTurns'),
        cron: _s(j, 'cron'),
        enabled: j['enabled'] == true,
        dryRun: j['dryRun'] is Map<String, dynamic>
            ? NodeRun.fromJson(j['dryRun'] as Map<String, dynamic>)
            : null,
      );
}
