// Pure-Dart parsers for the Dungeon Master session API surface
// (services/guild-service/guild/sessions.go). Kept free of Flutter imports so
// unit tests run without a widget harness.
//
// Backend contract:
//   GET  /dungeon-master/sessions      → {sessions: [SessionListItem]}
//   GET  /dungeon-master/sessions/:id  → SessionDetail (messages + suggestion)
//   POST /dungeon-master/sessions/:id/messages {messages: [SessionMessage]}
// SessionMessage roles are user|agent|system; content capped at 4KB server-side.

import 'dart:convert';

import 'package:agent_tale_core/dungeon_master/guild_suggestion_model.dart';

DateTime? _date(dynamic raw) => raw is String ? DateTime.tryParse(raw) : null;

/// Dungeon Master Project model representing a group of sessions with
/// custom instructions or context, optional bound Lore knowledge base,
/// and MCP toolset slugs.
class DungeonMasterProject {
  final int id;
  final String name;
  final String description;
  final DateTime? createdAt;
  final DateTime? updatedAt;
  final int sessionCount;
  final int? loreId;
  final List<String> toolsetSlugs;

  const DungeonMasterProject({
    required this.id,
    required this.name,
    this.description = '',
    this.createdAt,
    this.updatedAt,
    this.sessionCount = 0,
    this.loreId,
    this.toolsetSlugs = const [],
  });

  /// Alias for description representing custom instructions or context.
  String get customInstructions => description;

  static int? _parseLoreId(dynamic raw) {
    if (raw is num && raw > 0) return raw.toInt();
    if (raw is String) {
      final parsed = int.tryParse(raw.trim());
      if (parsed != null && parsed > 0) return parsed;
    }
    return null;
  }

  static List<String> _parseToolsetSlugs(dynamic raw) {
    if (raw == null) return const [];
    if (raw is List) {
      return raw
          .map((e) => e?.toString().trim() ?? '')
          .where((e) => e.isNotEmpty)
          .toList();
    }
    if (raw is String) {
      final str = raw.trim();
      if (str.isEmpty) return const [];
      if (str.startsWith('[') && str.endsWith(']')) {
        try {
          final decoded = jsonDecode(str);
          if (decoded is List) {
            return decoded
                .map((e) => e?.toString().trim() ?? '')
                .where((e) => e.isNotEmpty)
                .toList();
          }
        } catch (_) {}
      }
      return str
          .split(',')
          .map((e) => e.trim())
          .where((e) => e.isNotEmpty)
          .toList();
    }
    return const [];
  }

  static DungeonMasterProject? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final map =
        json.containsKey('project') && json['project'] is Map<String, dynamic>
            ? json['project'] as Map<String, dynamic>
            : json;
    final id = (map['id'] as num?)?.toInt();
    if (id == null || id <= 0) return null;
    final desc = (map['description'] as String?)?.trim() ??
        (map['custom_instructions'] as String?)?.trim() ??
        '';
    final loreId = _parseLoreId(map['lore_id'] ?? map['loreId']);
    final toolsetSlugs =
        _parseToolsetSlugs(map['toolset_slugs'] ?? map['toolsetSlugs']);

