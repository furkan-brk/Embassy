// Federation models of the node dashboard (F-UI-07..11): peers, the node
// directory, report templates, agreements and their signing challenges.
import 'dart:convert';

import 'package:agent_tale_core/embassy/embassy_canon.dart';
import 'package:crypto/crypto.dart';

import 'node_typed_data.dart';

String _s(Map j, String k) => j[k] is String ? j[k] as String : '';
int _i(Map j, String k) => (j[k] as num?)?.toInt() ?? 0;

/// `0x` + SHA-256 of the JCS form — the canon hash of terms and templates.
String embassyCanonHash(Object? value) =>
    '0x${sha256.convert(utf8.encode(embassyCanonicalize(value)))}';

String _hex0x(String h) {
  final x = h.trim().toLowerCase();
  return x.startsWith('0x') ? x : '0x$x';
}

bool sameHex(String a, String b) =>
    a.isNotEmpty && b.isNotEmpty && _hex0x(a) == _hex0x(b);

/// Peer trust states (embassyfed store.go).
enum PeerTrust { pending, trusted, revoked, rejected, unknown }

PeerTrust parsePeerTrust(Object? v) => switch (v) {
      'pending' => PeerTrust.pending,
      'trusted' => PeerTrust.trusted,
      'revoked' => PeerTrust.revoked,
      'rejected' => PeerTrust.rejected,
      _ => PeerTrust.unknown,
    };

class NodePeer {
  const NodePeer({
    required this.wallet,
    this.displayName = '',
    this.endpoint = '',
    this.trust = PeerTrust.unknown,
    this.direction = '',
    this.keyVersion = 0,
  });
  final String wallet;
  final String displayName;
  final String endpoint;
  final PeerTrust trust;

  /// `inbound` = they asked us (we confirm), `outbound` = we asked.
  final String direction;
  final int keyVersion;

  String get label => displayName.isNotEmpty ? displayName : wallet;
  bool get awaitingUs => trust == PeerTrust.pending && direction == 'inbound';

  factory NodePeer.fromJson(Map<String, dynamic> j) => NodePeer(
        wallet: _s(j, 'wallet').toLowerCase(),
        displayName: _s(j, 'display_name'),
        endpoint: _s(j, 'endpoint'),
        trust: parsePeerTrust(j['trust_state']),
        direction: _s(j, 'pair_direction'),
        keyVersion: _i(j, 'key_version'),
      );
}

/// One Registry node in `GET /directory`.
class NodeDirectoryEntry {
  const NodeDirectoryEntry({
    required this.node,
    this.displayName = '',
    this.blobEndpoint = '',
    this.encPubKey = '',
    this.frozen = false,
    this.self = false,
    this.paired = false,
    this.linkActive = false,
    this.compromised = false,
    this.trust,
    this.keyVersion = 0,
  });
  final String node;
  final String displayName;
  final String blobEndpoint;
  final String encPubKey;

  /// SHA-256 of the 32 public encryption-key bytes projected from the registry.
  String? get fingerprint {
    final hex = encPubKey.toLowerCase().replaceFirst(RegExp(r'^0x'), '');
    if (!RegExp(r'^[a-f0-9]{64}$').hasMatch(hex) || hex == '0' * 64) {
      return null;
    }
    return sha256.convert([
      for (var i = 0; i < 64; i += 2)
        int.parse(hex.substring(i, i + 2), radix: 16),
    ]).toString();
  }

  final bool frozen;
  final bool self;
  final bool paired;
  final bool linkActive;
  final bool compromised;
  final PeerTrust? trust;
  final int keyVersion;

  String get label => displayName.isNotEmpty ? displayName : node;

