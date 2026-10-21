// Pure-Dart parsers for MCP Base Case Runs (cross-project comparisons) —
// services/mcpbase-service/mcpbase/{service,case1_executor,case2_executor}.go.
// Kept free of Flutter imports so unit tests run without a widget harness.
//
// A Case Run spans 2-5 registered bases and is computed asynchronously by the
// backend: POST /case-runs returns a `pending` row, and the client polls
// GET /case-runs/:id until `success`/`failed`.
//
// Two shapes hide inside the `output_json` STRING field, keyed by `case_no`:
//   Case 1 → {"Case":1,"result":{common,compatible,incompatible,different}}
//   Case 2 → {"Case":2,"merged_endpoints":[…],"mcp_opportunities":[…]}
// On a failed run the executor writes the raw error text there instead of
// JSON (case1_executor.go), so every parser below has to tolerate garbage.

import 'dart:convert';

enum CaseRunStatus { pending, running, success, failed }

CaseRunStatus caseRunStatusFrom(String? raw) => switch (raw?.toLowerCase()) {
      'success' => CaseRunStatus.success,
      'failed' => CaseRunStatus.failed,
      'running' => CaseRunStatus.running,
      _ => CaseRunStatus.pending,
    };

/// Credit cost per case, mirroring mcpbase's `caseRegistry`. Shown before the
/// run so the operator knows what the button spends.
int caseRunCredits(int caseNo) => caseNo == 2 ? 5 : 3;

/// Backend limits: `RunCase` rejects fewer than 2 or more than
/// `maxBasesPerRun` distinct bases.
const int caseRunMinBases = 2;
const int caseRunMaxBases = 5;

// ---------------------------------------------------------------------------
// Case 1 — feature comparison buckets.
// ---------------------------------------------------------------------------

/// One compared feature with its per-project values. [bridge] is only set in
/// the `compatible` bucket and [reason] only in `incompatible`.
class CaseFeatureRow {
  final String feature;

  /// Project name → that project's value for this feature. Insertion-ordered
  /// so the rendered rows keep the model's order.
  final Map<String, String> values;
  final String bridge;
  final String reason;

  const CaseFeatureRow({
    required this.feature,
    this.values = const {},
    this.bridge = '',
    this.reason = '',
  });

  /// Returns null when the row carries no feature name — a malformed entry
  /// never breaks the surrounding list render.
  static CaseFeatureRow? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final feature = (json['feature'] as String?)?.trim();
    if (feature == null || feature.isEmpty) return null;
    return CaseFeatureRow(
      feature: feature,
      values: _stringMap(json['values']),
      bridge: (json['bridge'] as String?)?.trim() ?? '',
      reason: (json['reason'] as String?)?.trim() ?? '',
    );
  }
}

/// A feature only one project owns (`different` bucket).
class CaseOwnedFeature {
  final String feature;
  final String owner;
  final String value;

  const CaseOwnedFeature({
    required this.feature,
    this.owner = '',
    this.value = '',
  });

  static CaseOwnedFeature? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final feature = (json['feature'] as String?)?.trim();
    if (feature == null || feature.isEmpty) return null;
    return CaseOwnedFeature(
      feature: feature,
      owner: (json['owner'] as String?)?.trim() ?? '',
      value: (json['value'] as String?)?.trim() ?? '',
    );
  }
}

class CaseOneResult {
  final List<CaseFeatureRow> common;
  final List<CaseFeatureRow> compatible;
  final List<CaseFeatureRow> incompatible;
  final List<CaseOwnedFeature> different;

  const CaseOneResult({
    this.common = const [],
    this.compatible = const [],
    this.incompatible = const [],
    this.different = const [],
  });

  bool get isEmpty =>
      common.isEmpty &&
      compatible.isEmpty &&
      incompatible.isEmpty &&
      different.isEmpty;

  int get totalFeatures =>
      common.length +
      compatible.length +
      incompatible.length +
      different.length;

  /// Every project name mentioned anywhere in the result, in first-seen order.
  /// Used to label the per-project value rows consistently.
  List<String> get projects {
    final seen = <String>{};
    for (final row in [...common, ...compatible, ...incompatible]) {
      seen.addAll(row.values.keys);
    }
    for (final row in different) {
      if (row.owner.isNotEmpty) seen.add(row.owner);
    }
    return seen.toList(growable: false);
  }

