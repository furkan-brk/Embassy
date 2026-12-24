// Pure-Dart parser for the Dungeon Master suggestion payload
// (POST /dungeon-master/suggest → guild.GuildSuggestion). Kept free of Flutter
// imports so unit tests run without a widget harness.
//
// Backend contract (services/guild-service/guild/dungeonmaster.go):
//   - matching_agents: []MatchingAgent (embeds models.Agent → id/title/
//     character_type + reason/confidence/contribution explainability)
//   - owners: []OwnerAssignment {type, role, responsibility} — structured
//     v3.8 block; used as a fallback when no concrete agents matched
//   - reasoning/goal/recommended_types/suggested_name: summary surfaces

/// Structured plan step returned by the Dungeon Master planner.
class GuildPlanStep {
  final int step;
  final String title;
  final String description;

  const GuildPlanStep({
    required this.step,
    required this.title,
    this.description = '',
  });

  static GuildPlanStep? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final step = (json['step'] as num?)?.toInt() ?? 0;
    final title = (json['title'] as String?)?.trim() ?? '';
    if (title.isEmpty && step <= 0) return null;
    return GuildPlanStep(
      step: step,
      title: title,
      description: (json['description'] as String?)?.trim() ?? '',
    );
  }

  Map<String, dynamic> toJson() => {
        'step': step,
        'title': title,
        'description': description,
      };
}

/// Owner assignment mapping character type to role and responsibility.
class GuildOwnerAssignment {
  final String type;
  final String role;
  final String responsibility;

  const GuildOwnerAssignment({
    required this.type,
    this.role = '',
    this.responsibility = '',
  });

  static GuildOwnerAssignment? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final type = (json['type'] as String?)?.trim().toLowerCase() ?? '';
    if (type.isEmpty) return null;
    return GuildOwnerAssignment(
      type: type,
      role: (json['role'] as String?)?.trim() ?? '',
      responsibility: (json['responsibility'] as String?)?.trim() ?? '',
    );
  }

  Map<String, dynamic> toJson() => {
        'type': type,
        'role': role,
        'responsibility': responsibility,
      };
}

/// One member of the proposed team. [agentId] is 0 when the slot comes from
/// the structured owners block (a character-type recommendation without a
/// concrete store agent behind it).
class SuggestedMember {
  final int agentId;
  final String title;
  final String characterType;
  final String role;
  final String reason;
  final double confidence;

  /// Card frame tier; `common` when the slot has no store agent.
  final String rarity;

  /// Credits per use; 0 is free.
  final double price;

  const SuggestedMember({
    required this.agentId,
    required this.title,
    required this.characterType,
    this.role = '',
    this.reason = '',
    this.confidence = 0.0,
    this.rarity = 'common',
    this.price = 0,
  });

  bool get hasAgent => agentId > 0;

  SuggestedMember copyWith({
    int? agentId,
    String? title,
    String? characterType,
    String? role,
    String? reason,
    double? confidence,
    String? rarity,
    double? price,
  }) =>
      SuggestedMember(
        agentId: agentId ?? this.agentId,
        title: title ?? this.title,
        characterType: characterType ?? this.characterType,
        role: role ?? this.role,
        reason: reason ?? this.reason,
        confidence: confidence ?? this.confidence,
        rarity: rarity ?? this.rarity,
        price: price ?? this.price,
      );

  static SuggestedMember? fromJson(Map<String, dynamic>? raw) {
    if (raw == null) return null;
    final title = (raw['title'] as String?)?.trim() ?? '';
    if (title.isEmpty) return null;
    final roleStr = (raw['role'] as String?)?.trim();
    final contribStr = (raw['contribution'] as String?)?.trim();
    final resolvedRole =
        (roleStr != null && roleStr.isNotEmpty) ? roleStr : (contribStr ?? '');
    return SuggestedMember(
      agentId: (raw['id'] as num?)?.toInt() ?? 0,
      title: title,
      characterType:
          (raw['character_type'] as String?)?.trim().toLowerCase() ?? '',
      role: resolvedRole,
      reason: (raw['reason'] as String?)?.trim() ?? '',
      confidence: (raw['confidence'] as num?)?.toDouble() ?? 0.0,
      rarity: (raw['rarity'] as String?)?.trim().toLowerCase() ?? 'common',
      price: (raw['price'] as num?)?.toDouble() ?? 0,
    );
  }

  Map<String, dynamic> toJson() => {
        'id': agentId,
        'title': title,
        'character_type': characterType,
        'role': role,
        'reason': reason,
        'confidence': confidence,
        'rarity': rarity,
        'price': price,
      };
}

class GuildSuggestionModel {
  final String reasoning;
  final String goal;
  final String suggestedName;
  final List<String> recommendedTypes;
  final List<SuggestedMember> team;
  final List<GuildPlanStep> plan;
  final List<GuildOwnerAssignment> owners;
  final List<String> risks;
  final List<String> successCriteria;
  final Map<String, double> confidencePerType;

  /// How the backend chose the team: "ai", or "keyword" when the model was
  /// unavailable and the problem text was matched against keywords. Empty
  /// from backends older than v3.221.
  final String source;

  const GuildSuggestionModel({
    this.reasoning = '',
    this.goal = '',
    this.suggestedName = '',
    this.recommendedTypes = const [],
    this.team = const [],
    this.plan = const [],
    this.owners = const [],
    this.risks = const [],
    this.successCriteria = const [],
    this.confidencePerType = const {},
    this.source = '',
  });

  bool get hasTeam => team.isNotEmpty;

