// Node Audit Trail screen (F-UI-15, SDD Fig 23, F-STO-06..09, UC-16, UC-17):
// - Adım 1: free search inside the event, actor and date filters, applied
//   together; cursor-paged list (`after`/`limit` for 10k+ logs); click any
//   entry for full fields + hash chain (`prev_hash` -> `entry_hash`).
// - Adım 2: Verify integrity (`POST /api/v1/audit/verify`) opens its result as
//   a report; Ed25519-signed JSONL/JSON/CSV export
//   (`POST /api/v1/audit/export`) of what the filters leave.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_ops_models.dart';
import '../../../../service/node/node_api_ops.dart';
import '../../../widget/node/audit/node_audit_filters.dart';
import '../../../widget/node/audit/node_audit_list.dart';
import '../../../widget/node/audit/node_audit_report.dart';
import '../../../widget/node/common/embassy_error_note.dart';
import '../../../widget/node/common/node_design.dart';
import '../../../widget/node/common/node_feedback.dart';
import '../../../widget/node/common/node_names.dart';
import '../../../widget/node/common/node_pdf_download.dart';
import '../../../widget/node/common/node_table.dart';
import '../../../widget/node/shell/node_scope.dart';
import '../delivery/node_inbound_detail_screen.dart';

class NodeAuditScreen extends StatefulWidget {
  const NodeAuditScreen({
    super.key,
    this.pageSize = 50,
    this.onSaveFile,
    this.onSavePdf,
  });

  /// Cursor page size — keeps 10k+ audit logs fast without rendering everything
  /// at once (`F-UI-15 §6`).
  final int pageSize;

  /// Optional file download hook (defaults to `downloadTextFile` on web).
  final NodeFileSaver? onSaveFile;

  /// The same for the integrity report's PDF.
  final NodeSaveBytes? onSavePdf;

  @override
  State<NodeAuditScreen> createState() => _NodeAuditScreenState();
}

class _NodeAuditScreenState extends State<NodeAuditScreen> {
  final _draft = NodeAuditDraft();
  NodeAuditFilters _applied = kNoAuditFilters;

  final _entries = <NodeAuditEntry>[];
  NodeAuditPage? _last;
  NodeError? _error;
  bool _loading = false;
  bool _newestFirst = true;

  bool _verifying = false;
  NodeAuditReport? _report;
  bool _openingBroken = false;
  bool _exporting = false;
  final _exportMenu = MenuController();
  bool _integrityAlert = false;
  bool _viewRecorded = false;

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;

  bool get _pending => _draft.value != _applied;
  bool get _busy => _loading || _exporting;

  bool _canVerifyOrExport(BuildContext context) {
    final roles = NodeScope.of(context).session.roles;
    return roles.contains(NodeRole.owner) ||
        roles.contains(NodeRole.operator) ||
        roles.contains(NodeRole.auditor);
  }

