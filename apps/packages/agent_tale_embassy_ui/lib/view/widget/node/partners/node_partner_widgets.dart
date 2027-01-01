// Partner nodes and report templates panels of the agreements page
// (F-UI-07, F-UI-08): pairing with a Registry node, confirming or revoking
// a pairing, and editing report template versions.
import 'dart:convert';
import 'dart:typed_data';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api_fed.dart';
import '../../../../service/node/node_event_stream.dart';
import '../common/embassy_error_note.dart';
import '../common/node_design.dart';
import '../common/node_feedback.dart';
import '../jobs/node_run_widgets.dart';
import '../shell/node_role_labels.dart';
import '../shell/node_scope.dart';
import 'node_partner_dialogs.dart';

part 'node_template_columns.dart';
part 'node_template_diff.dart';
part 'node_template_editor.dart';
part 'node_template_examples.dart';
part 'node_template_version_detail.dart';
part 'node_templates_panel.dart';

String nodeTrustLabel(BuildContext context, PeerTrust t) {
  final l = context.l10n;
  return switch (t) {
    PeerTrust.pending => l.embassyPeerTrustPending,
    PeerTrust.trusted => l.embassyPeerTrustTrusted,
    PeerTrust.revoked => l.embassyPeerTrustRevoked,
    PeerTrust.rejected => l.embassyPeerTrustRejected,
    PeerTrust.unknown => '—',
  };
}

Color nodeTrustColor(AppColors c, PeerTrust t) => switch (t) {
      PeerTrust.trusted => c.success,
      PeerTrust.pending => c.warning,
      PeerTrust.revoked || PeerTrust.rejected => c.error,
      PeerTrust.unknown => c.textM,
    };

/// Peers and the Registry directory. Operators pair, confirm and revoke;
/// Officers propose agreements; both see how many agreements a partner has.
class NodePartnersPanel extends StatefulWidget {
  const NodePartnersPanel({
    super.key,
    required this.canManage,
    this.addTrigger,
    this.onPropose,
    this.onOpenAgreements,
  });
  final bool canManage;

  /// The page header owns the "Add partner" button and fires this.
  final Listenable? addTrigger;

  /// Starts a proposal with a trusted partner; null hides the action.
  final ValueChanged<NodePeer>? onPropose;

  /// Lists the agreements of one partner.
  final ValueChanged<NodePeer>? onOpenAgreements;

  @override
  State<NodePartnersPanel> createState() => _NodePartnersPanelState();
}

class _NodePartnersPanelState extends State<NodePartnersPanel> {
  List<NodePeer>? _peers;
  NodeDirectory? _dir;
  // Null while unknown: a failed read must not look like "no agreements".
  List<NodeAgreement>? _agreements;
  NodeError? _error;
  String _busy = '';
  NodePairRequest _draft = (wallet: '', endpoint: '');
  NodeLiveRefresher? _live;

  @override
  void initState() {
    super.initState();
    widget.addTrigger?.addListener(_add);
  }

