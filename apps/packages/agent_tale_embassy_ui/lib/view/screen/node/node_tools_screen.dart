// Node tools (F-UI-06): import an OpenAPI service (by URL or pasted spec)
// with a preview where the operator picks operations and their data class,
// approve pending resyncs, propose services found on the network, and manage
// the catalogue — class, agent access, test call.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_ops_models.dart';
import '../../../service/node/node_api_ops.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_design.dart';
import '../../widget/node/node_expandable_section.dart';
import '../../widget/node/node_scope.dart';
import '../../widget/node/node_tool_widgets.dart';

class NodeToolsScreen extends StatefulWidget {
  const NodeToolsScreen({super.key});

  @override
  State<NodeToolsScreen> createState() => _NodeToolsScreenState();
}

class _NodeToolsScreenState extends State<NodeToolsScreen> {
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

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_catalog == null) _load();
  }

  @override
  void dispose() {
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
  bool _wide = false;
  void _test(NodeTool t) {
    if (_wide) {
      setState(() => _selected = t);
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
    Widget page() => ModulePage(
          slivers: [
            if (filtered.isNotEmpty)
              SliverList.builder(
                itemCount: filtered.length,
                itemBuilder: (_, index) {
                  final t = filtered[index];
                  return NodeToolRow(
                    key: ValueKey(t.id),
                    tool: t,
                    onClass: (c) => _update(t, cls: c),
                    onAgent: (v) => _update(t, agent: v),
                    onTest: () => _test(t),
                  );
                },
              ),
          ],
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              ModulePageHeader(
                eyebrow: l.embassyNodeAppTitle,
                title: l.embassyNodeNavTools,
                subtitle: l.embassyToolsLede,
              ),
              if (_error != null) EmbassyErrorNote(_error!),
              if (_notice != null) InlineNote(_notice!, tone: NoteTone.ok),
              if (cat != null)
                NodeExpandableSection(
                  label: l.embassyToolAdd,
                  initiallyOpen: tools.isEmpty,
                  maintainState: true,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      ModuleSection(
                        label: l.embassyToolImport,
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
                      ),
                      ModuleSection(
                        label: l.embassyToolDiscover,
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
                            for (final c in _candidates ??
                                const <NodeServiceCandidate>[])
                              ListRow(
                                adaptiveTrailing: true,
                                title: c.title.isEmpty ? c.baseUri : c.title,
                                subtitle: '${c.specUrl} · ${c.source}',
                                trailing: TextLinkButton(
                                  label: l.embassyToolUseCandidate,
                                  onPressed: () => setState(() {
                                    _specUrl.text = c.specUrl;
                                    _base.text = c.baseUri;
                                  }),
                                ),
                              ),
                          ],
                        ),
                      ),
                    ],
                  ),
                ),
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
                          trailing: SecondaryButton(
                            label: l.embassyToolApprove,
                            onPressed: () => _approve(d),
                          ),
                        ),
                    ],
                  ),
                ),
              ModuleSection(
                label: l.embassyToolCatalog,
                child: cat == null
                    ? const ModuleStateView(
                        kind: ModuleStateKind.loading,
                        eyebrow: '',
                      )
                    : !cat.ok
                        ? EmbassyErrorNote(cat.error!, onRetry: _load)
                        : cat.data!.tools.isEmpty
                            ? ModuleStateView(
                                kind: ModuleStateKind.empty,
                                eyebrow: l.embassyNodeNavTools,
                                message: l.embassyToolEmpty,
                                showMark: false,
                              )
                            : Column(
                                crossAxisAlignment: CrossAxisAlignment.stretch,
                                children: [
                                  AppTextField(
                                    controller: _search,
                                    label: l.embassyToolSearch,
                                    onChanged: (_) => setState(() {}),
                                  ),
                                  const Gap(AppSpacing.x12),
                                  Wrap(
                                    spacing: AppSpacing.x12,
                                    runSpacing: AppSpacing.x12,
                                    crossAxisAlignment: WrapCrossAlignment.end,
                                    children: [
                                      for (final (label, value, options, select)
                                          in [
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
                                        SizedBox(
                                          width: 220,
                                          child: AppDropdown<String>(
                                            label: label,
                                            value: value,
                                            items: [
                                              AppDropdownItem(
                                                '',
                                                l.embassyAgrFilterAll,
                                              ),
                                              for (final e in options.entries)
                                                AppDropdownItem(e.key, e.value),
                                            ],
                                            onChanged: (v) =>
                                                setState(() => select(v ?? '')),
                                          ),
                                        ),
                                      if (hasFilters)
                                        TextLinkButton(
                                          label: l.embassyAuditClearFilters,
                                          onPressed: _resetFilters,
                                        ),
                                    ],
                                  ),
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
                                ],
                              ),
              ),
            ],
          ),
        );
    return LayoutBuilder(
      builder: (context, b) {
        _wide = AppBreakpoints.isDesktop(
          b.maxWidth / MediaQuery.textScalerOf(context).scale(1),
        );
        final selected =
            filtered.where((t) => t.id == _selected?.id).firstOrNull;
        if (!_wide || selected == null) return page();
        return Row(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Expanded(child: page()),
            Container(
              width: 340,
              decoration: BoxDecoration(
                color: context.colors.card,
                border:
                    Border(left: BorderSide(color: context.colors.hairline)),
              ),
              child: Column(
                children: [
                  Align(
                    alignment: Alignment.centerRight,
                    child: CloseButton(
                      onPressed: () => setState(() => _selected = null),
                    ),
                  ),
                  Expanded(
                    child: NodeToolTestSheet(
                      key: ValueKey(selected.id),
                      tool: selected,
                    ),
                  ),
                ],
              ),
            ),
          ],
        );
      },
    );
  }
}
