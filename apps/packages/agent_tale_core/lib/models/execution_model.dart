// Legend workflow execution — mirrors the backend ExecutionStatusDTO
// (GET /user/legend/executions/:id and the {executions:[...]} list). Node
// results/states are the per-step timeline the Observability trace renders.

class ExecutionModel {
  final int id;
  final String workflowId;
  final String workflowName;
  final String status; // running | awaiting_approval | completed | failed
  final String inputMessage;
  final String finalOutput;
  final List<NodeExecutionResult> nodeResults;
  final int totalNodes;
  final int completedNodes;
  final int creditsUsed;
  final String errorMessage;
  final String pendingNodeId;
  final DateTime? startedAt;
  final DateTime? finishedAt;

  const ExecutionModel({
    required this.id,
    required this.workflowId,
    required this.workflowName,
    required this.status,
    required this.inputMessage,
    required this.finalOutput,
    required this.nodeResults,
    required this.totalNodes,
    required this.completedNodes,
    required this.creditsUsed,
    required this.errorMessage,
    required this.pendingNodeId,
    required this.startedAt,
    required this.finishedAt,
  });

  factory ExecutionModel.fromJson(Map<String, dynamic> j) {
    return ExecutionModel(
      id: (j['id'] as num?)?.toInt() ?? 0,
      workflowId: (j['workflow_id'] as String?) ?? '',
      workflowName: (j['workflow_name'] as String?) ?? 'Workflow',
      status: (j['status'] as String?) ?? 'running',
      inputMessage: (j['input_message'] as String?) ?? '',
      finalOutput: (j['final_output'] as String?) ?? '',
      nodeResults: ((j['node_results'] as List<dynamic>?) ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(NodeExecutionResult.fromJson)
          .toList(),
      totalNodes: (j['total_nodes'] as num?)?.toInt() ?? 0,
      completedNodes: (j['completed_nodes'] as num?)?.toInt() ?? 0,
      creditsUsed: (j['credits_used'] as num?)?.toInt() ?? 0,
      errorMessage: (j['error_message'] as String?) ?? '',
      pendingNodeId: (j['pending_node_id'] as String?) ?? '',
      startedAt: _parseDate(j['started_at']),
      finishedAt: _parseDate(j['finished_at']),
    );
  }

  bool get isAwaitingApproval => status == 'awaiting_approval';

  static DateTime? _parseDate(dynamic v) =>
      v is String ? DateTime.tryParse(v) : null;
}

class NodeExecutionResult {
  final String nodeId;
  final String nodeType;
  final String nodeLabel;
  final String input;
  final String output;
  final int durationMs;
  final String error;

  const NodeExecutionResult({
    required this.nodeId,
    required this.nodeType,
    required this.nodeLabel,
    required this.input,
    required this.output,
    required this.durationMs,
    required this.error,
  });

  factory NodeExecutionResult.fromJson(Map<String, dynamic> j) {
    return NodeExecutionResult(
      nodeId: (j['node_id'] as String?) ?? '',
      nodeType: (j['node_type'] as String?) ?? '',
      nodeLabel: (j['node_label'] as String?) ?? '',
      input: (j['input'] as String?) ?? '',
      output: (j['output'] as String?) ?? '',
      durationMs: (j['duration_ms'] as num?)?.toInt() ?? 0,
      error: (j['error'] as String?) ?? '',
    );
  }

  bool get hasError => error.isNotEmpty;
}
