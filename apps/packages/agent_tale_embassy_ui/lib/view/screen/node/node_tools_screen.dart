// Node tools (F-UI-06): the catalogue first; "Import a service" opens the
// OpenAPI form (by URL or pasted spec) with a preview where the operator picks
// operations and their data class. Operators also approve pending resyncs and
// manage the catalogue: class, agent access, test call. The Links tab holds the on-chain tool links with peers.
// Officers see both tabs read-only.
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

/// Operator changes to one tool that the node has not confirmed yet.
class _ToolEdit {
  const _ToolEdit({this.dataClass, this.agentEnabled});
  final String? dataClass;
  final bool? agentEnabled;

  bool get isEmpty => dataClass == null && agentEnabled == null;

  /// Making a tool Confidential also takes it away from agents, as the node
  /// does.
  _ToolEdit merge({String? cls, bool? agent}) => _ToolEdit(
        dataClass: cls ?? dataClass,
        agentEnabled: cls == 'confidential' ? false : agent ?? agentEnabled,
      );

  _ToolEdit changesFrom(NodeTool t) => _ToolEdit(
        dataClass: dataClass == t.dataClass ? null : dataClass,
        agentEnabled: agentEnabled == t.agentEnabled ? null : agentEnabled,
      );

  NodeTool applyTo(NodeTool t) =>
      t.copyWith(dataClass: dataClass, agentEnabled: agentEnabled);
}

class NodeToolsScreen extends StatefulWidget {
  const NodeToolsScreen({super.key, this.initialTab = 0});

  /// `0` = Catalogue, `1` = Links.
  final int initialTab;

  @override
  State<NodeToolsScreen> createState() => _NodeToolsScreenState();
}