  factory NodeDirectoryEntry.fromJson(Map<String, dynamic> j) {
    final rec = j['node'] is Map ? j['node'] as Map : const {};
    return NodeDirectoryEntry(
      node: _s(rec, 'node').toLowerCase(),
      displayName: _s(rec, 'display_name'),
      blobEndpoint: _s(rec, 'blob_endpoint'),
      encPubKey: _s(rec, 'enc_pub_key'),
      frozen: rec['frozen'] == true,
      self: j['self'] == true,
      paired: j['paired'] == true,
      linkActive: j['link_active'] == true,
      compromised: j['compromised'] == true,
      trust: j['trust_state'] == null ? null : parsePeerTrust(j['trust_state']),
      keyVersion: _i(j, 'key_version'),
    );
  }
}

class NodeDirectory {
  const NodeDirectory({
    required this.nodes,
    this.stale = false,
    this.ageSeconds = 0,
  });
  final List<NodeDirectoryEntry> nodes;

  /// The Registry index lags; new links are refused while stale.
  final bool stale;
  final int ageSeconds;

  factory NodeDirectory.fromJson(Map<String, dynamic> j) => NodeDirectory(
        nodes: [
          for (final n in (j['nodes'] as List?) ?? const [])
            if (n is Map<String, dynamic>) NodeDirectoryEntry.fromJson(n),
        ],
        stale: j['stale'] == true,
        ageSeconds: _i(j, 'age_seconds'),
      );
}

/// What the node read from an example file: a proposal for the template form.
class NodeTemplateDraft {
  const NodeTemplateDraft({
    required this.templateId,
    required this.name,
    required this.sheet,
    required this.sheets,
    required this.headerRow,
    required this.headerChoices,
    required this.rows,
    required this.delimiter,
    required this.decimalSeparator,
    required this.columns,
    required this.notes,
  });
  final String templateId;
  final String name;

  /// Empty for a CSV file.
  final String sheet;
  final List<String> sheets;
  final int headerRow;

  /// Row number and its text, for the rows that could be the header.
  final List<(int, String)> headerChoices;
  final int rows;

  /// Empty for a comma.
  final String delimiter;

  /// Empty for a point.
  final String decimalSeparator;

  /// name, type, required, sample and notes of each column.
  final List<Map<String, dynamic>> columns;
  final List<String> notes;

  factory NodeTemplateDraft.fromJson(Map<String, dynamic> j) {
    List<Map<String, dynamic>> maps(Object? v) => [
          for (final m in v is List ? v : const [])
            if (m is Map) m.cast<String, dynamic>(),
        ];
    List<String> texts(Object? v) =>
        [for (final s in v is List ? v : const []) '$s'];
    return NodeTemplateDraft(
      templateId: '${j['templateId'] ?? ''}',
      name: '${j['name'] ?? ''}',
      sheet: '${j['sheet'] ?? ''}',
      sheets: texts(j['sheets']),
      headerRow: (j['headerRow'] as num?)?.toInt() ?? 0,
      headerChoices: [
        for (final h in maps(j['headerChoices']))
          ((h['row'] as num?)?.toInt() ?? 0, '${h['text'] ?? ''}'),
      ],
      rows: (j['rows'] as num?)?.toInt() ?? 0,
      delimiter: '${j['delimiter'] ?? ''}',
      decimalSeparator: '${j['decimalSeparator'] ?? ''}',
      columns: maps(j['columns']),
      notes: texts(j['notes']),
    );
  }
}

/// A report template with its hash (embassyfed templates.go).
class NodeTemplate {
  const NodeTemplate({
    required this.templateId,
    required this.version,
    required this.name,
    required this.format,
    required this.maxBytes,
    required this.templateHash,
    required this.definition,
    this.purpose = '',
    this.createdAt,
  });
  final String templateId;
  final int version;
  final String name;
  final String purpose;
  final String format;
  final int maxBytes;

  /// `0x`-prefixed.
  final String templateHash;

  /// Optional creation timestamp returned by the node (excluded from hash).
  final DateTime? createdAt;

  /// The hashed TemplateDef (the stored fields minus hash, time, row schema).
  final Map<String, dynamic> definition;