  @override
  void initState() {
    super.initState();
    _draft.addListener(() => setState(() {}));
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub == null) {
      final stream = NodeScope.of(context).events;
      _sub = stream.events.listen((e) {
        // A check that passed is no alert, and the report already says what
        // this page's own check found.
        if (!mounted ||
            e.auditEvent != 'INTEGRITY_FAILURE' ||
            _verifying ||
            _report?.result.valid == false) {
          return;
        }
        setState(() => _integrityAlert = true);
      });
      _reconnectSub = stream.reconnected.listen((_) {
        if (mounted && !_pending) _load();
      });
    }
    if (_last == null && !_loading) _load();
    if (!_viewRecorded) {
      _viewRecorded = true;
      unawaited(NodeScope.of(context).session.api.recordAuditView());
    }
  }

  @override
  void dispose() {
    _sub?.cancel();
    _reconnectSub?.cancel();
    _draft.dispose();
    super.dispose();
  }

  /// Reads the first page for [filters] (those applied now when null), or the
  /// page after the last one when [more]. They count as applied once the node
  /// has answered.
  Future<void> _load({NodeAuditFilters? filters, bool more = false}) async {
    if (_busy) return;
    final f = filters ?? _applied;
    final dates = nodeAuditDates(f);
    if (dates == null) return;
    setState(() => _loading = true);
    final r = await NodeScope.of(context).session.api.audit(
          descending: _newestFirst,
          limit: widget.pageSize,
          after: more ? _last?.nextAfter : null,
          search: f.search,
          searchTypes: nodeAuditSearchTypes(context.l10n, f.search),
          type: f.type,
          actor: f.actor,
          from: dates.$1,
          to: dates.$2,
        );
    if (!mounted) return;
    // Rows already on screen stay; every failed read here was asked for.
    if (!r.ok && _last != null) showEmbassyError(context, r.error!);
    setState(() {
      _loading = false;
      _error = _last == null ? r.error : null;
      if (!r.ok) return;
      if (!more) {
        _entries.clear();
        _applied = f;
      }
      if (!r.data!.hashChained) _report = null;
      _entries.addAll(r.data!.entries);
      _last = r.data;
    });
  }

  /// True when the draft could be applied.
  bool _apply() {
    final draft = _draft.value;
    if (_busy || !_pending || nodeAuditReversed(draft)) return false;
    if (nodeAuditDates(draft) == null) {
      _draft.refuseDate();
      return false;
    }
    _load(filters: draft);
    return true;
  }

  void _clear() {
    _draft.value = kNoAuditFilters;
    _load(filters: kNoAuditFilters);
  }

  void _pickActor(String actor) {
    if (_busy) return;
    _draft.actor.text = actor;
    _apply();
  }

  Future<void> _openFilters() async {
    final applied = await AppSheet.show<bool>(
      context,
      builder: (ctx) => NodeDesign(
        child: AppSheet(
          title: ctx.l10n.embassyAuditFilters,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              NodeAuditFilterFields(
                draft: _draft,
                onSubmit: () => _applyFrom(ctx),
              ),
              const Gap(AppSpacing.x20),
              Row(
                children: [
                  Expanded(
                    child: SecondaryButton(
                      label: ctx.l10n.commonCancel,
                      expand: true,
                      onPressed: () => Navigator.of(ctx).pop(),
                    ),
                  ),
                  const Gap(AppSpacing.x12),
                  Expanded(
                    child: ListenableBuilder(
                      listenable: _draft,
                      builder: (_, __) => _applyButton(
                        expand: true,
                        onPressed: () => _applyFrom(ctx),
                      ),
                    ),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
    if (applied == true || !mounted) return;
    // Leaving the sheet keeps what was typed in the search box outside it.
    final search = _draft.search.text;
    _draft.value = (
      search: search,
      type: _applied.type,
      actor: _applied.actor,
      range: _applied.range,
      from: _applied.from,
      to: _applied.to,
    );
  }

  void _applyFrom(BuildContext sheet) {
    if (_apply()) Navigator.of(sheet).pop(true);
  }

  Widget _applyButton({
    required VoidCallback onPressed,
    bool expand = false,
    bool compact = false,
  }) =>
      PrimaryButton(
        label: context.l10n.embassyAuditApply,
        // As tall as the fields it stands beside.
        size: compact ? AppButtonSize.compact : AppButtonSize.normal,
        expand: expand,
        onPressed: _busy || !_pending || nodeAuditReversed(_draft.value)
            ? null
            : onPressed,
      );

  Future<void> _toggleSortOrder() async {
    if (_busy) return;
    setState(() => _newestFirst = !_newestFirst);
    await _load();
  }

  Future<void> _verifyIntegrity() async {
    final session = NodeScope.of(context).session;
    setState(() {
      _verifying = true;
      _integrityAlert = false;
    });
    final r = await session.api.verifyAudit();
    if (!mounted) return;
    setState(() {
      _verifying = false;
      if (r.ok) {
        _report = NodeAuditReport(
          result: r.data!,
          at: DateTime.now(),
          nodeName: NodeNames.of(context).selfName,
          nodeAddress: session.nodeAddress ?? '',
          verifiedBy: session.address ?? '',
        );
      }
    });
    if (!r.ok) return showEmbassyError(context, r.error!);
    await _openReport();
  }

  Future<void> _openReport() async {
    final report = _report;
    if (report == null) return;
    final broken = await showNodeAuditReport(
      context,
      report,
      onSavePdf: widget.onSavePdf,
    );
    if (broken && mounted) await _openBroken(report.result.firstBrokenIdx!);
  }

  /// Reads the broken entry with the one before it, wherever they are in the
  /// log.
  Future<void> _openBroken(int idx) async {
    if (_openingBroken) return;
    setState(() => _openingBroken = true);
    final r = await NodeScope.of(
      context,
    ).session.api.audit(limit: 2, after: idx > 2 ? idx - 2 : null);
    if (!mounted) return;
    setState(() => _openingBroken = false);
    if (!r.ok) return showEmbassyError(context, r.error!);
    NodeAuditEntry? at(int i) =>
        r.data!.entries.where((e) => e.idx == i).firstOrNull;
    final entry = at(idx);
    if (entry == null) {
      AppSnackBar.error(context, context.l10n.embassyAuditBrokenMissing(idx));
      return;
    }
    await showNodeAuditEntrySheet(
      context,
      entry,
      isBroken: true,
      previous: at(idx - 1),
    );
  }

  Future<void> _exportSigned(String format) async {
    final dates = nodeAuditDates(_applied);
    if (dates == null) return;
    setState(() => _exporting = true);
    final r = await NodeScope.of(context).session.api.exportAudit(
          format: format,
          search: _applied.search,
          searchTypes: nodeAuditSearchTypes(context.l10n, _applied.search),
          type: _applied.type,
          actor: _applied.actor,
          from: dates.$1,
          to: dates.$2,
        );
    if (!mounted) return;
    setState(() => _exporting = false);
    if (!r.ok) return showEmbassyError(context, r.error!);
    final exp = r.data!;
    final saver = widget.onSaveFile ?? downloadTextFile;
    saver(exp.suggestedFilename, exp.downloadText, exp.mimeType);
    AppSnackBar.success(
      context,
      context.l10n.embassyAuditExportReady(exp.suggestedFilename, exp.count),
    );
  }

  Widget _exportButton(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    return MenuAnchor(
      controller: _exportMenu,
      alignmentOffset: const Offset(0, AppSpacing.x4),
      style: MenuStyle(
        backgroundColor: WidgetStatePropertyAll(c.elevated),
        surfaceTintColor: const WidgetStatePropertyAll(AppColors.transparent),
        padding: const WidgetStatePropertyAll(EdgeInsets.all(AppSpacing.x4)),
        shape: WidgetStatePropertyAll(
          RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(AppRadius.md),
            side: BorderSide(color: c.border),
          ),
        ),
      ),
      menuChildren: [
        for (final format in kAuditExportFormats)
          MenuItemButton(
            onPressed: () => _exportSigned(format),
            child: Text(
              switch (format) {
                'jsonl' => l.embassyAuditFormatJsonl,
                'json' => l.embassyAuditFormatJson,
                _ => l.embassyAuditFormatCsv,
              },
              style: context.type.body.copyWith(color: c.textH),
            ),
          ),
        Padding(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x12,
            vertical: AppSpacing.x8,
          ),
          child: Text(l.embassyAuditExportNote, style: context.type.small),
        ),
      ],
      builder: (_, menu, __) => SecondaryButton(
        label: l.embassyAuditExportCta,
        icon: LineIconGlyph.download,
        isLoading: _exporting,
        onPressed: _busy || _pending
            ? null
            : () => menu.isOpen ? menu.close() : menu.open(),
      ),
    );
  }

  Widget _filterArea(BuildContext context, bool wide) {
    final l = context.l10n;
    final chosen = [
      _applied.type,
      _applied.actor,
      _applied.range,
    ].where((v) => v.isNotEmpty).length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        NodeSearchField(
          controller: _draft.search,
          semanticLabel: l.embassyAuditSearch,
          hint: l.embassyAuditSearchHint,
          onSubmitted: (_) => _apply(),
        ),
        const Gap(AppSpacing.x12),
        if (wide)
          NodeAuditFilterFields(
            draft: _draft,
            wide: true,
            onSubmit: _apply,
            action: _applyButton(compact: true, onPressed: _apply),
          )
        else
          Row(
            children: [
              Expanded(
                child: SecondaryButton(
                  label: chosen == 0
                      ? l.embassyAuditFilters
                      : l.embassyAuditFiltersCount(chosen),
                  icon: LineIconGlyph.filter,
                  expand: true,
                  onPressed: _openFilters,
                ),
              ),
              const Gap(AppSpacing.x12),
              Expanded(child: _applyButton(expand: true, onPressed: _apply)),
            ],
          ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final last = _last;
    final report = _report;
    final chained = last?.hashChained ?? false;
    final canVerifyExport = _canVerifyOrExport(context);
    final filtered = _applied != kNoAuditFilters;
    final brokenIdx =
        report?.result.valid == false ? report?.result.firstBrokenIdx : null;
    final sortToggle = NodeSortOrderToggle(
      key: NodeSortOrderToggle.toggleKey,
      newestFirst: _newestFirst,
      enabled: !_busy,
      onToggle: _toggleSortOrder,
    );
    final clear = TextLinkButton(
      label: l.embassyAuditClearFilters,
      onPressed: _busy ? null : _clear,
    );

    return ModulePage(
      maxWidth: AppSizing.pageMaxWide,
      slivers: [
        if (_entries.isNotEmpty)
          NodeAuditList(
            sliver: true,
            entries: _entries,
            brokenIdx: brokenIdx,
            onActor: _pickActor,
            onSelect: (entry) => entry.idx == brokenIdx
                ? _openBroken(entry.idx)
                : showNodeAuditEntrySheet(context, entry),
          ),
        if (last?.nextAfter != null)
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.only(top: AppSpacing.x16),
              child: Align(
                alignment: Alignment.centerLeft,
                child: SecondaryButton(
                  label: l.embassyAuditMore,
                  isLoading: _loading,
                  onPressed: _busy || _pending ? null : () => _load(more: true),
                ),
              ),
            ),
          ),
      ],
      child: LayoutBuilder(
        builder: (context, box) {
          final wide = nodeAuditWide(context, box.maxWidth);
          final actions = [
            if (chained && canVerifyExport) ...[
              PrimaryButton(
                label: l.embassyAuditVerifyCta,
                icon: LineIconGlyph.shield,
                isLoading: _verifying,
                onPressed: _verifying ? null : _verifyIntegrity,
              ),
              _exportButton(context),
            ],
          ];
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              ModulePageHeader(
                eyebrow: '',
                title: l.embassyNodeNavAudit,
                subtitle: last == null || report != null
                    ? null
                    : !chained
                        ? l.embassyAuditLogMemory
                        : canVerifyExport
                            ? l.embassyAuditNotVerified
                            : l.embassyAuditLogChained,
                actions: wide ? actions : const [],
              ),
              if (!wide && actions.isNotEmpty) ...[
                const Gap(AppSpacing.x16),
                Wrap(
                  spacing: AppSpacing.x8,
                  runSpacing: AppSpacing.x8,
                  children: actions,
                ),
              ],
              if (report != null) ...[
                const Gap(AppSpacing.x8),
                NodeAuditLastCheck(report: report, onOpen: _openReport),
              ],
              if (_integrityAlert) ...[
                const Gap(AppSpacing.x12),
                InlineNote(l.embassyAuditAlertSse, tone: NoteTone.warn),
              ],
              if (!canVerifyExport) ...[
                const Gap(AppSpacing.x12),
                InlineNote(
                  l.embassyAuditVerifyExportRoleNote,
                  tone: NoteTone.info,
                ),
              ] else if (last != null && !chained) ...[
                const Gap(AppSpacing.x12),
                InlineNote(l.embassyAuditMemory, tone: NoteTone.info),
              ],
              const Gap(AppSpacing.x28),
              _filterArea(context, wide),
              if (_error != null) ...[
                const Gap(AppSpacing.x8),
                EmbassyErrorNote(_error!, onRetry: _load),
              ],
              const Gap(AppSpacing.x12),
              if (last != null)
                // As tall with the link as without, so the list stays put.
                ConstrainedBox(
                  constraints: const BoxConstraints(
                    minHeight: AppSpacing.x48,
                  ),
                  child: Row(
                    children: [
                      Expanded(
                        child: Semantics(
                          liveRegion: true,
                          child: Text(
                            _pending
                                ? l.embassyAuditPending
                                : _entries.isEmpty
                                    ? ''
                                    : l.embassyAuditLoadedCount(
                                        _entries.length,
                                      ),
                            style: context.type.small,
                          ),
                        ),
                      ),
                      if (_entries.isNotEmpty && (filtered || _pending)) clear,
                      if (!wide && _entries.isNotEmpty) sortToggle,
                    ],
                  ),
                ),
              if (last == null && _error == null)
                const ModuleStateView(
                  kind: ModuleStateKind.loading,
                  eyebrow: '',
                )
              else if (last != null && _entries.isEmpty)
                _empty(context, filtered ? clear : null)
              else if (wide && _entries.isNotEmpty)
                NodeAuditTableHeader(sort: sortToggle),
            ],
          );
        },
      ),
    );
  }

  /// Nothing to list: says what was searched for and offers to clear it.
  Widget _empty(BuildContext context, Widget? clear) {
    final l = context.l10n;
    final search = _applied.search;
    final others = _applied.type.isNotEmpty ||
        _applied.actor.isNotEmpty ||
        _applied.range.isNotEmpty;
    return Semantics(
      liveRegion: true,
      container: true,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: AppSpacing.x32),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              clear == null
                  ? l.embassyDashNoActivity
                  : search.isEmpty
                      ? l.embassyNodeFilteredEmpty
                      : l.embassyAuditNoMatch(search),
              style: context.type.h3,
            ),
            if (clear != null) ...[
              const Gap(AppSpacing.x4),
              Text(
                search.isNotEmpty && others
                    ? l.embassyAuditNoMatchInside
                    : l.embassyAuditNoMatchHint,
                style: context.type.body,
              ),
              const Gap(AppSpacing.x12),
              clear,
            ],
          ],
        ),
      ),
    );
  }
}
