// Officer approval queue and signed report decision calls (F-UI-13,
// F-DLV-01..03, SDD Fig 22).
import '../../model/node/node_approval_models.dart';
import '../../model/node/node_models.dart';
import '../../model/node/node_run_models.dart';
import 'node_api.dart';

extension NodeApprovalsApi on NodeApi {
  /// Paginated pending approvals (`GET /api/v1/approvals?page=&size=`,
  /// Officer only).
  Future<NodeResult<NodeApprovalPage>> approvals({
    String status = 'pending',
    int page = 1,
    int size = 20,
  }) =>
      send(
        'GET',
        '/api/v1/approvals',
        query: {
          if (status != 'pending') 'status': status,
          'page': '$page',
          'size': '$size',
        },
        parse: (j) => NodeApprovalPage.fromJson(
          NodeApi.map(j),
          fallbackPage: page,
          fallbackSize: size,
        ),
      );

  /// Report review payload (`GET /api/v1/approvals/{reportId}`, Officer only).
  /// When [summaryOnly] is true (used by `main_mobile.dart`, F-MOB-03), the
  /// node omits raw report content (`summary` / `outputJson`) and returns only
  /// agreement, template, verification badges, and `contentHash`.
  Future<NodeResult<NodeRun>> approval(
    String reportId, {
    bool summaryOnly = false,
  }) =>
      send(
        'GET',
        '/api/v1/approvals/${Uri.encodeComponent(reportId)}',
        query: summaryOnly ? const {'view': 'summary'} : null,
        parse: (j) => NodeRun.fromJson(NodeApi.map(j)),
      );

  /// Two-step Officer report decision (`POST /api/v1/approvals/{reportId}/decision`):
  /// - Without [signature], the node returns `needsSignature: true` + `toSign`
  ///   (EIP-712 `ReportApproval` for `approve` or `ReportDecision` for `reject`
  ///   / `reject_rerun`).
  /// - With [signature], [deadline], and optional mobile [deviceId], the node
  ///   verifies the Officer signature, audits `device_id`, and anchors/rejects.
  Future<NodeResult<NodeApprovalDecisionStep>> decideApproval(
    String reportId,
    String decision, {
    bool rerun = false,
    String reason = '',
    String signature = '',
    int deadline = 0,
    String deviceId = '',
  }) =>
      send(
        'POST',
        '/api/v1/approvals/${Uri.encodeComponent(reportId)}/decision',
        body: {
          'decision': decision,
          if (rerun) 'rerun': true,
          if (reason.isNotEmpty) 'reason': reason,
          if (signature.isNotEmpty) 'signature': signature,
          if (deadline > 0) 'deadline': deadline,
          if (deviceId.trim().isNotEmpty) 'device_id': deviceId.trim(),
        },
        parse: (j) {
          final m = NodeApi.map(j);
          if (m['needsSignature'] == true && m['toSign'] is Map) {
            return NodeApprovalDecisionStep.challenge(
              NodeApprovalSigningRequest.fromJson(
                Map<String, dynamic>.from(m['toSign'] as Map),
              ),
            );
          }
          final rep = m['report'] is Map<String, dynamic>
              ? NodeRun.fromJson(m['report'] as Map<String, dynamic>)
              : null;
          final next = m['rerun'] is Map<String, dynamic>
              ? NodeRun.fromJson(m['rerun'] as Map<String, dynamic>)
              : null;
          return NodeApprovalDecisionStep.done(
            decision:
                m['decision'] is String ? m['decision'] as String : decision,
            report: rep,
            rerun: next,
          );
        },
        timeout: signature.isEmpty ? null : NodeApi.chainTimeout,
      );
}
