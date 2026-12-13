// Approval queue and report review models & pure-Dart verifiers (F-UI-13,
// F-DLV-01..03, NFR-U1, SDD Fig 22):
// - Paginated Officer approval queue (page, size, total, hasMore)
// - Byte-identical report content hash (`canon.ReportContentHash`) and
//   on-chain reportId / reasonHash helpers
// - Local EIP-712 ReportApproval / ReportDecision challenge verification
// - Template coverage diff (JSON Schema properties/required + CSV columns)
// - Paginated report content slicer so large reports stay responsive.
import 'dart:convert';
import 'dart:math' as math;

import 'package:agent_tale_core/embassy/embassy_eip712.dart';
import 'package:agent_tale_core/embassy/embassy_keccak.dart';
import 'package:crypto/crypto.dart';

import 'node_fed_models.dart';
import 'node_run_models.dart';
import 'node_typed_data.dart';

String _s(Map j, String k) => j[k] is String ? j[k] as String : '';
int _i(Map j, String k) => (j[k] as num?)?.toInt() ?? 0;

String _hexBytes(List<int> b) =>
    '0x${b.map((x) => x.toRadixString(16).padLeft(2, '0')).join()}';

/// On-chain bytes32 reportId mirroring Go `embassyfed.ReportID32(uid)`:
/// `keccak256("agenttale-report:" + uid)`.
String embassyReportId32(String uid) =>
    _hexBytes(embassyKeccak256Utf8('agenttale-report:$uid'));

/// Rejection reason hash mirroring Go `embassyfed.ReasonHash(reason)`:
/// `keccak256(reason)`.
String embassyReasonHash(String reason) =>
    _hexBytes(embassyKeccak256Utf8(reason));

/// Mirrors Go `embassy.oneLine(s, maxLen)` (`MaxRerunNote = 500`) used on
/// reject / reject_rerun reasons before hashing.
String normalizeApprovalReason(String reason, {int maxLen = 500}) {
  final one = reason.replaceAll('\r', ' ').replaceAll('\n', ' ').trim();
  if (one.length <= maxLen) return one;
  return one.substring(0, maxLen);
}

/// Byte-identical mirror of Go `canon.ReportContentHash(format, body)`
/// (`services/shared/pkg/canon/hashes.go:122`):
/// - `json`: `0x` + SHA-256 of RFC 8785 JCS
/// - `csv` / `text` (default): strip leading UTF-8 BOM, CRLF/CR → LF, strip
///   trailing LFs, then `0x` + SHA-256.
/// Returns `null` if `format == 'json'` and [body] is not valid JSON.
String? embassyReportContentHash(String format, String body) {
  final fmt = format.trim().toLowerCase();
  if (fmt == 'json') {
    try {
      final decoded = jsonDecode(body);
      return embassyCanonHash(decoded);
    } catch (_) {
      return null;
    }
  }
  if (fmt == 'csv' || fmt == 'text' || fmt.isEmpty) {
    var normalized = body.startsWith('\uFEFF') ? body.substring(1) : body;
    normalized = normalized.replaceAll('\r\n', '\n').replaceAll('\r', '\n');
    normalized = normalized.replaceFirst(RegExp(r'\n+$'), '');
    return '0x${sha256.convert(utf8.encode(normalized))}';
  }
  return null;
}

/// Infers report format (`json`, `csv`, `text`) from explicit [format] or body.
String effectiveReportFormat(NodeRun report) {
  final fmt = report.format.trim().toLowerCase();
  if (fmt == 'json' || fmt == 'csv' || fmt == 'text') return fmt;
  final trimmed = report.rawContent.trimLeft();
  if (trimmed.startsWith('{') || trimmed.startsWith('[')) return 'json';
  return 'text';
}

