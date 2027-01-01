// Outbox & Inbound report models, local ManualDispute EIP-712 verifier and
// SSE matchers (F-UI-14, F-DLV-06..09, F-EXE-10, UC-15, UC-25).
import 'dart:convert';
import 'dart:typed_data';

import 'node_approval_models.dart';
import 'node_fed_models.dart';
import 'node_models.dart';
import 'node_run_models.dart';
import 'node_typed_data.dart';

String _s(Map j, String k) => j[k] is String ? j[k] as String : '';
int _i(Map j, String k) => (j[k] as num?)?.toInt() ?? 0;

DateTime? _parseTimestamp(Object? v) {
  if (v is num) {
    final n = v.toInt();
    if (n <= 0) return null;
    // Accept both unix seconds (10 digits) and unix milliseconds (13 digits).
    final ms = n < 100000000000 ? n * 1000 : n;
    final dt = DateTime.fromMillisecondsSinceEpoch(ms, isUtc: true);
    return dt.year <= 1970 ? null : dt;
  }
  if (v is String && v.trim().isNotEmpty) {
    final dt = DateTime.tryParse(v.trim());
    if (dt == null || dt.year <= 1970) return null;
    return dt;
  }
  return null;
}

/// Canonical filter keys for the Outbox tab (`F-UI-14 Adım 1`).
const kOutboxStatuses = ['pending', 'delivering', 'delivered', 'dead'];

/// Maps both live `embassy.ReportState` (`approved`/`delivering`/`delivered`/
/// `dead`) and `IOutboxService` (`pending`/`inflight`/`acked`/`dead`) into one
/// canonical status vocabulary.
String normalizeOutboxStatus(String raw) => switch (raw.trim().toLowerCase()) {
      'approved' || 'pending' => 'pending',
      'delivering' || 'inflight' || 'sending' => 'delivering',
      'delivered' || 'acked' => 'delivered',
      'dead' => 'dead',
      final other => other,
    };

/// One delivery envelope in `GET /api/v1/outbox`.
class NodeOutboxEnvelope {
  const NodeOutboxEnvelope({
    required this.envelopeId,
    required this.reportId,
    required this.status,
    this.peerWallet = '',
    this.kind = '',
    this.format = '',
    this.agreementId = '',
    this.assignmentId = 0,
    this.attempts = 0,
    this.maxAttempts = 12,
    this.nextAttemptAt,
    this.lastError = '',
    this.contentHash = '',
    this.anchorTx = '',
    this.startedAt,
    this.finishedAt,
  });

  final String envelopeId;
  final String reportId;
  final String peerWallet;

  /// What a peer message is, such as `agreement.terms`; empty for a report and
  /// on nodes that do not send it.
  final String kind;

  /// Format of a report; empty for a peer message.
  final String format;

  /// Canonical status: `pending`, `delivering`, `delivered`, `dead`.
  final String status;
  final String agreementId;
  final int assignmentId;
  final int attempts;
  final int maxAttempts;
  final DateTime? nextAttemptAt;
  final String lastError;
  final String contentHash;
  final String anchorTx;
  final DateTime? startedAt;
  final DateTime? finishedAt;

  bool get isMessage => peerWallet.isNotEmpty;
  bool get isPending => status == 'pending';
  bool get isDelivering => status == 'delivering';
  bool get isDelivered => status == 'delivered';
  bool get isDead => status == 'dead';

  NodeOutboxEnvelope copyWith({
    String? status,
    int? attempts,
    DateTime? nextAttemptAt,
    bool clearNextAttempt = false,
    String? lastError,
  }) =>
      NodeOutboxEnvelope(
        envelopeId: envelopeId,
        reportId: reportId,
        peerWallet: peerWallet,
        kind: kind,
        format: format,
        status: status ?? this.status,
        agreementId: agreementId,
        assignmentId: assignmentId,
        attempts: attempts ?? this.attempts,
        maxAttempts: maxAttempts,
        nextAttemptAt:
            clearNextAttempt ? null : (nextAttemptAt ?? this.nextAttemptAt),
        lastError: lastError ?? this.lastError,
        contentHash: contentHash,
        anchorTx: anchorTx,
        startedAt: startedAt,
        finishedAt: finishedAt,
      );

