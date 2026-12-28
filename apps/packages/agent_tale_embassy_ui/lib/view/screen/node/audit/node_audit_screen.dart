// Node Audit Trail screen (F-UI-15, SDD Fig 23, F-STO-06..09, UC-16, UC-17):
// - Adım 1: filter by date (from/to), event type, actor, and object/agreement;
//   cursor-paged list (`after`/`limit` for 10k+ logs); click any entry for full
//   fields + hash chain (`prev_hash` -> `entry_hash`).
// - Adım 2: Verify integrity (`POST /api/v1/audit/verify` showing exact broken
//   idx + on-chain anchor head match) and Ed25519-signed JSONL/JSON/CSV export
//   (`POST /api/v1/audit/export`).
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_ops_models.dart';
import '../../../../service/node/node_api_ops.dart';
import '../../../widget/node/audit/node_audit_list.dart';
import '../../../widget/node/common/embassy_error_note.dart';
import '../../../widget/node/common/node_expandable_section.dart';
import '../../../widget/node/common/node_feedback.dart';
import '../../../widget/node/common/node_table.dart';
import '../../../widget/node/shell/node_scope.dart';
import '../delivery/node_inbound_detail_screen.dart';

class NodeAuditScreen extends StatefulWidget {
  const NodeAuditScreen({
    super.key,
    this.pageSize = 50,
    this.onSaveFile,
  });

  /// Cursor page size — keeps 10k+ audit logs fast without rendering everything
  /// at once (`F-UI-15 §6`).
  final int pageSize;

  /// Optional file download hook (defaults to `downloadTextFile` on web).
  final NodeFileSaver? onSaveFile;

  @override
  State<NodeAuditScreen> createState() => _NodeAuditScreenState();
}

class _NodeAuditScreenState extends State<NodeAuditScreen> {
  final _filtersKey = GlobalKey<NodeAuditFilterDropdownState>();
  final _type = TextEditingController();
  final _actor = TextEditingController();
  final _object = TextEditingController();
  final _from = TextEditingController();
  final _to = TextEditingController();

  final _entries = <NodeAuditEntry>[];
  NodeAuditPage? _last;
  NodeError? _error;
  String _filterError = '';
  bool _loading = false;
  bool _newestFirst = true;

  String _exportFormat = 'jsonl';
  bool _verifying = false;
  NodeAuditVerifyResult? _verifyResult;
  bool _openingBroken = false;
  bool _exporting = false;
  NodeAuditExport? _exportResult;
  bool _integritySseAlert = false;
  bool _viewRecorded = false;

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;