/// Verifies [report]'s raw content locally against [report.contentHash].
/// Returns `null` when no content hash or raw content is available to check.
bool? verifyReportContentHash(NodeRun report) {
  if (report.contentHash.isEmpty || report.rawContent.isEmpty) return null;
  final fmt = effectiveReportFormat(report);
  final computed = embassyReportContentHash(fmt, report.rawContent);
  if (computed == null) return false;
  return sameHex(computed, report.contentHash);
}

/// One page of `GET /api/v1/approvals?page=&size=` (`F-UI-13`, `F-DLV-01`).
class NodeApprovalPage {
  const NodeApprovalPage({
    required this.items,
    required this.total,
    this.page = 1,
    this.size = 20,
    this.hasMore = false,
  });

  final List<NodeRun> items;
  final int total;
  final int page;
  final int size;
  final bool hasMore;

  int get totalPages => total <= 0 ? 1 : ((total - 1) ~/ size) + 1;

  factory NodeApprovalPage.fromJson(
    Map<String, dynamic> j, {
    int fallbackPage = 1,
    int fallbackSize = 20,
  }) {
    final raw = (j['items'] as List?) ?? const [];
    final items = [
      for (final e in raw)
        if (e is Map<String, dynamic>) NodeRun.fromJson(e),
    ];
    final total =
        j['total'] is num ? (j['total'] as num).toInt() : items.length;
    final page = _i(j, 'page') > 0 ? _i(j, 'page') : fallbackPage;
    final size = _i(j, 'size') > 0 ? _i(j, 'size') : fallbackSize;
    final hasMore =
        j['hasMore'] is bool ? j['hasMore'] as bool : (page * size) < total;
    return NodeApprovalPage(
      items: items,
      total: total,
      page: page,
      size: size,
      hasMore: hasMore,
    );
  }
}

/// The node's EIP-712 signing challenge returned by
/// `POST /api/v1/approvals/{reportId}/decision` when `signature` is omitted
/// (`embassy.SigningRequest`, `F-DLV-02`).
class NodeApprovalSigningRequest {
  const NodeApprovalSigningRequest({
    required this.reportId,
    required this.agreementId,
    required this.contentHash,
    required this.decision,
    required this.digest,
    required this.deadline,
    this.reportId32 = '',
    this.reason = '',
    this.typedData,
  });

  final String reportId;
  final String agreementId;
  final String reportId32;
  final String contentHash;
  final String decision;
  final String reason;
  final String digest;
  final int deadline;
  final NodeTypedData? typedData;

  factory NodeApprovalSigningRequest.fromJson(Map<String, dynamic> j) {
    final digest = _s(j, 'digest');
    return NodeApprovalSigningRequest(
      reportId: _s(j, 'report_id'),
      agreementId: _s(j, 'agreement_id'),
      reportId32: _s(j, 'onchain_report_id'),
      contentHash: _s(j, 'content_hash'),
      decision: _s(j, 'decision'),
      reason: _s(j, 'reason'),
      digest: digest,
      deadline: _i(j, 'deadline'),
      typedData: NodeTypedData.fromJson(j['typed_data'], digest: digest),
    );
  }
}

/// Either a signing challenge (`needsSignature: true`) or the completed
/// decision response from `POST /api/v1/approvals/{reportId}/decision`.
class NodeApprovalDecisionStep {
  const NodeApprovalDecisionStep.challenge(
    NodeApprovalSigningRequest this.challenge,
  )   : decision = '',
        report = null,
        rerun = null;

  const NodeApprovalDecisionStep.done({
    required this.decision,
    this.report,
    this.rerun,
  }) : challenge = null;

  final NodeApprovalSigningRequest? challenge;
  final String decision;
  final NodeRun? report;
  final NodeRun? rerun;

  bool get needsSignature => challenge != null;
}

