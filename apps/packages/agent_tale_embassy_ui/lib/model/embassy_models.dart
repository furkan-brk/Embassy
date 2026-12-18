// Node job, link and policy payloads.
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
  final String workflowId;

  bool get needsOfficerDecision =>
      direction == 'in' &&
      isWaitingApproval &&
      jobId.isNotEmpty &&
      decidedBy.isEmpty &&
      workflowId != 'node-approve' &&
      workflowId != 'node-reject' &&
      !workflowId.startsWith('node-task:');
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
    this.workflowId = '',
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
      workflowId: _s(j['workflow_id']),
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

class LinkTerms {
  const LinkTerms(this.callsPerHour, this.validUntil);
  final int callsPerHour;
  final DateTime validUntil;
  bool get expired => !DateTime.now().isBefore(validUntil);
  Map<String, dynamic> toJson() => {
        'v': 2,
        'callsPerHour': callsPerHour,
        'validUntil': validUntil.millisecondsSinceEpoch ~/ 1000,
      };
  static LinkTerms? parse(dynamic j) {
    if (j is! Map || j['v'] != 2) return null;
    return LinkTerms(
      _i(j['callsPerHour']),
      DateTime.fromMillisecondsSinceEpoch(
        _i(j['validUntil']) * 1000,
        isUtc: true,
      ),
    );
  }
}

class EmbassyLink {
  final LinkTerms? pendingTerms, agreedTerms;
  final int? remaining, nextAt;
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
    this.pendingTerms,
    this.agreedTerms,
    this.remaining,
    this.nextAt,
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
        pendingTerms: LinkTerms.parse(j["pending_terms"]),
        agreedTerms: LinkTerms.parse(j["agreed_terms"]),
        remaining: j["remaining"] as int?,
        nextAt: j["next_at"] as int?,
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
  static const modes = ['approve', 'deny'];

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
        mode: j['mode'] == 'deny' ? 'deny' : 'approve',
        updatedBy: _s(j['updated_by']),
        updatedAt: _t(j['updated_at']),
      );
}

/// One page of `GET /jobs`, newest first.
class EmbassyJobsPage {
  final List<EmbassyJob> jobs;

  /// Absent = last page; pass as `before` for the next one.
  final int? nextBefore;
  final int? pendingCount;
  const EmbassyJobsPage({
    this.jobs = const [],
    this.nextBefore,
    this.pendingCount,
  });

  factory EmbassyJobsPage.fromJson(Map<String, dynamic> j) {
    final next = j['next_before'];
    return EmbassyJobsPage(
      pendingCount: j['pending_count'] as int?,
      jobs: ((j['jobs'] as List?) ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(EmbassyJob.fromJson)
          .toList(growable: false),
      nextBefore: _i(next) > 0 ? _i(next) : null,
    );
  }
}
