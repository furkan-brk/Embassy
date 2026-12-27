// The user's workspaces and the products they may open.
import 'dart:convert';
import 'dart:math';

import 'package:agent_tale_core/network/api_client.dart';
import 'package:agent_tale_core/network/api_constants.dart';
import 'package:agent_tale_core/network/api_service.dart';
import 'package:agent_tale_core/storage/local_kv_store.dart';
import 'package:get/get.dart';

enum WorkspaceProduct {
  agentTale('agent-tale', 'Agent Tale'),
  finter('finter', 'Finter'),
  embassy('embassy', 'Embassy');

  const WorkspaceProduct(this.id, this.label);
  final String id;
  final String label;
}

class WorkspaceMembership {
  const WorkspaceMembership(this.id, this.name, this.products);

  factory WorkspaceMembership.fromJson(Map<String, dynamic> json) {
    final products = json['products'] as List<dynamic>;
    return WorkspaceMembership(
      json['id'] as String,
      json['name'] as String,
      WorkspaceProduct.values.where((p) => products.contains(p.id)).toList(),
    );
  }

  final String id;
  final String name;
  final List<WorkspaceProduct> products;
}

typedef WorkspaceChoice = ({String workspace, WorkspaceProduct product});

class WorkspaceDirectory {
  const WorkspaceDirectory(
    this.node,
    this.memberships, {
    this.nodeProducts = const [],
  });

  final String? node;
  final List<WorkspaceMembership> memberships;
  final List<WorkspaceProduct> nodeProducts;

  bool get managed => node != null;
}

class WorkspaceApi {
  WorkspaceApi([ApiClient? client]) : _client = client ?? ApiService.instance;

  final ApiClient _client;
  static const _base = '${ApiConstants.apiV1}/workspaces';

  Future<WorkspaceDirectory> list(String authorization) async {
    final json = await _client.getJson<Map<String, dynamic>>(
      _base,
      headers: {'Authorization': authorization},
    );
    final String? node =
        json['managed'] == false ? null : json['node_id'] as String;
    return WorkspaceDirectory(
      node,
      (json['workspaces'] as List<dynamic>)
          .cast<Map<String, dynamic>>()
          .map(WorkspaceMembership.fromJson)
          .toList(),
      nodeProducts: WorkspaceProduct.values.where((p) {
        return (json['node_products'] as List<dynamic>? ?? []).contains(p.id);
      }).toList(),
    );
  }

  Future<String> personal(String authorization) async {
    final json = await _client.putJson<Map<String, dynamic>>(
      '$_base/personal',
      headers: {'Authorization': authorization},
    );
    return json['id'] as String;
  }

  Future<String> organization(
    String authorization,
    String name,
    String request, {
    WorkspaceProduct? product,
  }) async {
    final json = await _client.putJson<Map<String, dynamic>>(
      '$_base/organizations/setup/$request',
      headers: {'Authorization': authorization},
      body: {'name': name, if (product != null) 'product': product.id},
    );
    return json['id'] as String;
  }

  Future<String> accept(String authorization, String token) async {
    final json = await _client.postJson<Map<String, dynamic>>(
      '$_base/invitations/accept',
      headers: {'Authorization': authorization},
      body: {'token': token},
    );
    return json['id'] as String;
  }
}

enum WorkspaceAccessStatus { loading, legacy, choose, ready, failed }

class WorkspaceAccessController extends GetxController {
  WorkspaceAccessController({WorkspaceApi? api, this.onlyProduct})
      : api = api ?? WorkspaceApi();

  final WorkspaceApi api;
  final WorkspaceProduct? onlyProduct;
  final status = WorkspaceAccessStatus.loading.obs;
  final memberships = <WorkspaceMembership>[].obs;
  final selection = Rxn<WorkspaceChoice>();
  final nodeProducts = <WorkspaceProduct>[].obs;
  final working = false.obs;
  final actionFailed = false.obs;
  String? _authorization;
  String? _preferenceKey;
  int _generation = 0;
  ({String name, WorkspaceProduct? product, String id})? _organizationRequest;

  List<WorkspaceProduct> products(WorkspaceMembership membership) =>
      membership.products
          .where((p) => onlyProduct == null || p == onlyProduct)
          .toList();

  bool allows(WorkspaceChoice choice) => memberships.any(
        (m) => m.id == choice.workspace && products(m).contains(choice.product),
      );

  Future<void> session(String? authorization) async {
    if (_authorization == authorization) return;
    _authorization = authorization;
    _organizationRequest = null;
    working.value = false;
    actionFailed.value = false;
    await refresh();
  }

