// Node dashboard models for setup, audit and the tool catalogue (F-UI-04..06).

DateTime? _ts(Object? v) {
  if (v is! num) return null;
  final n = v.toInt();
  // Gateway audit uses unix ms; tolerate seconds.
  return DateTime.fromMillisecondsSinceEpoch(n > 100000000000 ? n : n * 1000);
}

String _s(Map j, String k) => j[k] is String ? j[k] as String : '';

/// One `/api/v1/audit` entry.
class NodeAuditEntry {
  const NodeAuditEntry({
    required this.idx,
    required this.eventType,
    this.actor = '',
    this.ts,
    this.refs = const {},
    this.entryHash = '',
  });
  final int idx;
  final String eventType;
  final String actor;
  final DateTime? ts;
  final Map<String, String> refs;
  final String entryHash;

  factory NodeAuditEntry.fromJson(Map<String, dynamic> j) => NodeAuditEntry(
        idx: (j['idx'] as num?)?.toInt() ?? 0,
        eventType: _s(j, 'event_type'),
        actor: _s(j, 'actor'),
        ts: _ts(j['ts']),
        refs: {
          for (final e in ((j['payload_refs'] as Map?) ?? const {}).entries)
            '${e.key}': '${e.value}',
        },
        entryHash: _s(j, 'entry_hash'),
      );
}

/// `GET /api/v1/audit` page.
class NodeAuditPage {
  const NodeAuditPage({
    required this.entries,
    this.total = 0,
    this.hashChained = false,
    this.nextAfter,
  });
  final List<NodeAuditEntry> entries;
  final int total;

  /// `integrity: hash_chained` (database-backed log) vs `unverified`.
  final bool hashChained;
  final int? nextAfter;

  factory NodeAuditPage.fromJson(Map<String, dynamic> j) => NodeAuditPage(
        entries: [
          for (final e in (j['entries'] as List?) ?? const [])
            if (e is Map<String, dynamic>) NodeAuditEntry.fromJson(e),
        ],
        total: (j['total'] as num?)?.toInt() ?? 0,
        hashChained: j['integrity'] == 'hash_chained',
        nextAfter: (j['next_after'] as num?)?.toInt(),
      );
}

/// Tool data classes (toolgate DataClass).
const kNodeDataClasses = ['public', 'internal', 'confidential'];

/// One catalogue tool (`GET /mcp/tools` entry).
class NodeTool {
  const NodeTool({
    required this.id,
    required this.name,
    this.service = '',
    this.method = '',
    this.path = '',
    this.description = '',
    this.dataClass = 'internal',
    this.classSource = '',
    this.agentEnabled = false,
    this.inputSchema,
  });
  final String id;
  final String name;
  final String service;
  final String method;
  final String path;
  final String description;
  final String dataClass;
  final String classSource;
  final bool agentEnabled;
  final Object? inputSchema;

  bool get confidential => dataClass == 'confidential';

  factory NodeTool.fromJson(Map<String, dynamic> j) => NodeTool(
        id: _s(j, 'id').isNotEmpty ? _s(j, 'id') : _s(j, 'name'),
        name: _s(j, 'name'),
        service: _s(j, 'service'),
        method: _s(j, 'method'),
        path: _s(j, 'path'),
        description: _s(j, 'description'),
        dataClass:
            _s(j, 'data_class').isEmpty ? 'internal' : _s(j, 'data_class'),
        classSource: _s(j, 'class_source'),
        agentEnabled: j['agent_enabled'] == true,
        inputSchema: j['input_schema'],
      );
}

/// A pending resync diff waiting for operator approval.
class NodePendingDiff {
  const NodePendingDiff({
    required this.id,
    required this.service,
    this.added = 0,
    this.changed = 0,
    this.removed = 0,
  });
  final String id;
  final String service;
  final int added;
  final int changed;
  final int removed;

  static NodePendingDiff? fromJson(Object? raw) {
    if (raw is! Map || raw['id'] is! String) return null;
    var a = 0, c = 0, r = 0;
    for (final ch in (raw['changes'] as List?) ?? const []) {
      switch (ch is Map ? ch['kind'] : null) {
        case 'added':
          a++;
        case 'changed':
          c++;
        case 'removed':
          r++;
      }
    }
    return NodePendingDiff(
      id: raw['id'] as String,
      service: '${raw['service'] ?? ''}',
      added: a,
      changed: c,
      removed: r,
    );
  }
}

/// `GET /mcp/tools`.
class NodeToolCatalog {
  const NodeToolCatalog({
    required this.tools,
    this.services = const [],
    this.pending = const [],
  });
  final List<NodeTool> tools;
  final List<String> services;
  final List<NodePendingDiff> pending;

