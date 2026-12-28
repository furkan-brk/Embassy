// Node settings, LLM probe, and Officer list models (F-UI-17).
// Mirrors services/mcpbase-service/cmd/mcpbase/node_dashboard_settings.go and
// services/shared/pkg/llm/{cloud_hosts,factory}.go.

enum SettingsSection {
  model,
  data,
  notifications,
  identity,
  roles;

  bool get usesSettings =>
      this == model || this == data || this == notifications;

  static SettingsSection? parse(String? tab) {
    for (final section in values) {
      if (section.name == tab) return section;
    }
    return null;
  }
}

const kNodeLlmProviders = <String>[
  'ollama',
  'foundry-local',
  'openai-compat',
  'openai',
  'anthropic',
  'stub',
];

const kNodeDefaultDataClasses = <String>[
  'auto',
  'public',
  'internal',
  'confidential',
];

/// Exact confirmation keyword required in the second step of the Cloud LLM
/// double-confirmation dialog (F-UI-17 Risk #6, ADR-K09).
const kNodeCloudConfirmKeyword = 'CLOUD';

/// Hosted model APIs mirroring services/shared/pkg/llm/cloud_hosts.go.
const kNodeCloudLlmHosts = <String>[
  'api.openai.com',
  'openai.azure.com',
  'api.anthropic.com',
  'generativelanguage.googleapis.com',
  'aiplatform.googleapis.com',
  'openrouter.ai',
  'api.groq.com',
  'api.together.xyz',
  'api.together.ai',
  'api.mistral.ai',
  'api.deepseek.com',
  'api.fireworks.ai',
  'api.perplexity.ai',
  'integrate.api.nvidia.com',
  'api.x.ai',
  'api.cohere.com',
];

String nodeLlmDefaultBaseUrl(String provider) => switch (provider) {
      'ollama' => 'http://ollama:11434/v1',
      'foundry' || 'foundry-local' => 'http://host.docker.internal:5272/v1',
      'openai' => 'https://api.openai.com/v1',
      'anthropic' => 'https://api.anthropic.com/v1',
      _ => '',
    };

String nodeLlmDefaultModel(String provider) => switch (provider) {
      'ollama' || 'foundry' || 'foundry-local' => 'phi-3.5-mini',
      'anthropic' => 'sonnet',
      'openai' => 'gpt-4o-mini',
      'stub' => 'stub',
      _ => '',
    };

/// True when [baseUrl] points at a known hosted cloud LLM API (exact host or
/// subdomain), mirroring Go `llm.IsCloudLLMEndpoint`.
bool isCloudLlmEndpoint(String baseUrl) {
  final trimmed = baseUrl.trim();
  if (trimmed.isEmpty) return false;
  final uri = Uri.tryParse(trimmed);
  if (uri == null || uri.host.isEmpty) return false;
  final host = uri.host.toLowerCase().replaceAll(RegExp(r'\.+$'), '');
  for (final h in kNodeCloudLlmHosts) {
    if (host == h || host.endsWith('.$h')) return true;
  }
  return false;
}

/// True when the chosen provider or endpoint requires Cloud LLM opt-in.
bool isCloudLlmConfig({required String provider, required String baseUrl}) =>
    provider.trim().toLowerCase() == 'anthropic' || isCloudLlmEndpoint(baseUrl);

/// Validates an LLM HTTP(S) base URL mirroring Go `validateLLMEndpoint`.
bool isValidLlmBaseUrl(String raw) {
  final trimmed = raw.trim();
  if (trimmed.isEmpty) return false;
  final uri = Uri.tryParse(trimmed);
  if (uri == null) return false;
  if (uri.scheme != 'http' && uri.scheme != 'https') return false;
  if (uri.host.isEmpty) return false;
  if (uri.userInfo.isNotEmpty || uri.hasQuery || uri.hasFragment) return false;
  return true;
}

bool sameNetworks(List<String> a, List<String> b) {
  final unique = a.toSet();
  return unique.length == b.toSet().length && unique.containsAll(b);
}

/// Splits comma/newline/space-separated CIDR entries into a clean list.
List<String> parseCidrsInput(String raw) => [
      for (final part in raw.split(RegExp(r'[\s,]+')))
        if (part.trim().isNotEmpty) part.trim(),
    ];

