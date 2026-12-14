// lib/model/embassy_models.dart — wire models for the Embassy federation API
// (docs/mimari/genel/EMBASSY_API.md: node #20, jobs #17/#18, links/policies/audit
// #18). Every `fromJson` tolerates missing or mistyped fields so a backend that
// is a version ahead or behind never crashes the screen.

/// Outcome of one embassy call. [data] is set on a 2xx; [code]/[error] carry
/// the backend's `{"error", "code"}` envelope on failure.
class EmbassyResult<T> {
  final T? data;
  final int statusCode;

  /// Machine-readable error code (`insufficient_gas`, `scope_mismatch`, …).
  /// Jobs/policies errors have no code — only [error] text.
  final String? code;
  final String? error;
  final String? txHash;

  const EmbassyResult({
    this.data,
    required this.statusCode,
    this.code,
    this.error,
    this.txHash,
  });

  /// Transport failure (timeout, DNS, CORS): no HTTP status at all.
  const EmbassyResult.transport()
      : data = null,
        statusCode = 0,
        code = null,
        error = null,
        txHash = null;

  bool get ok => statusCode >= 200 && statusCode < 300;

  /// 202 — sent, outcome not seen yet (node writes, link writes, decisions).
  bool get accepted => statusCode == 202;
  bool get forbidden => statusCode == 403;
  bool get notFound => statusCode == 404;
}

String _s(Object? v) => v is String ? v : (v == null ? '' : '$v');
int _i(Object? v) =>
    v is int ? v : (v is num ? v.toInt() : int.tryParse('$v') ?? 0);
bool _b(Object? v) => v is bool ? v : v == 'true';
DateTime? _t(Object? v) => v is String ? DateTime.tryParse(v) : null;
Map<String, dynamic> _m(Object? v) =>
    v is Map ? v.map((k, val) => MapEntry('$k', val)) : const {};

/// `null` when the field is absent/null — the backend uses null for "this node
/// does not know the list behind that hash", which differs from `[]`.
List<String>? _sl(Object? v) =>
    v is List ? v.map((e) => '$e').toList(growable: false) : null;

// ── Jobs ────────────────────────────────────────────────────────────────────

class EmbassyJobResult {
  final bool ok;
  final Object? output;
  final String error;
  const EmbassyJobResult({this.ok = false, this.output, this.error = ''});

  factory EmbassyJobResult.fromJson(Map<String, dynamic> j) => EmbassyJobResult(
        ok: _b(j['ok']),
        output: j['output'],
        error: _s(j['error']),
      );
}

/// The decrypted inbound call (operator, `waiting_approval` rows only).
class EmbassyJobCall {
  final String tool;
  final Map<String, dynamic> args;
  const EmbassyJobCall({this.tool = '', this.args = const {}});

  factory EmbassyJobCall.fromJson(Map<String, dynamic> j) =>
      EmbassyJobCall(tool: _s(j['tool']), args: _m(j['args']));
}

class EmbassyJob {
  static const terminalStates = {
    'completed',
    'rejected',
    'cancelled',
    'expired',
    'failed',
  };

  /// States the backend's cancel accepts (`submitted|creating|open`) — the
  /// job is not on chain yet or still Open there.
  static const cancellableStates = {'submitted', 'creating', 'open'};

  final int id;
  final String direction;
  final String jobId;
  final String peer;

  /// The peer's registry displayName ("" = unknown / not resolved in time).
  final String peerName;
  final String state;
  final String chainState;
  final String tool;
  final int linkVersion;
  final int reasonCode;
  final int payloadSize;
  final int resultSize;
  final bool resultOk;
  final String createTxHash;
  final String error;
  final String decidedBy;
  final DateTime? createdAt;
  final DateTime? updatedAt;
  final DateTime? terminalAt;
  final DateTime? shreddedAt;
  final EmbassyJobResult? result;
  final EmbassyJobCall? call;

  const EmbassyJob({
    required this.id,
    this.direction = 'out',
    this.jobId = '',
    this.peer = '',
    this.peerName = '',
    this.state = '',
    this.chainState = '',
    this.tool = '',
    this.linkVersion = 0,
    this.reasonCode = 0,
    this.payloadSize = 0,
    this.resultSize = 0,
    this.resultOk = false,
    this.createTxHash = '',
    this.error = '',
    this.decidedBy = '',
    this.createdAt,
    this.updatedAt,
    this.terminalAt,
    this.shreddedAt,
    this.result,
    this.call,
  });

