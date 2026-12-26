// Node assignment and run calls (F-UI-12).
import '../../model/node/node_models.dart';
import '../../model/node/node_run_models.dart';
import 'node_api.dart';

/// Older nodes omit executionEnabled and still serve their normal lists.
typedef NodeExecutionList<T> = ({bool executionEnabled, List<T> items});

extension NodeRunsApi on NodeApi {
  /// Binds an agent to an agreement and starts the mandatory dry run; follow
  /// it with [dryRunVerdict]. Older nodes ignore `background` and answer with
  /// the verdict, so this waits like a chain write.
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
          'background': true,
          if (maxTurns > 0) 'maxTurns': maxTurns,
          if (cron.isNotEmpty) 'cron': cron,
          if (title.isNotEmpty) 'title': title,
        },
        parse: (j) => NodeBindResult.fromJson(NodeApi.map(j)),
        timeout: NodeApi.chainTimeout,
      );

  /// Both kinds go on in the background: follow a dry run with
  /// [dryRunVerdict]; the report of a real run shows up in [runs].
  Future<NodeResult<NodeBindResult?>> triggerAssignment(
    int assignmentId, {
    bool dryRun = false,
  }) =>
      send(
        'POST',
        '/api/v1/assignments/$assignmentId/trigger',
        body: {
          if (dryRun) ...{'mode': 'dry_run', 'background': true},
        },
        parse: (j) => dryRun ? NodeBindResult.fromJson(NodeApi.map(j)) : null,
        timeout: dryRun ? NodeApi.chainTimeout : null,
      );

  /// Reads the dry run of [bound] until it ends. Stops with a failure when
  /// [keepGoing] says so or the node stays unreachable.
  Future<NodeResult<NodeBindResult>> dryRunVerdict(
    NodeBindResult bound, {
    bool Function()? keepGoing,
  }) async {
    var current = bound;
    var misses = 0;
    while (current.dryRun?.running ?? false) {
      await Future<void>.delayed(const Duration(seconds: 3));
      if (keepGoing?.call() == false) {
        return const NodeResult.fail(NodeError(status: 0));
      }
      final r = await run(current.dryRun!.id);
      if (r.ok) {
        misses = 0;
        current = current.withDryRun(r.data!);
      } else if (++misses >= 5) {
        return NodeResult.fail(r.error!);
      }
    }
    return NodeResult.ok(current);
  }

  /// Removes an assignment bound on this node; its runs stay.
  Future<NodeResult<void>> removeAssignment(int assignmentId) =>
      send('DELETE', '/api/v1/assignments/$assignmentId');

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