  factory NodeToolCatalog.fromJson(Map<String, dynamic> j) {
    final pending = <NodePendingDiff>[];
    final all = j['pending_all'];
    if (all is Map) {
      for (final d in all.values) {
        final p = NodePendingDiff.fromJson(d);
        if (p != null) pending.add(p);
      }
    } else if (all is List) {
      for (final d in all) {
        final p = NodePendingDiff.fromJson(d);
        if (p != null) pending.add(p);
      }
    }
    final own = NodePendingDiff.fromJson(j['pending']);
    if (own != null && pending.every((p) => p.id != own.id)) pending.add(own);
    return NodeToolCatalog(
      tools: [
        for (final t in (j['tools'] as List?) ?? const [])
          if (t is Map<String, dynamic>) NodeTool.fromJson(t),
      ],
      services: [
        for (final s in (j['services'] as List?) ?? const [])
          if (s is Map) '${s['id']}',
      ],
      pending: pending,
    );
  }
}

/// One operation of an import preview.
class NodeImportOperation {
  const NodeImportOperation({
    required this.name,
    this.method = '',
    this.path = '',
    this.description = '',
    this.suggestedClass = 'internal',
  });
  final String name;
  final String method;
  final String path;
  final String description;
  final String suggestedClass;

  factory NodeImportOperation.fromJson(Map<String, dynamic> j) =>
      NodeImportOperation(
        name: _s(j, 'name'),
        method: _s(j, 'method'),
        path: _s(j, 'path'),
        description: _s(j, 'description'),
        suggestedClass: _s(j, 'suggested_class').isEmpty
            ? 'internal'
            : _s(j, 'suggested_class'),
      );
}

/// `POST /mcp/services/import` answer: a new-service preview or a resync.
class NodeImportResult {
  const NodeImportResult({
    required this.mode,
    required this.serviceId,
    this.previewId = '',
    this.baseUri = '',
    this.operations = const [],
    this.skipped = const [],
    this.warnings = const [],
    this.pending,
  });
  final String mode;
  final String serviceId;
  final String previewId;
  final String baseUri;
  final List<NodeImportOperation> operations;

  /// `where — reason` lines of parts of the spec that were not imported.
  final List<String> skipped;
  final List<String> warnings;
  final NodePendingDiff? pending;

  bool get isResync => mode == 'resync';

  factory NodeImportResult.fromJson(Map<String, dynamic> j) {
    final rep = j['report'] is Map ? j['report'] as Map : const {};
    return NodeImportResult(
      mode: _s(j, 'mode'),
      serviceId: _s(j, 'service_id'),
      previewId: _s(j, 'preview_id'),
      baseUri: _s(j, 'base_uri'),
      operations: [
        for (final o in (j['operations'] as List?) ?? const [])
          if (o is Map<String, dynamic>) NodeImportOperation.fromJson(o),
      ],
      skipped: [
        for (final s in (rep['skipped'] as List?) ?? const [])
          if (s is Map) '${s['where']} — ${s['reason']}',
      ],
      warnings: [for (final w in (rep['warnings'] as List?) ?? const []) '$w'],
      pending: NodePendingDiff.fromJson(j['pending']),
    );
  }
}

/// `POST /mcp/services/discover` candidate.
class NodeServiceCandidate {
  const NodeServiceCandidate({
    required this.baseUri,
    required this.specUrl,
    this.title = '',
    this.source = '',
  });
  final String baseUri;
  final String specUrl;
  final String title;
  final String source;

  factory NodeServiceCandidate.fromJson(Map<String, dynamic> j) =>
      NodeServiceCandidate(
        baseUri: _s(j, 'base_uri'),
        specUrl: _s(j, 'spec_url'),
        title: _s(j, 'title'),
        source: _s(j, 'source'),
      );
}

/// `POST /mcp/tools/{id}/test` answer.
class NodeToolTest {
  const NodeToolTest({
    this.ok = false,
    this.called = false,
    this.status = 0,
    this.latencyMs = 0,
    this.bytes = 0,
    this.truncated = false,
    this.masked = 0,
    this.preview = '',
    this.error = '',
  });
  final bool ok;
  final bool called;
  final int status;
  final int latencyMs;
  final int bytes;
  final bool truncated;
  final int masked;
  final String preview;
  final String error;

  factory NodeToolTest.fromJson(Map<String, dynamic> j) {
    int n(String k) => (j[k] as num?)?.toInt() ?? 0;
    final masked = j['masked'];
    return NodeToolTest(
      ok: j['ok'] == true,
      called: j['called'] == true,
      status: n('status'),
      latencyMs: n('latency_ms'),
      bytes: n('bytes'),
      truncated: j['truncated'] == true,
      masked: masked is num
          ? masked.toInt()
          : masked is List
              ? masked.length
              : 0,
      preview: j['preview'] is String
          ? j['preview'] as String
          : '${j['preview'] ?? ''}',
      error: _s(j, 'error'),
    );
  }
}