  @override
  Future<void> refresh({String? workspace}) async {
    final generation = ++_generation;
    final authorization = _authorization;
    status.value = WorkspaceAccessStatus.loading;
    selection.value = null;
    memberships.clear();
    nodeProducts.clear();
    _preferenceKey = null;
    if (authorization == null) return;
    try {
      final directory =
          await api.list(authorization).timeout(const Duration(seconds: 12));
      final key = _workspacePreference(
        authorization,
        directory.node,
        onlyProduct,
      );
      String? saved;
      if (key != null && workspace == null) {
        try {
          saved = await LocalKvStore.instance.getString(key);
        } catch (_) {
          // A preference is optional when browser storage is unavailable.
        }
      }
      if (_generation != generation) return;
      _preferenceKey = key;
      memberships.assignAll(directory.memberships);
      nodeProducts.assignAll(
        directory.nodeProducts.where(
          (p) => onlyProduct == null || p == onlyProduct,
        ),
      );
      if (!directory.managed) {
        status.value = WorkspaceAccessStatus.legacy;
        return;
      }
      final choices = [
        for (final membership in memberships)
          for (final product in products(membership))
            (workspace: membership.id, product: product),
      ];
      final restored = choices
          .where(
            (option) =>
                saved == jsonEncode([option.workspace, option.product.id]),
          )
          .firstOrNull;
      final available = workspace == null
          ? choices
          : choices.where((option) => option.workspace == workspace).toList();
      if (restored != null) {
        choose(restored);
      } else if (available.length == 1 &&
          (workspace != null || memberships.length == 1)) {
        choose(available.single);
      } else {
        status.value = WorkspaceAccessStatus.choose;
      }
    } catch (_) {
      if (generation == _generation) {
        status.value = WorkspaceAccessStatus.failed;
      }
    }
  }

  void choose(WorkspaceChoice choice) {
    if (!allows(choice)) return;
    selection.value = choice;
    status.value = WorkspaceAccessStatus.ready;
    final key = _preferenceKey;
    if (key != null) _savePreference(key, choice);
  }

  Future<void> _savePreference(String key, WorkspaceChoice choice) async {
    try {
      await LocalKvStore.instance.setString(
        key,
        jsonEncode([choice.workspace, choice.product.id]),
      );
    } catch (_) {
      // Storage failure does not affect this session.
    }
  }

  Future<void> createPersonal() => _change(api.personal);

  Future<void> createOrganization(String name, {WorkspaceProduct? product}) {
    final cleanName = name.trim();
    var request = _organizationRequest;
    if (request == null ||
        request.name != cleanName ||
        request.product != product) {
      request = (name: cleanName, product: product, id: _requestId());
      _organizationRequest = request;
    }
    final id = request.id;
    return _change(
      (authorization) =>
          api.organization(authorization, cleanName, id, product: product),
    );
  }

  Future<void> acceptInvite(String token) =>
      _change((authorization) => api.accept(authorization, token.trim()));

  Future<void> _change(Future<String> Function(String) submit) async {
    final authorization = _authorization;
    if (working.value || authorization == null) return;
    working.value = true;
    actionFailed.value = false;
    try {
      final id =
          await submit(authorization).timeout(const Duration(seconds: 12));
      if (_authorization == authorization && !isClosed) {
        await refresh(workspace: id);
      }
    } catch (_) {
      if (_authorization == authorization && !isClosed) {
        actionFailed.value = true;
      }
    } finally {
      if (_authorization == authorization && !isClosed) working.value = false;
    }
  }

  @override
  void onClose() {
    _generation++;
    super.onClose();
  }
}

String? _workspacePreference(
  String authorization,
  String? node,
  WorkspaceProduct? onlyProduct,
) {
  if (node == null) return null;
  final parts = authorization.split('.');
  if (parts.length != 3) return null;
  try {
    final claims = jsonDecode(
      utf8.decode(base64Url.decode(base64Url.normalize(parts[1]))),
    );
    final wallet = claims is Map ? claims['wallet'] : null;
    if (wallet is! String || wallet.isEmpty) return null;
    return 'platform.workspace.${jsonEncode([
          ApiConstants.baseUrl,
          node,
          wallet.toLowerCase(),
          onlyProduct?.id,
        ])}';
  } on FormatException {
    return null;
  }
}

String _requestId() {
  final random = Random.secure();
  final bytes = List<int>.generate(16, (_) => random.nextInt(256));
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  final hex =
      bytes.map((byte) => byte.toRadixString(16).padLeft(2, '0')).join();
  return '${hex.substring(0, 8)}-${hex.substring(8, 12)}-${hex.substring(12, 16)}-'
      '${hex.substring(16, 20)}-${hex.substring(20)}';
}