  /// The team came from the keyword fallback, not from the AI.
  bool get isKeywordFallback => source == 'keyword';

  /// Human-readable chat summary: prefers reasoning, then goal, then the
  /// recommended type list. Null when nothing usable is present.
  String? get summary {
    if (reasoning.trim().isNotEmpty) return reasoning.trim();
    if (goal.trim().isNotEmpty) return goal.trim();
    if (recommendedTypes.isNotEmpty) {
      return "I'd assemble a team around: ${recommendedTypes.join(', ')}.";
    }
    return null;
  }

  GuildSuggestionModel copyWithTeam(List<SuggestedMember> newTeam) =>
      GuildSuggestionModel(
        reasoning: reasoning,
        goal: goal,
        suggestedName: suggestedName,
        recommendedTypes: recommendedTypes,
        team: newTeam,
        plan: plan,
        owners: owners,
        risks: risks,
        successCriteria: successCriteria,
        confidencePerType: confidencePerType,
        source: source,
      );

  static GuildSuggestionModel? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final recommendedTypes = _stringList(
      json['recommended_types'] ?? json['recommendedTypes'],
    );

    // Primary source: concrete matching agents with explainability.
    final team = <SuggestedMember>[];
    final rawAgents = json['matching_agents'] ?? json['matchingAgents'];
    for (final raw in (rawAgents as List<dynamic>?) ?? const <dynamic>[]) {
      if (raw is! Map<String, dynamic>) continue;
      final member = SuggestedMember.fromJson(raw);
      if (member != null) team.add(member);
    }

    // Owners block
    final owners = <GuildOwnerAssignment>[];
    final rawOwners = json['owners'] ?? json['Owners'];
    for (final raw in (rawOwners as List<dynamic>?) ?? const <dynamic>[]) {
      if (raw is! Map<String, dynamic>) continue;
      final o = GuildOwnerAssignment.fromJson(raw);
      if (o != null) owners.add(o);
    }

    // Fallback: structured owners block (type-level recommendation without a
    // concrete agent — rendered as an unfilled slot the user can swap).
    if (team.isEmpty) {
      for (final o in owners) {
        team.add(
          SuggestedMember(
            agentId: 0,
            title: _titleCase(o.type),
            characterType: o.type,
            role: o.role,
            reason: o.responsibility,
          ),
        );
      }
    }

    // Plan block
    final plan = <GuildPlanStep>[];
    final rawPlan = json['plan'] ?? json['Plan'];
    for (final raw in (rawPlan as List<dynamic>?) ?? const <dynamic>[]) {
      if (raw is! Map<String, dynamic>) continue;
      final step = GuildPlanStep.fromJson(raw);
      if (step != null) plan.add(step);
    }

    // Confidence per type map (supports snake_case and camelCase)
    final confidenceMap = <String, double>{};
    final rawConf = json['confidence_per_type'] ??
        json['confidencePerType'] ??
        json['ConfidencePerType'];
    if (rawConf is Map) {
      for (final entry in rawConf.entries) {
        final k = entry.key?.toString().trim().toLowerCase() ?? '';
        final v = entry.value;
        if (k.isNotEmpty && v is num) {
          confidenceMap[k] = v.toDouble();
        }
      }
    }

    return GuildSuggestionModel(
      source: (json['source'] as String?)?.trim() ?? '',
      reasoning: (json['reasoning'] as String?)?.trim() ??
          (json['Reasoning'] as String?)?.trim() ??
          '',
      goal: (json['goal'] as String?)?.trim() ??
          (json['Goal'] as String?)?.trim() ??
          '',
      suggestedName: (json['suggested_name'] as String?)?.trim() ??
          (json['suggestedName'] as String?)?.trim() ??
          (json['SuggestedName'] as String?)?.trim() ??
          '',
      recommendedTypes: recommendedTypes,
      team: team,
      plan: plan,
      owners: owners,
      risks: _stringList(json['risks'] ?? json['Risks']),
      successCriteria: _stringList(
        json['success_criteria'] ??
            json['successCriteria'] ??
            json['SuccessCriteria'],
      ),
      confidencePerType: confidenceMap,
    );
  }

  Map<String, dynamic> toJson() => {
        'recommended_types': recommendedTypes,
        'matching_agents': [for (final m in team) m.toJson()],
        'reasoning': reasoning,
        'suggested_name': suggestedName,
        'goal': goal,
        'plan': [for (final p in plan) p.toJson()],
        'owners': [for (final o in owners) o.toJson()],
        'risks': risks,
        'success_criteria': successCriteria,
        'confidence_per_type': confidencePerType,
      };

  static List<String> _stringList(dynamic raw) => [
        for (final v in (raw as List<dynamic>?) ?? const <dynamic>[])
          if (v is String && v.trim().isNotEmpty) v.trim(),
      ];

  static String _titleCase(String s) =>
      s.isEmpty ? s : s[0].toUpperCase() + s.substring(1);
}

/// The optional question Dungeon Master asks before proposing a team
/// (POST /dungeon-master/clarify). [fromJson] returns null for `{}` — the goal
/// was clear enough — and for anything without at least two options.
class GuildClarification {
  final String question;
  final List<String> options;

  const GuildClarification({required this.question, required this.options});

  static GuildClarification? fromJson(Map<String, dynamic>? json) {
    final question = (json?['question'] as String?)?.trim() ?? '';
    final options = [
      for (final o in (json?['options'] as List<dynamic>?) ?? const [])
        if (o is String && o.trim().isNotEmpty) o.trim(),
    ];
    if (question.isEmpty || options.length < 2) return null;
    return GuildClarification(question: question, options: options);
  }
}