  /// The node's hash equals SHA-256(JCS(definition)) computed here.
  bool get hashVerified => sameHex(embassyCanonHash(definition), templateHash);

  static DateTime? _parseCreatedAt(Object? raw) {
    if (raw is num && raw > 0) {
      final ms = raw > 100000000000 ? raw.toInt() : raw.toInt() * 1000;
      return DateTime.fromMillisecondsSinceEpoch(ms, isUtc: true);
    }
    if (raw is String && raw.trim().isNotEmpty) {
      return DateTime.tryParse(raw.trim());
    }
    return null;
  }

  factory NodeTemplate.fromJson(Map<String, dynamic> j) {
    final def = Map<String, dynamic>.of(j)
      ..remove('templateHash')
      ..remove('createdAt')
      ..remove('created_at')
      ..remove('rowSchema');
    def.removeWhere((k, v) => v == null);
    if (def['purpose'] == '') def.remove('purpose');
    return NodeTemplate(
      templateId: _s(j, 'templateId'),
      version: _i(j, 'version'),
      name: _s(j, 'name'),
      purpose: _s(j, 'purpose'),
      format: _s(j, 'format'),
      maxBytes: _i(j, 'maxBytes'),
      templateHash: _hex0x(_s(j, 'templateHash')),
      definition: def,
      createdAt: _parseCreatedAt(j['createdAt'] ?? j['created_at']),
    );
  }
}

/// One field of a report, read from its template for display.
class NodeTemplateField {
  const NodeTemplateField({
    required this.name,
    required this.type,
    required this.required,
    this.itemType = '',
    this.description = '',
    this.depth = 0,
  });
  final String name;

  /// `string`, `date`, `integer`, `number`, `boolean`, `array`, `object`, or
  /// empty when the template does not say.
  final String type;

  /// Type of the entries of an `array`.
  final String itemType;
  final bool required;
  final String description;

  /// How many fields this one is nested in.
  final int depth;
}

/// The fields a report of [template] has, in template order; nested fields
/// follow their parent. Empty when the schema does not name any.
List<NodeTemplateField> nodeTemplateFields(NodeTemplate template) {
  if (template.format.toLowerCase() == 'csv') {
    final csv = template.definition['csv'];
    final columns = csv is Map ? csv['columns'] : null;
    return [
      if (columns is List)
        for (final c in columns)
          if (c is Map)
            NodeTemplateField(
              name: '${c['name'] ?? ''}',
              type: switch ('${c['type'] ?? ''}') {
                '' || 'string' => 'string',
                'int' => 'integer',
                'number' || 'decimal' => 'number',
                'bool' => 'boolean',
                final other => other,
              },
              required: c['required'] == true,
            ),
    ];
  }

  final root = template.definition['schema'];

  /// Follows local references (`#/$defs/row`).
  Map<dynamic, dynamic>? resolve(Object? raw) {
    Object? node = raw;
    for (var hops = 0; hops < 8 && node is Map; hops++) {
      final ref = node[r'$ref'];
      if (ref is! String) return node;
      if (!ref.startsWith('#/')) return null;
      node = root;
      for (final part in ref.substring(2).split('/')) {
        node = node is Map ? node[part] : null;
      }
    }
    return null;
  }

  String typeOf(Map<dynamic, dynamic>? schema) {
    if (schema == null) return '';
    final raw = schema['type'];
    final type = raw is List
        ? raw.where((t) => t != 'null').firstOrNull ?? ''
        : raw ?? (schema['properties'] is Map ? 'object' : '');
    return type == 'string' && schema['format'] == 'date' ? 'date' : '$type';
  }

  final out = <NodeTemplateField>[];
  void walk(Map<dynamic, dynamic>? schema, int depth) {
    // A schema may refer to itself.
    if (schema == null || depth > 5) return;
    if (typeOf(schema) == 'array') {
      return walk(resolve(schema['items']), depth);
    }
    final properties = schema['properties'];
    if (properties is! Map) return;
    final needed = schema['required'];
    for (final MapEntry(:key, :value) in properties.entries) {
      final field = resolve(value);
      final type = typeOf(field);
      out.add(
        NodeTemplateField(
          name: '$key',
          type: type,
          itemType: type == 'array' ? typeOf(resolve(field?['items'])) : '',
          required: needed is List && needed.contains(key),
          description: '${field?['description'] ?? field?['title'] ?? ''}',
          depth: depth,
        ),
      );
      walk(field, depth + 1);
    }
  }

  walk(resolve(root), 0);
  return out;
}