    return DungeonMasterProject(
      id: id,
      name: (map['name'] as String?)?.trim() ?? 'Untitled project',
      description: desc,
      createdAt: _date(map['created_at']),
      updatedAt: _date(map['updated_at']),
      sessionCount: (map['session_count'] as num?)?.toInt() ??
          (map['sessions_count'] as num?)?.toInt() ??
          0,
      loreId: loreId,
      toolsetSlugs: toolsetSlugs,
    );
  }

  /// Parses {projects: [...]} or {data: [...]} skipping malformed rows.
  static List<DungeonMasterProject> listFromJson(Map<String, dynamic>? json) =>
      [
        for (final raw in (json?['projects'] as List<dynamic>?) ??
            (json?['data'] as List<dynamic>?) ??
            const <dynamic>[])
          if (raw is Map<String, dynamic> && fromJson(raw) != null)
            fromJson(raw)!,
      ];

  Map<String, dynamic> toJson() => {
        'id': id,
        'name': name,
        'description': description,
        'custom_instructions': customInstructions,
        'session_count': sessionCount,
        if (loreId != null) 'lore_id': loreId,
        if (toolsetSlugs.isNotEmpty) 'toolset_slugs': toolsetSlugs.join(','),
        if (createdAt != null) 'created_at': createdAt!.toIso8601String(),
        if (updatedAt != null) 'updated_at': updatedAt!.toIso8601String(),
      };

  DungeonMasterProject copyWith({
    int? id,
    String? name,
    String? description,
    DateTime? createdAt,
    DateTime? updatedAt,
    int? sessionCount,
    int? loreId,
    bool clearLore = false,
    List<String>? toolsetSlugs,
  }) {
    return DungeonMasterProject(
      id: id ?? this.id,
      name: name ?? this.name,
      description: description ?? this.description,
      createdAt: createdAt ?? this.createdAt,
      updatedAt: updatedAt ?? this.updatedAt,
      sessionCount: sessionCount ?? this.sessionCount,
      loreId: clearLore ? null : (loreId ?? this.loreId),
      toolsetSlugs: toolsetSlugs ?? this.toolsetSlugs,
    );
  }

  List<Object?> get props => [
        id,
        name,
        description,
        createdAt,
        updatedAt,
        sessionCount,
        loreId,
        toolsetSlugs,
      ];

  @override
  bool operator ==(Object other) {
    if (identical(this, other)) return true;
    if (other is! DungeonMasterProject) return false;
    if (id != other.id ||
        name != other.name ||
        description != other.description ||
        createdAt != other.createdAt ||
        updatedAt != other.updatedAt ||
        sessionCount != other.sessionCount ||
        loreId != other.loreId) {
      return false;
    }
    if (toolsetSlugs.length != other.toolsetSlugs.length) return false;
    for (var i = 0; i < toolsetSlugs.length; i++) {
      if (toolsetSlugs[i] != other.toolsetSlugs[i]) return false;
    }
    return true;
  }

  @override
  int get hashCode => Object.hash(
        id,
        name,
        description,
        createdAt,
        updatedAt,
        sessionCount,
        loreId,
        Object.hashAll(toolsetSlugs),
      );
}

/// Left-rail metadata row (no message bodies).
class GuildSessionListItem {
  final int id;
  final String title;
  final String problem;
  final int messageCount;
  final DateTime? updatedAt;
  final bool pinned;
  final int? projectId;

  const GuildSessionListItem({
    required this.id,
    required this.title,
    this.problem = '',
    this.messageCount = 0,
    this.updatedAt,
    this.pinned = false,
    this.projectId,
  });

  static GuildSessionListItem? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final id = (json['id'] as num?)?.toInt();
    if (id == null || id <= 0) return null;
    return GuildSessionListItem(
      id: id,
      title: (json['title'] as String?)?.trim() ?? 'Untitled session',
      problem: (json['problem'] as String?)?.trim() ?? '',
      messageCount: (json['message_count'] as num?)?.toInt() ?? 0,
      updatedAt: _date(json['updated_at']),
      pinned: (json['pinned'] as bool?) ?? false,
      projectId: (json['project_id'] as num?)?.toInt(),
    );
  }

  /// Parses {sessions: [...]} skipping malformed rows.
  static List<GuildSessionListItem> listFromJson(Map<String, dynamic>? json) =>
      [
        for (final raw
            in (json?['sessions'] as List<dynamic>?) ?? const <dynamic>[])
          if (raw is Map<String, dynamic> && fromJson(raw) != null)
            fromJson(raw)!,
      ];

  Map<String, dynamic> toJson() => {
        'id': id,
        'title': title,
        'problem': problem,
        'message_count': messageCount,
        'pinned': pinned,
        if (projectId != null) 'project_id': projectId,
        if (updatedAt != null) 'updated_at': updatedAt!.toIso8601String(),
      };

  GuildSessionListItem copyWith({
    int? id,
    String? title,
    String? problem,
    int? messageCount,
    DateTime? updatedAt,
    bool? pinned,
    int? projectId,
    bool clearProject = false,
  }) {
    return GuildSessionListItem(
      id: id ?? this.id,
      title: title ?? this.title,
      problem: problem ?? this.problem,
      messageCount: messageCount ?? this.messageCount,
      updatedAt: updatedAt ?? this.updatedAt,
      pinned: pinned ?? this.pinned,
      projectId: clearProject ? null : (projectId ?? this.projectId),
    );
  }
}