  /// Parses the `result` object of a Case-1 payload. Returns null when the
  /// payload has no usable `result` map at all.
  static CaseOneResult? fromJson(Map<String, dynamic>? json) {
    final result = json?['result'];
    if (result is! Map<String, dynamic>) return null;
    return CaseOneResult(
      common: _featureRows(result['common']),
      compatible: _featureRows(result['compatible']),
      incompatible: _featureRows(result['incompatible']),
      different: [
        for (final raw in _list(result['different']))
          if (raw is Map<String, dynamic> &&
              CaseOwnedFeature.fromJson(raw) != null)
            CaseOwnedFeature.fromJson(raw)!,
      ],
    );
  }

  static List<CaseFeatureRow> _featureRows(dynamic raw) => [
        for (final item in _list(raw))
          if (item is Map<String, dynamic> &&
              CaseFeatureRow.fromJson(item) != null)
            CaseFeatureRow.fromJson(item)!,
      ];
}

// ---------------------------------------------------------------------------
// Case 2 — merged endpoint surface + suggested MCP toolsets.
// ---------------------------------------------------------------------------

class CaseMergedEndpoint {
  final String method;
  final String path;
  final String auth;

  /// Project names this endpoint was merged from.
  final List<String> sources;

  const CaseMergedEndpoint({
    required this.path,
    this.method = '',
    this.auth = '',
    this.sources = const [],
  });

  /// Returns null without a path — method alone identifies nothing.
  static CaseMergedEndpoint? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final path = (json['path'] as String?)?.trim();
    if (path == null || path.isEmpty) return null;
    return CaseMergedEndpoint(
      path: path,
      method: ((json['method'] as String?) ?? '').trim().toUpperCase(),
      auth: (json['auth'] as String?)?.trim() ?? '',
      sources: _stringList(json['sources']),
    );
  }
}

class CaseMcpOpportunity {
  final String name;
  final String description;

  /// Endpoints/features this proposed toolset would cover.
  final List<String> covers;
  final int estTools;

  const CaseMcpOpportunity({
    required this.name,
    this.description = '',
    this.covers = const [],
    this.estTools = 0,
  });

  static CaseMcpOpportunity? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final name = (json['name'] as String?)?.trim();
    if (name == null || name.isEmpty) return null;
    return CaseMcpOpportunity(
      name: name,
      description: (json['description'] as String?)?.trim() ?? '',
      covers: _stringList(json['covers']),
      estTools: (json['est_tools'] as num?)?.toInt() ?? 0,
    );
  }
}

class CaseTwoResult {
  final List<CaseMergedEndpoint> mergedEndpoints;
  final List<CaseMcpOpportunity> mcpOpportunities;

  const CaseTwoResult({
    this.mergedEndpoints = const [],
    this.mcpOpportunities = const [],
  });

  bool get isEmpty => mergedEndpoints.isEmpty && mcpOpportunities.isEmpty;

  /// Case 2 keeps both lists at the payload's top level (no `result` wrapper).
  /// Returns null when neither key is present at all.
  static CaseTwoResult? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    if (!json.containsKey('merged_endpoints') &&
        !json.containsKey('mcp_opportunities')) {
      return null;
    }
    return CaseTwoResult(
      mergedEndpoints: [
        for (final raw in _list(json['merged_endpoints']))
          if (raw is Map<String, dynamic> &&
              CaseMergedEndpoint.fromJson(raw) != null)
            CaseMergedEndpoint.fromJson(raw)!,
      ],
      mcpOpportunities: [
        for (final raw in _list(json['mcp_opportunities']))
          if (raw is Map<String, dynamic> &&
              CaseMcpOpportunity.fromJson(raw) != null)
            CaseMcpOpportunity.fromJson(raw)!,
      ],
    );
  }
}

// ---------------------------------------------------------------------------
// The run row itself.
// ---------------------------------------------------------------------------

class CaseRunModel {
  final int id;
  final String ownerWallet;

  /// Persisted server-side as a JSON array in a TEXT column, so the wire value
  /// is a STRING like "[3,7]" — [fromJson] decodes either that or a real array.
  final List<int> baseIds;
  final int caseNo;
  final CaseRunStatus status;
  final String inputJson;
  final String outputJson;
  final int creditsSpent;
  final String attestHash;
  final String attestTx;
  final DateTime? attestedAt;
  final DateTime? createdAt;

  const CaseRunModel({
    required this.id,
    required this.caseNo,
    this.ownerWallet = '',
    this.baseIds = const [],
    this.status = CaseRunStatus.pending,
    this.inputJson = '',
    this.outputJson = '',
    this.creditsSpent = 0,
    this.attestHash = '',
    this.attestTx = '',
    this.attestedAt,
    this.createdAt,
  });

