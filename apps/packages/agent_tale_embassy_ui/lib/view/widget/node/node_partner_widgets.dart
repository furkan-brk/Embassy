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
import 'node_link_terms.dart';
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
/// Officers read.
class NodePartnersPanel extends StatefulWidget {
  const NodePartnersPanel({super.key, required this.canManage});
  final bool canManage;

  @override
  State<NodePartnersPanel> createState() => _NodePartnersPanelState();
}

class _NodePartnersPanelState extends State<NodePartnersPanel> {
  final _wallet = TextEditingController();
  final _endpoint = TextEditingController();
  // Peer endpoint inside the pair dialog; owned here (not by _review) so the
  // dialog's closing animation never sees a disposed controller.
  final _dialogEndpoint = TextEditingController();
  List<NodePeer>? _peers;
  NodeDirectory? _dir;
  NodeError? _error;
  String _busy = '';
  NodeLiveRefresher? _live;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_live == null) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: (e) => e.type.startsWith('peer'),
        onRefresh: _load,
      );
      _load();
    }
  }

  @override
  void dispose() {
    _live?.cancel();
    _wallet.dispose();
    _endpoint.dispose();
    _dialogEndpoint.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final api = NodeScope.of(context).session.api;
    final p = await api.peers();
    final d = await api.directory();
    if (!mounted) return;
    setState(() {
      _error = p.error ?? d.error;
      _peers = p.data ?? const [];
      _dir = d.data;
    });
  }

  Future<void> _act(String key, Future<NodeResult<void>> Function() f) async {
    setState(() {
      _busy = key;
      _error = null;
    });
    final r = await f();
    if (!mounted) return;
    setState(() {
      _busy = '';
      _error = r.error;
    });
    if (r.ok) await _load();
  }

  Future<void> _review(
    String wallet, {
    String endpoint = '',
    bool incoming = false,
  }) async {
    final l = context.l10n;
    String t(String tr, String en) => embassyText(context, tr, en);
    final entry = _dir?.nodes.where((n) => sameHex(n.node, wallet)).firstOrNull;
    final fingerprint = entry?.fingerprint;
    final blocked =
        entry != null && (entry.self || entry.frozen || entry.compromised);
    final api = NodeScope.of(context).session.api;
    final keyLabel = 'SHA-256 · v${entry?.keyVersion}\n$fingerprint';
    var compared = false;
    // The Registry only carries the blob endpoint: an outbound pair needs the
    // peer's own federation endpoint (the node answers 400 without it).
    final endpointCtrl = _dialogEndpoint..text = endpoint;
    bool endpointOk() {
      final u = Uri.tryParse(endpointCtrl.text.trim());
      return u != null &&
          (u.scheme == 'https' || u.scheme == 'http') &&
          u.host.isNotEmpty;
    }

    final confirm = await showAppDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, update) {
          return AppDialog(
            title: incoming ? l.embassyPeerConfirm : l.embassyPeerPair,
            maxWidth: 540,
            content: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (entry != null) Text(entry.label, style: context.type.h3),
                SelectableText(wallet, style: context.type.monoSmall),
                if (incoming && endpoint.isNotEmpty) SelectableText(endpoint),
                if (!incoming && !blocked) ...[
                  const Gap(AppSpacing.x12),
                  AppTextField(
                    controller: endpointCtrl,
                    label: l.embassyPeerEndpoint,
                    helper: t(
                      'Karşı düğümün eş (federasyon) adresi; ondan alın.',
                      "The peer's federation endpoint; ask the peer for it.",
                    ),
                    dense: true,
                    keyboardType: TextInputType.url,
                    onChanged: (_) => update(() {}),
                  ),
                ],
                const Gap(AppSpacing.x12),
                if (blocked)
                  InlineNote(
                    t(
                      'Bu düğümle eşleşme yapılamıyor.',
                      'This node is unavailable for pairing.',
                    ),
                    tone: NoteTone.error,
                  )
                else if (fingerprint != null) ...[
                  Text(
                    t(
                      'Monad dizinindeki şifreleme anahtarı',
                      'Encryption key from the Monad directory',
                    ),
                    style: context.type.label,
                  ),
                  SelectableText(keyLabel, style: context.type.monoSmall),
                  if (_dir!.stale)
                    InlineNote(
                      l.embassyPeerDirectoryStale(_dir!.ageSeconds),
                      tone: NoteTone.warn,
                    ),
                  CheckboxListTile(
                    contentPadding: EdgeInsets.zero,
                    value: compared,
                    onChanged: (value) =>
                        update(() => compared = value == true),
                    title: Text(
                      t(
                        'Anahtar parmak izini karşı tarafla başka bir kanaldan doğruladım.',
                        'I verified the key fingerprint with the peer over a separate channel.',
                      ),
                    ),
                  ),
                ] else
                  InlineNote(
                    t(
                      'Dizinden anahtar okunamadı. Cüzdan adresini karşı tarafla doğrulayın.',
                      'Directory key unavailable. Verify the wallet address with the peer.',
                    ),
                    tone: NoteTone.warn,
                  ),
              ],
            ),
            actions: [
              DialogAction(
                label: l.commonCancel,
                onPressed: () => Navigator.pop(ctx),
              ),
              DialogAction(
                label: incoming ? l.embassyPeerConfirm : l.embassyPeerPairThis,
                isPrimary: true,
                onPressed: blocked ||
                        (fingerprint != null && !compared) ||
                        (!incoming && !endpointOk())
                    ? null
                    : () => Navigator.pop(ctx, true),
              ),
            ],
          );
        },
      ),
    );
    final peerEndpoint = endpointCtrl.text.trim();
    if (!mounted || confirm != true || _busy.isNotEmpty) return;
    await _act(
      incoming ? 'c:$wallet' : 'pair:$wallet',
      () => incoming
          ? api.confirmPeer(wallet)
          : api.pairPeer(wallet, endpoint: peerEndpoint),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final peers = _peers;
    final dir = _dir;
    final api = NodeScope.of(context).session.api;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_error != null) EmbassyErrorNote(_error!, onRetry: _load),
        if (widget.canManage)
          ModuleSection(
            label: l.embassyPeerPair,
            topGap: AppSpacing.x16,
            child: LayoutBuilder(
              builder: (context, box) {
                final stacked = AppBreakpoints.isMobile(
                  box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
                );
                final walletField = AppTextField(
                  controller: _wallet,
                  label: l.embassyPeerWallet,
                  dense: true,
                );
                final endpointField = AppTextField(
                  controller: _endpoint,
                  label: l.embassyPeerEndpoint,
                  dense: true,
                );
                final pairButton = PrimaryButton(
                  label: l.embassyPeerPairThis,
                  isLoading: _busy.startsWith('pair:'),
                  onPressed: _busy.isNotEmpty
                      ? null
                      : () {
                          final w = _wallet.text.trim();
                          if (w.isNotEmpty) {
                            _review(w, endpoint: _endpoint.text.trim());
                          }
                        },
                );
                if (stacked) {
                  return Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      walletField,
                      const Gap(AppSpacing.x8),
                      endpointField,
                      const Gap(AppSpacing.x8),
                      Align(alignment: Alignment.centerLeft, child: pairButton),
                    ],
                  );
                }
                return Row(
                  children: [
                    Expanded(child: walletField),
                    const Gap(AppSpacing.x12),
                    Expanded(child: endpointField),
                    const Gap(AppSpacing.x12),
                    pairButton,
                  ],
                );
              },
            ),
          ),
        ModuleSection(
          label: l.embassyAgrTabPartners,
          child: peers == null
              ? const ModuleStateView(
                  kind: ModuleStateKind.loading,
                  eyebrow: '',
                )
              : peers.isEmpty
                  ? _error == null
                      ? InlineNote(l.embassyPeerEmpty)
                      : const SizedBox.shrink()
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        for (final p in peers)
                          ListRow(
                            adaptiveTrailing: true,
                            title: p.label,
                            subtitle: [
                              shortAddress(p.wallet),
                              if (p.endpoint.isNotEmpty) p.endpoint,
                              if (p.awaitingUs) l.embassyPeerAwaiting,
                            ].join(' · '),
                            trailing: Wrap(
                              spacing: AppSpacing.x8,
                              crossAxisAlignment: WrapCrossAlignment.center,
                              children: [
                                if (p.trust != PeerTrust.trusted)
                                  NodeStatusLabel(
                                    label: nodeTrustLabel(context, p.trust),
                                    color:
                                        nodeTrustColor(context.colors, p.trust),
                                  ),
                                if (widget.canManage && p.awaitingUs) ...[
                                  TextLinkButton(
                                    label: l.embassyPeerConfirm,
                                    onPressed: _busy.isNotEmpty
                                        ? null
                                        : () => _review(
                                              p.wallet,
                                              endpoint: p.endpoint,
                                              incoming: true,
                                            ),
                                  ),
                                  TextLinkButton(
                                    label: l.embassyPeerDecline,
                                    onPressed: _busy.isNotEmpty
                                        ? null
                                        : () => _act(
                                              'd:${p.wallet}',
                                              () => api.confirmPeer(
                                                p.wallet,
                                                accept: false,
                                              ),
                                            ),
                                  ),
                                ],
                                if (widget.canManage &&
                                    p.trust == PeerTrust.trusted)
                                  TextLinkButton(
                                    label: l.embassyPeerRevoke,
                                    onPressed: _busy.isNotEmpty
                                        ? null
                                        : () => _act(
                                              'r:${p.wallet}',
                                              () => api.revokePeer(p.wallet),
                                            ),
                                  ),
                              ],
                            ),
                          ),
                      ],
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
                for (final n in dir.nodes)
                  ListRow(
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
                        : n.trust != null
                            ? NodeStatusLabel(
                                label: nodeTrustLabel(context, n.trust!),
                                color: n.trust == PeerTrust.trusted
                                    ? context.colors.textM
                                    : nodeTrustColor(context.colors, n.trust!),
                              )
                            : (widget.canManage &&
                                    !n.frozen &&
                                    !n.compromised &&
                                    !dir.stale)
                                ? TextLinkButton(
                                    label: l.embassyPeerPairThis,
                                    onPressed: _busy.isNotEmpty
                                        ? null
                                        : () => _review(n.node),
                                  )
                                : null,
                  ),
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
      setState(() => _error = result.error);
      return;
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
    setState(() {
      _error = r.error;
      _list = r.data ?? const [];
    });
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
        if (_error != null) EmbassyErrorNote(_error!, onRetry: _load),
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
              ? const ModuleStateView(
                  kind: ModuleStateKind.loading,
                  eyebrow: '',
                )
              : list.isEmpty
                  ? _error == null
                      ? InlineNote(l.embassyTplEmpty)
                      : const SizedBox.shrink()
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
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: AppSpacing.x12,
                    vertical: AppSpacing.x8,
                  ),
                  decoration: BoxDecoration(
                    color: c.success.withValues(alpha: 0.1),
                    borderRadius: BorderRadius.circular(AppRadius.md),
                    border: Border(
                      left: BorderSide(color: c.success, width: 2),
                    ),
                  ),
                  child: Row(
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