/// Verifies every field of [challenge] on this device before the Officer's
/// wallet is asked to sign (`F-UI-13 §3`, `F-DLV-02`):
/// - `typedData` present and local EIP-712 digest matches server digest
/// - `primaryType` matches `ReportApproval` (approve) or `ReportDecision`
/// - `agreementId`, `reportId` (`ReportID32(uid)`), and `contentHash` match
///   the exact report currently shown on screen
/// - for `reject` / `reject_rerun`: `decision` (2 or 3) and `reasonHash` match.
bool verifyApprovalChallenge({
  required NodeRun report,
  required NodeApprovalSigningRequest challenge,
  required String decision,
  bool rerun = false,
  String reason = '',
}) {
  final td = challenge.typedData;
  if (td == null || !td.digestMatches) return false;
  if (challenge.digest.isNotEmpty &&
      !sameHex(challenge.digest, td.serverDigest)) {
    return false;
  }
  final expectedPrimary =
      decision == 'approve' ? 'ReportApproval' : 'ReportDecision';
  if (td.primaryType != expectedPrimary) return false;

  final msg = td.message;
  String v(String k) => '${msg[k] ?? ''}';

  if (report.agreementId.isNotEmpty &&
      !sameHex(v('agreementId'), report.agreementId)) {
    return false;
  }
  if (!sameHex(v('reportId'), embassyReportId32(report.id))) {
    return false;
  }
  if (report.contentHash.isNotEmpty &&
      !sameHex(v('contentHash'), report.contentHash)) {
    return false;
  }
  if (challenge.deadline > 0 && v('deadline') != '${challenge.deadline}') {
    return false;
  }
  if (decision != 'approve') {
    final wantCode = (rerun || decision == 'reject_rerun')
        ? '$kReportDecisionRejectRerun'
        : '$kReportDecisionReject';
    if (v('decision') != wantCode) return false;
    final clean = normalizeApprovalReason(reason);
    if (!sameHex(v('reasonHash'), embassyReasonHash(clean))) return false;
  }
  return true;
}

// ── Template Coverage Diff (F-UI-13 §3) ──────────────────────────────────────

enum TemplateCoverageStatus {
  covered,
  missingRequired,
  missingOptional,
  extra,
}

class TemplateCoverageItem {
  const TemplateCoverageItem({
    required this.name,
    required this.status,
    this.required = false,
    this.typeHint = '',
  });

  final String name;
  final TemplateCoverageStatus status;
  final bool required;
  final String typeHint;
}

class TemplateCoverageDiff {
  const TemplateCoverageDiff({
    required this.templateName,
    required this.templateVersion,
    required this.format,
    required this.items,
    this.parseFailed = false,
  });

  final String templateName;
  final int templateVersion;
  final String format;
  final List<TemplateCoverageItem> items;
  final bool parseFailed;

  int get expectedCount =>
      items.where((i) => i.status != TemplateCoverageStatus.extra).length;
  int get coveredCount =>
      items.where((i) => i.status == TemplateCoverageStatus.covered).length;
  int get missingRequiredCount => items
      .where((i) => i.status == TemplateCoverageStatus.missingRequired)
      .length;
  int get extraCount =>
      items.where((i) => i.status == TemplateCoverageStatus.extra).length;
}

/// Compares [rawContent] against [template]'s declared JSON Schema properties
/// or CSV columns (`F-UI-13 §3`: "şablon kapsama farkı").
TemplateCoverageDiff computeTemplateCoverage(
  NodeTemplate template,
  String rawContent,
) {
  final fmt = template.format.trim().toLowerCase();
  if (fmt == 'csv') {
    return _computeCsvCoverage(template, rawContent);
  }
  return _computeJsonCoverage(template, rawContent);
}

