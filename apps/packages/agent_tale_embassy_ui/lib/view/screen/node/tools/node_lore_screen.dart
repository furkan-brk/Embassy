// Node Lore (F-UI-14, F-EXE-10): the node's local index of verified inbound
// reports, laid out like Agent Tale's Lore page — header, search on top,
// tabs, report list on the left and the selected report on the right. Typing
// in the search box swaps the list for matching chunks. Only the node's own
// endpoints are used (`GET /inbound`, `POST|DELETE /inbound/{id}/lore`,
// `GET /inbound/lore/search`); the data never leaves this node.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_delivery_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api_delivery.dart';
import '../../../widget/node/agreements/node_agreement_widgets.dart';
import '../../../widget/node/common/embassy_error_note.dart';
import '../../../widget/node/common/node_feedback.dart';
import '../../../widget/node/common/node_table.dart';
import '../../../widget/node/shell/node_role_labels.dart';
import '../../../widget/node/shell/node_scope.dart';
import '../../../widget/node/tools/node_lore_widgets.dart';

class NodeLoreScreen extends StatefulWidget {
  const NodeLoreScreen({super.key});
  @override
  State<NodeLoreScreen> createState() => _NodeLoreScreenState();
}

class _NodeLoreScreenState extends State<NodeLoreScreen> {
  final _query = TextEditingController();
  Timer? _debounce;
  int _loadSeq = 0;
  bool _loadingReports = false;
  int _searchSeq = 0;

  List<NodeInboundReport>? _reports;
  NodeError? _error;

  /// 0 = indexed, 1 = not indexed yet.
  int _tab = 0;
  String? _selectedId;

  /// Narrow layout: the detail pane replaces the list until Back.
  bool _showDetail = false;

  List<NodeLoreChunk>? _hits;
  NodeError? _searchError;
  bool _searching = false;