  bool _canVerifyOrExport(BuildContext context) {
    final roles = NodeScope.of(context).session.roles;
    return roles.contains(NodeRole.owner) ||
        roles.contains(NodeRole.operator) ||
        roles.contains(NodeRole.auditor);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub == null) {
      final stream = NodeScope.of(context).events;
      _sub = stream.events.listen((e) {
        if (e.type == 'audit.integrity' && mounted) {
          setState(() => _integritySseAlert = true);
        }
      });
      _reconnectSub = stream.reconnected.listen((_) {
        if (mounted && !_loading && _draft == _applied) _load(reset: true);
      });
    }
    if (_last == null && !_loading) _load(reset: true);
    if (!_viewRecorded) {
      _viewRecorded = true;
      unawaited(NodeScope.of(context).session.api.recordAuditView());
    }
  }

  @override
  void dispose() {
    _sub?.cancel();
    _reconnectSub?.cancel();
    _type.dispose();
    _actor.dispose();
    _object.dispose();
    _from.dispose();
    _to.dispose();
    super.dispose();
  }

  (String, String, String, String, String) get _draft => (
        _type.text.trim().toUpperCase(),
        _actor.text.trim(),
        _object.text.trim(),
        _from.text.trim(),
        _to.text.trim()
      );
  var _applied = ('', '', '', '', '');

  Future<void> _pickDate(TextEditingController field) async {
    final date = DateTime.tryParse(field.text.trim()) ?? DateTime.now().toUtc();
    final picked = await showDatePicker(
      context: context,
      firstDate: DateTime(1),
      lastDate: DateTime(9999, 12, 31),
      initialDate: date.year >= 1 && date.year <= 9999 ? date : null,
      helpText: context.l10n.embassyAuditPickDate,
    );
    if (!mounted || picked == null) return;
    setState(() {
      field.text = picked.toIso8601String().split('T').first;
      _filterError = '';
    });
  }

  (String, String)? _validatedDates() {
    final fromIso = normalizeAuditDateFilter(_from.text, endOfDay: false);
    final toIso = normalizeAuditDateFilter(_to.text, endOfDay: true);
    if (fromIso == null || toIso == null) {
      setState(() => _filterError = context.l10n.embassyAuditInvalidDate);
      return null;
    }
    int millis(String s) =>
        int.tryParse(s) ?? DateTime.parse(s).millisecondsSinceEpoch;
    if (fromIso.isNotEmpty &&
        toIso.isNotEmpty &&
        millis(fromIso) > millis(toIso)) {
      setState(() => _filterError = context.l10n.embassyAuditRange);
      return null;
    }
    return (fromIso, toIso);
  }

  Future<void> _load({required bool reset}) async {
    if (_loading || _exporting) return;
    final draft = _draft;
    final dates = _validatedDates();
    if (dates == null) return;
    final (fromIso, toIso) = dates;
    setState(() {
      _loading = true;
      _filterError = '';
    });
    final r = await NodeScope.of(context).session.api.audit(
          descending: _newestFirst,
          limit: widget.pageSize,
          after: reset ? null : _last?.nextAfter,
          type: _type.text.trim().toUpperCase(),
          actor: _actor.text.trim(),
          agreement: _object.text.trim(),
          from: fromIso,
          to: toIso,
        );
    if (!mounted) return;
    // Rows already on screen stay; every failed read here was asked for.
    if (!r.ok && _last != null) showEmbassyError(context, r.error!);
    setState(() {
      _loading = false;
      _error = _last == null ? r.error : null;
      if (!r.ok) return;
      if (reset) {
        _entries.clear();
        _exportResult = null;
        _applied = draft;
      }
      if (!r.data!.hashChained) _verifyResult = null;
      _entries.addAll(r.data!.entries);
      _last = r.data;
    });
  }

  Future<void> _applyFilters() async {
    if (_validatedDates() == null) return;
    _filtersKey.currentState?.close();
    await _load(reset: true);
  }

  void _clearFilters() {
    _type.clear();
    _actor.clear();
    _object.clear();
    _from.clear();
    _to.clear();
    _filtersKey.currentState?.close();
    _load(reset: true);
  }

  Future<void> _toggleSortOrder() async {
    if (_loading || _exporting) return;
    setState(() => _newestFirst = !_newestFirst);
    await _load(reset: true);
  }

  Future<void> _verifyIntegrity() async {
    setState(() {
      _verifying = true;
      _integritySseAlert = false;
    });
    final r = await NodeScope.of(context).session.api.verifyAudit();
    if (!mounted) return;
    setState(() {
      _verifying = false;
      if (r.ok) _verifyResult = r.data;
    });
    if (!r.ok) showEmbassyError(context, r.error!);
  }

  /// Reads the broken entry with the one before it, wherever they are in the
  /// log.
  Future<void> _openBroken(int idx) async {
    if (_openingBroken) return;
    setState(() => _openingBroken = true);
    final r = await NodeScope.of(context)
        .session
        .api
        .audit(limit: 2, after: idx > 2 ? idx - 2 : null);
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

  Future<void> _exportSigned() async {
    final dates = _validatedDates();
    if (dates == null) return;
    final (fromIso, toIso) = dates;
    setState(() {
      _exporting = true;
      _filterError = '';
    });
    final r = await NodeScope.of(context).session.api.exportAudit(
          format: _exportFormat,
          type: _type.text.trim().toUpperCase(),
          actor: _actor.text.trim(),
          agreement: _object.text.trim(),
          from: fromIso,
          to: toIso,
        );
    if (!mounted) return;
    if (!r.ok) {
      setState(() => _exporting = false);
      showEmbassyError(context, r.error!);
      return;
    }
    final exp = r.data!;
    final saver = widget.onSaveFile ?? downloadTextFile;
    saver(exp.suggestedFilename, exp.downloadText, exp.mimeType);
    setState(() {
      _exporting = false;
      _exportResult = exp;
    });
  }

  String _formatLabel(BuildContext context, String fmt) {
    final l = context.l10n;
    return switch (fmt) {
      'jsonl' => l.embassyAuditFormatJsonl,
      'json' => l.embassyAuditFormatJson,
      'csv' => l.embassyAuditFormatCsv,
      _ => fmt.toUpperCase(),
    };
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final last = _last;
    final pending = _draft != _applied;
    final filters = [
      for (final (label, value) in [
        (l.embassyAuditType, _applied.$1),
        (l.embassyAuditActor, _applied.$2),
        (l.embassyAuditObject, _applied.$3),
        (l.embassyAuditFromDate, _applied.$4),
        (l.embassyAuditToDate, _applied.$5),
      ])
        if (value.isNotEmpty) '$label · $value',
    ];
    final summary =
        '${l.embassyAuditActiveCount(filters.length)} · ${filters.join(' / ')}';
    final canVerifyExport = _canVerifyOrExport(context);
    final brokenIdx =
        _verifyResult?.valid == false ? _verifyResult?.firstBrokenIdx : null;

    return ModulePage(
      maxWidth: AppSizing.pageMaxWide,
      slivers: [
        if (_entries.isNotEmpty)
          NodeAuditList(
            sliver: true,
            entries: _entries,
            brokenIdx: brokenIdx,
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
                  onPressed: _loading || pending || _exporting
                      ? null
                      : () => _load(reset: false),
                ),
              ),
            ),
          ),
      ],
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: '',
            title: l.embassyNodeNavAudit,
            subtitle: last == null
                ? null
                : last.hashChained
                    ? l.embassyAuditLogChained
                    : l.embassyAuditLogMemory,
          ),
          if (_integritySseAlert)
            InlineNote(l.embassyAuditAlertSse, tone: NoteTone.warn),
          if (_verifyResult != null)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x20),
              child: NodeAuditVerifyBanner(
                result: _verifyResult!,
                opening: _openingBroken,
                onOpenBroken: () => _openBroken(_verifyResult!.firstBrokenIdx!),
              ),
            ),
          NodeExpandableSection(
            initiallyOpen: false,
            compactOnly: true,
            topGap: AppSpacing.x20,
            label: l.embassyAuditToolsSection,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (!canVerifyExport)
                  InlineNote(
                    l.embassyAuditVerifyExportRoleNote,
                    tone: NoteTone.info,
                  )
                else if (last?.hashChained == false)
                  InlineNote(l.embassyAuditMemory, tone: NoteTone.info)
                else if (last != null)
                  NodeAuditGrid(
                    tools: true,
                    children: [
                      PrimaryButton(
                        label: l.embassyAuditVerifyCta,
                        icon: LineIconGlyph.shield,
                        isLoading: _verifying,
                        expand: true,
                        onPressed: _verifying ? null : _verifyIntegrity,
                      ),
                      NodeSelect(
                        label: l.embassyAuditExportFormat,
                        value: _exportFormat,
                        compact: true,
                        items: [
                          for (final f in kAuditExportFormats)
                            AppDropdownItem(f, _formatLabel(context, f)),
                        ],
                        onChanged: (v) {
                          if (v.isNotEmpty) {
                            setState(() => _exportFormat = v);
                          }
                        },
                      ),
                      SecondaryButton(
                        label: l.embassyAuditExportCta,
                        icon: LineIconGlyph.download,
                        isLoading: _exporting,
                        expand: true,
                        onPressed: _exporting || pending || _loading
                            ? null
                            : _exportSigned,
                      ),
                    ],
                  ),
                if (_exportResult != null) ...[
                  const Gap(AppSpacing.x12),
                  NodeAuditExportSummary(export: _exportResult!),
                ],
              ],
            ),
          ),
          const Gap(AppSpacing.x20),
          NodeAuditFilterDropdown(
            key: _filtersKey,
            label: l.embassyAuditFilters,
            activeCount: filters.length,
            summary: filters.isEmpty ? null : summary,
            clearLabel: l.embassyAuditClearFilters,
            onClear: _loading || _exporting ? null : _clearFilters,
            errorText: _filterError,
            child: NodeAuditGrid(
              children: [
                for (final (controller, label) in [
                  (_type, l.embassyAuditType),
                  (_actor, l.embassyAuditActor),
                  (_object, l.embassyUiAuditObjectHint),
                  (_from, l.embassyAuditFromDate),
                  (_to, l.embassyAuditToDate),
                ])
                  AppTextField(
                    controller: controller,
                    label: label,
                    hint: controller == _from || controller == _to
                        ? l.embassyAuditDateHint
                        : null,
                    suffixIcon: controller == _from || controller == _to
                        ? AppIconButton(
                            icon: LineIconGlyph.clock,
                            tooltip: '$label · ${l.embassyAuditPickDate}',
                            onPressed: () => _pickDate(controller),
                          )
                        : null,
                    onChanged: (_) => setState(() => _filterError = ''),
                    onSubmitted: (_) => _applyFilters(),
                  ),
                Row(
                  children: [
                    Expanded(
                      child: SecondaryButton(
                        label: l.embassyAuditApply,
                        expand: true,
                        onPressed:
                            _loading || _exporting ? null : _applyFilters,
                      ),
                    ),
                    const Gap(AppSpacing.x8),
                    Flexible(
                      child: TextLinkButton(
                        label: l.embassyAuditClearFilters,
                        onPressed:
                            _loading || _exporting ? null : _clearFilters,
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
          if (pending && _filterError.isEmpty) ...[
            const Gap(AppSpacing.x12),
            InlineNote(l.embassyAuditPending, tone: NoteTone.info),
          ],
          if (_filterError.isNotEmpty &&
              _filtersKey.currentState?.isOpen != true) ...[
            const Gap(AppSpacing.x8),
            InlineNote(_filterError, tone: NoteTone.warn),
          ],
          if (_error != null) ...[
            const Gap(AppSpacing.x8),
            EmbassyErrorNote(_error!, onRetry: () => _load(reset: true)),
          ],
          const Gap(AppSpacing.x28),
          LayoutBuilder(
            builder: (context, box) {
              final stacked = AppBreakpoints.isMobile(
                box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
              );
              final count = Text(
                l.embassyAuditLoadedCount(_entries.length),
                style: context.type.small,
              );
              final sortToggle = NodeSortOrderToggle(
                key: NodeSortOrderToggle.toggleKey,
                newestFirst: _newestFirst,
                enabled: !_loading && !_exporting,
                onToggle: _toggleSortOrder,
              );
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  ModuleSectionHeader(
                    label: l.embassyAuditRecords,
                    trailing: stacked || _entries.isEmpty
                        ? sortToggle
                        : Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              count,
                              const Gap(AppSpacing.x8),
                              sortToggle,
                            ],
                          ),
                  ),
                  if (stacked && _entries.isNotEmpty) ...[
                    const Gap(AppSpacing.x8),
                    count,
                  ],
                ],
              );
            },
          ),
          if (last == null && _error == null)
            const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
          else if (_entries.isEmpty && _error == null)
            ModuleStateView(
              kind: ModuleStateKind.empty,
              eyebrow: l.embassyNodeNavAudit,
              message: filters.isEmpty
                  ? l.embassyDashNoActivity
                  : l.embassyNodeFilteredEmpty,
              showMark: false,
            ),
        ],
      ),
    );
  }
}
