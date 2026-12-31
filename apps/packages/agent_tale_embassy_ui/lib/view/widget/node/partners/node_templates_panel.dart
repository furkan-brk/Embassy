// Report templates tab: the list of templates and the selected one.
part of 'node_partner_widgets.dart';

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
              ctx.l10n.embassyPartnerVersionsHint(list.length),
              style: ctx.type.small,
            ),
            const Gap(AppSpacing.x12),
            for (final version in list)
              ListRow(
                key: ValueKey(
                  'tpl-ver-${version.templateId}-${version.version}',
                ),
                title: context.l10n.embassyUiVersionTitle(
                  version.version,
                  version.name.isNotEmpty ? version.name : version.templateId,
                ),
                subtitle: [
                  version.format.toUpperCase(),
                  context.l10n.embassyUiBytes(version.maxBytes),
                  if (version.createdAt != null)
                    nodeDateTime(context, version.createdAt),
                  if (version.templateHash.isNotEmpty)
                    shortAddress(version.templateHash),
                ].join(' · '),
                trailing: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    if (version.version == latestVersion) ...[
                      NodeStatusLabel(
                        label: ctx.l10n.embassyPartnerLatest,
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
          topGap: AppSpacing.x20,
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
                                  runSpacing: AppSpacing.x8,
                                  crossAxisAlignment: WrapCrossAlignment.center,
                                  children: [
                                    TextLinkButton(
                                      label:
                                          context.l10n.embassyPartnerVersions,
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
