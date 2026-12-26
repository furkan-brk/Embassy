// Embassy NODE dashboard models (gateway :8443, F-UI-01..12). The platform
// side (`/api/v1/embassy/*`) keeps its own models in embassy_models.dart.

/// A role on this node (gateway rbac.go). `admin` is the operator alias.
enum NodeRole { owner, operator, officer, auditor }

bool canReadNodePeers(Set<NodeRole> roles) =>
    roles.contains(NodeRole.operator) || roles.contains(NodeRole.officer);

/// Parses the gateway's comma-joined role claim (`"owner,operator"`).
Set<NodeRole> parseNodeRoles(String? raw) {
  final out = <NodeRole>{};
  for (final part in (raw ?? '').split(',')) {
    switch (part.trim().toLowerCase()) {
      case 'owner':
        out.add(NodeRole.owner);
      case 'operator' || 'admin':
        out.add(NodeRole.operator);
      case 'officer':
        out.add(NodeRole.officer);
      case 'auditor':
        out.add(NodeRole.auditor);
    }
  }
  return out;
}

/// Where a signed-in wallet lands first (F-UI-02): Owner → setup/dashboard,
/// Operator → dashboard, Officer → agreements, Auditor → audit.
String nodeHomeFor(Set<NodeRole> roles) {
  if (roles.contains(NodeRole.owner) || roles.contains(NodeRole.operator)) {
    return '/dashboard';
  }
  if (roles.contains(NodeRole.officer)) return '/agreements';
  if (roles.contains(NodeRole.auditor)) return '/audit';
  return '/login';
}

/// `{code, message, next_step, request_id}` — every gateway error.
class NodeError {
  const NodeError({
    required this.status,
    this.code = '',
    this.message = '',
    this.nextStep = '',
    this.requestId = '',
    this.detail = '',
    this.detailCode = '',
    this.language = '',
  });

  /// 0 = no HTTP answer at all (offline, CORS, timeout).
  final int status;
  final String code;
  final String message;
  final String nextStep;
  final String requestId;

  /// Operator-facing context of some 4xx (e.g. a spec line), never a value.
  final String detail;
  final String detailCode;
  final String language;

  /// True also for a 5xx whose body is not the node's (a proxy or tunnel
  /// error page): the node itself always answers with a code.
  bool get isTransport =>
      status == 0 || (status >= 500 && code.isEmpty && message.isEmpty);

  factory NodeError.fromJson(
    int status,
    Object? json, {
    String requestId = '',
    String language = '',
  }) {
    final m = json is Map ? json : const {};
    String s(String k) => m[k] is String ? m[k] as String : '';
    return NodeError(
      status: status,
      code: s('code'),
      message: s('message').isNotEmpty ? s('message') : s('error'),
      nextStep: s('next_step'),
      requestId: s('request_id').isNotEmpty ? s('request_id') : requestId,
      detail: s('detail'),
      detailCode: s('detail_code'),
      language: language,
    );
  }
}

/// One node API answer: [data] on 2xx, [error] otherwise.
class NodeResult<T> {
  const NodeResult.ok(this.data, {this.status = 200}) : error = null;
  const NodeResult.fail(NodeError this.error)
      : data = null,
        status = 0;

  final T? data;
  final NodeError? error;
  final int status;

  bool get ok => error == null;
  int get statusCode => error?.status ?? status;
}

/// `POST /auth/nonce` answer: the exact message to `personal_sign`.
class NodeNonce {
  const NodeNonce({
    required this.nonce,
    required this.message,
    required this.issuedAt,
  });
  final String nonce;
  final String message;
  final String issuedAt;

  factory NodeNonce.fromJson(Map<String, dynamic> j) => NodeNonce(
        nonce: '${j['nonce'] ?? ''}',
        message: '${j['message'] ?? ''}',
        issuedAt: '${j['issuedAt'] ?? ''}',
      );
}

/// `POST /auth/verify` and `/auth/refresh` answer.
class NodeToken {
  const NodeToken({required this.token, required this.expiresAt, this.role});
  final String token;

  /// Absent on refresh (the role claim travels inside the token).
  final String? role;
  final DateTime expiresAt;

  factory NodeToken.fromJson(Map<String, dynamic> j) => NodeToken(
        token: '${j['token'] ?? ''}',
        role: j['role'] is String ? j['role'] as String : null,
        expiresAt: DateTime.fromMillisecondsSinceEpoch(
          (j['expiresAt'] as num?)?.toInt() ?? 0,
          isUtc: true,
        ),
      );
}