  factory EmbassyJob.fromJson(Map<String, dynamic> j) {
    final result = j['result'];
    final call = j['call'];
    return EmbassyJob(
      id: _i(j['id']),
      direction: _s(j['direction']).isEmpty ? 'out' : _s(j['direction']),
      jobId: _s(j['job_id']),
      peer: _s(j['peer']),
      peerName: _s(j['peer_name']),
      state: _s(j['state']),
      chainState: _s(j['chain_state']),
      tool: _s(j['tool']),
      linkVersion: _i(j['link_version']),
      reasonCode: _i(j['reason_code']),
      payloadSize: _i(j['payload_size']),
      resultSize: _i(j['result_size']),
      resultOk: _b(j['result_ok']),
      createTxHash: _s(j['create_tx_hash']),
      error: _s(j['error']),
      decidedBy: _s(j['decided_by']),
      createdAt: _t(j['created_at']),
      updatedAt: _t(j['updated_at']),
      terminalAt: _t(j['terminal_at']),
      shreddedAt: _t(j['shredded_at']),
      result: result is Map ? EmbassyJobResult.fromJson(_m(result)) : null,
      call: call is Map ? EmbassyJobCall.fromJson(_m(call)) : null,
    );
  }

  bool get isTerminal => terminalStates.contains(state);
  bool get canCancel => direction == 'out' && cancellableStates.contains(state);
  bool get isWaitingApproval => state == 'waiting_approval';
}

// ── Links ───────────────────────────────────────────────────────────────────

class EmbassyLink {
  final int id;
  final String from;
  final String to;

  /// `out` = self → peer (we call the peer's tools); `in` = peer → self.
  final String direction;
  final String peer;

  /// The peer's registry displayName ("" = unknown / not resolved in time).
  final String peerName;
  final String state; // none | active | revoked
  final String pending; // none | proposed | countered
  final String offeredBy;
  final int version;
  final String pendingScopeHash;
  final String agreedScopeHash;
  final String grantScopeHash;
  final List<String>? pendingTools;
  final List<String>? agreedTools;
  final List<String>? grantTools;
  final List<String>? effectiveTools;
  final DateTime? updatedAt;

  const EmbassyLink({
    this.id = 0,
    this.from = '',
    this.to = '',
    this.direction = 'out',
    this.peer = '',
    this.peerName = '',
    this.state = 'none',
    this.pending = 'none',
    this.offeredBy = '',
    this.version = 0,
    this.pendingScopeHash = '',
    this.agreedScopeHash = '',
    this.grantScopeHash = '',
    this.pendingTools,
    this.agreedTools,
    this.grantTools,
    this.effectiveTools,
    this.updatedAt,
  });

  factory EmbassyLink.fromJson(Map<String, dynamic> j) => EmbassyLink(
        id: _i(j['id']),
        from: _s(j['from']),
        to: _s(j['to']),
        direction: _s(j['direction']) == 'in' ? 'in' : 'out',
        peer: _s(j['peer']),
        peerName: _s(j['peer_name']),
        state: _s(j['state']).isEmpty ? 'none' : _s(j['state']),
        pending: _s(j['pending']).isEmpty ? 'none' : _s(j['pending']),
        offeredBy: _s(j['offered_by']),
        version: _i(j['version']),
        pendingScopeHash: _s(j['pending_scope_hash']),
        agreedScopeHash: _s(j['agreed_scope_hash']),
        grantScopeHash: _s(j['grant_scope_hash']),
        pendingTools: _sl(j['pending_tools']),
        agreedTools: _sl(j['agreed_tools']),
        grantTools: _sl(j['grant_tools']),
        effectiveTools: _sl(j['effective_tools']),
        updatedAt: _t(j['updated_at']),
      );

  bool get isOut => direction == 'out';
  bool get isActive => state == 'active';
  bool get hasPending => pending != 'none';
}

class EmbassyLinks {
  final String self;
  final List<EmbassyLink> links;
  const EmbassyLinks({this.self = '', this.links = const []});

