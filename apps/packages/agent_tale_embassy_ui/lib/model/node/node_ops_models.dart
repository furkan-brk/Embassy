// Node dashboard models for setup, audit and the tool catalogue (F-UI-04..06,
// F-UI-15).
import 'dart:convert';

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
    this.prevHash = '',
    this.entryHash = '',
  });
  final int idx;
  final String eventType;
  final String actor;
  final DateTime? ts;
  final Map<String, String> refs;
  final String prevHash;
  final String entryHash;

  /// How the entry is referred to, in any language.
  String get number => '#$idx';

  bool get isGenesis =>
      idx <= 1 ||
      prevHash.isEmpty ||
      RegExp(r'^(0x)?0+$').hasMatch(prevHash.trim());

  factory NodeAuditEntry.fromJson(Map<String, dynamic> j) => NodeAuditEntry(
        idx: (j['idx'] as num?)?.toInt() ?? 0,
        eventType: _s(j, 'event_type'),
        actor: _s(j, 'actor'),
        ts: _ts(j['ts']),
        refs: {
          for (final e in ((j['payload_refs'] as Map?) ?? const {}).entries)
            '${e.key}': '${e.value}',
        },
        prevHash: _s(j, 'prev_hash'),
        entryHash: _s(j, 'entry_hash'),
      );
}

/// Supported signed audit export formats (`F-UI-15`, `F-STO-09`).
const kAuditExportFormats = ['jsonl', 'json', 'csv'];

/// Normalises a user-entered date filter (`YYYY-MM-DD`, RFC 3339, or unix ms)
/// for `GET /api/v1/audit` and `POST /api/v1/audit/export`.
/// Returns `''` for empty input, a gateway-compatible value when valid, or
/// `null` when malformed. A date is a whole day on the reader's clock, which is
/// the one the list shows.
String? normalizeAuditDateFilter(String raw, {required bool endOfDay}) {
  final s = raw.trim();
  if (s.isEmpty) return '';
  if (RegExp(r'^\d+$').hasMatch(s)) return int.tryParse(s) == null ? null : s;
  final dateOnly = RegExp(r'^(\d{4})-(\d{2})-(\d{2})$').firstMatch(s);
  if (dateOnly != null) {
    final y = int.parse(dateOnly.group(1)!);
    final m = int.parse(dateOnly.group(2)!);
    final d = int.parse(dateOnly.group(3)!);
    final dt = DateTime(y, m, d);
    if (dt.year != y || dt.month != m || dt.day != d) return null;
    final at = endOfDay ? DateTime(y, m, d, 23, 59, 59, 999) : dt;
    return at.toUtc().toIso8601String();
  }
  final parsed = DateTime.tryParse(s);
  if (parsed == null) return null;
  return parsed.toUtc().toIso8601String();
}

/// On-chain audit head cross-check returned inside `POST /api/v1/audit/verify`.
class NodeAuditChainCheck {
  const NodeAuditChainCheck({
    this.chainHead = '',
    this.anchorIdx = 0,
    this.anchorHead = '',
    this.entryHash = '',
    this.match = false,
    this.notAnchored = false,
    this.error = '',
  });

  final String chainHead;
  final int anchorIdx;
  final String anchorHead;
  final String entryHash;
  final bool match;
  final bool notAnchored;
  final String error;

  static NodeAuditChainCheck? fromJson(Object? raw) {
    if (raw is! Map) return null;
    return NodeAuditChainCheck(
      chainHead: _s(raw, 'chain_head'),
      anchorIdx: (raw['anchor_idx'] as num?)?.toInt() ?? 0,
      anchorHead: _s(raw, 'anchor_head'),
      entryHash: _s(raw, 'entry_hash'),
      match: raw['match'] == true,
      notAnchored: raw['not_anchored'] == true,
      error: _s(raw, 'error'),
    );
  }
}

/// First discrepancy returned by `POST /api/v1/audit/verify` on-chain event
/// cross-check (`FR-U4`).
class NodeAuditEventMismatch {
  const NodeAuditEventMismatch({
    this.kind = '',
    this.chainEvent = '',
    this.blockNumber = 0,
    this.logIndex = 0,
    this.txHash = '',
    this.agreementId = '',
    this.reportId = '',
    this.localIdx,
    this.field = '',
    this.expectedValue = '',
    this.actualValue = '',
    this.detail = '',
  });

  final String kind;
  final String chainEvent;
  final int blockNumber;
  final int logIndex;
  final String txHash;
  final String agreementId;
  final String reportId;
  final int? localIdx;
  final String field;
  final String expectedValue;
  final String actualValue;
  final String detail;