  bool get _searchActive => _query.text.trim().isNotEmpty;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (!_loadingReports && _reports == null && _error == null) _load();
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _query.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final id = ++_loadSeq;
    setState(() => _loadingReports = true);
    final res = await NodeScope.of(context).session.api.inboundReports();
    if (!mounted || id != _loadSeq) return;
    final previous = _error;
    setState(() {
      _loadingReports = false;
      _error = res.error;
      if (res.ok) {
        // Only fully verified reports whose hashes match and that carry no
        // manual dispute belong in Lore (F-EXE-10). Newest first.
        _reports = [
          for (final r in res.data ?? const <NodeInboundReport>[])
            if (r.isVerified && r.hashesMatch != false && !r.hasManualDispute)
              r,
        ]..sort(
            (a, b) => (b.receivedAt ?? DateTime(0))
                .compareTo(a.receivedAt ?? DateTime(0)),
          );
      }
    });
    if (_reports != null) {
      showEmbassyRefreshError(context, res.error, previous: previous);
    }
  }

  void _onQueryChanged(String _) {
    _debounce?.cancel();
    if (!_searchActive) {
      _clearSearch();
      return;
    }
    ++_searchSeq;
    setState(() {
      _searching = true;
      _searchError = null;
      _hits = null;
    });
    _debounce = Timer(AppAnimations.inputDebounce, _search);
  }

  Future<void> _search() async {
    final text = _query.text.trim();
    if (text.isEmpty) return;
    final id = ++_searchSeq;
    setState(() => _searching = true);
    final res = await NodeScope.of(context).session.api.searchInboundLore(text);
    if (!mounted || id != _searchSeq) return;
    setState(() {
      _searching = false;
      _searchError = res.error;
      _hits = res.data;
    });
  }

  void _clearSearch() {
    _debounce?.cancel();
    ++_searchSeq;
    if (_query.text.isNotEmpty) _query.clear();
    setState(() {
      _hits = null;
      _searchError = null;
      _searching = false;
    });
  }

  void _select(String reportId) => setState(() {
        _selectedId = reportId;
        _showDetail = true;
      });

  /// A search hit opens its report on the Indexed tab.
  void _openHit(NodeLoreChunk h) {
    _clearSearch();
    setState(() {
      _tab = 0;
      _selectedId = h.reportId;
      _showDetail = true;
    });
  }

  void _replace(NodeInboundReport updated) {
    final list = _reports;
    if (list == null) return;
    setState(() {
      _reports = [
        for (final r in list) r.reportId == updated.reportId ? updated : r,
      ];
      // Follow the report to the tab it now belongs to.
      _tab = updated.inLore ? 0 : 1;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final reports = _reports;
    final indexed = reports?.where((r) => r.inLore).toList() ?? const [];
    final open = reports?.where((r) => !r.inLore).toList() ?? const [];
    final visible = _tab == 0 ? indexed : open;

    return ModulePage(
      maxWidth: AppSizing.pageMaxWide,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: '',
            title: context.l10n.navLore,
            subtitle: l.embassyInbLoreDataStaysNote,
            actions: [
              SecondaryButton(
                label: l.embassyAppRefresh,
                icon: LineIconGlyph.refresh,
                onPressed: () {
                  _load();
                  if (_searchActive) {
                    _debounce?.cancel();
                    _search();
                  }
                },
              ),
            ],
          ),
          const Gap(AppSpacing.x20),
          NodeFilterBar(
            search: NodeSearchField(
              controller: _query,
              semanticLabel: l.embassyInbLoreSearchSection,
              hint: context.l10n.embassyLoreSearchChunksOfIndexedReports,
              onChanged: _onQueryChanged,
            ),
            trailing: _searchActive
                ? TextLinkButton(
                    label: context.l10n.embassyLoreClearSearch,
                    onPressed: _clearSearch,
                  )
                : null,
          ),
          const Gap(AppSpacing.x20),
          if (_error != null && reports == null) ...[
            EmbassyErrorNote(_error!, onRetry: _load),
            const Gap(AppSpacing.x12),
          ],
          if (_searchActive)
            _results(context)
          else ...[
            AppTabs(
              selected: _tab,
              onChanged: (i) => setState(() {
                _tab = i;
                _showDetail = false;
              }),
              tabs: [
                AppTab(
                  label: context.l10n.embassyLoreIndexed,
                  count: reports == null ? null : indexed.length,
                ),
                AppTab(
                  label: context.l10n.embassyLoreNotIndexed,
                  count: reports == null ? null : open.length,
                ),
              ],
            ),
            const Gap(AppSpacing.x20),
            if (reports == null && _error == null)
              const ModuleStateView(
                kind: ModuleStateKind.loading,
                eyebrow: '',
                skeletonRows: 4,
              )
            else if (reports != null && visible.isEmpty)
              ModuleStateView(
                kind: ModuleStateKind.empty,
                eyebrow: context.l10n.navLore,
                message: _tab == 0
                    ? context.l10n.embassyLoreNoReportsInTheIndex
                    : context.l10n.embassyLoreNoVerifiedReportsLeftToIndex,
                detail: _tab == 0 && open.isNotEmpty
                    ? context.l10n.embassyLoreIndexAReportFromTheNotIndexedTab
                    : null,
                showMark: false,
              )
            else if (reports != null)
              _masterDetail(context, visible),
          ],
        ],
      ),
    );
  }

  Widget _masterDetail(BuildContext context, List<NodeInboundReport> list) {
    final selected = list.firstWhere(
      (r) => r.reportId == _selectedId,
      orElse: () => list.first,
    );
    final detail = NodeLoreReportDetail(
      key: ValueKey(selected.reportId),
      report: selected,
      onChanged: _replace,
    );
    final picker = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final r in list)
          ListRow(
            title: nodeLoreReportTitle(r),
            subtitle: [
              shortAddress(r.agreementId),
              nodeDate(context, r.receivedAt),
            ].join(' · '),
            leading: LineIcon(
              r.inLore ? LineIconGlyph.book : LineIconGlyph.file,
              size: AppSpacing.lg,
              color: context.colors.textM,
            ),
            selected: r.reportId == selected.reportId,
            onTap: () => _select(r.reportId),
          ),
      ],
    );
    return LayoutBuilder(
      builder: (context, box) {
        final width = box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
        if (!AppBreakpoints.isNarrow(width)) {
          return Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(width: AppSizing.masterListWidth, child: picker),
              const Gap(AppSpacing.lg),
              Expanded(child: detail),
            ],
          );
        }
        if (!_showDetail) return picker;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            DetailHeader.compact(
              title: nodeLoreReportTitle(selected),
              backLabel: context.l10n.commonBack,
              onBack: () => setState(() => _showDetail = false),
            ),
            const Gap(AppSpacing.sm),
            detail,
          ],
        );
      },
    );
  }

  Widget _results(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    // Reports and search can finish in either order. Join only current data.
    if (_error != null) return const SizedBox.shrink();
    if (_searching || _loadingReports || _reports == null) {
      return const ModuleStateView(
        kind: ModuleStateKind.loading,
        eyebrow: '',
        skeletonRows: 4,
      );
    }
    if (_searchError != null) {
      return EmbassyErrorNote(_searchError!, onRetry: _search);
    }
    final byId = {
      for (final r in _reports!)
        if (r.inLore) r.reportId: r,
    };
    final hits = _hits?.where((h) => byId.containsKey(h.reportId)).toList();
    if (hits == null || hits.isEmpty) {
      return ModuleStateView(
        kind: ModuleStateKind.empty,
        eyebrow: l.embassyInbLoreSearchSection,
        message: l.embassyInbLoreSearchEmpty,
        showMark: false,
      );
    }
    final reportCount = hits.map((h) => h.reportId).toSet().length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Semantics(
          liveRegion: true,
          child: Text(
            context.l10n.embassyLoreSearchSummary(hits.length, reportCount),
            style: context.type.monoSmall.copyWith(color: c.textM),
          ),
        ),
        const Gap(AppSpacing.x12),
        for (final h in hits)
          NodeLoreHitRow(
            hit: h,
            title: nodeLoreReportTitle(byId[h.reportId]!),
            onOpen: () => _openHit(h),
          ),
      ],
    );
  }
}