  bool get isRunning =>
      status == CaseRunStatus.pending || status == CaseRunStatus.running;
  bool get isSuccess => status == CaseRunStatus.success;
  bool get isFailed => status == CaseRunStatus.failed;
  bool get isAttested => attestTx.isNotEmpty || attestHash.isNotEmpty;

  /// A failed run stores the executor's raw error text in `output_json`, so
  /// surface it as a message rather than trying to parse it as a result.
  String get failureMessage => isFailed ? outputJson.trim() : '';

  /// Decoded `output_json`, or null when it is empty / not a JSON object
  /// (the failed-run case above).
  Map<String, dynamic>? get output {
    if (outputJson.trim().isEmpty) return null;
    try {
      final decoded = jsonDecode(outputJson);
      return decoded is Map<String, dynamic> ? decoded : null;
    } catch (_) {
      return null;
    }
  }

  /// Typed Case-1 result, or null when this run is not a parseable Case 1.
  CaseOneResult? get caseOneResult =>
      caseNo == 1 ? CaseOneResult.fromJson(output) : null;

  /// Typed Case-2 result, or null when this run is not a parseable Case 2.
  CaseTwoResult? get caseTwoResult =>
      caseNo == 2 ? CaseTwoResult.fromJson(output) : null;

  /// True when the run finished successfully but nothing could be read out of
  /// `output_json` — an empty-state the screen must show instead of a blank
  /// result panel.
  bool get hasUnreadableOutput {
    if (!isSuccess) return false;
    return switch (caseNo) {
      1 => caseOneResult?.isEmpty ?? true,
      2 => caseTwoResult?.isEmpty ?? true,
      _ => true,
    };
  }

  /// Tolerant parser — returns null without a usable id so a malformed row
  /// never breaks a list render.
  static CaseRunModel? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final id = (json['id'] as num?)?.toInt();
    if (id == null || id <= 0) return null;
    return CaseRunModel(
      id: id,
      caseNo: (json['case_no'] as num?)?.toInt() ?? 0,
      ownerWallet: (json['owner_wallet'] as String?)?.trim() ?? '',
      baseIds: _baseIds(json['base_ids']),
      status: caseRunStatusFrom(json['status'] as String?),
      inputJson: (json['input_json'] as String?) ?? '',
      outputJson: (json['output_json'] as String?) ?? '',
      creditsSpent: (json['credits_spent'] as num?)?.toInt() ?? 0,
      attestHash: (json['attest_hash'] as String?)?.trim() ?? '',
      attestTx: (json['attest_tx'] as String?)?.trim() ?? '',
      attestedAt: _date(json['attested_at']),
      createdAt: _date(json['created_at']),
    );
  }

  /// Parses {runs: [...]} from GET /case-runs, skipping malformed rows.
  static List<CaseRunModel> listFromJson(Map<String, dynamic>? json) => [
        for (final raw in _list(json?['runs']))
          if (raw is Map<String, dynamic> && fromJson(raw) != null)
            fromJson(raw)!,
      ];

  static List<int> _baseIds(dynamic raw) {
    if (raw is List) return _ints(raw);
    if (raw is String && raw.trim().isNotEmpty) {
      try {
        final decoded = jsonDecode(raw);
        if (decoded is List) return _ints(decoded);
      } catch (_) {
        // Not JSON — treat as no ids rather than failing the whole row.
      }
    }
    return const [];
  }

  static List<int> _ints(List<dynamic> raw) => [
        for (final item in raw)
          if (item is num) item.toInt(),
      ];

  static DateTime? _date(dynamic raw) =>
      raw is String && raw.isNotEmpty ? DateTime.tryParse(raw) : null;
}

// ---------------------------------------------------------------------------
// Shared tolerant primitives.
// ---------------------------------------------------------------------------

List<dynamic> _list(dynamic raw) =>
    raw is List<dynamic> ? raw : const <dynamic>[];

List<String> _stringList(dynamic raw) => [
      for (final item in _list(raw))
        if (item is String && item.trim().isNotEmpty) item.trim(),
    ];

/// Values are documented as strings but an LLM-produced payload may hand back
/// a number or bool — stringify instead of dropping the entry.
Map<String, String> _stringMap(dynamic raw) {
  if (raw is! Map) return const {};
  final out = <String, String>{};
  raw.forEach((key, value) {
    if (key is! String || key.trim().isEmpty || value == null) return;
    out[key.trim()] = value is String ? value : value.toString();
  });
  return out;
}