/// Agreement conditions (`Conditions`, JSON names as hashed).
class NodeConditions {
  const NodeConditions({
    this.noPii = true,
    this.localLlmOnly = true,
    this.humanApproval = true,
    this.cloudLlm = false,
    this.maxBytes = 65536,
    this.forbiddenFields = const [],
    this.minGroupSize = 0,
    this.requiredTools = const [],
  });
  final bool noPii;
  final bool localLlmOnly;
  final bool humanApproval;
  final bool cloudLlm;
  final int maxBytes;
  final List<String> forbiddenFields;
  final int minGroupSize;
  final List<String> requiredTools;

  Map<String, dynamic> toJson() => {
        'noPii': noPii,
        'localLlmOnly': localLlmOnly,
        'humanApproval': humanApproval,
        'maxBytes': maxBytes,
        'cloudLlm': cloudLlm,
        if (forbiddenFields.isNotEmpty) 'forbiddenFields': forbiddenFields,
        if (minGroupSize > 0) 'minGroupSize': minGroupSize,
        if (requiredTools.isNotEmpty) 'requiredTools': requiredTools,
      };

  factory NodeConditions.fromJson(Object? raw) {
    final j = raw is Map ? raw : const {};
    List<String> l(String k) =>
        [for (final x in (j[k] as List?) ?? const []) '$x'];
    return NodeConditions(
      noPii: j['noPii'] == true,
      localLlmOnly: j['localLlmOnly'] == true,
      humanApproval: j['humanApproval'] == true,
      cloudLlm: j['cloudLlm'] == true,
      maxBytes: (j['maxBytes'] as num?)?.toInt() ?? 0,
      forbiddenFields: l('forbiddenFields'),
      minGroupSize: (j['minGroupSize'] as num?)?.toInt() ?? 0,
      requiredTools: l('requiredTools'),
    );
  }

  NodeConditions copyWith({
    bool? noPii,
    bool? localLlmOnly,
    bool? humanApproval,
    bool? cloudLlm,
    int? maxBytes,
    List<String>? forbiddenFields,
    int? minGroupSize,
    List<String>? requiredTools,
  }) =>
      NodeConditions(
        noPii: noPii ?? this.noPii,
        localLlmOnly: localLlmOnly ?? this.localLlmOnly,
        humanApproval: humanApproval ?? this.humanApproval,
        cloudLlm: cloudLlm ?? this.cloudLlm,
        maxBytes: maxBytes ?? this.maxBytes,
        forbiddenFields: forbiddenFields ?? this.forbiddenFields,
        minGroupSize: minGroupSize ?? this.minGroupSize,
        requiredTools: requiredTools ?? this.requiredTools,
      );
}

/// Base URL of the Monad testnet block explorer for agreement tx links.
/// Configurable at build time via `--dart-define=MONAD_EXPLORER_URL=...`.
const kMonadExplorerBaseUrl = String.fromEnvironment(
  'MONAD_EXPLORER_URL',
  defaultValue: 'https://testnet.monadexplorer.com',
);

/// Builds a Monad explorer transaction URL for [txHash], or empty string if
/// [txHash] is blank.
String monadExplorerTxUrl(String txHash) {
  final clean = txHash.trim();
  if (clean.isEmpty) return '';
  final base = kMonadExplorerBaseUrl.endsWith('/')
      ? kMonadExplorerBaseUrl.substring(0, kMonadExplorerBaseUrl.length - 1)
      : kMonadExplorerBaseUrl;
  return '$base/tx/${Uri.encodeComponent(clean)}';
}