  @override
  void didUpdateWidget(NodePartnersPanel oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.addTrigger != widget.addTrigger) {
      oldWidget.addTrigger?.removeListener(_add);
      widget.addTrigger?.addListener(_add);
    }
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_live == null) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: (e) =>
            e.type.startsWith('peer') || e.type.startsWith('agreement'),
        onRefresh: _load,
      );
      _load();
    }
  }

  @override
  void dispose() {
    widget.addTrigger?.removeListener(_add);
    _live?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    final api = NodeScope.of(context).session.api;
    final (p, d, a) = await (
      api.peers(),
      api.directory(),
      api.agreements(),
    ).wait;
    if (!mounted) return;
    final previous = _error;
    setState(() {
      _error = p.error ?? d.error;
      _peers = p.data ?? _peers;
      _dir = d.data ?? _dir;
      _agreements = a.data ?? _agreements;
    });
    if (_complete) {
      showEmbassyRefreshError(context, _error, previous: previous);
    }
  }

  bool get _complete => _peers != null && _dir != null;

  Future<bool> _act(String key, Future<NodeResult<void>> Function() f) async {
    setState(() => _busy = key);
    final r = await f();
    if (!mounted) return r.ok;
    setState(() => _busy = '');
    if (!r.ok) showEmbassyError(context, r.error!);
    if (r.ok) await _load();
    return r.ok;
  }

  Future<void> _add() async {
    if (!widget.canManage || !mounted || _busy.isNotEmpty) return;
    // The dialog compares the address with the directory.
    if (_dir == null) await _load();
    if (mounted) await _pair();
  }

  Future<void> _pair([String? wallet]) async {
    final api = NodeScope.of(context).session.api;
    final request = await showNodePairDialog(
      context,
      directory: _dir,
      wallet: wallet,
      draft: wallet == null ? _draft : (wallet: '', endpoint: ''),
    );
    if (!mounted || request == null || _busy.isNotEmpty) return;
    final ok = await _act(
      'pair:${request.wallet}',
      () => api.pairPeer(request.wallet, endpoint: request.endpoint),
    );
    // A failed pairing keeps what was typed for the next try.
    if (wallet == null) _draft = ok ? (wallet: '', endpoint: '') : request;
  }

  Future<void> _confirm(NodePeer peer) async {
    final api = NodeScope.of(context).session.api;
    final request = await showNodePairDialog(
      context,
      directory: _dir,
      wallet: peer.wallet,
      draft: (wallet: peer.wallet, endpoint: peer.endpoint),
      incoming: true,
    );
    if (!mounted || request == null || _busy.isNotEmpty) return;
    await _act('c:${peer.wallet}', () => api.confirmPeer(peer.wallet));
  }

  Future<void> _revoke(NodePeer peer) async {
    final api = NodeScope.of(context).session.api;
    setState(() => _busy = 'r:${peer.wallet}');
    final r = await api.agreements(counterparty: peer.wallet);
    if (!mounted) return;
    setState(() => _busy = '');
    // The same agreements the node suspends (embassyfed suspendAgreements).
    final open = r.data
        ?.where(
          (a) =>
              !a.suspended && (a.status == 'proposed' || a.status == 'active'),
        )
        .length;
    if (!await confirmNodePeerRevoke(context, peer: peer, open: open)) return;
    if (!mounted || _busy.isNotEmpty) return;
    await _act('r:${peer.wallet}', () => api.revokePeer(peer.wallet));
  }

  Widget? _agreementCount(BuildContext context, NodePeer peer) {
    final all = _agreements;
    if (all == null) return null;
    final l = context.l10n;
    final count = all.where((a) => sameHex(a.counterparty, peer.wallet)).length;
    if (count > 0 && widget.onOpenAgreements != null) {
      return TextLinkButton(
        label: l.embassyAgrCount(count),
        onPressed: () => widget.onOpenAgreements!(peer),
      );
    }
    if (count == 0 && peer.trust != PeerTrust.trusted) return null;
    return Text(
      count == 0 ? l.embassyPeerNoAgreements : l.embassyAgrCount(count),
      style: context.type.small,
    );
  }

  Widget _peerRow(BuildContext context, NodePeer p) {
    final l = context.l10n;
    final api = NodeScope.of(context).session.api;
    final idle = _busy.isEmpty;
    final trusted = p.trust == PeerTrust.trusted;
    final count = _agreementCount(context, p);
    return ListRow(
      key: ValueKey('peer-${p.wallet}'),
      adaptiveTrailing: true,
      title: p.label,
      subtitle: [
        shortAddress(p.wallet),
        if (p.endpoint.isNotEmpty) p.endpoint,
        if (p.awaitingUs) l.embassyPeerAwaiting,
      ].join(' · '),
      trailing: Wrap(
        spacing: AppSpacing.x8,
        runSpacing: AppSpacing.x8,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          if (!trusted)
            NodeStatusLabel(
              label: nodeTrustLabel(context, p.trust),
              color: nodeTrustColor(context.colors, p.trust),
            ),
          if (count != null) count,
          if (widget.canManage && p.awaitingUs) ...[
            TextLinkButton(
              label: l.embassyPeerConfirm,
              onPressed: idle ? () => _confirm(p) : null,
            ),
            TextLinkButton(
              label: l.embassyPeerDecline,
              destructive: true,
              onPressed: idle
                  ? () => _act(
                        'd:${p.wallet}',
                        () => api.confirmPeer(p.wallet, accept: false),
                      )
                  : null,
            ),
          ],
          if (trusted && widget.onPropose != null)
            SecondaryButton(
              label: l.embassyAgrProposeCta,
              size: AppButtonSize.compact,
              onPressed: idle ? () => widget.onPropose!(p) : null,
            ),
          if (trusted && widget.canManage)
            TextLinkButton(
              label: l.embassyPeerRevoke,
              destructive: true,
              onPressed: idle ? () => _revoke(p) : null,
            ),
        ],
      ),
    );
  }

  Widget _directoryRow(BuildContext context, NodeDirectoryEntry n) {
    final l = context.l10n;
    final trust = n.trust;
    final canPair =
        widget.canManage && !n.frozen && !n.compromised && !_dir!.stale;
    return ListRow(
      adaptiveTrailing: true,
      title: n.label,
      subtitle: [
        shortAddress(n.node),
        if (n.self) l.embassyPeerSelf,
        if (n.compromised) l.embassyPeerCompromised,
        if (n.frozen) l.embassyPeerFrozen,
      ].join(' · '),
      trailing: n.self
          ? null
          : trust != null
              ? NodeStatusLabel(
                  label: nodeTrustLabel(context, trust),
                  color: trust == PeerTrust.trusted
                      ? context.colors.textM
                      : nodeTrustColor(context.colors, trust),
                )
              : canPair
                  ? TextLinkButton(
                      label: l.embassyPeerPairThis,
                      onPressed: _busy.isEmpty ? () => _pair(n.node) : null,
                    )
                  : null,
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final peers = _peers;
    final dir = _dir;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_error != null && !_complete)
          EmbassyErrorNote(_error!, onRetry: _load),
        ModuleSection(
          label: l.embassyAgrTabPartners,
          topGap: AppSpacing.x20,
          child: peers == null
              ? _error != null
                  ? const SizedBox.shrink()
                  : const ModuleStateView(
                      kind: ModuleStateKind.loading,
                      eyebrow: '',
                    )
              : peers.isEmpty
                  ? ModuleStateView.inline(
                      kind: ModuleStateKind.empty,
                      message: l.embassyPeerEmpty,
                    )
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [for (final p in peers) _peerRow(context, p)],
                    ),
        ),
        if (dir != null)
          ModuleSection(
            label: l.embassyPeerDirectory,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (dir.stale)
                  InlineNote(
                    l.embassyPeerDirectoryStale(dir.ageSeconds),
                    tone: NoteTone.warn,
                  ),
                for (final n in dir.nodes) _directoryRow(context, n),
              ],
            ),
          ),
      ],
    );
  }
}
