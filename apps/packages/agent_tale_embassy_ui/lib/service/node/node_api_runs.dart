// Node assignment and run calls (F-UI-12).
import '../../model/node/node_models.dart';
import '../../model/node/node_run_models.dart';
import 'node_api.dart';

/// Older nodes omit executionEnabled and still serve their normal lists.
typedef NodeExecutionList<T> = ({bool executionEnabled, List<T> items});

extension NodeRunsApi on NodeApi {
  /// Binds an agent to an agreement; the node runs the mandatory dry run
  /// before answering, so this waits like a chain write.
  Future<NodeResult<NodeBindResult>> bindAgent(
    String agreementId, {
    required List<String> allowList,
    int maxTurns = 0,
    String cron = '',
    String title = '',
  }) =>
      send(
        'POST',
        '/api/v1/agreements/${Uri.encodeComponent(agreementId)}/assignments',
        body: {
          'allowList': allowList,
          if (maxTurns > 0) 'maxTurns': maxTurns,
          if (cron.isNotEmpty) 'cron': cron,
          if (title.isNotEmpty) 'title': title,
        },
        parse: (j) => NodeBindResult.fromJson(NodeApi.map(j)),
        timeout: NodeApi.chainTimeout,
      );

  /// A dry run answers with the verdict; a real run starts in the
  /// background (the report shows up in [runs]).
  Future<NodeResult<NodeBindResult?>> triggerAssignment(
    int assignmentId, {
    bool dryRun = false,
  }) =>
      send(
        'POST',
        '/api/v1/assignments/$assignmentId/trigger',
        body: {if (dryRun) 'mode': 'dry_run'},
        parse: (j) => dryRun ? NodeBindResult.fromJson(NodeApi.map(j)) : null,
        timeout: dryRun ? NodeApi.chainTimeout : null,
      );

  Future<NodeResult<NodeExecutionList<Map<String, dynamic>>>> assignments() =>
      send(
        'GET',
        '/api/v1/assignments',
        parse: (j) => (
          executionEnabled: NodeApi.map(j)['executionEnabled'] != false,
          items: NodeApi.list(j, 'assignments'),
        ),
      );

  Future<NodeResult<NodeExecutionList<NodeRun>>> runs({int assignment = 0}) =>
      send(
        'GET',
        '/api/v1/runs',
        query: {if (assignment > 0) 'assignment': '$assignment'},
        parse: (j) => (
          executionEnabled: NodeApi.map(j)['executionEnabled'] != false,
          items: [
            for (final r in NodeApi.list(j, 'runs')) NodeRun.fromJson(r),
          ],
        ),
      );

  Future<NodeResult<NodeRun>> run(String id) => send(
        'GET',
        '/api/v1/runs/${Uri.encodeComponent(id)}',
        parse: (j) => NodeRun.fromJson(NodeApi.map(j)),
      );
}
