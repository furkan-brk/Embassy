// Dungeon Master on the node (/api/v1/dungeon-master): conversations and projects
// of the signed-in wallet, kept in the node's own database and answered by
// the node's own model.
import 'package:agent_tale_core/dungeon_master/guild_session_model.dart';
import 'package:agent_tale_core/dungeon_master/guild_suggestion_model.dart';

import '../../model/node/node_models.dart';
import 'node_api.dart';

/// The conversation list and whether this node has a model to answer with.
typedef NodeGuildSessions = ({List<GuildSessionListItem> sessions, bool model});

/// A finished turn: the stored conversation, and the question's options when
/// Dungeon Master asked one.
typedef NodeGuildTurn = ({
  GuildSessionDetail session,
  GuildClarification? clarify,
});

extension NodeDungeonMasterApi on NodeApi {
  static const _base = '/api/v1/dungeon-master';

  /// The node gives its model 85 s; wait a little longer than that.
  static const _turnTimeout = Duration(seconds: 100);

  /// One Work step may take the node five minutes.
  static const _stepTimeout = Duration(seconds: 330);

  static GuildSessionDetail _detail(Object? j) =>
      GuildSessionDetail.fromJson(NodeApi.map(j)) ??
      (throw const FormatException());

  static void Function(Map<String, dynamic>)? _events(
    void Function(GuildActivityEvent)? on,
  ) =>
      on == null
          ? null
          : (json) {
              if (GuildActivityEvent.fromJson(json) case final e?) on(e);
            };

  Future<NodeResult<NodeGuildSessions>> guildSessions() => send(
        'GET',
        '$_base/sessions',
        parse: (j) => (
          sessions: GuildSessionListItem.listFromJson(NodeApi.map(j)),
          model: NodeApi.map(j)['model'] == true,
        ),
      );

  Future<NodeResult<GuildSessionDetail>> guildSession(int id) =>
      send('GET', '$_base/sessions/$id', parse: _detail);

  /// Only the given fields change; [projectId] 0 takes it out of its project.
  Future<NodeResult<void>> updateGuildSession(
    int id, {
    String? title,
    bool? pinned,
    int? projectId,
  }) =>
      send(
        'PATCH',
        '$_base/sessions/$id',
        body: {
          if (title != null) 'title': title,
          if (pinned != null) 'pinned': pinned,
          if (projectId != null) 'project_id': projectId,
        },
      );

  Future<NodeResult<void>> deleteGuildSession(int id) =>
      send('DELETE', '$_base/sessions/$id');

  /// Runs plan step [step] with the member responsible for it. [message]
  /// starts Work and is sent with the first step only.
  Future<NodeResult<GuildSessionDetail>> runGuildStep({
    required int sessionId,
    required int step,
    String message = '',
    Future<void>? abort,
    void Function(GuildActivityEvent)? onEvent,
  }) =>
      send(
        'POST',
        '$_base/turns',
        body: {
          'session_id': sessionId,
          'mode': 'work',
          'step': step,
          if (message.isNotEmpty) 'message': message,
        },
        timeout: _stepTimeout,
        abort: abort,
        onEvent: _events(onEvent),
        parse: _detail,
      );

  /// Records what the user did with change [index] of a step. [args] only
  /// when the user edited it.
  Future<NodeResult<GuildSessionDetail>> decideGuildStep({
    required int sessionId,
    required int step,
    required int index,
    required bool applied,
    String note = '',
    Map<String, dynamic>? args,
  }) =>
      send(
        'POST',
        '$_base/turns',
        body: {
          'session_id': sessionId,
          'mode': 'work',
          'step': step,
          'decision': {
            'index': index,
            'state': applied ? 'applied' : 'rejected',
            if (note.isNotEmpty) 'note': note,
            if (args != null) 'args': args,
          },
        },
        parse: _detail,
      );

  /// Sends one message. [work] asks about a running plan without changing
  /// it. [target] is empty for Dungeon Master, `team` for every
  /// member or a character type for one of them.
  Future<NodeResult<NodeGuildTurn>> guildTurn({
    required String message,
    int? sessionId,
    int? projectId,
    String target = '',
    bool work = false,
    void Function(GuildActivityEvent)? onEvent,
  }) =>
      send(
        'POST',
        '$_base/turns',
        body: {
          'message': message,
          if (sessionId != null) 'session_id': sessionId,
          if (sessionId == null && projectId != null) 'project_id': projectId,
          if (target.isNotEmpty) 'target': target,
          if (work) 'mode': 'work',
        },
        timeout: _turnTimeout,
        onEvent: _events(onEvent),
        parse: (j) => (
          session: _detail(j),
          clarify: GuildClarification.fromJson(
            NodeApi.map(NodeApi.map(j)['clarify']),
          ),
        ),
      );

  Future<NodeResult<List<DungeonMasterProject>>> guildProjects() => send(
        'GET',
        '$_base/projects',
        parse: (j) => DungeonMasterProject.listFromJson(NodeApi.map(j)),
      );

  /// Creates a project, or replaces the one with [id].
  Future<NodeResult<void>> saveGuildProject({
    int? id,
    required String name,
    required String description,
  }) =>
      send(
        id == null ? 'POST' : 'PATCH',
        id == null ? '$_base/projects' : '$_base/projects/$id',
        body: {'name': name, 'description': description},
      );

  Future<NodeResult<void>> deleteGuildProject(int id) =>
      send('DELETE', '$_base/projects/$id');
}