/// Formats [d] as `YYYY-MM-DD` (local calendar date), or `—` when null.
String formatNodeIsoDate(DateTime? d) {
  if (d == null) return '—';
  final local = d.toLocal();
  final y = local.year.toString().padLeft(4, '0');
  final m = local.month.toString().padLeft(2, '0');
  final day = local.day.toString().padLeft(2, '0');
  return '$y-$m-$day';
}

/// The calendar day an agreement's `validUntil` names. The end is stored as
/// 23:59:59 UTC of the chosen day, so the day is read in UTC; the viewer's
/// clock would show the next one east of Greenwich.
DateTime? nodeValidUntilDay(DateTime? validUntil) {
  if (validUntil == null) return null;
  final utc = validUntil.toUtc();
  return DateTime(utc.year, utc.month, utc.day);
}

/// Agreement states (embassyports AgreementStatus).
const kAgreementStatuses = [
  'proposed',
  'active',
  'fulfilled',
  'rejected',
  'cancelled',
  'expired',
];

DateTime? _ms(int v) {
  if (v <= 0) return null;
  final ms = v < 100000000000 ? v * 1000 : v;
  return DateTime.fromMillisecondsSinceEpoch(ms);
}

/// `AgreementView`.
class NodeAgreement {
  const NodeAgreement({
    required this.id,
    required this.localRole,
    required this.status,
    this.counterparty = '',
    this.counterpartyName = '',
    this.requester = '',
    this.requesterName = '',
    this.provider = '',
    this.providerName = '',
    this.templateHash = '',
    this.templateName = '',
    this.templateVersion = 0,
    this.templateFormat = '',
    this.termsHash = '',
    this.terms,
    this.validFrom,
    this.validUntil,
    this.proposedAt,
    this.maxRuns = 0,
    this.runsApproved = 0,
    this.runsConfirmed = 0,
    this.chainStatus = '',
    this.suspended = false,
    this.feasibility = const [],
    this.conditions = const NodeConditions(),
    this.schedule = '',
    this.proposeTx = '',
    this.decisionTx = '',
    this.cancelTx = '',
    this.termsMismatch = '',
    this.changeRequest,
    this.cancelRequestedBy = const [],
    this.cancelWindowEndsAt,
    this.loreEnabled = false,
    this.template,
  });
  final String id;

  /// `requester` | `provider` — this node's side.
  final String localRole;
  final String status;
  final String counterparty;
  final String counterpartyName;
  final String requester;
  final String requesterName;
  final String provider;
  final String providerName;
  final String templateHash;
  final String templateName;
  final int templateVersion;
  final String templateFormat;
  final String termsHash;
  final Object? terms;
  final DateTime? validFrom;
  final DateTime? validUntil;
  final DateTime? proposedAt;
  final int maxRuns;
  final int runsApproved;
  final int runsConfirmed;
  final String chainStatus;
  final bool suspended;
  final List<String> feasibility;
  final NodeConditions conditions;
  final String schedule;
  final String proposeTx;
  final String decisionTx;
  final String cancelTx;
  final String termsMismatch;
  final Map<String, dynamic>? changeRequest;
  final List<String> cancelRequestedBy;
  final DateTime? cancelWindowEndsAt;
  final bool loreEnabled;

  /// The template version agreed on. Only a single agreement carries it;
  /// null in lists, in decision answers and from older nodes.
  final NodeTemplate? template;

  bool get isProvider => localRole == 'provider';
  bool get isRequester => localRole == 'requester';

  /// Decision states the chain must be in for each action (agreements.go).
  bool get chainProposed =>
      (chainStatus.isEmpty ? status : chainStatus) == 'proposed';
  bool get chainActive =>
      (chainStatus.isEmpty ? status : chainStatus) == 'active';