class _NodeToolsScreenState extends State<NodeToolsScreen> {
  late int _tab = widget.initialTab == 1 ? 1 : 0;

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
  NodeResult<NodeToolCatalog>? _catalog;
  NodeImportResult? _preview;
  NodeError? _error;
  String? _notice;
  bool _importing = false;
  bool _importOpen = false;
  final _linkFormOpen = ValueNotifier<bool>(false);
  final _linksRefresh = ValueNotifier<int>(0);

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
    for (final c in [_search, _specUrl, _spec, _base]) {
      c.dispose();
    }
    _linkFormOpen.dispose();
    _linksRefresh.dispose();
    super.dispose();
  }

  /// Edits show at once: the row is the saved tool plus the edit being sent
  /// plus the edit waiting behind it.
  final _sending = <String, _ToolEdit>{};
  final _queued = <String, _ToolEdit>{};
  int _saves = 0;
  int _loads = 0;

  NodeTool _shown(NodeTool t) {
    final sent = _sending[t.id]?.applyTo(t) ?? t;
    return _queued[t.id]?.applyTo(sent) ?? sent;
  }

  /// [keepList] leaves the current list in place when the reload fails.
  Future<void> _load({bool keepList = false}) async {
    final load = ++_loads;
    final saves = _saves;
    final r = await NodeScope.of(context).session.api.tools();
    if (!mounted || load != _loads) return;
    // A save finished meanwhile, so this answer may predate it.
    if (saves != _saves) return _load(keepList: keepList);
    if (!r.ok && keepList && (_catalog?.ok ?? false)) return;
    setState(() {
      _catalog = r;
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
      setState(() {
        _importOpen = false;
        _notice = context.l10n.embassyToolResyncQueued;
      });
      _load();
    } else {
      setState(() => _preview = res);
    }
  }

  Future<void> _approve(NodePendingDiff d) async {
    final r = await NodeScope.of(context).session.api.approveResync(d);
    if (!mounted) return;
    if (!r.ok) return _fail(r.error);
    _load();
  }

  void _update(NodeTool t, {String? cls, bool? agent}) {
    setState(() {
      _error = null;
      _queued[t.id] =
          (_queued[t.id] ?? const _ToolEdit()).merge(cls: cls, agent: agent);
    });
    if (!_sending.containsKey(t.id)) _save(t.id);
  }

  /// Sends one tool's edits in order. Clicks made while a request is running
  /// collapse into the latest choice, which still goes out if the page closes.
  Future<void> _save(String id) async {
    final api = NodeScope.of(context).session.api;
    while (true) {
      final saved = _catalog?.data?.tools.where((t) => t.id == id).firstOrNull;
      final queued = _queued.remove(id);
      final edit = saved == null ? queued : queued?.changesFrom(saved);
      if (edit == null || edit.isEmpty) return;
      _sending[id] = edit;
      final r = await api.updateTool(
        id,
        dataClass: edit.dataClass,
        agentEnabled: edit.agentEnabled,
      );
      _sending.remove(id);
      if (!r.ok) {
        _queued.remove(id);
        if (!mounted) return;
        _fail(r.error);
        // After a timeout the node may still have applied the change.
        _load(keepList: true);
        return;
      }
      _saves++;
      final catalog = _catalog?.data;
      if (catalog != null) {
        _catalog = NodeResult.ok(catalog.withTool(r.data!));
      }
      if (mounted) setState(() {});
    }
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

  Widget _importForm(BuildContext context, bool canImport) {
    final l = context.l10n;
    return ModuleSection(
      label: l.embassyToolImport,
      trailing: TextLinkButton(
        label: embassyText(context, 'Kapat', 'Close'),
        onPressed: () => setState(() => _importOpen = false),
      ),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 720),
        child: LayoutBuilder(
          builder: (context, box) {
            final stacked = AppBreakpoints.isMobile(
              box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
            );
            final specUrlField = AppTextField(
              controller: _specUrl,
              label: l.embassyToolSpecUrl,
              dense: true,
              keyboardType: TextInputType.url,
              onChanged: (_) => setState(() {}),
            );
            final baseUriField = AppTextField(
              controller: _base,
              label: l.embassyToolBaseUri,
              helper: l.embassyToolBaseHelper,
              dense: true,
              keyboardType: TextInputType.url,
            );
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (stacked) ...[
                  specUrlField,
                  const Gap(AppSpacing.x12),
                  baseUriField,
                ] else
                  Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(child: specUrlField),
                      const Gap(AppSpacing.x12),
                      Expanded(child: baseUriField),
                    ],
                  ),
                const Gap(AppSpacing.x12),
                AppTextField(
                  controller: _spec,
                  label: l.embassyToolSpecPaste,
                  dense: true,
                  maxLines: 5,
                  minLines: 2,
                  autocorrect: false,
                  enableSuggestions: false,
                  style: context.type.monoSmall,
                  onChanged: (_) => setState(() {}),
                ),
                const Gap(AppSpacing.x12),
                Align(
                  alignment: Alignment.centerLeft,
                  child: PrimaryButton(
                    label: l.embassyToolPreview,
                    isLoading: _importing,
                    onPressed: canImport ? _import : null,
                  ),
                ),
                if (_preview != null) ...[
                  const Gap(AppSpacing.x16),
                  NodeImportPreview(
                    result: _preview!,
                    onDone: (n) {
                      setState(() {
                        _preview = null;
                        _importOpen = false;
                        _notice = l.embassyToolImported(n);
                      });
                      _load();
                    },
                  ),
                ],
              ],
            );
          },
        ),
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

  Widget _primaryAction(BuildContext context) {
    final l = context.l10n;
    // Keep both tab CTAs the same width so switching tabs never shifts the
    // Refresh link or changes the primary button size.
    return IntrinsicWidth(
      child: IndexedStack(
        index: _tab,
        sizing: StackFit.passthrough,
        children: [
          PrimaryButton(
            label: l.embassyToolImport,
            icon: LineIconGlyph.plus,
            onPressed: () => setState(() => _importOpen = !_importOpen),
          ),
          PrimaryButton(
            label: l.embassyProposeTitle,
            icon: LineIconGlyph.plus,
            onPressed: () => _linkFormOpen.value = !_linkFormOpen.value,
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final cat = _catalog;
    final tools = [
      for (final t in cat?.data?.tools ?? const <NodeTool>[]) _shown(t),
    ];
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
            formOpen: _linkFormOpen,
            refreshTrigger: _linksRefresh,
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
              actions: [
                TextLinkButton(
                  label: l.embassyAppRefresh,
                  icon: LineIconGlyph.refresh,
                  onPressed: () => _linksRefresh.value++,
                ),
                if (isOperator) _primaryAction(context),
              ],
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
                  TextLinkButton(
                    label: l.embassyAppRefresh,
                    icon: LineIconGlyph.refresh,
                    onPressed: _load,
                  ),
                  if (isOperator) _primaryAction(context),
                ],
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
              if (isOperator && _importOpen) _importForm(context, canImport),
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
              Padding(
                padding: const EdgeInsets.only(top: AppSpacing.x20),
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
                                      hasFilters
                                          ? l.embassyToolResults(
                                              filtered.length,
                                              tools.length,
                                            )
                                          : embassyText(
                                              context,
                                              '${tools.length} araç · ${services.length} servis',
                                              '${tools.length} tools · ${services.length} services',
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