TemplateCoverageDiff _computeJsonCoverage(
  NodeTemplate template,
  String rawContent,
) {
  final schema = template.definition['schema'];
  final schemaMap = schema is Map ? schema : const <String, dynamic>{};

  // Support both root object schema (`properties`) and root array schema
  // (`items.properties`).
  Map targetSchema = schemaMap;
  if (schemaMap['properties'] is! Map && schemaMap['items'] is Map) {
    targetSchema = schemaMap['items'] as Map;
  }
  final props = targetSchema['properties'] is Map
      ? (targetSchema['properties'] as Map)
      : const <String, dynamic>{};
  final requiredSet = <String>{
    for (final r in (targetSchema['required'] as List?) ?? const []) '$r',
  };

  Object? decoded;
  try {
    decoded = jsonDecode(rawContent);
  } catch (_) {
    return TemplateCoverageDiff(
      templateName: template.name,
      templateVersion: template.version,
      format: 'json',
      items: const [],
      parseFailed: true,
    );
  }

  final presentKeys = <String>{};
  if (decoded is Map) {
    for (final e in decoded.entries) {
      if (e.value != null) presentKeys.add('${e.key}');
    }
  } else if (decoded is List) {
    for (final row in decoded) {
      if (row is Map) {
        for (final e in row.entries) {
          if (e.value != null) presentKeys.add('${e.key}');
        }
      }
    }
  }

  final items = <TemplateCoverageItem>[];
  final declared = <String>{};
  for (final entry in props.entries) {
    final name = '${entry.key}';
    declared.add(name);
    final req = requiredSet.contains(name);
    final typeHint =
        entry.value is Map ? '${(entry.value as Map)['type'] ?? ''}' : '';
    final present = presentKeys.contains(name);
    items.add(
      TemplateCoverageItem(
        name: name,
        required: req,
        typeHint: typeHint,
        status: present
            ? TemplateCoverageStatus.covered
            : (req
                ? TemplateCoverageStatus.missingRequired
                : TemplateCoverageStatus.missingOptional),
      ),
    );
  }
  for (final r in requiredSet) {
    if (declared.add(r)) {
      items.add(
        TemplateCoverageItem(
          name: r,
          required: true,
          status: presentKeys.contains(r)
              ? TemplateCoverageStatus.covered
              : TemplateCoverageStatus.missingRequired,
        ),
      );
    }
  }
  final extras = presentKeys.difference(declared).toList()..sort();
  for (final e in extras) {
    items.add(
      TemplateCoverageItem(
        name: e,
        status: TemplateCoverageStatus.extra,
      ),
    );
  }

  return TemplateCoverageDiff(
    templateName: template.name,
    templateVersion: template.version,
    format: 'json',
    items: items,
  );
}

TemplateCoverageDiff _computeCsvCoverage(
  NodeTemplate template,
  String rawContent,
) {
  final csvDef = template.definition['csv'] is Map
      ? template.definition['csv'] as Map
      : const <String, dynamic>{};
  final rawDelimiter = '${csvDef['delimiter'] ?? ','}';
  final delimiter = rawDelimiter.isEmpty ? ',' : rawDelimiter[0];
  final cols = (csvDef['columns'] as List?) ?? const [];

  final lines = rawContent
      .replaceAll('\r\n', '\n')
      .replaceAll('\r', '\n')
      .split('\n')
      .where((l) => l.trim().isNotEmpty)
      .toList();
  if (lines.isEmpty) {
    return TemplateCoverageDiff(
      templateName: template.name,
      templateVersion: template.version,
      format: 'csv',
      items: const [],
      parseFailed: true,
    );
  }
  final headerCols = lines.first
      .split(delimiter)
      .map((s) => s.trim().replaceAll(RegExp(r'^"|"$'), ''))
      .where((s) => s.isNotEmpty)
      .toSet();

  final items = <TemplateCoverageItem>[];
  final declared = <String>{};
  for (final c in cols) {
    if (c is! Map) continue;
    final name = '${c['name'] ?? ''}'.trim();
    if (name.isEmpty) continue;
    declared.add(name);
    final req = c['required'] == true;
    final typeHint = '${c['type'] ?? ''}';
    final present = headerCols.contains(name);
    items.add(
      TemplateCoverageItem(
        name: name,
        required: req,
        typeHint: typeHint,
        status: present
            ? TemplateCoverageStatus.covered
            : (req
                ? TemplateCoverageStatus.missingRequired
                : TemplateCoverageStatus.missingOptional),
      ),
    );
  }
  final extras = headerCols.difference(declared).toList()..sort();
  for (final e in extras) {
    items.add(
      TemplateCoverageItem(
        name: e,
        status: TemplateCoverageStatus.extra,
      ),
    );
  }
  return TemplateCoverageDiff(
    templateName: template.name,
    templateVersion: template.version,
    format: 'csv',
    items: items,
  );
}