/// One transcript message — wire shape for both read (GET :id) and append
/// (POST :id/messages, via [toJson]).
class GuildSessionMessage {
  final String role; // user | agent | system
  final String content;
  final String agentTitle;
  final String sentAt;

  /// What happened while this answer was made.
  final List<GuildActivityEvent> events;

  const GuildSessionMessage({
    required this.role,
    required this.content,
    this.agentTitle = '',
    this.sentAt = '',
    this.events = const [],
  });

  static GuildSessionMessage? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final content = (json['content'] as String?)?.trim() ?? '';
    if (content.isEmpty) return null;
    return GuildSessionMessage(
      role: (json['role'] as String?)?.trim().toLowerCase() ?? 'agent',
      content: content,
      agentTitle: (json['agent_title'] as String?)?.trim() ?? '',
      sentAt: (json['sent_at'] as String?)?.trim() ?? '',
      events: GuildActivityEvent.listFromJson(json['events']),
    );
  }

  Map<String, dynamic> toJson() => {
        'role': role,
        'content': content,
        if (agentTitle.isNotEmpty) 'agent_title': agentTitle,
        if (sentAt.isNotEmpty) 'sent_at': sentAt,
        if (events.isNotEmpty) 'events': [for (final e in events) e.toJson()],
      };
}

/// Full session payload: transcript + stored suggestion (parsed with the
/// existing GuildSuggestionModel so the team cards restore identically).
class GuildSessionDetail {
  final int id;
  final String title;
  final String problem;
  final List<GuildSessionMessage> messages;
  final GuildSuggestionModel? suggestion;
  final bool pinned;
  final int? projectId;

  const GuildSessionDetail({
    required this.id,
    required this.title,
    this.problem = '',
    this.messages = const [],
    this.suggestion,
    this.pinned = false,
    this.projectId,
  });

  static GuildSessionDetail? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final id = (json['id'] as num?)?.toInt();
    if (id == null || id <= 0) return null;
    return GuildSessionDetail(
      id: id,
      title: (json['title'] as String?)?.trim() ?? 'Untitled session',
      problem: (json['problem'] as String?)?.trim() ?? '',
      messages: [
        for (final raw
            in (json['messages'] as List<dynamic>?) ?? const <dynamic>[])
          if (raw is Map<String, dynamic> &&
              GuildSessionMessage.fromJson(raw) != null)
            GuildSessionMessage.fromJson(raw)!,
      ],
      suggestion: GuildSuggestionModel.fromJson(
        json['suggestion'] as Map<String, dynamic>?,
      ),
      pinned: (json['pinned'] as bool?) ?? false,
      projectId: (json['project_id'] as num?)?.toInt(),
    );
  }

  GuildSessionDetail copyWith({
    int? id,
    String? title,
    String? problem,
    List<GuildSessionMessage>? messages,
    GuildSuggestionModel? suggestion,
    bool? pinned,
    int? projectId,
    bool clearProject = false,
  }) {
    return GuildSessionDetail(
      id: id ?? this.id,
      title: title ?? this.title,
      problem: problem ?? this.problem,
      messages: messages ?? this.messages,
      suggestion: suggestion ?? this.suggestion,
      pinned: pinned ?? this.pinned,
      projectId: clearProject ? null : (projectId ?? this.projectId),
    );
  }
}

/// Pure-Dart helper to partition sessions into pinned and recents (unpinned),
/// with optional project filtering and search query matching.
class GuildSessionPartition {
  final List<GuildSessionListItem> pinned;
  final List<GuildSessionListItem> recents;

  const GuildSessionPartition({
    required this.pinned,
    required this.recents,
  });

  static GuildSessionPartition fromList(
    List<GuildSessionListItem> allSessions, {
    int? projectId,
    String query = '',
  }) {
    final q = query.trim().toLowerCase();
    final filtered = allSessions.where((s) {
      if (projectId != null && s.projectId != projectId) return false;
      if (q.isNotEmpty) {
        final titleMatch = s.title.toLowerCase().contains(q);
        final probMatch = s.problem.toLowerCase().contains(q);
        if (!titleMatch && !probMatch) return false;
      }
      return true;
    }).toList();

    final pinned = <GuildSessionListItem>[];
    final recents = <GuildSessionListItem>[];
    for (final s in filtered) {
      if (s.pinned) {
        pinned.add(s);
      } else {
        recents.add(s);
      }
    }
    return GuildSessionPartition(pinned: pinned, recents: recents);
  }
}