  static NodeAuditEventMismatch? fromJson(Object? raw) {
    if (raw is! Map) return null;
    final idx = raw['local_idx'] ?? raw['localIdx'];
    return NodeAuditEventMismatch(
      kind: _s(raw, 'kind'),
      chainEvent: _s(raw, 'chain_event'),
      blockNumber: (raw['block_number'] as num?)?.toInt() ?? 0,
      logIndex: (raw['log_index'] as num?)?.toInt() ?? 0,
      txHash: _s(raw, 'tx_hash'),
      agreementId: _s(raw, 'agreement_id'),
      reportId: _s(raw, 'report_id'),
      localIdx: idx is num ? idx.toInt() : null,
      field: _s(raw, 'field'),
      expectedValue: _s(raw, 'expected_value'),
      actualValue: _s(raw, 'actual_value'),
      detail: _s(raw, 'detail'),
    );
  }
}

/// Event-level on-chain cross-check summary returned inside
/// `POST /api/v1/audit/verify` (`FR-U4`).
class NodeAuditEventsCheck {
  const NodeAuditEventsCheck({
    this.status = '',
    this.scope = '',
    this.checkedCount = 0,
    this.matchedCount = 0,
    this.mismatchCount = 0,
    this.match = false,
    this.firstMismatch,
    this.reason = '',
  });

  final String status;
  final String scope;
  final int checkedCount;
  final int matchedCount;
  final int mismatchCount;
  final bool match;
  final NodeAuditEventMismatch? firstMismatch;
  final String reason;

  static NodeAuditEventsCheck? fromJson(Object? raw) {
    if (raw is! Map) return null;
    return NodeAuditEventsCheck(
      status: _s(raw, 'status'),
      scope: _s(raw, 'scope'),
      checkedCount: (raw['checked_count'] as num?)?.toInt() ?? 0,
      matchedCount: (raw['matched_count'] as num?)?.toInt() ?? 0,
      mismatchCount: (raw['mismatch_count'] as num?)?.toInt() ?? 0,
      match: raw['match'] == true,
      firstMismatch: NodeAuditEventMismatch.fromJson(raw['first_mismatch']),
      reason: _s(raw, 'reason'),
    );
  }
}

/// Result of `POST /api/v1/audit/verify` (`F-STO-07`, `F-UI-15`, `FR-U4`).
class NodeAuditVerifyResult {
  const NodeAuditVerifyResult({
    required this.valid,
    required this.checkedCount,
    this.firstBrokenIdx,
    this.chain,
    this.events,
    this.firstMismatch,
    this.verificationScope = '',
    this.verificationStatus = '',
    this.partial = false,
    this.partialReasons = const [],
  });

  final bool valid;
  final int checkedCount;
  final int? firstBrokenIdx;
  final NodeAuditChainCheck? chain;
  final NodeAuditEventsCheck? events;
  final NodeAuditEventMismatch? firstMismatch;
  final String verificationScope;
  final String verificationStatus;
  final bool partial;
  final List<String> partialReasons;

  factory NodeAuditVerifyResult.fromJson(Map<String, dynamic> j) {
    final checked = j['checkedCount'] ?? j['checked_count'];
    final broken =
        j['firstBrokenIdx'] ?? j['first_broken_idx'] ?? j['broken_idx'];
    final events = NodeAuditEventsCheck.fromJson(j['events']);
    return NodeAuditVerifyResult(
      valid: j['valid'] == true,
      checkedCount: checked is num ? checked.toInt() : 0,
      firstBrokenIdx: broken is num ? broken.toInt() : null,
      chain: NodeAuditChainCheck.fromJson(j['chain']),
      events: events,
      firstMismatch: NodeAuditEventMismatch.fromJson(j['firstMismatch']) ??
          events?.firstMismatch,
      verificationScope: _s(j, 'verificationScope'),
      verificationStatus: _s(j, 'verificationStatus'),
      partial: j['partial'] == true,
      partialReasons: [
        for (final r in (j['partialReasons'] as List?) ?? const []) '$r',
      ],
    );
  }
}

/// Result of `POST /api/v1/audit/export` (`F-STO-09`, `F-UI-15`).
class NodeAuditExport {
  const NodeAuditExport({
    required this.format,
    required this.count,
    required this.firstIdx,
    required this.lastIdx,
    this.headHash = '',
    this.contentSha256 = '',
    this.exportedAt,
    this.formatVersion = 1,
    this.publicKey = '',
    this.signature = '',
    this.content = '',
    this.rawBundle = const {},
  });

  final String format;
  final int count;
  final int firstIdx;
  final int lastIdx;
  final String headHash;
  final String contentSha256;
  final DateTime? exportedAt;
  final int formatVersion;
  final String publicKey;
  final String signature;
  final String content;
  final Map<String, dynamic> rawBundle;

  String get normalizedFormat => format.trim().toLowerCase().isEmpty
      ? 'jsonl'
      : format.trim().toLowerCase();