  factory NodeOutboxEnvelope.fromJson(Map<String, dynamic> j) {
    final id = _s(j, 'envelopeId').isNotEmpty
        ? _s(j, 'envelopeId')
        : (_s(j, 'envelope_id').isNotEmpty
            ? _s(j, 'envelope_id')
            : _s(j, 'id'));
    final repId = _s(j, 'reportId').isNotEmpty
        ? _s(j, 'reportId')
        : (_s(j, 'report_id').isNotEmpty ? _s(j, 'report_id') : id);
    // Live reports carry the run outcome in status and delivery in state.
    // Envelope-only responses use status for delivery.
    final state = _s(j, 'state').trim();
    final rawStatus = state.isNotEmpty ? state : _s(j, 'status');
    final peerWallet = _s(j, 'peerWallet');
    final maxAtt = _i(j, 'maxAttempts');
    return NodeOutboxEnvelope(
      envelopeId: id,
      reportId: peerWallet.isEmpty ? repId : '',
      peerWallet: peerWallet,
      kind: _s(j, 'kind'),
      format: _s(j, 'format'),
      status: normalizeOutboxStatus(rawStatus),
      agreementId: _s(j, 'agreementId').isNotEmpty
          ? _s(j, 'agreementId')
          : _s(j, 'agreement_id'),
      assignmentId: _i(j, 'assignmentId'),
      attempts: _i(j, 'attempts'),
      maxAttempts: maxAtt > 0 ? maxAtt : 12,
      nextAttemptAt:
          _parseTimestamp(j['nextAttemptAt'] ?? j['next_attempt_at']),
      lastError: _s(j, 'lastError').isNotEmpty
          ? _s(j, 'lastError')
          : _s(j, 'last_error'),
      contentHash: _s(j, 'contentHash'),
      anchorTx: _s(j, 'anchorTx'),
      startedAt: _parseTimestamp(j['startedAt']),
      finishedAt: _parseTimestamp(j['finishedAt']),
    );
  }
}

/// Canonical inbound verification statuses (`embassyfed.InboundReport.Status`).
const kInboundStatuses = [
  'verified',
  'verified_with_violations',
  'disputed',
];

String normalizeInboundStatus(String raw) => switch (raw.trim().toLowerCase()) {
      'verified' => 'verified',
      'verified_with_violations' ||
      'verified-with-violations' =>
        'verified_with_violations',
      'disputed' => 'disputed',
      final other => other,
    };

/// One received report from a provider (`GET /api/v1/inbound` & `/inbound/:id`).
class NodeInboundReport {
  const NodeInboundReport({
    required this.reportId,
    required this.status,
    this.agreementId = '',
    this.sender = '',
    this.receivedHash = '',
    this.recomputedHash = '',
    this.anchoredHash = '',
    this.schemaOk,
    this.violations = const [],
    this.format = 'json',
    this.receiptTx = '',
    this.disputeTx = '',
    this.manualDisputeTx = '',
    this.loreStatus = '',
    this.summary = '',
    this.receivedAt,
    this.officeViewer = false,
  });

  final String reportId;
  final String agreementId;
  final String sender;
  final String status;
  final String receivedHash;
  final String recomputedHash;
  final String anchoredHash;
  final bool? schemaOk;
  final List<NodeViolation> violations;
  final String format;
  final String receiptTx;
  final String disputeTx;
  final String manualDisputeTx;
  final String loreStatus;
  final String summary;
  final DateTime? receivedAt;

  /// The node can open this report in an Excel viewer.
  final bool officeViewer;

  bool get isVerified => status == 'verified';
  bool get isVerifiedWithViolations => status == 'verified_with_violations';
  bool get isDisputed => status == 'disputed';
  bool get hasManualDispute => manualDisputeTx.isNotEmpty;

  /// Whether this report is currently indexed in the node's local Lore store.
  bool get inLore {
    final s = loreStatus.trim().toLowerCase();
    return s == 'indexed' || s == 'inlore';
  }

