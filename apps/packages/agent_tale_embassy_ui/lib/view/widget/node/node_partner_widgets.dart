// Partner nodes and report templates panels of the agreements page
// (F-UI-07, F-UI-08): pairing with a Registry node, confirming or revoking
// a pairing, and editing report template versions.
import 'dart:convert';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_fed.dart';
import '../../../service/node/node_event_stream.dart';
import 'embassy_error_note.dart';
import 'node_design.dart';
import 'node_feedback.dart';
import 'node_link_terms.dart';
import 'node_partner_dialogs.dart';
import 'node_role_labels.dart';
import 'node_scope.dart';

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
        runSpacing: AppSpacing.x6,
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
          topGap: AppSpacing.x16,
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

/// Report templates: latest versions, their hash checked here, and the
/// version editor (Officers).
class NodeTemplatesPanel extends StatefulWidget {
  const NodeTemplatesPanel({
    super.key,
    required this.canEdit,
    this.showCreateButton = true,
    this.createTrigger,
    this.onProposeWithTemplate,
  });
  final bool canEdit;

  /// When false, the parent page header owns the "New template" CTA and
  /// triggers [_edit] via [createTrigger].
  final bool showCreateButton;
  final Listenable? createTrigger;

  /// Optional callback to start a new agreement proposal pre-filled with a
  /// published template.
  final ValueChanged<NodeTemplate>? onProposeWithTemplate;

  @override
  State<NodeTemplatesPanel> createState() => _NodeTemplatesPanelState();
}

class _NodeTemplatesPanelState extends State<NodeTemplatesPanel> {
  List<NodeTemplate>? _list;
  NodeError? _error;

  @override
  void initState() {
    super.initState();
    widget.createTrigger?.addListener(_onCreateTrigger);
  }

  @override
  void didUpdateWidget(NodeTemplatesPanel oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.createTrigger != widget.createTrigger) {
      oldWidget.createTrigger?.removeListener(_onCreateTrigger);
      widget.createTrigger?.addListener(_onCreateTrigger);
    }
  }

  @override
  void dispose() {
    widget.createTrigger?.removeListener(_onCreateTrigger);
    super.dispose();
  }

  void _onCreateTrigger() {
    if (widget.canEdit && mounted) _edit();
  }

  Future<void> _showVersionDetail(
    NodeTemplate version,
    List<NodeTemplate> allVersions,
  ) async {
    await showNodeModalDialog<void>(
      context,
      maxWidth: 880,
      scrollable: false,
      showClose: false,
      contentPadding: EdgeInsets.zero,
      builder: (ctx) => NodeTemplateVersionDetail(
        version: version,
        allVersions: allVersions,
        onClose: () => Navigator.of(ctx).pop(),
      ),
    );
  }

  Future<void> _versions(NodeTemplate item) async {
    final result = await NodeScope.of(
      context,
    ).session.api.templateVersions(item.templateId);
    if (!mounted) return;
    if (!result.ok) {
      return showEmbassyError(context, result.error!);
    }
    final versions = [
      ...(result.data ?? const <NodeTemplate>[]),
    ]..sort((a, b) => b.version.compareTo(a.version));
    final list = versions.isEmpty ? [item] : versions;
    final latestVersion = list.first.version;
    await showNodeModalDialog<void>(
      context,
      maxWidth: 640,
      title: item.name.isNotEmpty ? item.name : item.templateId,
      actionsBuilder: (ctx) => [
        SecondaryButton(
          label: ctx.l10n.commonClose,
          size: AppButtonSize.compact,
          onPressed: () => Navigator.of(ctx).pop(),
        ),
      ],
      builder: (ctx) {
        final c = ctx.colors;
        return Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              embassyText(
                ctx,
                '${list.length} sürüm · Detay ve kıyas için bir sürüme tıklayın.',
                '${list.length} versions · Select a version to inspect and compare.',
              ),
              style: ctx.type.small,
            ),
            const Gap(AppSpacing.x12),
            for (final version in list)
              ListRow(
                key: ValueKey(
                  'tpl-ver-${version.templateId}-${version.version}',
                ),
                title:
                    'v${version.version} · ${version.name.isNotEmpty ? version.name : version.templateId}',
                subtitle: [
                  version.format.toUpperCase(),
                  '${version.maxBytes} B',
                  if (version.createdAt != null)
                    formatNodeLocalDateTime(version.createdAt),
                  if (version.templateHash.isNotEmpty)
                    shortAddress(version.templateHash),
                ].join(' · '),
                trailing: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    if (version.version == latestVersion) ...[
                      NodeStatusLabel(
                        label: embassyText(ctx, 'Güncel', 'Latest'),
                        color: c.success,
                      ),
                      const Gap(AppSpacing.x8),
                    ],
                    LineIcon(
                      LineIconGlyph.chevronRight,
                      size: 16,
                      color: c.textM,
                    ),
                  ],
                ),
                onTap: () => _showVersionDetail(version, list),
              ),
          ],
        );
      },
    );
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_list == null && _error == null) _load();
  }

  Future<void> _load() async {
    final api = NodeScope.of(context).session.api;
    final r = await api.templates();
    if (!mounted) return;
    final previous = _error;
    setState(() {
      _error = r.error;
      _list = r.data ?? _list;
    });
    if (_list != null) {
      showEmbassyRefreshError(context, r.error, previous: previous);
    }
  }

  Future<void> _edit([NodeTemplate? base]) async {
    final scope = NodeScope.of(context);
    final saved = await showNodeModalDialog<NodeTemplate>(
      context,
      maxWidth: 740,
      scrollable: false,
      showClose: false,
      contentPadding: EdgeInsets.zero,
      builder: (_) => NodeScope(
        session: scope.session,
        routePrefix: scope.routePrefix,
        events: scope.events,
        child: NodeTemplateEditor(base: base),
      ),
    );
    if (saved != null && mounted) {
      await _load();
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final list = _list;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_error != null && list == null)
          EmbassyErrorNote(_error!, onRetry: _load),
        ModuleSection(
          label: l.embassyAgrTabTemplates,
          topGap: AppSpacing.x16,
          trailing: widget.canEdit && widget.showCreateButton
              ? SecondaryButton(
                  label: l.embassyTplNew,
                  icon: LineIconGlyph.plus,
                  size: AppButtonSize.compact,
                  onPressed: _edit,
                )
              : null,
          child: list == null
              ? _error != null
                  ? const SizedBox.shrink()
                  : const ModuleStateView(
                      kind: ModuleStateKind.loading,
                      eyebrow: '',
                    )
              : list.isEmpty
                  ? ModuleStateView.inline(
                      kind: ModuleStateKind.empty,
                      message: l.embassyTplEmpty,
                    )
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        for (final t in list)
                          Padding(
                            padding:
                                const EdgeInsets.only(bottom: AppSpacing.x12),
                            child: NodePanel(
                              child: ListRow(
                                adaptiveTrailing: true,
                                title:
                                    t.name.isNotEmpty ? t.name : t.templateId,
                                subtitle: [
                                  t.templateId,
                                  l.embassyTplVersion(t.version),
                                  t.format.toUpperCase(),
                                  if (t.templateHash.isNotEmpty)
                                    shortAddress(t.templateHash),
                                ].join(' · '),
                                trailing: Wrap(
                                  spacing: AppSpacing.x8,
                                  runSpacing: AppSpacing.x6,
                                  crossAxisAlignment: WrapCrossAlignment.center,
                                  children: [
                                    TextLinkButton(
                                      label: embassyText(
                                        context,
                                        'Sürümler',
                                        'Versions',
                                      ),
                                      onPressed: () => _versions(t),
                                    ),
                                    if (!t.hashVerified)
                                      NodeStatusLabel(
                                        label: l.embassyTplHashBad,
                                        color: c.error,
                                        icon: LineIconGlyph.alertCircle,
                                      ),
                                    if (widget.canEdit &&
                                        widget.onProposeWithTemplate != null)
                                      SecondaryButton(
                                        label: l.embassyAgrProposeCta,
                                        size: AppButtonSize.compact,
                                        onPressed: () =>
                                            widget.onProposeWithTemplate!(t),
                                      ),
                                    if (widget.canEdit)
                                      TextLinkButton(
                                        label: l.embassyTplNewVersion,
                                        onPressed: () => _edit(t),
                                      ),
                                  ],
                                ),
                              ),
                            ),
                          ),
                      ],
                    ),
        ),
      ],
    );
  }
}