  /// Canonical UI lifecycle status: treats exhausted run limits on active
  /// agreements as `fulfilled` (Fig 20 lifecycle).
  String get effectiveStatus {
    final raw = chainStatus.isNotEmpty ? chainStatus : status;
    if (raw == 'fulfilled') return 'fulfilled';
    if (raw == 'active' && maxRuns > 0 && runsConfirmed >= maxRuns) {
      return 'fulfilled';
    }
    return raw;
  }

  bool get isFulfilled => effectiveStatus == 'fulfilled';

  /// True when either the node flagged a `TERMS_MISMATCH` or local JCS hash
  /// recomputation disagreed with `termsHash`. Disables all incoming decisions.
  bool get hasTermsMismatch =>
      termsMismatch.isNotEmpty || (terms != null && !termsVerified);

  /// The node refuses to accept a suspended agreement; rejecting stays open.
  bool get canAccept =>
      isProvider && chainProposed && !suspended && !hasTermsMismatch;
  bool get canReject => isProvider && chainProposed && !hasTermsMismatch;
  bool get canChangeRequest => isProvider && chainProposed && !hasTermsMismatch;
  bool get canWithdraw => isRequester && chainProposed;
  bool get canRequestCancel => chainActive && !isFulfilled;

  /// SHA-256(JCS(terms)) computed here equals the agreed terms hash.
  bool get termsVerified =>
      terms != null && sameHex(embassyCanonHash(terms), termsHash);

  factory NodeAgreement.fromJson(Map<String, dynamic> j) => NodeAgreement(
        id: _s(j, 'agreement_id'),
        localRole: _s(j, 'local_role'),
        status: _s(j, 'status').toLowerCase(),
        counterparty: _s(j, 'counterparty_wallet').toLowerCase(),
        counterpartyName: _s(j, 'counterparty_name'),
        requester: _s(j, 'requester_wallet').toLowerCase(),
        requesterName: _s(j, 'requester_name'),
        provider: _s(j, 'provider_wallet').toLowerCase(),
        providerName: _s(j, 'provider_name'),
        templateHash: _s(j, 'template_hash'),
        templateName: _s(j, 'template_name'),
        templateVersion: _i(j, 'template_version'),
        templateFormat: _s(j, 'template_format'),
        termsHash: _s(j, 'terms_hash'),
        terms: j['terms'],
        validFrom: _ms(_i(j, 'valid_from')),
        validUntil: _ms(_i(j, 'valid_until')),
        proposedAt: _ms(
          _i(j, 'proposed_at') > 0 ? _i(j, 'proposed_at') : _i(j, 'created_at'),
        ),
        maxRuns: _i(j, 'max_runs'),
        runsApproved: _i(j, 'runs_approved'),
        runsConfirmed: _i(j, 'runs_confirmed'),
        chainStatus: _s(j, 'chain_status').toLowerCase(),
        suspended: j['suspended'] == true,
        feasibility: [
          for (final f in (j['feasibility'] as List?) ?? const []) '$f',
        ],
        conditions: NodeConditions.fromJson(j['conditions']),
        schedule: _s(j, 'schedule'),
        proposeTx: _s(j, 'propose_tx'),
        decisionTx: _s(j, 'decision_tx'),
        cancelTx: _s(j, 'cancel_tx'),
        termsMismatch: _s(j, 'terms_mismatch'),
        changeRequest: j['change_request'] is Map<String, dynamic>
            ? j['change_request'] as Map<String, dynamic>
            : null,
        cancelRequestedBy: [
          for (final w in (j['cancel_requested_by'] as List?) ?? const []) '$w',
        ],
        cancelWindowEndsAt: _ms(_i(j, 'cancel_window_ends_at')),
        loreEnabled: j['lore_enabled'] == true,
        template: j['template'] is Map<String, dynamic>
            ? NodeTemplate.fromJson(j['template'] as Map<String, dynamic>)
            : null,
      );
}

