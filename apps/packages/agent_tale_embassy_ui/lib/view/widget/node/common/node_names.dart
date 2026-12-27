// Readable names for reports and organisations. Runs and approvals only carry
// ids, so the shell reads the agreements, templates and peers once and every
// screen below it looks names up here. Without a host the lookups are empty and
// screens keep showing short ids.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_settings_models.dart';
import '../../../../service/node/node_api_fed.dart';
import '../../../../service/node/node_api_settings.dart';
import '../../../../service/node/node_event_stream.dart';
import '../../../../service/node/node_session.dart';
import '../../../../service/node/node_wallet.dart';
import '../agreements/node_agreement_widgets.dart';
import '../shell/node_scope.dart';

String _hexKey(String v) {
  final s = v.trim().toLowerCase();
  return s.startsWith('0x') ? s.substring(2) : s;
}

class NodeNames {
  const NodeNames({
    this.selfName = '',
    this.chainId = 0,
    this.agreements = const {},
    this.templates = const {},
    this.peers = const {},
    this.directory = const {},
  });

  /// This node's registered display name.
  final String selfName;

  /// 0 while unknown.
  final int chainId;

  /// Agreements and templates are keyed by lower-case hex without `0x`,
  /// peers and directory by lower-case wallet.
  final Map<String, NodeAgreement> agreements;
  final Map<String, NodeTemplate> templates;
  final Map<String, NodePeer> peers;
  final Map<String, NodeDirectoryEntry> directory;

  static NodeNames of(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<_NodeNamesScope>()?.names ??
      const NodeNames();

  /// The explorer only knows the Monad testnet; a local chain has no page.
  bool get hasExplorer => chainId == 0 || chainId == kMonadTestnetChainId;

  NodeAgreement? agreement(String id) => agreements[_hexKey(id)];

  /// Display name of [wallet], or its short address.
  String peer(String wallet, {String fallbackName = ''}) =>
      nodeResolvePeerLabel(
        wallet,
        fallbackName: fallbackName,
        peers: peers,
        directory: directory,
      );

  /// Name of the other organisation on an agreement; empty when unknown.
  String organisation(String agreementId) {
    final a = agreement(agreementId);
    if (a == null) return '';
    final wallet = a.counterparty.isNotEmpty
        ? a.counterparty
        : a.isProvider
            ? a.requester
            : a.provider;
    final name = peer(wallet, fallbackName: a.counterpartyName);
    return name.startsWith('0x') || name == '—' ? '' : name;
  }

  /// Template name of a report; empty when unknown.
  String template({String templateHash = '', String agreementId = ''}) {
    final a = agreement(agreementId);
    final hash = templateHash.isNotEmpty ? templateHash : a?.templateHash ?? '';
    final name = hash.isEmpty ? '' : templates[_hexKey(hash)]?.name ?? '';
    return name.isNotEmpty ? name : a?.templateName ?? '';
  }

  /// "Template · Organisation · 18 Dec", or null when the template is unknown.
  String? report(
    BuildContext context, {
    String agreementId = '',
    String templateHash = '',
    DateTime? at,
  }) {
    final name = template(templateHash: templateHash, agreementId: agreementId);
    if (name.isEmpty) return null;
    final org = organisation(agreementId);
    return [
      name,
      if (org.isNotEmpty) org,
      if (at != null)
        MaterialLocalizations.of(context).formatShortMonthDay(at.toLocal()),
    ].join(' · ');
  }

  /// Agreements that still say something about this node's side: a suspended,
  /// rejected or cancelled one does not.
  Iterable<NodeAgreement> get _standing => agreements.values.where(
        (a) =>
            !a.suspended &&
            a.effectiveStatus != 'rejected' &&
            a.effectiveStatus != 'cancelled',
      );

  /// Whether this node requests, or provides, in any standing agreement.
  bool get requests => _standing.any((a) => a.isRequester);
  bool get provides => _standing.any((a) => a.isProvider);

  /// This node's side of its agreements; empty before the first one.
  String side(BuildContext context) {
    final l = context.l10n;
    return requests && provides
        ? l.embassyNodeSideBoth
        : requests
            ? l.embassyNodeSideRequester
            : provides
                ? l.embassyNodeSideProvider
                : '';
  }
}

class _NodeNamesScope extends InheritedWidget {
  const _NodeNamesScope({required this.names, required super.child});
  final NodeNames names;

  @override
  bool updateShouldNotify(_NodeNamesScope old) => old.names != names;
}

/// Loads the names for the signed-in session and keeps them current.
class NodeNamesHost extends StatefulWidget {
  const NodeNamesHost({super.key, required this.child});
  final Widget child;

  @override
  State<NodeNamesHost> createState() => _NodeNamesHostState();
}

class _NodeNamesHostState extends State<NodeNamesHost> {
  NodeNames _names = const NodeNames();
  NodeLiveRefresher? _live;
  Object? _identity;
  int _request = 0;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final scope = NodeScope.of(context);
    final s = scope.session;
    final identity = (
      s,
      scope.events,
      s.address,
      s.chatGeneration,
      Object.hashAllUnordered(s.roles),
    );
    if (identity == _identity) return;
    _identity = identity;
    _names = const NodeNames();
    _live?.cancel();
    _live = NodeLiveRefresher(
      stream: scope.events,
      matches: (e) =>
          e.type.startsWith('agreement') ||
          e.type.startsWith('peer') ||
          e.type.startsWith('template') ||
          e.type.startsWith('node.'),
      onRefresh: _load,
    );
    _load();
  }

  @override
  void dispose() {
    _live?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    final request = ++_request;
    final NodeSession session = NodeScope.of(context).session;
    if (!session.signedIn) return;
    final api = session.api;
    final roles = session.roles;
    final readsAgreements = roles.any((r) => r != NodeRole.owner);
    final readsPeers = canReadNodePeers(roles);
    final (node, agreements, templates, peers, directory) = await (
      api.nodeIdentity(),
      readsAgreements
          ? api.agreements()
          : Future.value(const NodeResult<List<NodeAgreement>>.ok([])),
      readsAgreements
          ? api.templates()
          : Future.value(const NodeResult<List<NodeTemplate>>.ok([])),
      readsPeers
          ? api.peers()
          : Future.value(const NodeResult<List<NodePeer>>.ok([])),
      readsPeers
          ? api.directory()
          : Future.value(const NodeResult<NodeDirectory>.ok(null)),
    ).wait;
    if (!mounted || request != _request) return;
    final NodeIdentitySummary? self = node.data;
    // A failed read keeps the names already on screen.
    setState(
      () => _names = NodeNames(
        selfName: self?.displayName ?? _names.selfName,
        chainId: self?.chainId ?? _names.chainId,
        agreements: !agreements.ok
            ? _names.agreements
            : {for (final a in agreements.data!) _hexKey(a.id): a},
        templates: !templates.ok
            ? _names.templates
            : {for (final t in templates.data!) _hexKey(t.templateHash): t},
        peers: !peers.ok
            ? _names.peers
            : {for (final p in peers.data!) p.wallet.toLowerCase(): p},
        directory: !directory.ok
            ? _names.directory
            : {
                for (final n
                    in directory.data?.nodes ?? const <NodeDirectoryEntry>[])
                  n.node: n,
              },
      ),
    );
  }

  @override
  Widget build(BuildContext context) =>
      _NodeNamesScope(names: _names, child: widget.child);
}
