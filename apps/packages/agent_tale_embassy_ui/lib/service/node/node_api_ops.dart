// Node API calls for setup, audit and the tool catalogue (F-UI-04..06).
import '../../model/node/node_models.dart';
import '../../model/node/node_ops_models.dart';
import '../../model/node/node_typed_data.dart';
import 'node_api.dart';

SetupStatus _setup(Object? j) => SetupStatus.fromJson(NodeApi.map(j));

extension NodeSetupApi on NodeApi {
  Future<NodeResult<SetupStatus>> setupInit(String passphrase) => send(
        'POST',
        '/api/v1/setup/init',
        body: {'passphrase': passphrase},
        parse: _setup,
      );

  Future<NodeResult<SetupStatus>> setupUnlock(String passphrase) => send(
        'POST',
        '/api/v1/setup/unlock',
        body: {'passphrase': passphrase},
        parse: _setup,
      );

  Future<NodeResult<SetupStatus>> setupKeys() =>
      send('POST', '/api/v1/setup/keys', body: const {}, parse: _setup);

  /// The RegisterNode typed data the owner wallet signs.
  Future<NodeResult<NodeTypedData>> setupOwnerTypedData(String owner) => send(
        'GET',
        '/api/v1/setup/owner-typed-data',
        query: {'owner': owner},
        parse: (j) =>
            NodeTypedData.fromJson(j) ??
            (throw const FormatException('owner typed data')),
      );

  Future<NodeResult<SetupStatus>> setupRegister({
    required String owner,
    required String displayName,
    required String blobEndpoint,
    required int deadline,
    required String ownerSig,
  }) =>
      send(
        'POST',
        '/api/v1/setup/register',
        body: {
          'owner': owner,
          'displayName': displayName,
          'blobEndpoint': blobEndpoint,
          'deadline': deadline,
          'ownerSig': ownerSig,
        },
        parse: _setup,
        timeout: NodeApi.chainTimeout,
      );
}

extension NodeOpsApi on NodeApi {
  /// [search] looks inside the other filters. [searchTypes] are the events
  /// whose readable name matches it, which the node cannot know.
  Future<NodeResult<NodeAuditPage>> audit({
    bool descending = false,
    int limit = 50,
    int? after,
    String type = '',
    String actor = '',
    String search = '',
    List<String> searchTypes = const [],
    String from = '',
    String to = '',
  }) =>
      send(
        'GET',
        '/api/v1/audit',
        query: {
          if (descending) 'order': 'desc',
          'limit': '$limit',
          if (after != null) 'after': '$after',
          if (type.isNotEmpty) 'type': type,
          if (actor.isNotEmpty) 'actor': actor,
          if (search.isNotEmpty) 'q': search,
          if (search.isNotEmpty && searchTypes.isNotEmpty)
            'q_types': searchTypes.join(','),
          if (from.isNotEmpty) 'from': from,
          if (to.isNotEmpty) 'to': to,
        },
        parse: (j) => NodeAuditPage.fromJson(NodeApi.map(j)),
      );

  /// Explicitly records one `AUDIT_VIEWED` entry when the user opens the
  /// audit screen (`FR-U1`). List refreshes and pagination never call this.
  Future<NodeResult<void>> recordAuditView() =>
      send('POST', '/api/v1/audit/view', body: const {}, parse: (_) {});

  /// Verifies the hash chain over `[fromIdx, toIdx]` (0 = unbounded) and
  /// compares the latest anchor against the finalized chain head (`F-STO-07`).
  Future<NodeResult<NodeAuditVerifyResult>> verifyAudit({
    int? fromIdx,
    int? toIdx,
  }) =>
      send(
        'POST',
        '/api/v1/audit/verify',
        body: {
          if (fromIdx != null && fromIdx > 0) 'from': fromIdx,
          if (toIdx != null && toIdx > 0) 'to': toIdx,
        },
        parse: (j) => NodeAuditVerifyResult.fromJson(NodeApi.map(j)),
        timeout: NodeApi.chainTimeout,
      );

