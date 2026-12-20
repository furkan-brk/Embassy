// Node tools (F-UI-06): import an OpenAPI service (by URL or pasted spec)
// with a preview where the operator picks operations and their data class,
// approve pending resyncs, propose services found on the network, and manage
// the catalogue — class, agent access, test call. The Links tab holds the
// on-chain tool links with peers. Officers see both tabs read-only.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_ops_models.dart';
import '../../../service/node/node_api_ops.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_design.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_scope.dart';
import '../../widget/node/node_table.dart';
import '../../widget/node/node_tool_links.dart';
import '../../widget/node/node_tool_widgets.dart';

class NodeToolsScreen extends StatefulWidget {
  const NodeToolsScreen({super.key, this.initialTab = 0});

  /// `0` = Catalogue, `1` = Links.
  final int initialTab;

  @override
  State<NodeToolsScreen> createState() => _NodeToolsScreenState();
}

class _NodeToolsScreenState extends State<NodeToolsScreen> {
  late int _tab = widget.initialTab == 1 ? 1 : 0;
  final _proposeOpen = ValueNotifier<bool>(false);

  void _selectTab(int tab) {
    setState(() => _tab = tab);
    context.selectNodeTab('/tools', tab == 1 ? 'links' : '');
  }

  /// A tool named in a link row filters the catalogue.
  void _showTool(String name) {
    _search.text = name;
    _service = '';
    _class = '';
    _access = '';
    _selectTab(0);
  }

  final _search = TextEditingController();
  String _service = '';
  String _class = '';
  String _access = '';

  void _resetFilters() => setState(() {
        _search.clear();
        _service = '';
        _class = '';
        _access = '';
      });

  final _specUrl = TextEditingController();
  final _spec = TextEditingController();
  final _base = TextEditingController();
  final _cidrs = TextEditingController();
  NodeResult<NodeToolCatalog>? _catalog;
  NodeImportResult? _preview;
  List<NodeServiceCandidate>? _candidates;
  NodeError? _error;
  String? _notice;
  bool _importing = false;
  bool _discovering = false;