/// What the requester Officer fills in (`DraftRequest`).
class NodeDraftRequest {
  const NodeDraftRequest({
    required this.provider,
    required this.templateHash,
    required this.validUntil,
    required this.maxRuns,
    required this.schedule,
    required this.conditions,
    this.agreementId = '',
    this.deadline = 0,
  });
  final String provider;
  final String templateHash;

  /// Unix seconds.
  final int validUntil;
  final int maxRuns;
  final String schedule;
  final NodeConditions conditions;
  final String agreementId;
  final int deadline;

  Map<String, dynamic> toJson() => {
        if (agreementId.isNotEmpty) 'agreement_id': agreementId,
        'provider': provider,
        'template_hash': templateHash,
        'valid_from': 0,
        'valid_until': validUntil,
        'max_runs': maxRuns,
        'schedule': schedule,
        'conditions': conditions.toJson(),
        if (deadline > 0) 'deadline': deadline,
      };
}

/// `POST /agreements/drafts` answer.
class NodeDraft {
  const NodeDraft({
    required this.agreementId,
    required this.terms,
    required this.termsHash,
    required this.deadline,
    required this.digest,
    this.typedData,
  });
  final String agreementId;
  final Map<String, dynamic> terms;
  final String termsHash;
  final int deadline;
  final String digest;
  final NodeTypedData? typedData;

  factory NodeDraft.fromJson(Map<String, dynamic> j) => NodeDraft(
        agreementId: _s(j, 'agreement_id'),
        terms: j['terms'] is Map<String, dynamic>
            ? j['terms'] as Map<String, dynamic>
            : const {},
        termsHash: _s(j, 'terms_hash'),
        deadline: _i(j, 'deadline'),
        digest: _s(j, 'digest'),
        typedData: NodeTypedData.fromJson(j['typed_data']),
      );
}

/// The review checks before the Officer signs a proposal (F-UI-10 step 3).
class DraftCheck {
  const DraftCheck(this.key, this.ok);

  /// terms_hash · signed_terms · template · provider · max_runs · valid_until
  /// · digest.
  final String key;
  final bool ok;
}

/// Everything the dashboard can verify about a draft without trusting the
/// node: the terms hash is the hash of the terms shown, and the message to
/// sign names exactly these terms, this provider, template and limits.
List<DraftCheck> checkDraft(NodeDraft d, NodeDraftRequest req) {
  final m = d.typedData?.message ?? const {};
  String v(String k) => '${m[k] ?? ''}';
  return [
    DraftCheck('terms_hash', sameHex(embassyCanonHash(d.terms), d.termsHash)),
    DraftCheck('signed_terms', sameHex(v('termsHash'), d.termsHash)),
    DraftCheck(
      'template',
      sameHex(v('templateHash'), req.templateHash) &&
          sameHex('${d.terms['templateHash'] ?? ''}', req.templateHash),
    ),
    DraftCheck(
      'provider',
      v('provider').toLowerCase() == req.provider.toLowerCase(),
    ),
    DraftCheck('max_runs', v('maxRuns') == '${req.maxRuns}'),
    DraftCheck('valid_until', v('validUntil') == '${req.validUntil}'),
    DraftCheck(
      'digest',
      d.typedData != null &&
          d.typedData!.digestMatches &&
          sameHex(d.typedData!.serverDigest, d.digest),
    ),
  ];
}

/// The node's decision challenge (`status: signature_required`).
class NodeDecisionChallenge {
  const NodeDecisionChallenge({
    required this.deadline,
    required this.digest,
    this.typedData,
  });
  final int deadline;
  final String digest;
  final NodeTypedData? typedData;

  static NodeDecisionChallenge? fromJson(Map<String, dynamic> j) {
    if (j['status'] != 'signature_required') return null;
    return NodeDecisionChallenge(
      deadline: _i(j, 'deadline'),
      digest: _s(j, 'digest'),
      typedData: NodeTypedData.fromJson(j['typed_data']),
    );
  }
}
