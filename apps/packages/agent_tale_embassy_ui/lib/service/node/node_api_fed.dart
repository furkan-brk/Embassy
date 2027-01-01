// Node federation calls (F-UI-07..11): peers and the Registry directory,
// report templates, agreements and the Officer's signed decisions.
import 'dart:convert';
import 'dart:typed_data';

import '../../model/node/node_fed_models.dart';
import '../../model/node/node_models.dart';
import 'node_api.dart';

extension NodeFedApi on NodeApi {
  // ── Peers & directory ────────────────────────────────────────────────────

  Future<NodeResult<List<NodePeer>>> peers() => send(
        'GET',
        '/api/v1/peers',
        parse: (j) => [
          for (final p in NodeApi.list(j, 'peers')) NodePeer.fromJson(p),
        ],
      );

  Future<NodeResult<NodeDirectory>> directory() => send(
        'GET',
        '/api/v1/directory',
        parse: (j) => NodeDirectory.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<void>> pairPeer(String wallet, {String endpoint = ''}) =>
      send(
        'POST',
        '/api/v1/peers/pair',
        body: {'wallet': wallet, if (endpoint.isNotEmpty) 'endpoint': endpoint},
        timeout: NodeApi.chainTimeout,
      );

  Future<NodeResult<void>> confirmPeer(String wallet, {bool accept = true}) =>
      send(
        'POST',
        '/api/v1/peers/${Uri.encodeComponent(wallet)}/confirm',
        body: {'accept': accept},
      );

  Future<NodeResult<void>> revokePeer(String wallet) => send(
        'POST',
        '/api/v1/peers/${Uri.encodeComponent(wallet)}/revoke',
        body: const <String, dynamic>{},
      );

  // ── Templates ────────────────────────────────────────────────────────────

  Future<NodeResult<Map<String, dynamic>>> templateWorkspace([
    Map<String, dynamic>? body,
  ]) =>
      send(
        body == null ? 'GET' : 'POST',
        '/api/v1/templates/workspace',
        body: body,
        parse: NodeApi.map,
      );
  Future<NodeResult<List<NodeTemplate>>> templates() => send(
        'GET',
        '/api/v1/templates',
        parse: (j) => [
          for (final t in NodeApi.list(j, 'templates'))
            NodeTemplate.fromJson(t),
        ],
      );

  Future<NodeResult<List<NodeTemplate>>> templateVersions(String id) => send(
        'GET',
        '/api/v1/templates/${Uri.encodeComponent(id)}/versions',
        parse: (j) => [
          for (final t in NodeApi.list(j, 'versions')) NodeTemplate.fromJson(t),
        ],
      );

  /// Columns and types read from an example CSV or XLSX file. The node keeps
  /// neither the file nor the draft.
  Future<NodeResult<NodeTemplateDraft>> templateFromFile(
    String filename,
    Uint8List bytes, {
    String sheet = '',
    int headerRow = 0,
  }) =>
      send(
        'POST',
        '/api/v1/templates/from-file',
        body: {
          'filename': filename,
          'content': base64Encode(bytes),
          if (sheet.isNotEmpty) 'sheet': sheet,
          if (headerRow > 0) 'headerRow': headerRow,
        },
        timeout: const Duration(seconds: 60),
        parse: (j) => NodeTemplateDraft.fromJson(NodeApi.map(j)),
      );

  /// A new template, or a new version when [definition]'s templateId exists.
  /// [example] is validated against the schema and not stored.
  Future<NodeResult<NodeTemplate>> saveTemplate(
    Map<String, dynamic> definition, {
    Object? example,
  }) =>
      send(
        'POST',
        '/api/v1/templates',
        body: {...definition, if (example != null) 'example': example},
        parse: (j) => NodeTemplate.fromJson(NodeApi.map(j)),
      );

  // ── Agreements ───────────────────────────────────────────────────────────

  Future<NodeResult<List<NodeAgreement>>> agreements({
    String status = '',
    String counterparty = '',
  }) =>
      send(
        'GET',
        '/api/v1/agreements',
        query: {
          if (status.isNotEmpty) 'status': status,
          if (counterparty.isNotEmpty) 'counterparty': counterparty,
        },
        parse: (j) => [
          for (final a in NodeApi.list(j, 'agreements'))
            NodeAgreement.fromJson(a),
        ],
      );

  Future<NodeResult<NodeAgreement>> agreement(String id) => send(
        'GET',
        '/api/v1/agreements/${Uri.encodeComponent(id)}',
        parse: (j) => NodeAgreement.fromJson(NodeApi.map(j)),
      );

  Future<NodeResult<NodeDraft>> draftAgreement(NodeDraftRequest req) => send(
        'POST',
        '/api/v1/agreements/drafts',
        body: req.toJson(),
        parse: (j) => NodeDraft.fromJson(NodeApi.map(j)),
      );

  /// Proposes the reviewed draft on-chain with the Officer's signature.
  Future<NodeResult<NodeAgreement>> proposeAgreement(
    NodeDraftRequest req,
    NodeDraft draft,
    String officerSig,
  ) =>
      send(
        'POST',
        '/api/v1/agreements',
        body: {
          ...req.toJson(),
          'agreement_id': draft.agreementId,
          // Part of the signed terms: left at 0 the node uses its own clock,
          // and the rebuilt terms no longer match the signature.
          'valid_from': draft.terms['validFrom'] ?? 0,
          'deadline': draft.deadline,
          'officer_sig': officerSig,
        },
        parse: (j) => NodeAgreement.fromJson(NodeApi.map(j)),
        timeout: NodeApi.chainTimeout,
      );

  /// One decision step. Without [officerSig] the node answers with the
  /// message to sign ([NodeDecisionChallenge]); with it, the agreement.
  Future<NodeResult<NodeDecisionStep>> decideAgreement(
    String id,
    String decision, {
    String officerSig = '',
    int deadline = 0,
    String reason = '',
    Map<String, dynamic>? change,
  }) {
    final path = switch (decision) {
      'withdraw' => 'withdraw',
      'request_cancellation' => 'cancel-request',
      'change_request' => 'change-request',
      _ => 'decision',
    };
    return send(
      'POST',
      '/api/v1/agreements/${Uri.encodeComponent(id)}/$path',
      body: {
        if (path == 'decision') 'decision': decision,
        if (officerSig.isNotEmpty) 'officer_sig': officerSig,
        if (deadline > 0) 'deadline': deadline,
        if (reason.isNotEmpty) 'reason': reason,
        if (change != null && change.isNotEmpty) 'change': change,
      },
      parse: (j) {
        final m = NodeApi.map(j);
        final c = NodeDecisionChallenge.fromJson(m);
        return c != null
            ? NodeDecisionStep.challenge(c)
            : NodeDecisionStep.done(NodeAgreement.fromJson(m));
      },
      timeout: officerSig.isEmpty ? null : NodeApi.chainTimeout,
    );
  }

  /// Toggles local Lore indexing permission for a requester agreement
  /// (`PATCH /api/v1/agreements/{id}/lore`, Officer-only, UC-25).
  Future<NodeResult<bool>> setAgreementLore(
    String id, {
    required bool enabled,
  }) =>
      send(
        'PATCH',
        '/api/v1/agreements/${Uri.encodeComponent(id)}/lore',
        body: {'enabled': enabled},
        parse: (j) {
          final m = NodeApi.map(j);
          if (m['lore_enabled'] is bool) return m['lore_enabled'] as bool;
          if (m['loreEnabled'] is bool) return m['loreEnabled'] as bool;
          return enabled;
        },
      );
}

/// Either the message to sign or the decided agreement.
class NodeDecisionStep {
  const NodeDecisionStep.challenge(NodeDecisionChallenge this.challenge)
      : agreement = null;
  const NodeDecisionStep.done(NodeAgreement this.agreement) : challenge = null;
  final NodeDecisionChallenge? challenge;
  final NodeAgreement? agreement;
}