  /// Which add-a-service form is open: '', 'import' or 'discover'.
  String _addMode = '';
  bool _addModeSet = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_catalog == null) _load();
  }

  @override
  void didUpdateWidget(covariant NodeToolsScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.initialTab != widget.initialTab) {
      _tab = widget.initialTab == 1 ? 1 : 0;
    }
  }

  @override
  void dispose() {
    _proposeOpen.dispose();
    for (final c in [_search, _specUrl, _spec, _base, _cidrs]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _load() async {
    final r = await NodeScope.of(context).session.api.tools();
    if (!mounted) return;
    setState(() {
      _catalog = r;
      if (!_addModeSet && r.ok && r.data!.tools.isEmpty) _addMode = 'import';
      _addModeSet = true;
      if (r.ok && !r.data!.tools.any((t) => t.service == _service)) {
        _service = '';
      }
    });
  }

  void _fail(NodeError? e) => setState(() {
        _error = e;
        _notice = null;
      });

  Future<void> _import() async {
    setState(() {
      _importing = true;
      _error = null;
      _notice = null;
      _preview = null;
    });
    final r = await NodeScope.of(context).session.api.importSpec(
          specUrl: _specUrl.text.trim(),
          spec: _spec.text,
          baseUri: _base.text.trim(),
        );
    if (!mounted) return;
    setState(() => _importing = false);
    if (!r.ok) return _fail(r.error);
    final res = r.data!;
    if (res.isResync) {
      setState(() => _notice = context.l10n.embassyToolResyncQueued);
      _load();
    } else {
      setState(() => _preview = res);
    }
  }

  Future<void> _discover() async {
    setState(() {
      _discovering = true;
      _error = null;
    });
    final cidrs = [
      for (final c in _cidrs.text.split(RegExp(r'[,\s]+')))
        if (c.trim().isNotEmpty) c.trim(),
    ];
    final r = await NodeScope.of(context)
        .session
        .api
        .discoverServices(cidrs: cidrs, useDocker: cidrs.isEmpty);
    if (!mounted) return;
    setState(() {
      _discovering = false;
      if (r.ok) _candidates = r.data;
    });
    if (!r.ok) _fail(r.error);
  }

  Future<void> _approve(NodePendingDiff d) async {
    final r = await NodeScope.of(context).session.api.approveResync(d);
    if (!mounted) return;
    if (!r.ok) return _fail(r.error);
    _load();
  }

  Future<void> _update(NodeTool t, {String? cls, bool? agent}) async {
    final r = await NodeScope.of(context)
        .session
        .api
        .updateTool(t.id, dataClass: cls, agentEnabled: agent);
    if (!mounted) return;
    if (!r.ok) return _fail(r.error);
    _load();
  }

  NodeTool? _selected;
  bool _narrow = false;
  void _test(NodeTool t) {
    if (!_narrow) {
      setState(() => _selected = _selected?.id == t.id ? null : t);
      return;
    }
    final scope = NodeScope.of(context);
    showNodeModalDialog<void>(
      context,
      maxWidth: 620,
      scrollable: false,
      showClose: false,
      contentPadding: EdgeInsets.zero,
      builder: (ctx) => NodeScope(
        session: scope.session,
        routePrefix: scope.routePrefix,
        events: scope.events,
        child: NodeToolTestSheet(
          tool: t,
          onClose: () => Navigator.of(ctx).pop(),
        ),
      ),
    );
  }

  void _toggleAdd(String mode) =>
      setState(() => _addMode = _addMode == mode ? '' : mode);

  Widget _importForm(BuildContext context, bool canImport) {
    final l = context.l10n;
    return ModuleSection(
      label: l.embassyToolImport,
      trailing: TextLinkButton(
        label: embassyText(context, 'Kapat', 'Close'),
        onPressed: () => setState(() => _addMode = ''),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          AppTextField(
            controller: _specUrl,
            label: l.embassyToolSpecUrl,
            keyboardType: TextInputType.url,
            onChanged: (_) => setState(() {}),
          ),
          const Gap(AppSpacing.x12),
          AppTextField(
            controller: _spec,
            label: l.embassyToolSpecPaste,
            maxLines: 6,
            minLines: 2,
            autocorrect: false,
            enableSuggestions: false,
            style: context.type.monoSmall,
            onChanged: (_) => setState(() {}),
          ),
          const Gap(AppSpacing.x12),
          AppTextField(
            controller: _base,
            label: l.embassyToolBaseUri,
            helper: l.embassyToolBaseHelper,
            keyboardType: TextInputType.url,
          ),
          const Gap(AppSpacing.x12),
          PrimaryButton(
            label: l.embassyToolPreview,
            isLoading: _importing,
            onPressed: canImport ? _import : null,
          ),
          if (_preview != null) ...[
            const Gap(AppSpacing.x16),
            NodeImportPreview(
              result: _preview!,
              onDone: (n) {
                setState(() {
                  _preview = null;
                  _notice = l.embassyToolImported(n);
                });
                _load();
              },
            ),
          ],
        ],
      ),
    );
  }

  Widget _discoverForm(BuildContext context) {
    final l = context.l10n;
    return ModuleSection(
      label: l.embassyToolDiscover,
      trailing: TextLinkButton(
        label: embassyText(context, 'Kapat', 'Close'),
        onPressed: () => setState(() => _addMode = ''),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          AppTextField(
            controller: _cidrs,
            label: l.embassyToolCidrs,
            helper: l.embassyToolCidrsHelper,
          ),
          const Gap(AppSpacing.x12),
          SecondaryButton(
            label: l.embassyToolDiscoverCta,
            isLoading: _discovering,
            onPressed: _discovering ? null : _discover,
          ),
          if (_candidates != null && _candidates!.isEmpty)
            InlineNote(l.embassyToolNoCandidates),
          for (final c in _candidates ?? const <NodeServiceCandidate>[])
            ListRow(
              adaptiveTrailing: true,
              title: c.title.isEmpty ? c.baseUri : c.title,
              subtitle: '${c.specUrl} · ${c.source}',
              trailing: TextLinkButton(
                label: l.embassyToolUseCandidate,
                onPressed: () => setState(() {
                  _specUrl.text = c.specUrl;
                  _base.text = c.baseUri;
                  _addMode = 'import';
                }),
              ),
            ),
        ],
      ),
    );
  }

  Widget _filters(
    BuildContext context,
    List<String> services,
    bool hasFilters,
  ) {
    final l = context.l10n;
    return NodeFilterBar(
      search: NodeSearchField(
        controller: _search,
        label: embassyText(context, 'Ara', 'Search'),
        hint: l.embassyToolSearch,
        onChanged: (_) => setState(() {}),
      ),
      selects: [
        for (final (label, value, options, select) in [
          (
            l.embassyToolService,
            _service,
            {for (final s in services) s: s},
            (String v) => _service = v
          ),
          (
            l.embassyToolClass,
            _class,
            {
              for (final c in kNodeDataClasses)
                c: nodeDataClassLabel(context, c),
            },
            (String v) => _class = v
          ),
          (
            l.embassyToolAgentAccess,
            _access,
            {
              'enabled': l.embassyToolEnabled,
              'disabled': l.embassyToolDisabled,
            },
            (String v) => _access = v
          ),
        ])
          NodeFilterSelect(
            label: label,
            value: value,
            allLabel: l.embassyAgrFilterAll,
            options: options,
            onChanged: (v) => setState(() => select(v)),
          ),
      ],
      trailing: hasFilters
          ? TextLinkButton(
              label: l.embassyAuditClearFilters,
              onPressed: _resetFilters,
            )
          : null,
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final cat = _catalog;
    final tools = cat?.data?.tools ?? const <NodeTool>[];
    final services = tools
        .map((t) => t.service)
        .where((s) => s.isNotEmpty)
        .toSet()
        .toList()
      ..sort();
    final query = _search.text.trim();
    final filtered = tools
        .where(
          (t) => t.matchesCatalog(
            query,
            service: _service,
            dataClass: _class,
            access: _access,
          ),
        )
        .toList(growable: false);
    final hasFilters = query.isNotEmpty ||
        _service.isNotEmpty ||
        _class.isNotEmpty ||
        _access.isNotEmpty;
    final canImport = !_importing &&
        (_specUrl.text.trim().isNotEmpty || _spec.text.trim().isNotEmpty);
    final selected = filtered.where((t) => t.id == _selected?.id).firstOrNull;
    final catalogReady = cat != null && cat.ok && tools.isNotEmpty;
    final isOperator =
        NodeScope.of(context).session.roles.contains(NodeRole.operator);
    final names = {for (final t in tools) t.name};
    String? known(String scoped) {
      final name = scoped.split('/').last;
      return names.contains(name) ? name : null;
    }

    final tabs = AppTabs(
      revealSelected: true,
      tabs: [
        AppTab(label: embassyText(context, 'Katalog', 'Catalogue')),
        AppTab(label: embassyText(context, 'Bağlantılar', 'Links')),
      ],
      selected: _tab,
      onChanged: _selectTab,
    );
    if (_tab == 1) {
      return ModulePage(
        slivers: [
          NodeToolLinksSection(
            formOpen: _proposeOpen,
            onTool: (scoped) {
              final name = known(scoped);
              if (name != null) _showTool(name);
            },
            knowsTool: (scoped) => known(scoped) != null,
          ),
        ],
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ModulePageHeader(
              eyebrow: embassyText(context, 'Yerel çalışma', 'Local work'),
              title: l.embassyNodeNavTools,
              subtitle: l.embassyToolsLede,
              ctaLabel: isOperator
                  ? embassyText(context, 'Bağlantı öner', 'Propose link')
                  : null,
              onCta: isOperator
                  ? () => _proposeOpen.value = !_proposeOpen.value
                  : null,
            ),
            tabs,
          ],
        ),
      );
    }
    return LayoutBuilder(
      builder: (context, b) {
        _narrow = AppBreakpoints.isMobile(
          b.maxWidth / MediaQuery.textScalerOf(context).scale(1),
        );
        return ModulePage(
          slivers: [
            if (catalogReady && filtered.isNotEmpty)
              NodeSliverTable(
                columns: nodeToolColumns(context),
                trailingWidth: 72,
                rowCount: filtered.length,
                rowBuilder: (context, index) {
                  final t = filtered[index];
                  return nodeToolTableRow(
                    context,
                    tool: t,
                    selected: t.id == selected?.id,
                    onClass: isOperator ? (c) => _update(t, cls: c) : null,
                    onAgent: isOperator ? (v) => _update(t, agent: v) : null,
                    onTest: isOperator ? () => _test(t) : null,
                  );
                },
              ),
            if (selected != null && !_narrow)
              SliverToBoxAdapter(
                child: ModuleSection(
                  label: l.embassyToolTestTitle(selected.name),
                  trailing: TextLinkButton(
                    label: embassyText(context, 'Kapat', 'Close'),
                    onPressed: () => setState(() => _selected = null),
                  ),
                  child: NodeToolTestSheet(
                    key: ValueKey(selected.id),
                    tool: selected,
                    embedded: true,
                  ),
                ),
              ),
          ],
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              ModulePageHeader(
                eyebrow: embassyText(context, 'Yerel çalışma', 'Local work'),
                title: l.embassyNodeNavTools,
                subtitle: l.embassyToolsLede,
                actions: [
                  if (isOperator)
                    SecondaryButton(
                      label: embassyText(
                        context,
                        'Ağda keşfet',
                        'Discover in network',
                      ),
                      icon: LineIconGlyph.search,
                      onPressed: () => _toggleAdd('discover'),
                    ),
                ],
                ctaLabel: isOperator
                    ? embassyText(
                        context,
                        'OpenAPI içe aktar',
                        'Import OpenAPI',
                      )
                    : null,
                onCta: isOperator ? () => _toggleAdd('import') : null,
              ),
              tabs,
              if (!isOperator)
                InlineNote(
                  embassyText(
                    context,
                    'Katalog yalnız okunur; değişiklikleri Operator yapar.',
                    'The catalogue is read-only; an Operator makes changes.',
                  ),
                  tone: NoteTone.info,
                ),
              if (_error != null) EmbassyErrorNote(_error!),
              if (_notice != null) InlineNote(_notice!, tone: NoteTone.ok),
              if (_addMode == 'import') _importForm(context, canImport),
              if (_addMode == 'discover') _discoverForm(context),
              if (cat?.data?.pending.isNotEmpty ?? false)
                ModuleSection(
                  label: l.embassyToolPending,
                  child: Column(
                    children: [
                      for (final d in cat!.data!.pending)
                        ListRow(
                          adaptiveTrailing: true,
                          title: d.service,
                          subtitle: l.embassyToolPendingCounts(
                            d.added,
                            d.changed,
                            d.removed,
                          ),
                          trailing: isOperator
                              ? SecondaryButton(
                                  label: l.embassyToolApprove,
                                  onPressed: () => _approve(d),
                                )
                              : null,
                        ),
                    ],
                  ),
                ),
              ModuleSection(
                label: l.embassyToolCatalog,
                trailing: catalogReady
                    ? Text(
                        embassyText(
                          context,
                          '${tools.length} araç · ${services.length} servis',
                          '${tools.length} tools · ${services.length} services',
                        ),
                        style: context.type.small,
                      )
                    : null,
                child: cat == null
                    ? const ModuleStateView(
                        kind: ModuleStateKind.loading,
                        eyebrow: '',
                      )
                    : !cat.ok
                        ? EmbassyErrorNote(cat.error!, onRetry: _load)
                        : tools.isEmpty
                            ? ModuleStateView(
                                kind: ModuleStateKind.empty,
                                eyebrow: l.embassyNodeNavTools,
                                message: l.embassyToolEmpty,
                                showMark: false,
                              )
                            : Column(
                                crossAxisAlignment: CrossAxisAlignment.stretch,
                                children: [
                                  _filters(context, services, hasFilters),
                                  const Gap(AppSpacing.x12),
                                  Semantics(
                                    liveRegion: true,
                                    child: Text(
                                      l.embassyToolResults(
                                        filtered.length,
                                        tools.length,
                                      ),
                                      style: context.type.small,
                                    ),
                                  ),
                                  if (filtered.isEmpty)
                                    InlineNote(l.embassyNodeFilteredEmpty),
                                  const Gap(AppSpacing.x8),
                                ],
                              ),
              ),
            ],
          ),
        );
      },
    );
  }
}
