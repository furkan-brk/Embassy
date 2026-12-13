// Node Links & Jobs API client (F-UI-16, F-FED-12..15, Plan §6.1):
// - GET /api/v1/links, POST /links, /links/{peer}/decision|grant|revoke
// - GET /api/v1/jobs, POST /jobs, POST /jobs/{id}/decision (Officer EIP-712).
import '../../model/embassy_models.dart';
import '../../model/node/node_links_jobs_models.dart';
import '../../model/node/node_models.dart';
import 'node_api.dart';

extension NodeLinksJobsApi on NodeApi {
  Future<NodeResult<EmbassyLinks>> links() => send(
        'GET',
        '/api/v1/links',
        parse: (j) => EmbassyLinks.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<EmbassyLinkOpResult>> createLink({
    required String peer,
    required List<String> tools,
  }) =>
      send(
        'POST',
        '/api/v1/links',
        body: {'peer': peer, 'tools': tools},
        parse: (j) {
          final m = NodeApi.map(j);
          final inner = m['link'] is Map<String, dynamic>
              ? m['link'] as Map<String, dynamic>
              : m;
          return EmbassyLinkOpResult.fromJson(inner);
        },
        timeout: NodeApi.chainTimeout,
      );

  /// `decision` is one of `accept`, `counter`, `accept_counter`, `reject`.
  Future<NodeResult<EmbassyLinkOpResult>> decideLink({
    required String peer,
    required String decision,
    List<String> tools = const [],
    String direction = '',
  }) =>
      send(
        'POST',
        '/api/v1/links/${Uri.encodeComponent(peer)}/decision',
        body: {
          'decision': decision,
          if (tools.isNotEmpty) 'tools': tools,
          if (direction.isNotEmpty) 'direction': direction,
        },
        parse: (j) {
          final m = NodeApi.map(j);
          final inner = m['link'] is Map<String, dynamic>
              ? m['link'] as Map<String, dynamic>
              : m;
          return EmbassyLinkOpResult.fromJson(inner);
        },
        timeout: NodeApi.chainTimeout,
      );

  Future<NodeResult<EmbassyLinkOpResult>> grantLink({
    required String peer,
    required List<String> tools,
  }) =>
      send(
        'POST',
        '/api/v1/links/${Uri.encodeComponent(peer)}/grant',
        body: {'tools': tools},
        parse: (j) {
          final m = NodeApi.map(j);
          final inner = m['link'] is Map<String, dynamic>
              ? m['link'] as Map<String, dynamic>
              : m;
          return EmbassyLinkOpResult.fromJson(inner);
        },
        timeout: NodeApi.chainTimeout,
      );

  Future<NodeResult<EmbassyLinkOpResult>> revokeLink({
    required String peer,
    String direction = '',
  }) =>
      send(
        'POST',
        '/api/v1/links/${Uri.encodeComponent(peer)}/revoke',
        body: {
          if (direction.isNotEmpty) 'direction': direction,
        },
        parse: (j) {
          final m = NodeApi.map(j);
          final inner = m['link'] is Map<String, dynamic>
              ? m['link'] as Map<String, dynamic>
              : m;
          return EmbassyLinkOpResult.fromJson(inner);
        },
        timeout: NodeApi.chainTimeout,
      );

  Future<NodeResult<List<EmbassyJob>>> jobs() => send(
        'GET',
        '/api/v1/jobs',
        parse: (j) => [
          for (final item in NodeApi.list(j, 'jobs')) EmbassyJob.fromJson(item),
        ],
      );

  Future<NodeResult<({String jobId, String status})>> createJob({
    required String peer,
    required String tool,
    Map<String, dynamic> args = const {},
  }) =>
      send(
        'POST',
        '/api/v1/jobs',
        body: {'peer': peer, 'tool': tool, 'args': args},
        parse: (j) {
          final m = NodeApi.map(j);
          return (
            jobId: '${m['jobId'] ?? m['id'] ?? ''}',
            status: '${m['status'] ?? m['state'] ?? ''}',
          );
        },
        timeout: NodeApi.chainTimeout,
      );

  /// Two-step Officer decision for an inbound `waiting_approval` job (`K-14`).
  /// Without [signature], returns the `JobDecision` EIP-712 challenge (or a
  /// direct result in mock mode); with [signature] & [deadline], submits it.
  Future<NodeResult<NodeJobDecisionStep>> decideJob(
    int id, {
    required bool approve,
    int reasonCode = 0,
    String note = '',
    String signature = '',
    int deadline = 0,
  }) =>
      send(
        'POST',
        '/api/v1/jobs/$id/decision',
        body: {
          'approve': approve,
          if (!approve && reasonCode > 0) 'reason_code': reasonCode,
          if (note.isNotEmpty) 'note': note,
          if (signature.isNotEmpty) 'signature': signature,
          if (deadline > 0) 'deadline': deadline,
        },
        parse: (j) => NodeJobDecisionStep.fromJson(NodeApi.map(j)),
        timeout: signature.isEmpty ? null : NodeApi.chainTimeout,
      );
}
