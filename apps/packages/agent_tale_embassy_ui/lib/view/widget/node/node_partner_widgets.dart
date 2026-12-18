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
            child: Wrap(
              spacing: AppSpacing.x12,
              runSpacing: AppSpacing.x8,
              crossAxisAlignment: WrapCrossAlignment.end,
              children: [
                SizedBox(
                  width: 380,
                  child: AppTextField(
                    controller: _wallet,
                    label: l.embassyPeerWallet,
                    dense: true,
                  ),
                ),
                SizedBox(
                  width: 300,
                  child: AppTextField(
                    controller: _endpoint,
                    label: l.embassyPeerEndpoint,
                    dense: true,
                  ),
                ),
                PrimaryButton(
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
                ),
              ],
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
                                StatusPill(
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
                    trailing: n.trust != null
                        ? StatusPill(
                            label: nodeTrustLabel(context, n.trust!),
                            color: nodeTrustColor(context.colors, n.trust!),
                          )
                        : (widget.canManage &&
                                !n.self &&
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
  int _state = 0;
  final _drafts = <NodeTemplate>[], _archived = <NodeTemplate>[];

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

  Future<void> _archive(NodeTemplate item) async {
    final op = _state == 2 ? 'restore' : 'archived';
    final result = await NodeScope.of(context).session.api.templateWorkspace({
      'operation': op,
      'templateId': item.templateId,
      'version': item.version,
    });
    if (!mounted) return;
    if (result.ok) {
      await _load();
    } else {
      setState(() => _error = result.error);
    }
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
    await AppSheet.show<void>(
      context,
      builder: (ctx) => AppSheet(
        title: item.name,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            for (final version in result.data ?? <NodeTemplate>[])
              ListRow(
                title: 'v${version.version} · ${version.name}',
                subtitle: version.templateHash,
              ),
          ],
        ),
      ),
    );
  }

  NodeError? _error;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_list == null && _error == null) _load();
  }

  Future<void> _load() async {
    final api = NodeScope.of(context).session.api;
    final r = await api.templates();
    final workspace = widget.canEdit ? await api.templateWorkspace() : null;
    if (mounted && workspace?.ok == true) {
      _drafts.clear();
      _archived.clear();
      for (final entry in (workspace?.data?['items'] as List? ?? const [])) {
        if (entry is Map && entry['definition'] is Map<String, dynamic>) {
          (entry['state'] == 'draft' ? _drafts : _archived).add(
            NodeTemplate.fromJson(entry['definition'] as Map<String, dynamic>),
          );
        }
      }
    }
    if (!mounted) return;
    setState(() {
      _error = r.error;
      _list = r.data ?? const [];
    });
  }

  Future<void> _edit([NodeTemplate? base, bool isDraft = false]) async {
    final scope = NodeScope.of(context);
    final editor = NodeDesign(
      child: NodeScope(
        session: scope.session,
        routePrefix: scope.routePrefix,
        events: scope.events,
        child: NodeTemplateEditor(base: base, isDraft: isDraft),
      ),
    );
    final wide = !AppBreakpoints.isMedium(MediaQuery.sizeOf(context).width);
    final saved = await (wide
        ? showAppDialog<NodeTemplate>(
            context: context,
            builder: (ctx) => Dialog(
              backgroundColor: AppColors.transparent,
              elevation: 0,
              child: ClipRRect(
                borderRadius: BorderRadius.circular(AppRadius.xl),
                child: SizedBox(
                  width: AppBreakpoints.dialogWidth(ctx, max: 1040),
                  child: editor,
                ),
              ),
            ),
          )
        : AppSheet.show<NodeTemplate>(context, builder: (_) => editor));
    if (saved != null && mounted) {
      _state = saved.version == 0 ? 1 : 0;
      await _load();
    }
  }

  Widget _emptyState(BuildContext context) {
    final l = context.l10n;
    final message = switch (_state) {
      1 => embassyText(
          context,
          'Henüz taslak şablon yok. Yeni bir şablonu "Taslak kaydet" ile burada bekletebilir, tıklayıp düzenleyerek yayına alabilirsiniz.',
          'No draft templates yet. Save a work-in-progress template as a draft here, then click it to edit and publish.',
        ),
      2 => embassyText(
          context,
          'Arşivlenmiş şablon yok. "Yayında" sekmesindeki bir şablonun yanındaki "Arşivle" düğmesiyle buraya taşıyabilirsiniz.',
          'No archived templates. Use "Archive" on any published template to move it here.',
        ),
      _ => l.embassyTplEmpty,
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        InlineNote(message),
        if (widget.canEdit && _state != 2) ...[
          const Gap(AppSpacing.x12),
          SecondaryButton(
            label: _state == 1
                ? embassyText(context, 'Taslak oluştur', 'Create draft')
                : l.embassyTplNew,
            icon: LineIconGlyph.plus,
            size: AppButtonSize.compact,
            onPressed: _edit,
          ),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final list = switch (_state) {
      1 => _drafts,
      2 => _archived,
      _ => _list,
    };
    final publishedCount = _list == null ? null : '${_list!.length}';
    final draftsCount = _drafts.isEmpty ? null : '${_drafts.length}';
    final archivedCount = _archived.isEmpty ? null : '${_archived.length}';
    final sectionLabel = switch (_state) {
      1 => embassyText(context, 'Taslaklar', 'Drafts'),
      2 => embassyText(context, 'Arşiv', 'Archive'),
      _ => l.embassyAgrTabTemplates,
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_error != null) EmbassyErrorNote(_error!, onRetry: _load),
        if (widget.canEdit)
          AppTabs(
            tabs: [
              AppTab(
                label: embassyText(context, 'Yayında', 'Published'),
                countLabel: publishedCount,
              ),
              AppTab(
                label: embassyText(context, 'Taslaklar', 'Drafts'),
                countLabel: draftsCount,
              ),
              AppTab(
                label: embassyText(context, 'Arşiv', 'Archive'),
                countLabel: archivedCount,
              ),
            ],
            selected: _state,
            onChanged: (i) => setState(() => _state = i),
          ),
        ModuleSection(
          label: sectionLabel,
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
                      ? _emptyState(context)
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
                                  if (_state != 1)
                                    l.embassyTplVersion(t.version),
                                  t.format.toUpperCase(),
                                  if (_state != 1 && t.templateHash.isNotEmpty)
                                    shortAddress(t.templateHash),
                                ].join(' · '),
                                onTap: _state == 1 && widget.canEdit
                                    ? () => _edit(t, true)
                                    : null,
                                trailing: Wrap(
                                  spacing: AppSpacing.x8,
                                  runSpacing: AppSpacing.x6,
                                  crossAxisAlignment: WrapCrossAlignment.center,
                                  children: [
                                    if (_state == 1) ...[
                                      StatusPill(
                                        label: embassyText(
                                          context,
                                          'Taslak',
                                          'Draft',
                                        ),
                                        color: c.warning,
                                      ),
                                      if (widget.canEdit)
                                        PrimaryButton(
                                          label: embassyText(
                                            context,
                                            'Düzenle ve yayınla',
                                            'Edit & publish',
                                          ),
                                          size: AppButtonSize.compact,
                                          onPressed: () => _edit(t, true),
                                        ),
                                    ] else if (_state == 2) ...[
                                      StatusPill(
                                        label: embassyText(
                                          context,
                                          'Arşivlendi',
                                          'Archived',
                                        ),
                                        color: c.textM,
                                      ),
                                      TextLinkButton(
                                        label: embassyText(
                                          context,
                                          'Sürümler',
                                          'Versions',
                                        ),
                                        onPressed: () => _versions(t),
                                      ),
                                      if (widget.canEdit)
                                        SecondaryButton(
                                          label: embassyText(
                                            context,
                                            'Geri yükle',
                                            'Restore',
                                          ),
                                          size: AppButtonSize.compact,
                                          onPressed: () => _archive(t),
                                        ),
                                    ] else ...[
                                      TextLinkButton(
                                        label: embassyText(
                                          context,
                                          'Sürümler',
                                          'Versions',
                                        ),
                                        onPressed: () => _versions(t),
                                      ),
                                      if (widget.canEdit)
                                        TextLinkButton(
                                          label: embassyText(
                                            context,
                                            'Arşivle',
                                            'Archive',
                                          ),
                                          onPressed: () => _archive(t),
                                        ),
                                      StatusPill(
                                        label: t.hashVerified
                                            ? l.embassyTplHashOk
                                            : l.embassyTplHashBad,
                                        color: t.hashVerified
                                            ? c.success
                                            : c.error,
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

/// One template version: definition fields, schema or CSV columns, and an
/// example the node validates (and does not keep).
class NodeTemplateEditor extends StatefulWidget {
  const NodeTemplateEditor({super.key, this.base, this.isDraft = false});
  final NodeTemplate? base;
  final bool isDraft;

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
  final _example = TextEditingController();
  late String _format = widget.base?.format == 'csv' ? 'csv' : 'json';
  NodeError? _error;
  bool _badJson = false;
  bool _saving = false;

  @override
  void dispose() {
    for (final c in [
      _id,
      _name,
      _purpose,
      _maxBytes,
      _schema,
      _csv,
      _example,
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
      _example,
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
    final example =
        op != 'draft' && _format == 'json' ? _json(_example.text) : null;
    if (_badJson) {
      setState(() {});
      return;
    }
    final def = <String, dynamic>{
      'templateId': _id.text.trim(),
      'name': _name.text.trim(),
      if (_purpose.text.trim().isNotEmpty) 'purpose': _purpose.text.trim(),
      'format': _format,
      'maxBytes': int.tryParse(_maxBytes.text.trim()) ?? 0,
      if (schema != null) 'schema': schema,
      if (_format == 'csv') 'csv': {'columns': parseCsvColumns(_csv.text)},
    };
    setState(() {
      _saving = true;
      _error = null;
    });
    if (op != 'publish') {
      final res = await NodeScope.of(context).session.api.templateWorkspace({
        ...def,
        'operation': op,
        if (op == 'preview')
          'example': _format == 'csv' ? _example.text : example,
      });
      if (!mounted) return;
      if (res.ok && op == 'draft') {
        Navigator.of(context).pop(NodeTemplate.fromJson(def));
        return;
      }
      setState(() {
        _error = res.error;
        _saving = false;
        _preview = res.data?['templateHash'] as String?;
      });
      return;
    }
    final r = await NodeScope.of(context).session.api.saveTemplate(
          def,
          example: _format == 'csv' && _example.text.trim().isNotEmpty
              ? _example.text
              : example,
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
    final editingVersion = widget.base != null && !widget.isDraft;
    final heading = widget.isDraft
        ? embassyText(
            context,
            'Taslağı düzenle ve yayınla',
            'Edit & publish draft',
          )
        : (editingVersion ? l.embassyTplNewVersion : l.embassyTplNew);
    final definition = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppTextField(
          controller: _id,
          label: l.embassyTplId,
          enabled: !editingVersion,
        ),
        const Gap(AppSpacing.x12),
        AppTextField(controller: _name, label: l.embassyTplName),
        const Gap(AppSpacing.x12),
        AppTextField(controller: _purpose, label: l.embassyTplPurpose),
        const Gap(AppSpacing.x12),
        AppDropdown<String>(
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
        ),
        const Gap(AppSpacing.x12),
        AppTextField(
          controller: _maxBytes,
          label: l.embassyTplMaxBytes,
          keyboardType: TextInputType.number,
        ),
        const Gap(AppSpacing.x12),
        if (_format == 'json')
          AppTextField(
            controller: _schema,
            label: l.embassyTplSchema,
            maxLines: 10,
            minLines: 5,
          )
        else
          AppTextField(
            controller: _csv,
            label: l.embassyTplCsvColumns,
            maxLines: 8,
            minLines: 4,
          ),
      ],
    );
    final example = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppTextField(
          controller: _example,
          label: l.embassyTplExample,
          maxLines: 8,
          minLines: 3,
        ),
        if (_preview != null)
          SelectableText(_preview!, style: context.type.monoSmall),
        const Gap(AppSpacing.x10),
        Wrap(
          spacing: AppSpacing.x10,
          runSpacing: AppSpacing.x8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            TextLinkButton(
              label: embassyText(
                context,
                'Örneği doğrula ve özeti göster',
                'Validate example and preview hash',
              ),
              onPressed: _saving ? null : () => _save('preview'),
            ),
          ],
        ),
        if (_badJson) InlineNote(l.embassyTplBadJson, tone: NoteTone.error),
        if (_error != null) EmbassyErrorNote(_error!),
        const Gap(AppSpacing.x16),
        Wrap(
          spacing: AppSpacing.x10,
          runSpacing: AppSpacing.x10,
          children: [
            SecondaryButton(
              label: embassyText(context, 'Taslak kaydet', 'Save draft'),
              onPressed: _saving ? null : () => _save('draft'),
            ),
            PrimaryButton(
              label: widget.isDraft || !editingVersion
                  ? embassyText(context, 'Yayınla', 'Publish')
                  : l.embassyTplSave,
              isLoading: _saving,
              onPressed: _saving ? null : _save,
            ),
          ],
        ),
      ],
    );
    return AbsorbPointer(
      absorbing: _saving,
      child: ColoredBox(
        color: context.colors.elevated,
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(AppSpacing.x24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Expanded(child: Text(heading, style: context.type.h3)),
                  AppIconButton(
                    icon: LineIconGlyph.close,
                    tooltip: l.embassyProposeCloseTooltip,
                    onPressed:
                        _saving ? null : () => Navigator.of(context).pop(),
                  ),
                ],
              ),
              if (widget.isDraft) ...[
                const Gap(AppSpacing.x12),
                InlineNote(
                  embassyText(
                    context,
                    'Bu şablon henüz taslak durumunda. Yayınladığınızda "Yayında" sekmesine taşınır ve anlaşmalarda kullanılabilir.',
                    'This template is currently a draft. Publishing moves it to "Published" so it can be used in agreements.',
                  ),
                ),
              ],
              const Gap(AppSpacing.x16),
              LayoutBuilder(
                builder: (context, box) {
                  if (AppBreakpoints.isMedium(
                    box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
                  )) {
                    return Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        definition,
                        const Gap(AppSpacing.x16),
                        example,
                      ],
                    );
                  }
                  return Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(child: definition),
                      const Gap(AppSpacing.x32),
                      Expanded(child: example),
                    ],
                  );
                },
              ),
            ],
          ),
        ),
      ),
    );
  }
}
