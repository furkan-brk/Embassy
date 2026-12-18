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

  Future<NodeResult<Map<String, dynamic>>> linkCapabilities(String peer) =>
      send(
        'GET',
        '/api/v1/links-v2/${Uri.encodeComponent(peer)}/capabilities',
        parse: NodeApi.map,
      );
  Future<NodeResult<EmbassyLinkOpResult>> createLink({
    LinkTerms? terms,
    required String peer,
    required List<String> tools,
  }) =>
      send(
        'POST',
        terms == null ? '/api/v1/links' : '/api/v1/links-v2',
        body: {
          'peer': peer,
          'tools': tools,
          if (terms != null) 'terms': terms.toJson(),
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

  /// `decision` is one of `accept`, `counter`, `accept_counter`, `reject`.
  Future<NodeResult<EmbassyLinkOpResult>> decideLink({
    required String peer,
    required String decision,
    LinkTerms? terms,
    List<String> tools = const [],
    String direction = '',
  }) =>
      send(
        'POST',
        '/api/v1/${terms == null ? 'links' : 'links-v2'}/${Uri.encodeComponent(peer)}/decision',
        body: {
          'decision': decision,
          if (terms != null) 'terms': terms.toJson(),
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

  Future<NodeResult<EmbassyJobsPage>> jobPage({
    int? before,
    String direction = '',
  }) =>
      send(
        'GET',
        '/api/v1/jobs',
        query: {
          if (direction.isNotEmpty) 'direction': direction,
          if (before != null) 'before': '$before',
          'limit': '50',
        },
        parse: (j) => EmbassyJobsPage.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<EmbassyJobsPage>> pendingJobs({
    int? before,
    bool summary = false,
  }) async {
    final result = await send<EmbassyJobsPage>(
      'GET',
      '/api/v1/jobs/approvals/pending',
      query: {
        if (summary) 'summary': 'true' else 'limit': '50',
        if (before != null) 'before': '$before',
      },
      parse: (j) => EmbassyJobsPage.fromJson(NodeApi.map(j)),
    );
    // Older gateways may return a generic unregistered-route response.
    final error = result.error;
    if (!summary &&
        (error?.status == 404 ||
            error?.status == 405 ||
            error?.code == 'FORBIDDEN_ROUTE' ||
            (result.ok && result.data?.pendingCount == null))) {
      return jobPage(before: before, direction: 'in');
    }
    return result;
  }

  Future<NodeResult<EmbassyJob>> job(int id) => send(
        'GET',
        '/api/v1/jobs/$id',
        parse: (j) => EmbassyJob.fromJson(NodeApi.map(NodeApi.map(j)['job'])),
      );

  Future<NodeResult<String>> cancelJob(int id) => send(
        'POST',
        '/api/v1/jobs/$id/cancel',
        body: const {},
        parse: (j) => NodeApi.map(j)['status'] as String,
      );

  Future<NodeResult<EmbassyLinkOpResult>> attachScope(
    EmbassyLink link,
    String kind,
    List<String> tools,
  ) =>
      send(
        'POST',
        '/api/v1/links/${Uri.encodeComponent(link.peer)}/scope',
        body: {'direction': link.direction, 'kind': kind, 'tools': tools},
        parse: (j) => EmbassyLinkOpResult.fromJson(
          NodeApi.map(NodeApi.map(j)['link']),
        ),
      );

  Future<NodeResult<List<EmbassyPolicy>>> policies() => send(
        'GET',
        '/api/v1/policies',
        parse: (j) => [
          for (final item in NodeApi.list(j, 'policies'))
            EmbassyPolicy.fromJson(item),
        ],
      );

  Future<NodeResult<bool>> putPolicy(String peer, String tool, String mode) =>
      send(
        'PUT',
        '/api/v1/policies',
        body: {'peer': peer, 'tool': tool, 'mode': mode},
        parse: (j) => NodeApi.map(j)['policy'] != null,
      );

  Future<NodeResult<bool>> deletePolicy(int id) => send(
        'DELETE',
        '/api/v1/policies/$id',
        parse: (j) => NodeApi.map(j)['deleted'] == true,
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