/// Lightweight IPv4/IPv6 CIDR prefix validation (server performs canonical
/// `netip.ParsePrefix` validation too).
bool isValidCidrPrefix(String value) {
  final parts = value.split('/');
  if (parts.length != 2) return false;
  final prefix = int.tryParse(parts[1]);
  if (prefix == null || prefix < 0) return false;
  final addr = parts[0];
  final v4 = addr.split('.');
  if (v4.length == 4) {
    if (prefix > 32) return false;
    for (final octet in v4) {
      final n = int.tryParse(octet);
      if (n == null || n < 0 || n > 255) return false;
    }
    return true;
  }
  if (addr.contains(':') && prefix <= 128) {
    try {
      Uri.parseIPv6Address(addr);
      return true;
    } on FormatException {
      return false;
    }
  }
  return false;
}

class NodeLlmSettings {
  const NodeLlmSettings({
    this.provider = '',
    this.baseUrl = '',
    this.model = '',
    this.cloudEnabled = false,
    this.credentialLocked = false,
  });

  final String provider;
  final String baseUrl;
  final String model;
  final bool cloudEnabled;
  final bool credentialLocked;

  factory NodeLlmSettings.fromJson(Map<String, dynamic> j) => NodeLlmSettings(
        provider: '${j['provider'] ?? ''}'.trim(),
        baseUrl: '${j['baseUrl'] ?? ''}'.trim(),
        model: '${j['model'] ?? ''}'.trim(),
        cloudEnabled: j['cloudEnabled'] == true,
        credentialLocked: j['credentialLocked'] == true,
      );
}

/// Persisted overrides saved in `dashboard-settings.json` for the next restart.
class NodeSettingsOverrides {
  const NodeSettingsOverrides({
    this.provider,
    this.baseUrl,
    this.model,
    this.cloudEnabled,
    this.defaultDataClass,
    this.cidrs,
  });

  final String? provider;
  final String? baseUrl;
  final String? model;
  final bool? cloudEnabled;
  final String? defaultDataClass;
  final List<String>? cidrs;

  bool get isNotEmpty =>
      provider != null ||
      baseUrl != null ||
      model != null ||
      cloudEnabled != null ||
      defaultDataClass != null ||
      cidrs != null;

  factory NodeSettingsOverrides.fromJson(Map<String, dynamic> j) {
    final llm = j['llm'] is Map<String, dynamic>
        ? j['llm'] as Map<String, dynamic>
        : const <String, dynamic>{};
    final rawCidrs = j['cidrs'];
    return NodeSettingsOverrides(
      provider: llm['provider'] is String ? llm['provider'] as String : null,
      baseUrl: llm['baseUrl'] is String ? llm['baseUrl'] as String : null,
      model: llm['model'] is String ? llm['model'] as String : null,
      cloudEnabled:
          llm['cloudEnabled'] is bool ? llm['cloudEnabled'] as bool : null,
      defaultDataClass: j['defaultDataClass'] is String
          ? j['defaultDataClass'] as String
          : null,
      cidrs: rawCidrs is List
          ? [for (final c in rawCidrs) '$c'.trim()]
              .where((c) => c.isNotEmpty)
              .toList()
          : null,
    );
  }
}

/// Supported in-panel notification preferences (`FR-W5`). External channels
/// (email, Slack, webhook, mobile push) are out of scope in this release.
class NodeNotificationSettings {
  const NodeNotificationSettings({
    this.panelEnabled = true,
    this.approvals = true,
    this.approvalReminders = true,
    this.deliveries = true,
    this.agreements = true,
    this.health = true,
    this.supportedChannels = const ['panel'],
    this.unsupportedChannels = const ['email', 'slack', 'webhook', 'mobile_push'],
  });

  final bool panelEnabled;
  final bool approvals;
  final bool approvalReminders;
  final bool deliveries;
  final bool agreements;
  final bool health;
  final List<String> supportedChannels;
  final List<String> unsupportedChannels;

  NodeNotificationSettings copyWith({
    bool? panelEnabled,
    bool? approvals,
    bool? approvalReminders,
    bool? deliveries,
    bool? agreements,
    bool? health,
  }) =>
      NodeNotificationSettings(
        panelEnabled: panelEnabled ?? this.panelEnabled,
        approvals: approvals ?? this.approvals,
        approvalReminders: approvalReminders ?? this.approvalReminders,
        deliveries: deliveries ?? this.deliveries,
        agreements: agreements ?? this.agreements,
        health: health ?? this.health,
        supportedChannels: supportedChannels,
        unsupportedChannels: unsupportedChannels,
      );

  Map<String, dynamic> toJson() => {
        'panelEnabled': panelEnabled,
        'approvals': approvals,
        'approvalReminders': approvalReminders,
        'deliveries': deliveries,
        'agreements': agreements,
        'health': health,
      };