/// Extracts a deterministic map of `fieldName -> spec` (e.g. `integer*` for
/// required integer) from a JSON Schema or CSV template definition.
Map<String, String> extractTemplateFieldSpecs(NodeTemplate tpl) {
  final out = <String, String>{};
  if (tpl.format.toLowerCase() == 'csv') {
    final csv = tpl.definition['csv'];
    final cols = (csv is Map ? csv['columns'] : null) as List? ?? const [];
    for (final c in cols) {
      if (c is Map) {
        final name = '${c['name'] ?? ''}'.trim();
        if (name.isEmpty) continue;
        final type = '${c['type'] ?? 'string'}'.trim();
        final req = c['required'] == true ? '*' : '';
        out[name] = '$type$req';
      }
    }
    return out;
  }
  final schema = tpl.definition['schema'];
  if (schema is Map) {
    final props = schema['properties'];
    final requiredSet = {
      for (final r in (schema['required'] as List?) ?? const []) '$r',
    };
    if (props is Map) {
      for (final entry in props.entries) {
        final name = '${entry.key}'.trim();
        if (name.isEmpty) continue;
        final spec = entry.value;
        final type = spec is Map ? '${spec['type'] ?? 'any'}' : '$spec';
        final req = requiredSet.contains(name) ? '*' : '';
        out[name] = '$type$req';
      }
    }
  }
  return out;
}

/// Field-level difference between [selected] and [baseline].
({
  List<String> added,
  List<String> removed,
  List<({String name, String selectedSpec, String baselineSpec})> changed,
}) diffTemplateFields(NodeTemplate selected, NodeTemplate baseline) {
  final a = extractTemplateFieldSpecs(selected);
  final b = extractTemplateFieldSpecs(baseline);
  final added = <String>[];
  final removed = <String>[];
  final changed = <({String name, String selectedSpec, String baselineSpec})>[];
  final keys = {...a.keys, ...b.keys}.toList()..sort();
  for (final k in keys) {
    final inA = a[k];
    final inB = b[k];
    if (inA != null && inB == null) {
      added.add('$k: $inA');
    } else if (inA == null && inB != null) {
      removed.add('$k: $inB');
    } else if (inA != null && inB != null && inA != inB) {
      changed.add((name: k, selectedSpec: inA, baselineSpec: inB));
    }
  }
  return (added: added, removed: removed, changed: changed);
}

/// Line diff classification for side-by-side template schema comparison.
enum TemplateDiffKind { equal, added, removed }

/// One aligned row of a side-by-side template definition diff.
typedef TemplateDiffRow = ({
  int? leftLine,
  String? leftText,
  TemplateDiffKind leftKind,
  int? rightLine,
  String? rightText,
  TemplateDiffKind rightKind,
});