  /// True when recomputed and anchored hashes match (and receivedHash matches
  /// when present); false on mismatch; null when hashes are unavailable.
  bool? get hashesMatch {
    if (recomputedHash.isEmpty || anchoredHash.isEmpty) return null;
    if (!sameHex(recomputedHash, anchoredHash)) return false;
    if (receivedHash.isNotEmpty && !sameHex(receivedHash, anchoredHash)) {
      return false;
    }
    return true;
  }

  /// Only fully verified reports can be downloaded (`F-DLV-09`).
  bool get canDownload => isVerified;

  /// Only fully verified reports can be indexed in local Lore (`F-EXE-10`).
  bool get canToggleLore => isVerified;

  /// Manual dispute applies to confirmed receipts with schema violations that
  /// have not yet been manually disputed (`F-DLV-09`, `manual_dispute.go`).
  bool get canManualDispute => isVerifiedWithViolations && !hasManualDispute;

  NodeInboundReport copyWith({
    String? status,
    String? loreStatus,
    String? manualDisputeTx,
    String? disputeTx,
  }) =>
      NodeInboundReport(
        reportId: reportId,
        agreementId: agreementId,
        sender: sender,
        status: status ?? this.status,
        receivedHash: receivedHash,
        recomputedHash: recomputedHash,
        anchoredHash: anchoredHash,
        schemaOk: schemaOk,
        violations: violations,
        format: format,
        receiptTx: receiptTx,
        disputeTx: disputeTx ?? this.disputeTx,
        manualDisputeTx: manualDisputeTx ?? this.manualDisputeTx,
        loreStatus: loreStatus ?? this.loreStatus,
        summary: summary,
        receivedAt: receivedAt,
        officeViewer: officeViewer,
      );

  factory NodeInboundReport.fromJson(Map<String, dynamic> j) =>
      NodeInboundReport(
        reportId: _s(j, 'reportId').isNotEmpty
            ? _s(j, 'reportId')
            : _s(j, 'report_id'),
        agreementId: _s(j, 'agreementId').isNotEmpty
            ? _s(j, 'agreementId')
            : _s(j, 'agreement_id'),
        sender: _s(j, 'sender').isNotEmpty
            ? _s(j, 'sender')
            : _s(j, 'sender_node_id'),
        status: normalizeInboundStatus(_s(j, 'status')),
        receivedHash: _s(j, 'receivedHash').isNotEmpty
            ? _s(j, 'receivedHash')
            : _s(j, 'received_hash'),
        recomputedHash: _s(j, 'recomputedHash').isNotEmpty
            ? _s(j, 'recomputedHash')
            : _s(j, 'recomputed_hash'),
        anchoredHash: _s(j, 'anchoredHash').isNotEmpty
            ? _s(j, 'anchoredHash')
            : _s(j, 'anchored_hash'),
        schemaOk: j['schemaOk'] is bool
            ? j['schemaOk'] as bool
            : (j['schema_ok'] is bool ? j['schema_ok'] as bool : null),
        violations: [
          for (final v in (j['violations'] as List?) ?? const [])
            if (v is Map<String, dynamic>)
              NodeViolation(_s(v, 'path'), _s(v, 'kind')),
        ],
        format:
            _s(j, 'format').isEmpty ? 'json' : _s(j, 'format').toLowerCase(),
        receiptTx: _s(j, 'receiptTx').isNotEmpty
            ? _s(j, 'receiptTx')
            : _s(j, 'receipt_tx'),
        disputeTx: _s(j, 'disputeTx').isNotEmpty
            ? _s(j, 'disputeTx')
            : _s(j, 'dispute_tx'),
        manualDisputeTx: _s(j, 'manualDisputeTx').isNotEmpty
            ? _s(j, 'manualDisputeTx')
            : _s(j, 'manual_dispute_tx'),
        loreStatus: _s(j, 'loreStatus').isNotEmpty
            ? _s(j, 'loreStatus')
            : _s(j, 'lore_status'),
        summary: _s(j, 'summary').isNotEmpty ? _s(j, 'summary') : _s(j, 'note'),
        receivedAt: _parseTimestamp(j['receivedAt'] ?? j['received_at']),
        officeViewer: j['officeViewer'] == true,
      );
}

