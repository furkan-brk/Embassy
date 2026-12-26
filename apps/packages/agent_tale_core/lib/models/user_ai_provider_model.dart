// lib/model/user_ai_provider_model.dart — pure-Dart wire shapes for
// "bring your own key": a signed-in user's own AI provider, used by their
// agent chats (`/api/v1/user/ai-provider`). Kept free of Flutter and
// `package:web` so parsing and the small form helpers are VM-testable.
//
// Contract (frozen):
//   GET/PUT → {"configured","enabled","provider","base_url","model",
//              "key_masked","key_set","available_models":[],"updated_at",
//              "provider_specs":[{"id","requires_api_key","requires_base_url",
//                                 "default_base_url","default_model"}]}
//   POST /test → {"success","message","latency_ms"}
//   chat response "source": "user"|"admin"|"env"|"pipeline"

/// Provider ids the backend knows. Also the fallback catalog when a response
/// carries no `provider_specs` (an older backend, or a parse miss).
const String kProviderAnthropic = 'anthropic';
const String kProviderGemini = 'gemini';
const String kProviderOpenAiCompat = 'openai_compat';

/// Max length of a per-message `model` override the chat endpoint accepts.
const int kChatModelOverrideMaxChars = 128;

/// Cap on the quick-pick model list sent back as `available_models`.
const int kMaxRememberedModels = 12;

/// What one provider needs from the form, plus its defaults.
class ProviderSpec {
  final String id;
  final bool requiresApiKey;
  final bool requiresBaseUrl;
  final String defaultBaseUrl;
  final String defaultModel;

  const ProviderSpec({
    required this.id,
    this.requiresApiKey = true,
    this.requiresBaseUrl = false,
    this.defaultBaseUrl = '',
    this.defaultModel = '',
  });

  factory ProviderSpec.fromJson(Map<String, dynamic> j) => ProviderSpec(
        id: _str(j['id']),
        requiresApiKey: j['requires_api_key'] != false,
        requiresBaseUrl: j['requires_base_url'] == true,
        defaultBaseUrl: _str(j['default_base_url']),
        defaultModel: _str(j['default_model']),
      );

  /// Tolerant list parse: malformed entries and blank ids are skipped.
  static List<ProviderSpec> listFromJson(Object? raw) {
    if (raw is! List) return const [];
    return [
      for (final e in raw)
        if (e is Map<String, dynamic> && _str(e['id']).isNotEmpty)
          ProviderSpec.fromJson(e),
    ];
  }

  /// Used when the backend sent no specs, so the form still offers the three
  /// providers the contract names.
  static const List<ProviderSpec> fallback = [
    ProviderSpec(id: kProviderAnthropic),
    ProviderSpec(id: kProviderGemini),
    ProviderSpec(id: kProviderOpenAiCompat, requiresBaseUrl: true),
  ];
}

/// The signed-in user's own provider configuration (key always masked).
class UserAiProviderModel {
  /// A row exists for this user.
  final bool configured;

  /// The row is switched on — agent chats run on it.
  final bool enabled;
  final String provider;
  final String baseUrl;
  final String model;

  /// Server-masked key, e.g. `"••••1234"`; never the plaintext key.
  final String keyMasked;
  final bool keySet;
  final List<String> availableModels;
  final String updatedAt;
  final List<ProviderSpec> providerSpecs;

  const UserAiProviderModel({
    this.configured = false,
    this.enabled = false,
    this.provider = '',
    this.baseUrl = '',
    this.model = '',
    this.keyMasked = '',
    this.keySet = false,
    this.availableModels = const [],
    this.updatedAt = '',
    this.providerSpecs = const [],
  });

  static const UserAiProviderModel empty = UserAiProviderModel();

  factory UserAiProviderModel.fromJson(Map<String, dynamic> j) =>
      UserAiProviderModel(
        configured: j['configured'] == true,
        enabled: j['enabled'] == true,
        provider: _str(j['provider']),
        baseUrl: _str(j['base_url']),
        model: _str(j['model']),
        keyMasked: _str(j['key_masked']),
        keySet: j['key_set'] == true,
        availableModels: [
          if (j['available_models'] is List)
            for (final m in j['available_models'] as List)
              if (m is String && m.trim().isNotEmpty) m.trim(),
        ],
        updatedAt: _str(j['updated_at']),
        providerSpecs: ProviderSpec.listFromJson(j['provider_specs']),
      );

  /// True when agent chats actually run on the user's key.
  bool get isActive => configured && enabled && provider.isNotEmpty;

  /// Specs to offer in the form — the backend's, or [ProviderSpec.fallback].
  List<ProviderSpec> get specs =>
      providerSpecs.isNotEmpty ? providerSpecs : ProviderSpec.fallback;

  ProviderSpec? specFor(String id) {
    for (final s in specs) {
      if (s.id == id) return s;
    }
    return null;
  }

  /// Last four visible characters of [keyMasked] (`"••••1234"` → `"1234"`),
  /// or `''` when the mask carries none.
  String get keyLast4 {
    final visible = keyMasked.replaceAll(RegExp(r'[•*\s.]'), '');
    if (visible.isEmpty) return '';
    return visible.length <= 4
        ? visible
        : visible.substring(visible.length - 4);
  }

  /// Quick-pick models for [providerId]: the remembered list (only when it
  /// belongs to that provider), the stored model, then the spec default —
  /// deduplicated, order kept.
  List<String> modelSuggestions(String providerId) {
    final out = <String>[];
    void add(String m) {
      final t = m.trim();
      if (t.isNotEmpty && !out.contains(t)) out.add(t);
    }

    if (providerId == provider) {
      availableModels.forEach(add);
      add(model);
    }
    add(specFor(providerId)?.defaultModel ?? '');
    return out;
  }
}

/// The models to remember (`available_models`) after saving [current] for
/// [providerId]: the newly used model first, then the previous list when it
/// belongs to the same provider, capped at [kMaxRememberedModels].
List<String> rememberModels(
  UserAiProviderModel stored,
  String providerId,
  String current,
) {
  final out = <String>[];
  void add(String m) {
    final t = m.trim();
    if (t.isNotEmpty && !out.contains(t)) out.add(t);
  }

  add(current);
  if (stored.provider == providerId) {
    stored.availableModels.forEach(add);
    add(stored.model);
  }
  return out.take(kMaxRememberedModels).toList();
}

/// Result of `POST /user/ai-provider/test`.
class ProviderTestResult {
  final bool success;
  final String message;
  final int latencyMs;
  const ProviderTestResult({
    required this.success,
    this.message = '',
    this.latencyMs = 0,
  });

  factory ProviderTestResult.fromJson(Map<String, dynamic> j) =>
      ProviderTestResult(
        success: j['success'] == true,
        message: _str(j['message']),
        latencyMs: (j['latency_ms'] as num?)?.round() ?? 0,
      );
}

/// Which credentials served a chat reply (the response's `source`).
enum ChatModelSource { user, platform, unknown }

ChatModelSource chatModelSourceFromWire(String? raw) => switch (raw) {
      'user' => ChatModelSource.user,
      'admin' || 'env' || 'pipeline' => ChatModelSource.platform,
      _ => ChatModelSource.unknown,
    };

/// Trims and caps a per-message model override; `null` when blank so the
/// request omits the field.
String? normalizeModelOverride(String? raw) {
  final t = raw?.trim() ?? '';
  if (t.isEmpty) return null;
  return t.length > kChatModelOverrideMaxChars
      ? t.substring(0, kChatModelOverrideMaxChars)
      : t;
}

String _str(Object? v) => v is String ? v : '';