  /// Exports matching entries signed with the node's Ed25519 key (`F-STO-09`).
  Future<NodeResult<NodeAuditExport>> exportAudit({
    String format = 'jsonl',
    String type = '',
    String actor = '',
    String agreement = '',
    String search = '',
    List<String> searchTypes = const [],
    String from = '',
    String to = '',
  }) =>
      send(
        'POST',
        '/api/v1/audit/export',
        body: {
          'format': format,
          if (type.isNotEmpty) 'type': type,
          if (actor.isNotEmpty) 'actor': actor,
          if (agreement.isNotEmpty) 'agreement': agreement,
          if (search.isNotEmpty) 'q': search,
          if (search.isNotEmpty && searchTypes.isNotEmpty)
            'q_types': searchTypes.join(','),
          if (from.isNotEmpty) 'from': from,
          if (to.isNotEmpty) 'to': to,
        },
        parse: (j) => NodeAuditExport.fromJson(NodeApi.map(j)),
        timeout: NodeApi.chainTimeout,
      );

  Future<NodeResult<NodeToolCatalog>> tools() => send(
        'GET',
        '/api/v1/mcp/tools',
        parse: (j) => NodeToolCatalog.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<NodeTool>> updateTool(
    String id, {
    String? dataClass,
    bool? agentEnabled,
  }) =>
      send(
        'PATCH',
        '/api/v1/mcp/tools/${Uri.encodeComponent(id)}',
        body: {
          if (dataClass != null) 'data_class': dataClass,
          if (agentEnabled != null) 'agent_enabled': agentEnabled,
        },
        parse: (j) => NodeTool.fromJson(NodeApi.map(j)),
      );

  /// Spec by URL or pasted text; [baseUri] makes it a new service.
  Future<NodeResult<NodeImportResult>> importSpec({
    String specUrl = '',
    String spec = '',
    String baseUri = '',
    String serviceId = '',
  }) =>
      send(
        'POST',
        '/api/v1/mcp/services/import',
        body: {
          if (specUrl.isNotEmpty) 'spec_url': specUrl,
          if (spec.isNotEmpty) 'spec': spec,
          if (baseUri.isNotEmpty) 'base_uri': baseUri,
          if (serviceId.isNotEmpty) 'service_id': serviceId,
        },
        parse: (j) => NodeImportResult.fromJson(NodeApi.map(j)),
        timeout: NodeApi.chainTimeout,
      );

  Future<NodeResult<Map<String, dynamic>>> confirmImport({
    required String previewId,
    required List<String> operations,
    required Map<String, String> classes,
  }) =>
      send(
        'POST',
        '/api/v1/mcp/services/import/confirm',
        body: {
          'preview_id': previewId,
          'operations': operations,
          'classes': classes,
        },
        parse: NodeApi.map,
      );

  Future<NodeResult<Map<String, dynamic>>> resyncNodeService(String id) => send(
        'POST',
        '/api/v1/mcp/services/${Uri.encodeComponent(id)}/resync',
        parse: NodeApi.map,
      );

  Future<NodeResult<Map<String, dynamic>>> setNodeServiceAuth(
    String id,
    String kind,
    String header,
    String value,
  ) =>
      send(
        'PUT',
        '/api/v1/mcp/services/${Uri.encodeComponent(id)}/auth',
        body: {
          'kind': kind,
          if (kind == 'header') 'header': header,
          if (kind != 'none') 'value': value,
        },
        parse: NodeApi.map,
      );

  Future<NodeResult<Map<String, dynamic>>> approveResync(NodePendingDiff d) =>
      send(
        'POST',
        '/api/v1/mcp/services/import/confirm',
        body: {
          'diff_id': d.id,
          if (d.service.isNotEmpty) 'service_id': d.service,
        },
        parse: NodeApi.map,
      );

  Future<NodeResult<List<NodeServiceCandidate>>> discoverServices({
    List<String> cidrs = const [],
    bool useDocker = false,
  }) =>
      send(
        'POST',
        '/api/v1/mcp/services/discover',
        body: {'cidrs': cidrs, 'use_docker': useDocker},
        parse: (j) => [
          for (final c in NodeApi.list(j, 'candidates'))
            NodeServiceCandidate.fromJson(c),
        ],
        timeout: NodeApi.chainTimeout,
      );

  Future<NodeResult<NodeToolTest>> testTool(
    String id,
    Map<String, dynamic> args, {
    bool confirmConfidential = false,
  }) =>
      send(
        'POST',
        '/api/v1/mcp/tools/${Uri.encodeComponent(id)}/test',
        body: {
          'args': args,
          if (confirmConfidential) 'confirm_confidential': true,
        },
        parse: (j) => NodeToolTest.fromJson(NodeApi.map(j)),
        timeout: NodeApi.chainTimeout,
      );
}