// ── Paginated Large-Report Content Viewer Helper (F-UI-13 §6) ────────────────

/// One slice of a potentially large report body so rendering stays constant-time
/// regardless of payload size (`F-UI-13 §6`: "Büyük rapor ekranı yavaşlatır →
/// Sayfalı içerik görünümü").
class NodeContentPage {
  const NodeContentPage({
    required this.text,
    required this.page,
    required this.totalPages,
    required this.totalLines,
    required this.totalBytes,
  });

  final String text;
  final int page;
  final int totalPages;
  final int totalLines;
  final int totalBytes;

  bool get hasPrev => page > 1;
  bool get hasNext => page < totalPages;
}

/// Formats and slices [raw] into bounded pages of [pageSize] lines/rows.
/// For CSV, preserves the header line at the top of every page.
NodeContentPage paginateReportContent(
  String raw, {
  String format = '',
  int page = 1,
  int pageSize = 40,
}) {
  final safeSize = pageSize < 1 ? 40 : pageSize;
  final totalBytes = utf8.encode(raw).length;
  if (raw.isEmpty) {
    return const NodeContentPage(
      text: '',
      page: 1,
      totalPages: 1,
      totalLines: 0,
      totalBytes: 0,
    );
  }

  final fmt = format.trim().toLowerCase();
  if (fmt == 'csv') {
    final allLines =
        raw.replaceAll('\r\n', '\n').replaceAll('\r', '\n').split('\n');
    if (allLines.length <= 1) {
      return NodeContentPage(
        text: raw,
        page: 1,
        totalPages: 1,
        totalLines: allLines.length,
        totalBytes: totalBytes,
      );
    }
    final header = allLines.first;
    final dataRows = allLines.sublist(1);
    final totalPages =
        dataRows.isEmpty ? 1 : ((dataRows.length - 1) ~/ safeSize) + 1;
    final clampedPage = math.max(1, math.min(page, totalPages));
    final start = (clampedPage - 1) * safeSize;
    final end = math.min(start + safeSize, dataRows.length);
    final slice = <String>[header, ...dataRows.sublist(start, end)];
    return NodeContentPage(
      text: slice.join('\n'),
      page: clampedPage,
      totalPages: totalPages,
      totalLines: dataRows.length,
      totalBytes: totalBytes,
    );
  }

  var display = raw;
  if (fmt == 'json' ||
      raw.trimLeft().startsWith('{') ||
      raw.trimLeft().startsWith('[')) {
    try {
      display = const JsonEncoder.withIndent('  ').convert(jsonDecode(raw));
    } catch (_) {
      display = raw;
    }
  }
  final lines = display.replaceAll('\r\n', '\n').split('\n');
  final totalPages = lines.isEmpty ? 1 : ((lines.length - 1) ~/ safeSize) + 1;
  final clampedPage = math.max(1, math.min(page, totalPages));
  final start = (clampedPage - 1) * safeSize;
  final end = math.min(start + safeSize, lines.length);
  return NodeContentPage(
    text: lines.sublist(start, end).join('\n'),
    page: clampedPage,
    totalPages: totalPages,
    totalLines: lines.length,
    totalBytes: totalBytes,
  );
}