/// Component state in `/health` (`ok | degraded | down | disabled`).
enum NodeHealthState { ok, degraded, down, disabled, unknown }

NodeHealthState parseHealthState(Object? v) => switch (v) {
      'ok' => NodeHealthState.ok,
      'degraded' => NodeHealthState.degraded,
      'down' => NodeHealthState.down,
      'disabled' => NodeHealthState.disabled,
      _ => NodeHealthState.unknown,
    };

/// `GET /api/v1/health` (gateway health.go).
class NodeHealth {
  const NodeHealth({
    required this.status,
    required this.components,
    this.alarms = const [],
    this.checkedAt,
  });
  final NodeHealthState status;

  /// db, rpc, llm, peers, chain_worker, listener_lag — in that order.
  final Map<String, NodeHealthState> components;
  final List<String> alarms;
  final DateTime? checkedAt;

  static const componentKeys = [
    'db',
    'rpc',
    'llm',
    'peers',
    'chain_worker',
    'listener_lag',
  ];

  factory NodeHealth.fromJson(Map<String, dynamic> j) => NodeHealth(
        status: parseHealthState(j['status']),
        components: {
          for (final k in componentKeys) k: parseHealthState(j[k]),
        },
        alarms: [
          for (final a in (j['active_alarms'] as List?) ?? const []) '$a',
        ],
        checkedAt: j['checked_at'] is num
            ? DateTime.fromMillisecondsSinceEpoch(
                (j['checked_at'] as num).toInt(),
              )
            : null,
      );
}

/// Setup state machine (gateway setup.go), in order.
enum SetupState { uninitialized, locked, keysReady, registering, registered }

SetupState parseSetupState(Object? v) => switch (v) {
      'locked' => SetupState.locked,
      'keys_ready' => SetupState.keysReady,
      'registering' => SetupState.registering,
      'registered' => SetupState.registered,
      _ => SetupState.uninitialized,
    };

/// `GET /api/v1/setup/status` and every setup step's answer.
class SetupStatus {
  const SetupStatus({
    required this.state,
    this.registered = false,
    this.vaultUnlocked = false,
    this.operatorAddr = '',
    this.ownerAddr = '',
    this.x25519Pub = '',
    this.keyVersion = 0,
    this.displayName = '',
    this.blobEndpoint = '',
    this.txHash = '',
  });
  final SetupState state;
  final bool registered;
  final bool vaultUnlocked;
  final String operatorAddr;
  final String ownerAddr;
  final String x25519Pub;
  final int keyVersion;
  final String displayName;
  final String blobEndpoint;
  final String txHash;

  factory SetupStatus.fromJson(Map<String, dynamic> j) {
    String s(String k) => j[k] is String ? j[k] as String : '';
    return SetupStatus(
      state: parseSetupState(j['state']),
      registered: j['registered'] == true,
      vaultUnlocked: j['vaultUnlocked'] == true,
      operatorAddr: s('operatorAddr'),
      ownerAddr: s('ownerAddr'),
      x25519Pub: s('x25519Pub'),
      keyVersion: (j['keyVersion'] as num?)?.toInt() ?? 0,
      displayName: s('displayName'),
      blobEndpoint: s('blobEndpoint'),
      txHash: s('txHash'),
    );
  }
}

/// One `/api/v1/events` frame: `{idx, type, audit_event, ts, refs?}`. It
/// carries ids, states and counts only — never report content.
class NodeEvent {
  const NodeEvent({
    required this.id,
    required this.type,
    this.auditEvent = '',
    this.ts,
    this.refs = const {},
  });
  final String id;
  final String type;
  final String auditEvent;
  final DateTime? ts;
  final Map<String, String> refs;

  factory NodeEvent.fromJson(String id, String type, Map<String, dynamic> j) =>
      NodeEvent(
        id: id,
        type: j['type'] is String ? j['type'] as String : type,
        auditEvent: '${j['audit_event'] ?? ''}',
        ts: j['ts'] is num
            ? DateTime.fromMillisecondsSinceEpoch((j['ts'] as num).toInt())
            : null,
        refs: {
          for (final e in ((j['refs'] as Map?) ?? const {}).entries)
            '${e.key}': '${e.value}',
        },
      );
}