/// Post-execution reflection note attached to a Dungeon Master session.
class GuildSessionReflection {
  final int id;
  final int sessionId;
  final int executionId;
  final String summary;
  final DateTime? createdAt;

  const GuildSessionReflection({
    required this.id,
    required this.sessionId,
    required this.executionId,
    required this.summary,
    this.createdAt,
  });

  static GuildSessionReflection? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final id = (json['id'] as num?)?.toInt();
    if (id == null || id <= 0) return null;
    return GuildSessionReflection(
      id: id,
      sessionId: (json['session_id'] as num?)?.toInt() ??
          (json['sessionId'] as num?)?.toInt() ??
          0,
      executionId: (json['execution_id'] as num?)?.toInt() ??
          (json['executionId'] as num?)?.toInt() ??
          0,
      summary: (json['summary'] as String?)?.trim() ?? '',
      createdAt: _date(json['created_at'] ?? json['createdAt']),
    );
  }

  /// Parses {reflections: [...]} or {data: [...]} or a direct list skipping malformed rows.
  static List<GuildSessionReflection> listFromJson(dynamic json) {
    if (json == null) return const [];
    final List<dynamic>? list;
    if (json is List) {
      list = json;
    } else if (json is Map<String, dynamic>) {
      list = (json['reflections'] as List<dynamic>?) ??
          (json['data'] as List<dynamic>?);
    } else {
      list = null;
    }
    if (list == null) return const [];
    return [
      for (final raw in list)
        if (raw is Map<String, dynamic> && fromJson(raw) != null)
          fromJson(raw)!,
    ];
  }

  Map<String, dynamic> toJson() => {
        'id': id,
        'session_id': sessionId,
        'execution_id': executionId,
        'summary': summary,
        if (createdAt != null) 'created_at': createdAt!.toIso8601String(),
      };

  GuildSessionReflection copyWith({
    int? id,
    int? sessionId,
    int? executionId,
    String? summary,
    DateTime? createdAt,
  }) =>
      GuildSessionReflection(
        id: id ?? this.id,
        sessionId: sessionId ?? this.sessionId,
        executionId: executionId ?? this.executionId,
        summary: summary ?? this.summary,
        createdAt: createdAt ?? this.createdAt,
      );
}

/// Pure-Dart option model for binding Lore (Memory Hub) bases to a project.
///
/// Backend contract:
///   GET /api/v1/lore/bases → {bases: [{id, slug, name, description, ...}]}
class GuildLoreOption {
  final int id;
  final String name;
  final String slug;
  final String description;

  const GuildLoreOption({
    required this.id,
    required this.name,
    this.slug = '',
    this.description = '',
  });

  static GuildLoreOption? fromJson(Map<String, dynamic>? json) {
    if (json == null) return null;
    final id = (json['id'] as num?)?.toInt();
    if (id == null || id <= 0) return null;
    return GuildLoreOption(
      id: id,
      name: (json['name'] as String?)?.trim() ?? 'Untitled Lore',
      slug: (json['slug'] as String?)?.trim() ?? '',
      description: (json['description'] as String?)?.trim() ?? '',
    );
  }

  static List<GuildLoreOption> listFromJson(dynamic json) {
    if (json == null) return const [];
    final List<dynamic>? list;
    if (json is List) {
      list = json;
    } else if (json is Map<String, dynamic>) {
      list =
          (json['bases'] as List<dynamic>?) ?? (json['data'] as List<dynamic>?);
    } else {
      list = null;
    }
    if (list == null) return const [];
    return [
      for (final raw in list)
        if (raw is Map<String, dynamic> && fromJson(raw) != null)
          fromJson(raw)!,
    ];
  }

  Map<String, dynamic> toJson() => {
        'id': id,
        'name': name,
        if (slug.isNotEmpty) 'slug': slug,
        if (description.isNotEmpty) 'description': description,
      };

  @override
  bool operator ==(Object other) {
    if (identical(this, other)) return true;
    return other is GuildLoreOption &&
        other.id == id &&
        other.name == name &&
        other.slug == slug &&
        other.description == description;
  }

  @override
  int get hashCode => Object.hash(id, name, slug, description);
}