/// Decrypted payload returned by `GET /api/v1/inbound/{id}/download`
/// (`Cache-Control: no-store`, Officer-only, verified reports only).
class NodeInboundDownload {
  const NodeInboundDownload({
    required this.reportId,
    required this.format,
    required this.content,
  });

  final String reportId;
  final String format;
  final Object? content;

  String get normalizedFormat => format.trim().toLowerCase();

  String get mimeType => switch (normalizedFormat) {
        'json' => 'application/json;charset=utf-8',
        'csv' => 'text/csv;charset=utf-8',
        _ => 'text/plain;charset=utf-8',
      };

  String get fileExtension => switch (normalizedFormat) {
        'json' => 'json',
        'csv' => 'csv',
        _ => 'txt',
      };

  String get suggestedFilename {
    final clean = reportId
        .replaceFirst(RegExp(r'^0x', caseSensitive: false), '')
        .replaceAll(RegExp(r'[^a-zA-Z0-9_-]'), '');
    final suffix = clean.length > 16 ? clean.substring(0, 16) : clean;
    final stem = suffix.isEmpty ? 'report' : suffix;
    return 'embassy-report-$stem.$fileExtension';
  }

  /// Human-readable / file-ready text form of [content].
  String get formattedText {
    if (content == null) return '';
    if (content is String) {
      final raw = content as String;
      if (normalizedFormat == 'json') {
        try {
          return const JsonEncoder.withIndent('  ').convert(jsonDecode(raw));
        } catch (_) {
          return raw;
        }
      }
      return raw;
    }
    return const JsonEncoder.withIndent('  ').convert(content);
  }

  factory NodeInboundDownload.fromJson(Map<String, dynamic> j) =>
      NodeInboundDownload(
        reportId: _s(j, 'reportId'),
        format:
            _s(j, 'format').isEmpty ? 'json' : _s(j, 'format').toLowerCase(),
        content: j['content'],
      );
}

/// EIP-712 challenge returned by `POST /api/v1/inbound/{id}/dispute` when
/// `needsSignature == true` (`manual_dispute.go`).
class NodeDisputeChallenge {
  const NodeDisputeChallenge({
    required this.digest,
    required this.deadline,
    this.typedData,
  });

  final String digest;
  final int deadline;
  final NodeTypedData? typedData;

  static NodeDisputeChallenge? fromJson(Map<String, dynamic> j) {
    if (j['needsSignature'] != true) return null;
    final digest = _s(j, 'digest');
    final deadline = _i(j, 'deadline');
    final rawTd = j['typedData'] ?? j['typed_data'];
    final td = NodeTypedData.fromJson(rawTd, digest: digest);
    return NodeDisputeChallenge(
      digest: digest,
      deadline: deadline,
      typedData: td,
    );
  }
}

/// Response of one `POST /api/v1/inbound/{id}/dispute` call.
class NodeDisputeStep {
  const NodeDisputeStep({
    this.needsSignature = false,
    this.challenge,
    this.status = '',
    this.taskId = '',
    this.txHash = '',
  });

  final bool needsSignature;
  final NodeDisputeChallenge? challenge;
  final String status;
  final String taskId;
  final String txHash;

  bool get isConfirmed =>
      status.toLowerCase() == 'confirmed' || txHash.isNotEmpty;

  factory NodeDisputeStep.fromJson(Map<String, dynamic> j) {
    final ch = NodeDisputeChallenge.fromJson(j);
    if (ch != null) {
      return NodeDisputeStep(needsSignature: true, challenge: ch);
    }
    return NodeDisputeStep(
      status: _s(j, 'status').toLowerCase(),
      taskId: _s(j, 'taskId').isNotEmpty ? _s(j, 'taskId') : _s(j, 'task_id'),
      txHash: _s(j, 'txHash').isNotEmpty ? _s(j, 'txHash') : _s(j, 'tx_hash'),
    );
  }
}