  @override
  bool operator ==(Object other) =>
      other is NodeNotificationSettings &&
      panelEnabled == other.panelEnabled &&
      approvals == other.approvals &&
      approvalReminders == other.approvalReminders &&
      deliveries == other.deliveries &&
      agreements == other.agreements &&
      health == other.health;

  @override
  int get hashCode => Object.hash(
        panelEnabled,
        approvals,
        approvalReminders,
        deliveries,
        agreements,
        health,
      );

  factory NodeNotificationSettings.fromJson(Map<String, dynamic> j) =>
      NodeNotificationSettings(
        panelEnabled: j['panelEnabled'] != false,
        approvals: j['approvals'] != false,
        approvalReminders: j['approvalReminders'] != false,
        deliveries: j['deliveries'] != false,
        agreements: j['agreements'] != false,
        health: j['health'] != false,
        supportedChannels: [
          for (final c in (j['supportedChannels'] as List?) ?? const ['panel'])
            '$c',
        ],
        unsupportedChannels: [
          for (final c in (j['unsupportedChannels'] as List?) ??
              const ['email', 'slack', 'webhook', 'mobile_push'])
            '$c',
        ],
      );
}

/// Full `GET /api/v1/settings` / `PUT /api/v1/settings` response.
class NodeSettingsSnapshot {
  const NodeSettingsSnapshot({
    this.llm = const NodeLlmSettings(),
    this.defaultDataClass = 'auto',
    this.cidrs = const [],
    this.notifications = const NodeNotificationSettings(),
    this.savedOverrides = const NodeSettingsOverrides(),
    this.restartRequired = false,
  });

  final NodeLlmSettings llm;
  final String defaultDataClass;
  final List<String> cidrs;
  final NodeNotificationSettings notifications;
  final NodeSettingsOverrides savedOverrides;
  final bool restartRequired;

  NodeLlmSettings get effectiveLlm {
    final p = savedOverrides.provider ?? llm.provider;
    final b = savedOverrides.baseUrl ?? llm.baseUrl;
    final m = savedOverrides.model ?? llm.model;
    final c = savedOverrides.cloudEnabled ?? llm.cloudEnabled;
    return NodeLlmSettings(
      provider: p.isEmpty ? 'ollama' : (p == 'foundry' ? 'foundry-local' : p),
      baseUrl: b,
      model: m,
      cloudEnabled: c,
      credentialLocked: llm.credentialLocked,
    );
  }

  String get effectiveDefaultDataClass {
    final raw = (savedOverrides.defaultDataClass ?? defaultDataClass).trim();
    return kNodeDefaultDataClasses.contains(raw) ? raw : 'auto';
  }

  List<String> get effectiveCidrs => savedOverrides.cidrs ?? cidrs;

  // Overrides remain on disk after restart. Only differences are pending.
  bool pending(SettingsSection section) {
    final activeProvider = llm.provider.isEmpty
        ? 'ollama'
        : llm.provider == 'foundry'
            ? 'foundry-local'
            : llm.provider;
    return switch (section) {
      SettingsSection.model => effectiveLlm.provider != activeProvider ||
          effectiveLlm.model != llm.model ||
          effectiveLlm.baseUrl != llm.baseUrl ||
          effectiveLlm.cloudEnabled != llm.cloudEnabled,
      SettingsSection.data => effectiveDefaultDataClass != defaultDataClass ||
          !sameNetworks(effectiveCidrs, cidrs),
      _ => false,
    };
  }

  bool get hasPendingRestart =>
      SettingsSection.values.any(pending) ||
      (restartRequired && !savedOverrides.isNotEmpty);

  factory NodeSettingsSnapshot.fromJson(Map<String, dynamic> j) {
    final llmMap = j['llm'] is Map<String, dynamic>
        ? j['llm'] as Map<String, dynamic>
        : const <String, dynamic>{};
    final overridesMap = j['savedOverrides'] is Map<String, dynamic>
        ? j['savedOverrides'] as Map<String, dynamic>
        : const <String, dynamic>{};
    final notifMap = j['notifications'] is Map<String, dynamic>
        ? j['notifications'] as Map<String, dynamic>
        : const <String, dynamic>{};
    final rawClass = '${j['defaultDataClass'] ?? 'auto'}'.trim();
    return NodeSettingsSnapshot(
      llm: NodeLlmSettings.fromJson(llmMap),
      defaultDataClass:
          kNodeDefaultDataClasses.contains(rawClass) ? rawClass : 'auto',
      cidrs: [
        for (final c in (j['cidrs'] as List?) ?? const [])
          if ('$c'.trim().isNotEmpty) '$c'.trim(),
      ],
      notifications: NodeNotificationSettings.fromJson(notifMap),
      savedOverrides: NodeSettingsOverrides.fromJson(overridesMap),
      restartRequired: j['restartRequired'] == true,
    );
  }
}

