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

  static GuildSessionDetail _detail(Object? j) =>
      GuildSessionDetail.fromJson(NodeApi.map(j)) ??
      (throw const FormatException());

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

  /// Sends one message. [target] is empty for Dungeon Master, `team` for every
  /// member or a character type for one of them.
  Future<NodeResult<NodeGuildTurn>> guildTurn({
    required String message,
    int? sessionId,
    int? projectId,
    String target = '',
  }) =>
      send(
        'POST',
        '$_base/turns',
        body: {
          'message': message,
          if (sessionId != null) 'session_id': sessionId,
          if (sessionId == null && projectId != null) 'project_id': projectId,
          if (target.isNotEmpty) 'target': target,
        },
        timeout: _turnTimeout,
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