/// Local 6-point verification of a `ManualDispute` EIP-712 challenge before
/// asking the Officer's wallet to sign (`F-UI-03`, `F-DLV-09`).
bool verifyManualDisputeChallenge({
  required NodeInboundReport report,
  required NodeDisputeChallenge challenge,
  required String reason,
}) {
  final td = challenge.typedData;
  if (td == null) return false;
  if (td.primaryType != 'ManualDispute') return false;
  if (!td.digestMatches) return false;
  final local = td.localDigest();
  if (local == null) return false;
  if (challenge.digest.isNotEmpty && !sameHex(local, challenge.digest)) {
    return false;
  }

  final msg = td.message;
  if (!sameHex('${msg['agreementId'] ?? ''}', report.agreementId)) return false;
  if (!sameHex('${msg['reportId'] ?? ''}', report.reportId)) return false;

  final cleanReason = normalizeApprovalReason(reason);
  if (cleanReason.isEmpty) return false;
  if (!sameHex('${msg['reasonHash'] ?? ''}', embassyReasonHash(cleanReason))) {
    return false;
  }
  final msgDeadline = int.tryParse('${msg['deadline'] ?? ''}');
  if (msgDeadline == null ||
      msgDeadline <= 0 ||
      msgDeadline != challenge.deadline) {
    return false;
  }
  return true;
}

/// Result of `POST` / `DELETE /api/v1/inbound/{id}/lore`.
class NodeLoreResult {
  const NodeLoreResult({
    required this.reportId,
    required this.loreStatus,
    this.chunks = 0,
  });

  final String reportId;
  final String loreStatus;
  final int chunks;

  bool get inLore {
    final s = loreStatus.trim().toLowerCase();
    return s == 'indexed' || s == 'inlore';
  }

  factory NodeLoreResult.fromJson(Map<String, dynamic> j) => NodeLoreResult(
        reportId: _s(j, 'reportId'),
        loreStatus: _s(j, 'loreStatus'),
        chunks: _i(j, 'chunks'),
      );
}

/// One searchable chunk returned by `GET /api/v1/inbound/lore/search`.
class NodeLoreChunk {
  const NodeLoreChunk({
    required this.reportId,
    required this.chunkNo,
    required this.agreementId,
    required this.content,
    this.contentHash = '',
    this.templateVersion = 0,
    this.receivedAt,
  });

  final String reportId;
  final int chunkNo;
  final String agreementId;
  final String contentHash;
  final int templateVersion;
  final DateTime? receivedAt;
  final String content;

  factory NodeLoreChunk.fromJson(Map<String, dynamic> j) => NodeLoreChunk(
        reportId: _s(j, 'report_id').isNotEmpty
            ? _s(j, 'report_id')
            : _s(j, 'reportId'),
        chunkNo: _i(j, 'chunk_no'),
        agreementId: _s(j, 'agreement_id').isNotEmpty
            ? _s(j, 'agreement_id')
            : _s(j, 'agreementId'),
        contentHash: _s(j, 'content_hash'),
        templateVersion: _i(j, 'template_version'),
        receivedAt: _parseTimestamp(j['received_at'] ?? j['receivedAt']),
        content: _s(j, 'content'),
      );
}

/// Whether [e] should refresh the Outbox list.
bool isOutboxEvent(NodeEvent e) =>
    e.type == 'delivery.attempt' ||
    e.type == 'delivery.acked' ||
    e.type == 'delivery.dead' ||
    e.type == 'report.anchored' ||
    e.auditEvent == 'OUTBOX_RETRIED';

/// Whether [e] should refresh Inbound reports.
bool isInboundEvent(NodeEvent e) =>
    e.type == 'inbound.verified' ||
    e.type == 'inbound.disputed' ||
    e.auditEvent == 'REPORT_LORE_INDEXED' ||
    e.auditEvent == 'REPORT_LORE_REMOVED';

/// The Excel copy of a report, made by the node for reading.
class NodeExcelFile {
  const NodeExcelFile(this.filename, this.bytes);
  final String filename;
  final Uint8List bytes;

  static const mimeType =
      'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet';

  factory NodeExcelFile.fromJson(Map<String, dynamic> j) =>
      NodeExcelFile(_s(j, 'filename'), base64Decode(_s(j, 'content')));
}
