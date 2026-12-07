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
  Future<NodeResult<NodeAuditPage>> audit({
    int limit = 50,
    int? after,
    String type = '',
    String actor = '',
  }) =>
      send(
        'GET',
        '/api/v1/audit',
        query: {
          'limit': '$limit',
          if (after != null) 'after': '$after',
          if (type.isNotEmpty) 'type': type,
          if (actor.isNotEmpty) 'actor': actor,
        },
        parse: (j) => NodeAuditPage.fromJson(NodeApi.map(j)),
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

  Future<NodeResult<Map<String, dynamic>>> approveResync(
    NodePendingDiff d,
  ) =>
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