/// Computes an aligned side-by-side line diff between [selectedText] (left)
/// and [baselineText] (right) using LCS so added lines highlight green on the
/// left and removed lines highlight red on the right.
List<TemplateDiffRow> diffTemplateDefinitionLines(
  String selectedText,
  String baselineText,
) {
  final a = const LineSplitter().convert(selectedText);
  final b = const LineSplitter().convert(baselineText);
  final m = a.length;
  final n = b.length;
  final rows = <TemplateDiffRow>[];

  void flushHunk(
    List<(int, String)> added,
    List<(int, String)> removed,
  ) {
    final count = added.length > removed.length ? added.length : removed.length;
    for (var k = 0; k < count; k++) {
      final l = k < added.length ? added[k] : null;
      final r = k < removed.length ? removed[k] : null;
      rows.add(
        (
          leftLine: l?.$1,
          leftText: l?.$2,
          leftKind: l != null ? TemplateDiffKind.added : TemplateDiffKind.equal,
          rightLine: r?.$1,
          rightText: r?.$2,
          rightKind:
              r != null ? TemplateDiffKind.removed : TemplateDiffKind.equal,
        ),
      );
    }
    added.clear();
    removed.clear();
  }

  // Fallback for unusually large schemas to keep layout instantaneous.
  if (m * n > 250000) {
    final count = m > n ? m : n;
    for (var i = 0; i < count; i++) {
      final hasL = i < m;
      final hasR = i < n;
      final same = hasL && hasR && a[i] == b[i];
      rows.add(
        (
          leftLine: hasL ? i + 1 : null,
          leftText: hasL ? a[i] : null,
          leftKind:
              same || !hasL ? TemplateDiffKind.equal : TemplateDiffKind.added,
          rightLine: hasR ? i + 1 : null,
          rightText: hasR ? b[i] : null,
          rightKind:
              same || !hasR ? TemplateDiffKind.equal : TemplateDiffKind.removed,
        ),
      );
    }
    return rows;
  }

  final dp = List.generate(m + 1, (_) => List<int>.filled(n + 1, 0));
  for (var i = m - 1; i >= 0; i--) {
    for (var j = n - 1; j >= 0; j--) {
      if (a[i] == b[j]) {
        dp[i][j] = 1 + dp[i + 1][j + 1];
      } else {
        dp[i][j] = dp[i + 1][j] >= dp[i][j + 1] ? dp[i + 1][j] : dp[i][j + 1];
      }
    }
  }

  final pendingAdded = <(int, String)>[];
  final pendingRemoved = <(int, String)>[];
  var i = 0;
  var j = 0;
  while (i < m && j < n) {
    if (a[i] == b[j]) {
      if (pendingAdded.isNotEmpty || pendingRemoved.isNotEmpty) {
        flushHunk(pendingAdded, pendingRemoved);
      }
      rows.add(
        (
          leftLine: i + 1,
          leftText: a[i],
          leftKind: TemplateDiffKind.equal,
          rightLine: j + 1,
          rightText: b[j],
          rightKind: TemplateDiffKind.equal,
        ),
      );
      i++;
      j++;
    } else if (dp[i + 1][j] >= dp[i][j + 1]) {
      pendingAdded.add((i + 1, a[i]));
      i++;
    } else {
      pendingRemoved.add((j + 1, b[j]));
      j++;
    }
  }
  while (i < m) {
    pendingAdded.add((i + 1, a[i]));
    i++;
  }
  while (j < n) {
    pendingRemoved.add((j + 1, b[j]));
    j++;
  }
  if (pendingAdded.isNotEmpty || pendingRemoved.isNotEmpty) {
    flushHunk(pendingAdded, pendingRemoved);
  }
  return rows;
}

/// Formats a template's JSON Schema or CSV column definition for inspection.
String formatTemplateDefinitionText(NodeTemplate tpl) {
  if (tpl.format.toLowerCase() == 'csv') {
    final lines = formatCsvColumns(tpl.definition['csv']);
    return lines.isEmpty ? '—' : lines;
  }
  final schema = tpl.definition['schema'];
  if (schema == null) return '—';
  return const JsonEncoder.withIndent('  ').convert(schema);
}

/// Detailed view and side-by-side comparison dialog for a template version.
class NodeTemplateVersionDetail extends StatefulWidget {
  const NodeTemplateVersionDetail({
    super.key,
    required this.version,
    required this.allVersions,
    required this.onClose,
  });

  final NodeTemplate version;
  final List<NodeTemplate> allVersions;
  final VoidCallback onClose;

  @override
  State<NodeTemplateVersionDetail> createState() =>
      _NodeTemplateVersionDetailState();
}

class _NodeTemplateVersionDetailState extends State<NodeTemplateVersionDetail> {
  static const int _noCompare = -1;
  late int _compareVersion;

  List<NodeTemplate> get _sorted => [
        ...widget.allVersions,
      ]..sort((a, b) => b.version.compareTo(a.version));

  List<NodeTemplate> get _otherVersions => [
        for (final t in _sorted)
          if (t.version != widget.version.version) t,
      ];

  @override
  void initState() {
    super.initState();
    final others = _otherVersions;
    if (others.isEmpty) {
      _compareVersion = _noCompare;
    } else {
      // Compare older versions against the latest version, and the latest
      // version against the immediately preceding version.
      _compareVersion = others.first.version;
    }
  }

  NodeTemplate? get _compareTarget => _compareVersion == _noCompare
      ? null
      : _otherVersions.where((t) => t.version == _compareVersion).firstOrNull;