  factory EmbassyLinks.fromJson(Map<String, dynamic> j) => EmbassyLinks(
        self: _s(j['self']),
        links: ((j['links'] as List?) ?? const [])
            .whereType<Map>()
            .map((e) => EmbassyLink.fromJson(_m(e)))
            .toList(growable: false),
      );
}

class EmbassyLinkOpResult {
  final String op;
  final String peer;
  final String txHash;
  final bool pending;
  const EmbassyLinkOpResult({
    this.op = '',
    this.peer = '',
    this.txHash = '',
    this.pending = false,
  });

  factory EmbassyLinkOpResult.fromJson(Map<String, dynamic> j) =>
      EmbassyLinkOpResult(
        op: _s(j['op']),
        peer: _s(j['peer']),
        txHash: _s(j['tx_hash']),
        pending: _b(j['pending']),
      );
}

// ── Policies / audit ────────────────────────────────────────────────────────

class EmbassyPolicy {
  static const modes = ['auto', 'approve', 'deny'];

  final int id;
  final String peer;
  final String tool;
  final String mode;
  final String updatedBy;
  final DateTime? updatedAt;

  const EmbassyPolicy({
    required this.id,
    this.peer = '*',
    this.tool = '*',
    this.mode = 'approve',
    this.updatedBy = '',
    this.updatedAt,
  });

  factory EmbassyPolicy.fromJson(Map<String, dynamic> j) => EmbassyPolicy(
        id: _i(j['id']),
        peer: _s(j['peer']).isEmpty ? '*' : _s(j['peer']),
        tool: _s(j['tool']).isEmpty ? '*' : _s(j['tool']),
        mode: _s(j['mode']),
        updatedBy: _s(j['updated_by']),
        updatedAt: _t(j['updated_at']),
      );
}

class EmbassyAuditEntry {
  final int id;
  final DateTime? at;
  final String actor;
  final String action;
  final String jobId;
  final String peer;
  final String result;
  final String detail;

  const EmbassyAuditEntry({
    required this.id,
    this.at,
    this.actor = '',
    this.action = '',
    this.jobId = '',
    this.peer = '',
    this.result = '',
    this.detail = '',
  });

  factory EmbassyAuditEntry.fromJson(Map<String, dynamic> j) =>
      EmbassyAuditEntry(
        id: _i(j['id']),
        at: _t(j['at']),
        actor: _s(j['actor']),
        action: _s(j['action']),
        jobId: _s(j['job_id']),
        peer: _s(j['peer']),
        result: _s(j['result']),
        detail: _s(j['detail']),
      );
}

class EmbassyAuditPage {
  final List<EmbassyAuditEntry> entries;

  /// Absent = last page.
  final int? nextBefore;
  const EmbassyAuditPage({this.entries = const [], this.nextBefore});

  factory EmbassyAuditPage.fromJson(Map<String, dynamic> j) {
    final next = j['next_before'];
    return EmbassyAuditPage(
      entries: ((j['entries'] as List?) ?? const [])
          .whereType<Map>()
          .map((e) => EmbassyAuditEntry.fromJson(_m(e)))
          .toList(growable: false),
      nextBefore: next == null ? null : _i(next),
    );
  }
}

/// One page of `GET /jobs`, newest first.
class EmbassyJobsPage {
  final List<EmbassyJob> jobs;

  /// Absent = last page; pass as `before` for the next one.
  final int? nextBefore;
  const EmbassyJobsPage({this.jobs = const [], this.nextBefore});

  factory EmbassyJobsPage.fromJson(Map<String, dynamic> j) {
    final next = j['next_before'];
    return EmbassyJobsPage(
      jobs: ((j['jobs'] as List?) ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(EmbassyJob.fromJson)
          .toList(growable: false),
      nextBefore: next == null ? null : _i(next),
    );
  }
}

/// `GET /embassy/me` — what the signed-in wallet may do on this node.
class EmbassyMe {
  final bool operator;
  final bool officer;
  const EmbassyMe({this.operator = false, this.officer = false});

  factory EmbassyMe.fromJson(Map<String, dynamic> j) =>
      EmbassyMe(operator: j['operator'] == true, officer: j['officer'] == true);
}

// ── Node ────────────────────────────────────────────────────────────────────

class EmbassyGas {
  final String balanceWei;
  final String gasPriceWei;
  final String level; // ok | low | critical | unknown
  final String minRecommendedWei;
  final String criticalWei;
  final int estimatedActions;
  final String message;

