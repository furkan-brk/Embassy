// Outbox & Inbound delivery endpoints (F-UI-14, Plan §6.1):
// - GET /api/v1/outbox & POST /api/v1/outbox/{id}/retry (Operator retry)
// - GET /api/v1/inbound & /inbound/{id} (Operator + Officer)
// - GET /api/v1/inbound/{id}/download, POST /dispute, POST/DELETE /lore,
//   GET /inbound/lore/search (Officer-only).
import '../../model/node/node_delivery_models.dart';
import '../../model/node/node_models.dart';
import 'node_api.dart';

extension NodeDeliveryApi on NodeApi {
  Future<NodeResult<List<NodeOutboxEnvelope>>> outbox() => send(
        'GET',
        '/api/v1/outbox',
        parse: (j) => [
          for (final e in NodeApi.list(j, 'envelopes'))
            NodeOutboxEnvelope.fromJson(e),
        ],
      );

  Future<NodeResult<String>> retryOutbox(String envelopeId) => send(
        'POST',
        '/api/v1/outbox/${Uri.encodeComponent(envelopeId)}/retry',
        body: const <String, dynamic>{},
        parse: (j) =>
            normalizeOutboxStatus('${NodeApi.map(j)['status'] ?? ''}'),
      );

  Future<NodeResult<List<NodeInboundReport>>> inboundReports() => send(
        'GET',
        '/api/v1/inbound',
        parse: (j) => [
          for (final r in NodeApi.list(j, 'reports'))
            NodeInboundReport.fromJson(r),
        ],
      );

  Future<NodeResult<NodeInboundReport>> inboundReport(String reportId) => send(
        'GET',
        '/api/v1/inbound/${Uri.encodeComponent(reportId)}',
        parse: (j) => NodeInboundReport.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<NodeInboundDownload>> previewInbound(String reportId) =>
      send(
        'GET',
        '/api/v1/inbound/${Uri.encodeComponent(reportId)}/preview',
        parse: (j) => NodeInboundDownload.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<NodeInboundDownload>> downloadInbound(String reportId) =>
      send(
        'GET',
        '/api/v1/inbound/${Uri.encodeComponent(reportId)}/download',
        parse: (j) => NodeInboundDownload.fromJson(NodeApi.map(j)),
      );

  static String _excel(String id, bool inbound) =>
      '/api/v1/${inbound ? 'inbound' : 'approvals'}'
      '/${Uri.encodeComponent(id)}/xlsx';

  /// The Excel copy of a report (Officer only).
  Future<NodeResult<NodeExcelFile>> reportExcel(
    String reportId, {
    bool inbound = false,
  }) =>
      send(
        'GET',
        _excel(reportId, inbound),
        parse: (j) => NodeExcelFile.fromJson(NodeApi.map(j)),
      );

  /// The path of a page that shows the Excel copy for a few minutes.
  Future<NodeResult<String>> openReportExcel(
    String reportId, {
    bool inbound = false,
  }) =>
      send(
        'POST',
        '${_excel(reportId, inbound)}/view',
        body: const <String, dynamic>{},
        parse: (j) => '${NodeApi.map(j)['url'] ?? ''}',
      );

  /// Two-step manual dispute for an inbound report (`F-DLV-09`).
  /// Without [signature], returns the `ManualDispute` EIP-712 challenge (or a
  /// direct result in mock mode); with [signature] & [deadline], submits it.
  Future<NodeResult<NodeDisputeStep>> disputeInbound(
    String reportId, {
    required String reason,
    String signature = '',
    int deadline = 0,
  }) =>
      send(
        'POST',
        '/api/v1/inbound/${Uri.encodeComponent(reportId)}/dispute',
        body: {
          'reason': reason,
          if (signature.isNotEmpty) 'signature': signature,
          if (deadline > 0) 'deadline': deadline,
        },
        parse: (j) => NodeDisputeStep.fromJson(NodeApi.map(j)),
        timeout: signature.isEmpty ? null : NodeApi.chainTimeout,
      );

  Future<NodeResult<NodeLoreResult>> addInboundLore(String reportId) => send(
        'POST',
        '/api/v1/inbound/${Uri.encodeComponent(reportId)}/lore',
        body: const <String, dynamic>{},
        parse: (j) => NodeLoreResult.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<NodeLoreResult>> removeInboundLore(String reportId) => send(
        'DELETE',
        '/api/v1/inbound/${Uri.encodeComponent(reportId)}/lore',
        parse: (j) => NodeLoreResult.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<List<NodeLoreChunk>>> searchInboundLore(String query) =>
      send(
        'GET',
        '/api/v1/inbound/lore/search',
        query: {'q': query},
        parse: (j) => [
          for (final c in NodeApi.list(j, 'chunks')) NodeLoreChunk.fromJson(c),
        ],
      );
}