/// `POST /api/v1/settings/llm/test` response.
class NodeLlmTestResult {
  final bool healthOnly;
  const NodeLlmTestResult({
    this.healthOnly = false,
    required this.ok,
    this.status = '',
    this.httpStatus = 0,
    this.latencyMs = 0,
    this.provider = '',
    this.endpoint = '',
    this.model = '',
    this.models = const [],
    this.modelFound = false,
    this.code = '',
  });

  final bool ok;
  final String status;
  final int httpStatus;
  final int latencyMs;
  final String provider;
  final String endpoint;
  final String model;
  final List<String> models;
  final bool modelFound;
  final String code;

  factory NodeLlmTestResult.fromJson(Map<String, dynamic> j) =>
      NodeLlmTestResult(
        ok: j['ok'] == true,
        status: '${j['status'] ?? ''}',
        httpStatus: (j['httpStatus'] as num?)?.toInt() ?? 0,
        latencyMs: (j['latencyMs'] as num?)?.toInt() ?? 0,
        provider: '${j['provider'] ?? ''}',
        endpoint: '${j['endpoint'] ?? ''}',
        model: '${j['model'] ?? ''}',
        models: [
          for (final m in (j['models'] as List?) ?? const []) '$m',
        ],
        modelFound: j['modelFound'] == true,
        code: '${j['code'] ?? ''}',
      );
}

/// One row from `GET /api/v1/officers`.
class NodeOfficerEntry {
  const NodeOfficerEntry({
    required this.wallet,
    required this.active,
    this.blockNumber = 0,
  });

  final String wallet;
  final bool active;
  final int blockNumber;

  factory NodeOfficerEntry.fromJson(Map<String, dynamic> j) => NodeOfficerEntry(
        wallet: '${j['wallet'] ?? j['address'] ?? ''}'.trim(),
        active: j['active'] != false,
        blockNumber: (j['blockNumber'] as num?)?.toInt() ?? 0,
      );
}

/// Summary from `GET /api/v1/node`.
class NodeIdentitySummary {
  const NodeIdentitySummary({
    this.displayName = '',
    this.operatorAddr = '',
    this.ownerAddr = '',
    this.blobEndpoint = '',
    this.registered = false,
    this.frozen = false,
    this.keyVersion = 0,
    this.localKeyVersion = 0,
    this.keyHealthy,
    this.rotationPending = false,
    this.balanceWei = '',
    this.lowGas = false,
    this.insufficientGas = false,
    this.registryAddress = '',
    this.chainId = 0,
  });

  final String displayName;
  final String operatorAddr;
  final String ownerAddr;
  final String blobEndpoint;
  final bool registered;
  final bool frozen;
  final int keyVersion, localKeyVersion;
  final bool? keyHealthy;
  final bool rotationPending, lowGas, insufficientGas;
  final String balanceWei;
  final String registryAddress;
  final int chainId;

  factory NodeIdentitySummary.fromJson(Map<String, dynamic> j) =>
      NodeIdentitySummary(
        displayName: '${j['displayName'] ?? ''}'.trim(),
        operatorAddr: '${j['operatorAddr'] ?? ''}'.trim(),
        ownerAddr: '${j['ownerAddr'] ?? ''}'.trim(),
        blobEndpoint: '${j['blobEndpoint'] ?? ''}'.trim(),
        registered: j['registered'] == true,
        frozen: j['frozen'] == true,
        keyVersion: (j['keyVersion'] as num?)?.toInt() ?? 0,
        localKeyVersion: (j['localKeyVersion'] as num?)?.toInt() ?? 0,
        keyHealthy: j['keyHealthy'] as bool?,
        rotationPending: j['rotationPending'] == true,
        balanceWei: j['gas']?['balanceWei']?.toString() ?? '',
        lowGas: j['gas']?['low'] == true,
        insufficientGas: j['gas']?['insufficient'] == true,
        registryAddress: '${j['registryAddress'] ?? ''}'.trim(),
        chainId: (j['chainId'] as num?)?.toInt() ?? 0,
      );
}