  const EmbassyGas({
    this.balanceWei = '',
    this.gasPriceWei = '',
    this.level = 'unknown',
    this.minRecommendedWei = '',
    this.criticalWei = '',
    this.estimatedActions = 0,
    this.message = '',
  });

  factory EmbassyGas.fromJson(Map<String, dynamic> j) => EmbassyGas(
        balanceWei: _s(j['balanceWei']),
        gasPriceWei: _s(j['gasPriceWei']),
        level: _s(j['level']).isEmpty ? 'unknown' : _s(j['level']),
        minRecommendedWei: _s(j['minRecommendedWei']),
        criticalWei: _s(j['criticalWei']),
        estimatedActions: _i(j['estimatedActions']),
        message: _s(j['message']),
      );
}

class EmbassyLastOp {
  final String op;
  final String status; // ok | pending | converged | failed
  final String txHash;
  final String errorType;
  const EmbassyLastOp({
    this.op = '',
    this.status = '',
    this.txHash = '',
    this.errorType = '',
  });

  factory EmbassyLastOp.fromJson(Map<String, dynamic> j) => EmbassyLastOp(
        op: _s(j['op']),
        status: _s(j['status']),
        txHash: _s(j['tx_hash']),
        errorType: _s(j['error_type']),
      );
}

class EmbassyNode {
  final String address;
  final bool registered;
  final String displayName;
  final String blobEndpoint;
  final int keyVersion;
  final int chainKeyVersion;
  final bool keyMismatch;
  final String keyMismatchReason;
  final bool compromised;
  final bool chainReadable;
  final String chainError;
  final DateTime? keyCheckedAt;
  final EmbassyGas gas;
  final EmbassyLastOp? lastOp;
  final List<String> warnings;
  final String privacyNotice;

  const EmbassyNode({
    this.address = '',
    this.registered = false,
    this.displayName = '',
    this.blobEndpoint = '',
    this.keyVersion = 0,
    this.chainKeyVersion = 0,
    this.keyMismatch = false,
    this.keyMismatchReason = '',
    this.compromised = false,
    this.chainReadable = true,
    this.chainError = '',
    this.keyCheckedAt,
    this.gas = const EmbassyGas(),
    this.lastOp,
    this.warnings = const [],
    this.privacyNotice = '',
  });

  factory EmbassyNode.fromJson(Map<String, dynamic> j) {
    final lastOp = j['lastOp'];
    return EmbassyNode(
      address: _s(j['address']),
      registered: _b(j['registered']),
      displayName: _s(j['displayName']),
      blobEndpoint: _s(j['blobEndpoint']),
      keyVersion: _i(j['keyVersion']),
      chainKeyVersion: _i(j['chainKeyVersion']),
      keyMismatch: _b(j['keyMismatch']),
      keyMismatchReason: _s(j['keyMismatchReason']),
      compromised: _b(j['compromised']),
      // Absent → assume readable; only an explicit false raises the banner.
      chainReadable:
          j['chainReadable'] is bool ? j['chainReadable'] as bool : true,
      chainError: _s(j['chainError']),
      keyCheckedAt: _t(j['keyCheckedAt']),
      gas: EmbassyGas.fromJson(_m(j['gas'])),
      lastOp: lastOp is Map ? EmbassyLastOp.fromJson(_m(lastOp)) : null,
      warnings: _sl(j['warnings']) ?? const [],
      privacyNotice: _s(j['privacyNotice']),
    );
  }

  bool get lastOpPending => lastOp?.status == 'pending';
}

/// Node write response (`WriteResult`).
class EmbassyNodeWrite {
  final String op;
  final String status; // ok | converged | pending
  final String txHash;
  final String note;
  final EmbassyNode? node;
  const EmbassyNodeWrite({
    this.op = '',
    this.status = '',
    this.txHash = '',
    this.note = '',
    this.node,
  });

  factory EmbassyNodeWrite.fromJson(Map<String, dynamic> j) {
    final node = j['node'];
    return EmbassyNodeWrite(
      op: _s(j['op']),
      status: _s(j['status']),
      txHash: _s(j['txHash']),
      note: _s(j['note']),
      node: node is Map ? EmbassyNode.fromJson(_m(node)) : null,
    );
  }

  bool get pending => status == 'pending';
}