  Widget _metaRow(
    BuildContext context, {
    required String label,
    required String left,
    String? right,
    bool mono = false,
  }) {
    final c = context.colors;
    final changed = right != null && left != right;
    final valueStyle = (mono ? context.type.monoMicro : context.text.bodySmall!)
        .copyWith(color: changed ? c.warning : c.textH);
    return Container(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x6),
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: c.hairline)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 140,
            child: Text(label, style: context.type.small),
          ),
          const Gap(AppSpacing.x12),
          Expanded(
            child: SelectableText(
              left.isEmpty ? '—' : left,
              style: valueStyle,
            ),
          ),
          if (right != null) ...[
            const Gap(AppSpacing.x16),
            Expanded(
              child: SelectableText(
                right.isEmpty ? '—' : right,
                style: (mono ? context.type.monoMicro : context.text.bodySmall!)
                    .copyWith(color: changed ? c.textH : c.textM),
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _diffLineCell(
    BuildContext context, {
    required int? lineNo,
    required String? text,
    required TemplateDiffKind kind,
  }) {
    final c = context.colors;
    final Color? bg = switch (kind) {
      TemplateDiffKind.added => c.success.withValues(alpha: 0.14),
      TemplateDiffKind.removed => c.error.withValues(alpha: 0.14),
      TemplateDiffKind.equal =>
        text == null ? c.hairline.withValues(alpha: 0.35) : null,
    };
    final Color? bar = switch (kind) {
      TemplateDiffKind.added => c.success,
      TemplateDiffKind.removed => c.error,
      TemplateDiffKind.equal => null,
    };
    final prefix = switch (kind) {
      TemplateDiffKind.added => '+',
      TemplateDiffKind.removed => '-',
      TemplateDiffKind.equal => ' ',
    };
    final prefixColor = switch (kind) {
      TemplateDiffKind.added => c.success,
      TemplateDiffKind.removed => c.error,
      TemplateDiffKind.equal => c.textM,
    };
    final textColor = switch (kind) {
      TemplateDiffKind.added => c.success,
      TemplateDiffKind.removed => c.error,
      TemplateDiffKind.equal => c.textH,
    };
    return Container(
      constraints: const BoxConstraints(minHeight: AppSpacing.x20),
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x8,
        vertical: AppSpacing.x2,
      ),
      decoration: BoxDecoration(
        color: bg,
        border:
            bar == null ? null : Border(left: BorderSide(color: bar, width: 2)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: AppSpacing.x24,
            child: Text(
              lineNo == null ? '' : '$lineNo',
              textAlign: TextAlign.end,
              style: context.type.monoMicro.copyWith(color: c.textM),
            ),
          ),
          const Gap(AppSpacing.x6),
          SizedBox(
            width: AppSpacing.x12,
            child: Text(
              text == null ? '' : prefix,
              style: context.type.monoMicro.copyWith(
                color: prefixColor,
                fontWeight: FontWeight.w700,
              ),
            ),
          ),
          Expanded(
            child: text == null
                ? const SizedBox.shrink()
                : SelectableText(
                    text,
                    style: context.type.monoMicro.copyWith(
                      color: textColor,
                      fontWeight: kind == TemplateDiffKind.equal
                          ? FontWeight.w400
                          : FontWeight.w600,
                    ),
                  ),
          ),
        ],
      ),
    );
  }

  Widget _sideBySideDiffBox(
    BuildContext context, {
    required String leftHeading,
    required String rightHeading,
    required List<TemplateDiffRow> rows,
    required bool mobile,
  }) {
    final c = context.colors;
    if (mobile) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            [leftHeading, rightHeading].join(' ↔ '),
            style: context.type.monoCaps,
          ),
          const Gap(AppSpacing.x6),
          Container(
            constraints: const BoxConstraints(maxHeight: 260),
            decoration: BoxDecoration(
              color: c.bg,
              borderRadius: BorderRadius.circular(AppRadius.md),
              border: Border.all(color: c.hairline),
            ),
            child: ClipRRect(
              borderRadius: BorderRadius.circular(AppRadius.md),
              child: SingleChildScrollView(
                padding: const EdgeInsets.symmetric(vertical: AppSpacing.x6),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    for (final row in rows) ...[
                      if (row.leftKind == TemplateDiffKind.equal &&
                          row.rightKind == TemplateDiffKind.equal)
                        _diffLineCell(
                          context,
                          lineNo: row.leftLine,
                          text: row.leftText,
                          kind: TemplateDiffKind.equal,
                        )
                      else ...[
                        if (row.rightText != null)
                          _diffLineCell(
                            context,
                            lineNo: row.rightLine,
                            text: row.rightText,
                            kind: row.rightKind,
                          ),
                        if (row.leftText != null)
                          _diffLineCell(
                            context,
                            lineNo: row.leftLine,
                            text: row.leftText,
                            kind: row.leftKind,
                          ),
                      ],
                    ],
                  ],
                ),
              ),
            ),
          ),
        ],
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(child: Text(leftHeading, style: context.type.monoCaps)),
            const Gap(AppSpacing.x12),
            Expanded(child: Text(rightHeading, style: context.type.monoCaps)),
          ],
        ),
        const Gap(AppSpacing.x6),
        Container(
          constraints: const BoxConstraints(maxHeight: 260),
          decoration: BoxDecoration(
            color: c.bg,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: c.hairline),
          ),
          child: ClipRRect(
            borderRadius: BorderRadius.circular(AppRadius.md),
            child: SingleChildScrollView(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x6),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final row in rows)
                    IntrinsicHeight(
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          Expanded(
                            child: _diffLineCell(
                              context,
                              lineNo: row.leftLine,
                              text: row.leftText,
                              kind: row.leftKind,
                            ),
                          ),
                          VerticalDivider(
                            width: AppSpacing.x1,
                            color: c.hairline,
                          ),
                          Expanded(
                            child: _diffLineCell(
                              context,
                              lineNo: row.rightLine,
                              text: row.rightText,
                              kind: row.rightKind,
                            ),
                          ),
                        ],
                      ),
                    ),
                ],
              ),
            ),
          ),
        ),
      ],
    );
  }

  Widget _definitionBox(
    BuildContext context, {
    required String heading,
    required String content,
  }) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(heading, style: context.type.monoCaps),
        const Gap(AppSpacing.x6),
        Container(
          constraints: const BoxConstraints(maxHeight: 220),
          padding: const EdgeInsets.all(AppSpacing.x12),
          decoration: BoxDecoration(
            color: c.bg,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: c.hairline),
          ),
          child: SingleChildScrollView(
            child: SelectableText(
              content,
              style: context.type.monoMicro.copyWith(color: c.textH),
            ),
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final v = widget.version;
    final sorted = _sorted;
    final latestVersion = sorted.isNotEmpty ? sorted.first.version : v.version;
    final isLatest = v.version == latestVersion;
    final others = _otherVersions;
    final compare = _compareTarget;
    final diff = compare == null ? null : diffTemplateFields(v, compare);
    final hasFieldDiff = diff != null &&
        (diff.added.isNotEmpty ||
            diff.removed.isNotEmpty ||
            diff.changed.isNotEmpty);

    return ColoredBox(
      color: c.elevated,
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(AppSpacing.x24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        [v.templateId, l.embassyTplVersion(v.version)]
                            .join(' · '),
                        style: context.type.monoCaps,
                      ),
                      const Gap(AppSpacing.x4),
                      Wrap(
                        spacing: AppSpacing.x10,
                        runSpacing: AppSpacing.x4,
                        crossAxisAlignment: WrapCrossAlignment.center,
                        children: [
                          Text(
                            v.name.isNotEmpty ? v.name : v.templateId,
                            style: context.type.h3,
                          ),
                          NodeStatusLabel(
                            label: isLatest
                                ? embassyText(context, 'Güncel', 'Latest')
                                : embassyText(
                                    context,
                                    'Eski sürüm',
                                    'Older version',
                                  ),
                            color: isLatest ? c.success : c.textM,
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
                const Gap(AppSpacing.x12),
                AppIconButton(
                  icon: LineIconGlyph.close,
                  tooltip: l.embassyProposeCloseTooltip,
                  onPressed: widget.onClose,
                ),
              ],
            ),
            if (others.isNotEmpty) ...[
              const Gap(AppSpacing.x14),
              LayoutBuilder(
                builder: (context, box) {
                  final dropdown = SizedBox(
                    width: AppBreakpoints.isMobile(box.maxWidth)
                        ? box.maxWidth
                        : 320,
                    child: AppDropdown<int>(
                      label: embassyText(
                        context,
                        'Kıyaslanan sürüm',
                        'Compare with',
                      ),
                      value: _compareVersion,
                      items: [
                        AppDropdownItem(
                          _noCompare,
                          embassyText(
                            context,
                            'Kıyaslama yok (yalnız bu sürüm)',
                            'No comparison (this version only)',
                          ),
                        ),
                        for (final o in others)
                          AppDropdownItem(
                            o.version,
                            'v${o.version} · ${o.name.isNotEmpty ? o.name : o.templateId}'
                            '${o.version == latestVersion ? embassyText(context, ' (Güncel)', ' (Latest)') : ''}',
                          ),
                      ],
                      onChanged: (val) {
                        if (val != null) setState(() => _compareVersion = val);
                      },
                    ),
                  );
                  return Align(
                    alignment: AlignmentDirectional.centerStart,
                    child: dropdown,
                  );
                },
              ),
            ],
            const Gap(AppSpacing.x14),
            Divider(height: AppSpacing.x1, color: c.hairline),
            const Gap(AppSpacing.x10),
            if (compare != null)
              Padding(
                padding: const EdgeInsets.only(bottom: AppSpacing.x4),
                child: Row(
                  children: [
                    SizedBox(
                      width: 140,
                      child: Text(
                        embassyText(context, 'ALAN', 'FIELD'),
                        style: context.type.monoCaps,
                      ),
                    ),
                    const Gap(AppSpacing.x12),
                    Expanded(
                      child: Text(
                        [
                          l.embassyTplVersion(v.version),
                          embassyText(context, '(Seçili)', '(Selected)'),
                        ].join(' '),
                        style: context.type.monoCaps.copyWith(color: c.textH),
                      ),
                    ),
                    const Gap(AppSpacing.x16),
                    Expanded(
                      child: Text(
                        [
                          l.embassyTplVersion(compare.version),
                          embassyText(context, '(Kıyas)', '(Compare)'),
                        ].join(' '),
                        style: context.type.monoCaps,
                      ),
                    ),
                  ],
                ),
              ),
            _metaRow(
              context,
              label: l.embassyTplName,
              left: v.name,
              right: compare?.name,
            ),
            _metaRow(
              context,
              label: l.embassyTplPurpose,
              left: v.purpose,
              right: compare?.purpose,
            ),
            _metaRow(
              context,
              label: l.embassyTplFormat,
              left: v.format.toUpperCase(),
              right: compare?.format.toUpperCase(),
            ),
            _metaRow(
              context,
              label: l.embassyTplMaxBytes,
              left: '${v.maxBytes}',
              right: compare == null ? null : '${compare.maxBytes}',
            ),
            if (v.createdAt != null || compare?.createdAt != null)
              _metaRow(
                context,
                label: embassyText(context, 'Oluşturulma', 'Created'),
                left: formatNodeLocalDateTime(v.createdAt),
                right: compare == null
                    ? null
                    : formatNodeLocalDateTime(compare.createdAt),
              ),
            _metaRow(
              context,
              label: l.embassyAgrTemplateHash,
              left: v.templateHash,
              right: compare?.templateHash,
              mono: true,
            ),
            if (diff != null) ...[
              const Gap(AppSpacing.x14),
              Text(
                embassyText(context, 'ALAN FARKLARI', 'FIELD CHANGES'),
                style: context.type.monoCaps,
              ),
              const Gap(AppSpacing.x6),
              if (!hasFieldDiff)
                Text(
                  embassyText(
                    context,
                    'Şema / sütun alanlarında fark yok.',
                    'No field or column differences.',
                  ),
                  style: context.type.small,
                )
              else
                Container(
                  padding: const EdgeInsets.all(AppSpacing.x10),
                  decoration: BoxDecoration(
                    color: c.bg,
                    borderRadius: BorderRadius.circular(AppRadius.md),
                    border: Border.all(color: c.hairline),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (final a in diff.added)
                        Container(
                          margin: const EdgeInsets.only(bottom: AppSpacing.x4),
                          padding: const EdgeInsets.symmetric(
                            horizontal: AppSpacing.x8,
                            vertical: AppSpacing.x4,
                          ),
                          decoration: BoxDecoration(
                            color: c.success.withValues(alpha: 0.14),
                            border: Border(
                              left: BorderSide(color: c.success, width: 2),
                            ),
                          ),
                          child: Text(
                            ['+ $a', '(${l.embassyTplVersion(v.version)})']
                                .join('  '),
                            style: context.type.monoMicro.copyWith(
                              color: c.success,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                      for (final r in diff.removed)
                        Container(
                          margin: const EdgeInsets.only(bottom: AppSpacing.x4),
                          padding: const EdgeInsets.symmetric(
                            horizontal: AppSpacing.x8,
                            vertical: AppSpacing.x4,
                          ),
                          decoration: BoxDecoration(
                            color: c.error.withValues(alpha: 0.14),
                            border: Border(
                              left: BorderSide(color: c.error, width: 2),
                            ),
                          ),
                          child: Text(
                            [
                              '- $r',
                              '(${l.embassyTplVersion(compare!.version)})',
                            ].join('  '),
                            style: context.type.monoMicro.copyWith(
                              color: c.error,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                      for (final ch in diff.changed)
                        Container(
                          margin: const EdgeInsets.only(bottom: AppSpacing.x4),
                          padding: const EdgeInsets.symmetric(
                            horizontal: AppSpacing.x8,
                            vertical: AppSpacing.x4,
                          ),
                          decoration: BoxDecoration(
                            color: c.warning.withValues(alpha: 0.14),
                            border: Border(
                              left: BorderSide(color: c.warning, width: 2),
                            ),
                          ),
                          child: Text(
                            [
                              '~ ${ch.name}: ${ch.baselineSpec}',
                              ch.selectedSpec,
                            ].join(' → '),
                            style: context.type.monoMicro.copyWith(
                              color: c.warning,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
            ],
            const Gap(AppSpacing.x14),
            LayoutBuilder(
              builder: (context, box) {
                final leftText = formatTemplateDefinitionText(v);
                final leftHeading =
                    '${v.format.toUpperCase()} · ${l.embassyTplVersion(v.version)}';
                if (compare == null) {
                  return _definitionBox(
                    context,
                    heading: leftHeading,
                    content: leftText,
                  );
                }
                final rightText = formatTemplateDefinitionText(compare);
                final rightHeading =
                    '${compare.format.toUpperCase()} · ${l.embassyTplVersion(compare.version)}';
                final diffRows = diffTemplateDefinitionLines(
                  leftText,
                  rightText,
                );
                return _sideBySideDiffBox(
                  context,
                  leftHeading: leftHeading,
                  rightHeading: rightHeading,
                  rows: diffRows,
                  mobile: AppBreakpoints.isMobile(box.maxWidth),
                );
              },
            ),
            const Gap(AppSpacing.x16),
            Align(
              alignment: AlignmentDirectional.centerEnd,
              child: SecondaryButton(
                label: l.commonClose,
                size: AppButtonSize.compact,
                onPressed: widget.onClose,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// `name:type` per line, `*` after the type marks a required column.
List<Map<String, dynamic>> parseCsvColumns(String text) => [
      for (final line in const LineSplitter().convert(text))
        if (line.trim().isNotEmpty)
          () {
            final parts = line.split(':');
            var type = parts.length > 1 ? parts[1].trim() : '';
            final req = type.endsWith('*');
            if (req) type = type.substring(0, type.length - 1).trim();
            return {
              'name': parts[0].trim(),
              'type': type.isEmpty ? 'string' : type,
              'required': req,
            };
          }(),
    ];

String formatCsvColumns(Object? csv) {
  final cols = (csv is Map ? csv['columns'] : null) as List? ?? const [];
  return [
    for (final c in cols)
      if (c is Map)
        '${c['name']}:${c['type'] ?? 'string'}${c['required'] == true ? '*' : ''}',
  ].join('\n');
}

/// Synthesizes a minimal conforming JSON value from a JSON Schema 2020-12
/// object so template validation and saving satisfy the node's example check
/// without requiring a separate manual example input.
Object? synthesizeJsonSchemaExample(Object? rawSchema, {int depth = 0}) {
  if (depth > 8 || rawSchema is! Map) return <String, dynamic>{};
  if (rawSchema.containsKey('const')) return rawSchema['const'];
  final enumVals = rawSchema['enum'];
  if (enumVals is List && enumVals.isNotEmpty) return enumVals.first;
  if (rawSchema.containsKey('default')) return rawSchema['default'];
  final examples = rawSchema['examples'];
  if (examples is List && examples.isNotEmpty) return examples.first;

  String type = '';
  final rawType = rawSchema['type'];
  if (rawType is String) {
    type = rawType;
  } else if (rawType is List) {
    type = rawType
        .whereType<String>()
        .firstWhere((t) => t != 'null', orElse: () => 'string');
  }
  if (type.isEmpty) {
    if (rawSchema['properties'] is Map) {
      type = 'object';
    } else if (rawSchema['items'] is Map) {
      type = 'array';
    }
  }

  switch (type) {
    case 'object':
      final props = rawSchema['properties'] is Map
          ? rawSchema['properties'] as Map
          : const {};
      final requiredKeys = <String>[
        for (final r in (rawSchema['required'] as List?) ?? const []) '$r',
      ];
      final out = <String, dynamic>{};
      for (final key in requiredKeys) {
        out[key] = synthesizeJsonSchemaExample(
          props[key] ?? const {'type': 'string'},
          depth: depth + 1,
        );
      }
      if (out.isEmpty) {
        for (final entry in props.entries) {
          out['${entry.key}'] = synthesizeJsonSchemaExample(
            entry.value,
            depth: depth + 1,
          );
        }
      }
      return out;
    case 'array':
      final minItems = (rawSchema['minItems'] as num?)?.toInt() ?? 1;
      final count = minItems > 0 ? minItems : 0;
      if (count == 0) return const <Object?>[];
      final itemSchema = rawSchema['items'] ?? const {'type': 'string'};
      return [
        for (var i = 0; i < count; i++)
          synthesizeJsonSchemaExample(itemSchema, depth: depth + 1),
      ];
    case 'integer':
      final min = (rawSchema['minimum'] as num?)?.ceil();
      final exMin = (rawSchema['exclusiveMinimum'] as num?)?.floor();
      var v = min ?? (exMin != null ? exMin + 1 : 0);
      final max = (rawSchema['maximum'] as num?)?.floor();
      if (max != null && v > max) v = max;
      final exMax = (rawSchema['exclusiveMaximum'] as num?)?.ceil();
      if (exMax != null && v >= exMax) v = exMax - 1;
      return v;
    case 'number':
      final min = (rawSchema['minimum'] as num?)?.toDouble();
      final exMin = (rawSchema['exclusiveMinimum'] as num?)?.toDouble();
      var v = min ?? (exMin != null ? exMin + 0.5 : 0.0);
      final max = (rawSchema['maximum'] as num?)?.toDouble();
      if (max != null && v > max) v = max;
      return v;
    case 'boolean':
      return true;
    case 'null':
      return null;
    default:
      final fmt = '${rawSchema['format'] ?? ''}';
      if (fmt == 'date') return '2026-01-01';
      if (fmt == 'date-time') return '2026-01-01T00:00:00Z';
      if (fmt == 'email') return 'sample@example.com';
      if (fmt == 'uri' || fmt == 'url') return 'https://example.com';
      if (fmt == 'uuid') return '00000000-0000-4000-8000-000000000000';
      final pattern = rawSchema['pattern'];
      if (pattern is String) {
        final match = exampleForPattern(pattern);
        if (match != null) return match;
      }
      var s = 'sample';
      final minLen = (rawSchema['minLength'] as num?)?.toInt() ?? 0;
      if (minLen > s.length) s = s.padRight(minLen, 'x');
      final maxLen = (rawSchema['maxLength'] as num?)?.toInt();
      if (maxLen != null && maxLen >= 0 && s.length > maxLen) {
        s = s.substring(0, maxLen);
      }
      return s;
  }
}

/// A short text matching [pattern], or null when the pattern uses something
/// beyond literals, classes, groups and repeats (the node then says why the
/// example failed, and the schema can carry its own `examples`).
String? exampleForPattern(String pattern) {
  final reader = _PatternReader(pattern);
  try {
    final text = reader.alternatives();
    return reader.done && RegExp(pattern).hasMatch(text) ? text : null;
  } on FormatException {
    return null;
  }
}

class _PatternReader {
  _PatternReader(this.source);
  final String source;
  int _at = 0;

  bool get done => _at >= source.length;
  String? get _peek => done ? null : source[_at];

  String _next() {
    if (done) throw const FormatException('unexpected end of pattern');
    return source[_at++];
  }

  /// The first branch of `a|b|c`; the others are read and dropped.
  String alternatives() {
    final first = _sequence();
    while (_peek == '|') {
      _at++;
      _sequence();
    }
    return first;
  }

  String _sequence() {
    final out = StringBuffer();
    while (!done && _peek != '|' && _peek != ')') {
      final piece = _atom();
      out.write(piece * _repeat());
    }
    return out.toString();
  }

  String _atom() {
    final c = _next();
    switch (c) {
      case '^' || r'$':
        return '';
      case '.':
        return 'a';
      case r'\':
        return _escape(_next());
      case '[':
        return _class();
      case '(':
        if (_peek == '?') {
          _at++;
          if (_next() != ':') throw const FormatException('lookaround');
        }
        final inner = alternatives();
        if (_next() != ')') throw const FormatException('open group');
        return inner;
      default:
        return c;
    }
  }

  String _escape(String c) => switch (c) {
        'd' => '0',
        'w' => 'a',
        's' => ' ',
        _ when RegExp('[A-Za-z0-9]').hasMatch(c) =>
          throw const FormatException('escape'),
        _ => c,
      };

  /// The first member of a character class.
  String _class() {
    if (_peek == '^') throw const FormatException('negated class');
    var first = _next();
    if (first == r'\') first = _escape(_next());
    while (_peek != ']') {
      if (_next() == r'\') _next();
    }
    _at++;
    return first;
  }

  int _repeat() {
    var count = 1;
    switch (_peek) {
      case '*' || '?':
        _at++;
        count = 0;
      case '+':
        _at++;
      case '{':
        final end = source.indexOf('}', _at);
        final min = end < 0
            ? null
            : int.tryParse(source.substring(_at + 1, end).split(',').first);
        if (min == null || min > 1000) throw const FormatException('repeat');
        _at = end + 1;
        count = min;
      default:
        return 1;
    }
    if (_peek == '?') _at++;
    return count;
  }
}

/// Synthesizes a valid two-line CSV sample (header + one conforming row) from
/// parsed CSV column definitions.
String synthesizeCsvExample(List<Map<String, dynamic>> columns) {
  if (columns.isEmpty) return '';
  final header = [for (final c in columns) '${c['name'] ?? ''}'].join(',');
  final row = [
    for (final c in columns)
      switch ('${c['type'] ?? 'string'}'.toLowerCase()) {
        'int' || 'integer' => '1',
        'number' || 'decimal' => '1.5',
        'bool' || 'boolean' => 'true',
        'date' => '2026-01-01',
        _ => 'sample',
      },
  ].join(',');
  return '$header\n$row\n';
}

/// One template version: definition fields and schema or CSV columns.
class NodeTemplateEditor extends StatefulWidget {
  const NodeTemplateEditor({super.key, this.base});
  final NodeTemplate? base;

  @override
  State<NodeTemplateEditor> createState() => _NodeTemplateEditorState();
}

class _NodeTemplateEditorState extends State<NodeTemplateEditor> {
  late final _id = TextEditingController(text: widget.base?.templateId ?? '');
  late final _name = TextEditingController(text: widget.base?.name ?? '');
  late final _purpose = TextEditingController(text: widget.base?.purpose ?? '');
  late final _maxBytes = TextEditingController(
    text: '${widget.base?.maxBytes ?? 65536}',
  );
  late final _schema = TextEditingController(
    text: widget.base?.definition['schema'] == null
        ? ''
        : const JsonEncoder.withIndent(
            '  ',
          ).convert(widget.base!.definition['schema']),
  );
  late final _csv = TextEditingController(
    text: formatCsvColumns(widget.base?.definition['csv']),
  );
  late String _format = widget.base?.format == 'csv' ? 'csv' : 'json';
  NodeError? _error;
  bool _badJson = false;
  bool _saving = false;
  bool _previewing = false;

  @override
  void dispose() {
    for (final c in [
      _id,
      _name,
      _purpose,
      _maxBytes,
      _schema,
      _csv,
    ]) {
      c.dispose();
    }
    super.dispose();
  }

  Object? _json(String text) {
    if (text.trim().isEmpty) return null;
    try {
      return jsonDecode(text);
    } on FormatException {
      _badJson = true;
      return null;
    }
  }

  String? _preview;

  @override
  void initState() {
    super.initState();
    for (final c in [
      _id,
      _name,
      _purpose,
      _maxBytes,
      _schema,
      _csv,
    ]) {
      c.addListener(_clearValidation);
    }
  }

  void _clearValidation() {
    if (_preview != null || _badJson || _error != null) {
      setState(() {
        _preview = null;
        _badJson = false;
        _error = null;
      });
    }
  }

  Future<void> _save([String op = 'publish']) async {
    _badJson = false;
    final schema = _format == 'json' ? _json(_schema.text) : null;
    if (_badJson) {
      setState(() {});
      return;
    }
    final csvCols = _format == 'csv' ? parseCsvColumns(_csv.text) : null;
    final example = _format == 'csv'
        ? synthesizeCsvExample(csvCols ?? const [])
        : synthesizeJsonSchemaExample(schema);
    final def = <String, dynamic>{
      'templateId': _id.text.trim(),
      'name': _name.text.trim(),
      if (_purpose.text.trim().isNotEmpty) 'purpose': _purpose.text.trim(),
      'format': _format,
      'maxBytes': int.tryParse(_maxBytes.text.trim()) ?? 0,
      if (schema != null) 'schema': schema,
      if (_format == 'csv') 'csv': {'columns': csvCols},
    };
    setState(() {
      _saving = op == 'publish';
      _previewing = op != 'publish';
      _error = null;
    });
    if (op != 'publish') {
      final res = await NodeScope.of(context).session.api.templateWorkspace({
        ...def,
        'operation': op,
        if (op == 'preview') 'example': example,
      });
      if (!mounted) return;
      if (res.ok && op == 'draft') {
        Navigator.of(context).pop(NodeTemplate.fromJson(def));
        return;
      }
      setState(() {
        _error = res.error;
        _previewing = false;
        _preview = res.data?['templateHash'] as String?;
      });
      return;
    }
    final r = await NodeScope.of(context).session.api.saveTemplate(
          def,
          example: example,
        );
    if (!mounted) return;
    if (r.ok) {
      Navigator.of(context).pop(r.data);
      return;
    }
    setState(() {
      _saving = false;
      _error = r.error;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final editingVersion = widget.base != null;
    final heading = editingVersion ? l.embassyTplNewVersion : l.embassyTplNew;
    final busy = _saving || _previewing;

    return AbsorbPointer(
      absorbing: busy,
      child: ColoredBox(
        color: c.elevated,
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(AppSpacing.x24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              Row(
                children: [
                  Expanded(child: Text(heading, style: context.type.h3)),
                  AppIconButton(
                    icon: LineIconGlyph.close,
                    tooltip: l.embassyProposeCloseTooltip,
                    onPressed: busy ? null : () => Navigator.of(context).pop(),
                  ),
                ],
              ),
              const Gap(AppSpacing.x14),
              LayoutBuilder(
                builder: (context, box) {
                  final mobile = AppBreakpoints.isMobile(
                    box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
                  );
                  final idField = AppTextField(
                    controller: _id,
                    label: l.embassyTplId,
                    dense: true,
                    enabled: !editingVersion,
                  );
                  final nameField = AppTextField(
                    controller: _name,
                    label: l.embassyTplName,
                    dense: true,
                  );
                  final purposeField = AppTextField(
                    controller: _purpose,
                    label: l.embassyTplPurpose,
                    dense: true,
                  );
                  final formatField = AppDropdown<String>(
                    label: l.embassyTplFormat,
                    value: _format,
                    items: const [
                      AppDropdownItem('json', 'JSON'),
                      AppDropdownItem('csv', 'CSV'),
                    ],
                    onChanged: (v) {
                      _clearValidation();
                      setState(() => _format = v ?? 'json');
                    },
                  );
                  final maxBytesField = AppTextField(
                    controller: _maxBytes,
                    label: l.embassyTplMaxBytes,
                    dense: true,
                    keyboardType: TextInputType.number,
                  );
                  if (mobile) {
                    return Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        idField,
                        const Gap(AppSpacing.x10),
                        nameField,
                        const Gap(AppSpacing.x10),
                        purposeField,
                        const Gap(AppSpacing.x10),
                        formatField,
                        const Gap(AppSpacing.x10),
                        maxBytesField,
                      ],
                    );
                  }
                  return Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(child: idField),
                          const Gap(AppSpacing.x12),
                          Expanded(child: nameField),
                        ],
                      ),
                      const Gap(AppSpacing.x10),
                      Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(flex: 3, child: purposeField),
                          const Gap(AppSpacing.x12),
                          Expanded(child: formatField),
                          const Gap(AppSpacing.x12),
                          Expanded(flex: 2, child: maxBytesField),
                        ],
                      ),
                    ],
                  );
                },
              ),
              const Gap(AppSpacing.x12),
              Text(
                _format == 'json' ? l.embassyTplSchema : l.embassyTplCsvColumns,
                style: context.text.bodySmall!.copyWith(
                  color: c.textH,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const Gap(AppSpacing.x6),
              if (_format == 'json')
                Semantics(
                  textField: true,
                  label: l.embassyTplSchema,
                  child: AppTextField(
                    controller: _schema,
                    dense: true,
                    maxLines: 11,
                    minLines: 7,
                    autocorrect: false,
                    enableSuggestions: false,
                    style: context.type.monoSmall,
                  ),
                )
              else
                Semantics(
                  textField: true,
                  label: l.embassyTplCsvColumns,
                  child: AppTextField(
                    controller: _csv,
                    dense: true,
                    maxLines: 9,
                    minLines: 5,
                    autocorrect: false,
                    enableSuggestions: false,
                    style: context.type.monoSmall,
                  ),
                ),
              if (_preview != null) ...[
                const Gap(AppSpacing.x10),
                Row(
                  children: [
                    LineIcon(
                      LineIconGlyph.checkCircle,
                      size: 16,
                      color: c.success,
                    ),
                    const Gap(AppSpacing.x8),
                    Expanded(
                      child: SelectableText(
                        [l.embassyAgrTemplateHash, _preview].join(': '),
                        style: context.type.monoMicro.copyWith(
                          color: c.textH,
                        ),
                      ),
                    ),
                  ],
                ),
              ],
              if (_badJson) ...[
                const Gap(AppSpacing.x10),
                InlineNote(l.embassyTplBadJson, tone: NoteTone.error),
              ],
              if (_error != null) ...[
                const Gap(AppSpacing.x10),
                EmbassyErrorNote(_error!),
              ],
              const Gap(AppSpacing.x16),
              Wrap(
                spacing: AppSpacing.x12,
                runSpacing: AppSpacing.x8,
                alignment: WrapAlignment.spaceBetween,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  SecondaryButton(
                    label: embassyText(
                      context,
                      'Örneği doğrula ve özeti göster',
                      'Validate example and preview hash',
                    ),
                    icon: LineIconGlyph.checkCircle,
                    size: AppButtonSize.compact,
                    isLoading: _previewing,
                    onPressed: busy ? null : () => _save('preview'),
                  ),
                  PrimaryButton(
                    label: l.embassyTplSave,
                    size: AppButtonSize.compact,
                    isLoading: _saving,
                    onPressed: busy ? null : _save,
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