  String get mimeType => switch (normalizedFormat) {
        'jsonl' => 'application/x-ndjson;charset=utf-8',
        'csv' => 'text/csv;charset=utf-8',
        _ => 'application/json;charset=utf-8',
      };

  String get suggestedFilename {
    final range =
        firstIdx > 0 && lastIdx >= firstIdx ? '$firstIdx-$lastIdx' : 'all';
    final ext = switch (normalizedFormat) {
      'jsonl' => 'jsonl',
      'csv' => 'csv',
      _ => 'json',
    };
    return 'embassy-audit-signed-$range.$ext';
  }

  /// File-ready signed payload:
  /// - `jsonl`: line 1 holds the Ed25519 manifest + signature metadata object,
  ///   followed by every audit entry line verbatim (valid JSONL throughout).
  /// - `json`: the exact `SignedExport` JSON object (`embassydb.VerifySignedExport`).
  /// - `csv`: the signed CSV bundle (or raw CSV with manifest JSON envelope).
  String get downloadText {
    if (normalizedFormat == 'jsonl') {
      final header = jsonEncode({
        'type': 'embassy_audit_signed_manifest',
        'manifest': rawBundle['manifest'] ??
            {
              'format': 'jsonl',
              'count': count,
              'first_idx': firstIdx,
              'last_idx': lastIdx,
              'head_hash': headHash,
              'content_sha256': contentSha256,
              'format_version': formatVersion,
            },
        'public_key': publicKey,
        'signature': signature,
      });
      final trimmed = content.trim();
      return trimmed.isEmpty ? '$header\n' : '$header\n$trimmed\n';
    }
    if (rawBundle.isNotEmpty) {
      return const JsonEncoder.withIndent('  ').convert(rawBundle);
    }
    return content;
  }

  factory NodeAuditExport.fromJson(Map<String, dynamic> j) {
    final bundle = j['bundle'] is Map<String, dynamic>
        ? j['bundle'] as Map<String, dynamic>
        : j;
    final manifest =
        bundle['manifest'] is Map ? bundle['manifest'] as Map : bundle;
    final fmt =
        _s(j, 'format').isNotEmpty ? _s(j, 'format') : _s(manifest, 'format');
    return NodeAuditExport(
      format: fmt.isEmpty ? 'jsonl' : fmt.toLowerCase(),
      count: (manifest['count'] as num?)?.toInt() ?? 0,
      firstIdx: (manifest['first_idx'] as num?)?.toInt() ?? 0,
      lastIdx: (manifest['last_idx'] as num?)?.toInt() ?? 0,
      headHash: _s(manifest, 'head_hash'),
      contentSha256: _s(manifest, 'content_sha256'),
      exportedAt: _ts(manifest['exported_at']),
      formatVersion: (manifest['format_version'] as num?)?.toInt() ?? 1,
      publicKey: _s(bundle, 'public_key'),
      signature: _s(bundle, 'signature'),
      content: _s(bundle, 'content'),
      rawBundle: bundle,
    );
  }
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

  NodeTool copyWith({String? dataClass, bool? agentEnabled}) => NodeTool(
        id: id,
        name: name,
        service: service,
        method: method,
        path: path,
        description: description,
        dataClass: dataClass ?? this.dataClass,
        classSource: classSource,
        agentEnabled: agentEnabled ?? this.agentEnabled,
        inputSchema: inputSchema,
      );

  bool matchesCatalog(
    String query, {
    String service = '',
    String dataClass = '',
    String access = '',
  }) {
    if (service.isNotEmpty && service != this.service) return false;
    if (dataClass.isNotEmpty && dataClass != this.dataClass) return false;
    if (access.isNotEmpty &&
        (access == 'enabled') != (agentEnabled && !confidential)) {
      return false;
    }
    if (query.isEmpty) return true;
    String fold(String text) =>
        text.replaceAll('İ', 'i').replaceAll('ı', 'i').toLowerCase();
    final haystack = fold(
      '$id $name ${this.service} $method $path $description',
    );
    return fold(query).trim().split(RegExp(r'\s+')).every(haystack.contains);
  }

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

  /// The same catalogue with the entry of [tool]'s id replaced.
  NodeToolCatalog withTool(NodeTool tool) => NodeToolCatalog(
        tools: [for (final t in tools) t.id == tool.id ? tool : t],
        services: services,
        pending: pending,
      );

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
    this.invalidArgs = const [],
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

  /// Where the arguments break the tool's schema; the service was not called.
  final List<({String name, String kind})> invalidArgs;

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
      invalidArgs: [
        for (final a in (j['invalid_args'] as List?) ?? const [])
          if (a is Map)
            (
              name: '${a['path'] ?? ''}'.replaceFirst(RegExp(r'^\$\.?'), ''),
              kind: '${a['kind'] ?? ''}',
            ),
      ],
    );
  }
}
