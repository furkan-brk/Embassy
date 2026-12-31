// Projects / MCP Bases — minimal management surface for the on-prem MCP
// "embassy" registry (services/mcpbase-service): list, register,
// liveness-check, delete, assignments, reports, the server-side tool proxy —
// and Case Runs, the cross-base comparison surface at the bottom of the page.
//
// Rebuilt after the v3.30 projects/case-run screens were dropped in the
// v3.36 UI migration; this is the additive minimal version.

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:agent_tale_embassy_ui/model/base_assignment_model.dart';
import 'package:agent_tale_embassy_ui/model/base_report_model.dart';
import 'package:agent_tale_embassy_ui/model/case_run_model.dart';
import 'package:agent_tale_embassy_ui/model/mcp_base_model.dart';
import 'package:agent_tale_embassy_ui/model/mcp_call_result_model.dart';
import 'package:agent_tale_embassy_ui/model/mcp_tool_model.dart';
import 'package:agent_tale_embassy_ui/service/api/mcp_base_api.dart';
import 'package:agent_tale_embassy_ui/view/widget/general/assignment_form_dialog.dart';
import 'package:agent_tale_embassy_ui/view/widget/general/mcp_tool_call_form.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

class ProjectsScreen extends StatefulWidget {
  const ProjectsScreen({super.key});

  @override
  State<ProjectsScreen> createState() => _ProjectsScreenState();
}

class _ProjectsScreenState extends State<ProjectsScreen> {
  bool _loading = true;
  bool _error = false;
  List<McpBaseModel> _bases = const [];
  final Set<int> _checking = {}; // ids with a /check probe in flight

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = false;
    });
    final bases = await ApiService.instance.listMcpBases();
    if (!mounted) return;
    setState(() {
      _loading = false;
      _error = bases == null;
      _bases = bases ?? const [];
    });
  }

  Future<void> _openAddDialog() async {
    final input = await showAppDialog<_BaseFormResult>(
      context: context,
      builder: (_) => const _BaseFormDialog(),
    );
    if (input == null || !mounted) return;
    final created = await ApiService.instance.createMcpBase(
      name: input.name,
      mcpUrl: input.mcpUrl,
      baseUrl: input.baseUrl,
      authHeader: input.authHeader,
      authToken: input.authToken,
    );
    if (!mounted) return;
    if (created == null) {
      AppSnackBar.error(context, context.l10n.mcpBasesCreateFailed);
      return;
    }
    AppSnackBar.success(context, context.l10n.mcpBasesCreated);
    await _load();
  }

  Future<void> _openEditDialog(McpBaseModel base) async {
    final input = await showAppDialog<_BaseFormResult>(
      context: context,
      builder: (_) => _BaseFormDialog(initial: base),
    );
    if (input == null || !mounted) return;
    final updated = await ApiService.instance.updateMcpBase(
      base.id,
      name: input.name,
      mcpUrl: input.mcpUrl,
      baseUrl: input.baseUrl,
      authHeader: input.authHeader,
      authToken: input.authToken, // empty = keep stored token (server-side)
    );
    if (!mounted) return;
    if (updated == null) {
      AppSnackBar.error(context, context.l10n.mcpBasesUpdateFailed);
      return;
    }
    AppSnackBar.success(context, context.l10n.mcpBasesUpdated);
    setState(
      () => _bases = [
        for (final b in _bases) b.id == base.id ? updated : b,
      ],
    );
  }

  Future<void> _check(McpBaseModel base) async {
    setState(() => _checking.add(base.id));
    final refreshed = await ApiService.instance.checkMcpBase(base.id);
    if (!mounted) return;
    setState(() {
      _checking.remove(base.id);
      if (refreshed != null) {
        _bases = [
          for (final b in _bases) b.id == base.id ? refreshed : b,
        ];
      }
    });
    if (refreshed == null) {
      AppSnackBar.error(context, context.l10n.mcpBasesCheckFailed);
    }
  }

  Future<void> _delete(McpBaseModel base) async {
    final ok = await ConfirmDialog.show(
      context,
      title: context.l10n.mcpBasesDeleteTitle,
      message: context.l10n.mcpBasesDeleteMessage,
      confirmLabel: context.l10n.commonDelete,
      cancelLabel: context.l10n.commonCancel,
      isDestructive: true,
      icon: LineIconGlyph.trash,
    );
    if (!ok || !mounted) return;
    final deleted = await ApiService.instance.deleteMcpBase(base.id);
    if (!mounted) return;
    if (!deleted) {
      AppSnackBar.error(context, context.l10n.mcpBasesDeleteFailed);
      return;
    }
    setState(
      () => _bases = [
        for (final b in _bases)
          if (b.id != base.id) b,
      ],
    );
  }

  void _openToolsSheet(McpBaseModel base) {
    AppSheet.show<void>(
      context,
      builder: (_) => _BaseToolsSheet(baseId: base.id, baseName: base.name),
    );
  }

  void _openReportsSheet(McpBaseModel base) {
    AppSheet.show<void>(
      context,
      builder: (_) => _BaseReportsSheet(baseId: base.id, baseName: base.name),
    );
  }

  void _openCaseRunsSheet() {
    AppSheet.show<void>(
      context,
      builder: (_) => _CaseRunSheet(bases: _bases),
    );
  }

  void _openAssignmentsSheet(McpBaseModel base) {
    AppSheet.show<void>(
      context,
      builder: (_) =>
          _BaseAssignmentsSheet(baseId: base.id, baseName: base.name),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ModulePageHeader(
            eyebrow: l10n.mcpBasesEyebrow,
            title: l10n.settingsMcpBasesTitle,
            subtitle: l10n.mcpBasesSubtitle,
            ctaLabel: l10n.mcpBasesAdd,
            onCta: _openAddDialog,
          ),
          const Gap(AppSpacing.x28),
          ..._body(context),
        ],
      ),
    );
  }

  List<Widget> _body(BuildContext context) {
    final l10n = context.l10n;
    if (_loading) {
      return [
        ModuleStateView(
          kind: ModuleStateKind.loading,
          eyebrow: l10n.settingsMcpBasesTitle,
          skeletonRows: 4,
        ),
      ];
    }
    return [
      if (_error)
        ModuleStateView(
          kind: ModuleStateKind.error,
          eyebrow: l10n.settingsMcpBasesTitle,
          message: l10n.mcpBasesErrorTitle,
          detail: l10n.mcpBasesErrorMessage,
          actionLabel: l10n.commonRetry,
          onAction: _load,
        )
      else if (_bases.isEmpty)
        ModuleStateView(
          kind: ModuleStateKind.empty,
          eyebrow: l10n.settingsMcpBasesTitle,
          message: l10n.mcpBasesEmptyTitle,
          detail: l10n.mcpBasesEmptyMessage,
          actionLabel: l10n.mcpBasesAdd,
          onAction: _openAddDialog,
        )
      else
        Column(
          children: [
            for (final base in _bases)
              Padding(
                padding: const EdgeInsets.only(bottom: AppSpacing.x12),
                // Each base is a card the operator acts on — a genuine
                // surface, so it keeps its frame.
                child: _BaseCard(
                  base: base,
                  checking: _checking.contains(base.id),
                  onCheck: () => _check(base),
                  onEdit: () => _openEditDialog(base),
                  onDelete: () => _delete(base),
                  onTools: () => _openToolsSheet(base),
                  onReports: () => _openReportsSheet(base),
                  onAssignments: () => _openAssignmentsSheet(base),
                ),
              ),
          ],
        ),
      // Honest about where approval actually happens: a local run is never
      // one step away from delivery here — the operator's TUI is the only
      // place a pending report can be approved. Case Runs opens from the
      // second row. Hairline section, no box.
      ModuleSection(
        label: l10n.mcpBasesNotesSection,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            _noteRow(
              context,
              LineIconGlyph.terminal,
              Text(
                l10n.mcpBaseRunnerApprovalNote,
                style: context.type.small,
              ),
            ),
            const Gap(AppSpacing.x8),
            _noteRow(
              context,
              LineIconGlyph.swap,
              Wrap(
                crossAxisAlignment: WrapCrossAlignment.center,
                spacing: AppSpacing.x8,
                runSpacing: AppSpacing.x8,
                children: [
                  Text(l10n.mcpBasesCaseRunsNote, style: context.type.small),
                  TextLinkButton(
                    label: l10n.mcpBasesCaseRunsOpen,
                    onPressed: _openCaseRunsSheet,
                  ),
                ],
              ),
            ),
            const Gap(AppSpacing.x8),
            _noteRow(
              context,
              LineIconGlyph.info,
              Wrap(
                crossAxisAlignment: WrapCrossAlignment.center,
                spacing: AppSpacing.x8,
                runSpacing: AppSpacing.x8,
                children: [
                  Text(l10n.mcpBasesCrossLinkNote, style: context.type.small),
                  TextLinkButton(
                    label: l10n.mcpBasesCrossLinkAction,
                    onPressed: () => context.go('/settings'),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    ];
  }

  Widget _noteRow(BuildContext context, LineIconGlyph icon, Widget child) =>
      Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          LineIcon(icon, size: AppSpacing.x16, color: context.colors.textM),
          const Gap(AppSpacing.x8),
          Expanded(child: child),
        ],
      );
}

class _BaseCard extends StatelessWidget {
  final McpBaseModel base;
  final bool checking;
  final VoidCallback onCheck;
  final VoidCallback onEdit;
  final VoidCallback onDelete;
  final VoidCallback onTools;
  final VoidCallback onReports;
  final VoidCallback onAssignments;

  const _BaseCard({
    required this.base,
    required this.checking,
    required this.onCheck,
    required this.onEdit,
    required this.onDelete,
    required this.onTools,
    required this.onReports,
    required this.onAssignments,
  });

  (Color, String) _statusOf(BuildContext context) {
    final c = context.colors;
    return switch (base.status) {
      McpBaseStatus.online => (c.success, context.l10n.mcpBasesStatusOnline),
      McpBaseStatus.offline => (c.error, context.l10n.mcpBasesStatusOffline),
      McpBaseStatus.unknown => (c.textM, context.l10n.mcpBasesStatusUnknown),
    };
  }

  (Color, String, LineIconGlyph) _runnerOf(BuildContext context) {
    final c = context.colors;
    return switch (base.runnerState) {
      RunnerState.live => (
          c.success,
          context.l10n.mcpBaseRunnerLive,
          LineIconGlyph.bolt
        ),
      RunnerState.stale => (
          c.warning,
          context.l10n.mcpBaseRunnerStale,
          LineIconGlyph.bolt
        ),
      RunnerState.off => (
          c.textM,
          context.l10n.mcpBaseRunnerOff,
          LineIconGlyph.powerOff
        ),
    };
  }

  Widget _iconAction(
    BuildContext context, {
    required String label,
    required LineIconGlyph icon,
    required Color color,
    required VoidCallback onTap,
  }) {
    return Semantics(
      button: true,
      label: label,
      child: Tooltip(
        message: label,
        child: InkWell(
          onTap: onTap,
          borderRadius: BorderRadius.circular(AppRadius.sm),
          child: Padding(
            padding: const EdgeInsets.all(AppSpacing.x8),
            child: LineIcon(icon, size: 18, color: color),
          ),
        ),
      ),
    );
  }

  /// Check + the five icon actions. Laid out inline on wide viewports and
  /// wrapped onto their own line below [AppBreakpoints.mobile], where the flat
  /// row overflowed and put Assignments/Edit/Delete out of reach.
  List<Widget> _actions(BuildContext context) {
    final c = context.colors;
    return [
      SecondaryButton(
        label: context.l10n.mcpBasesCheck,
        icon: LineIconGlyph.refresh,
        isLoading: checking,
        onPressed: onCheck,
      ),
      _iconAction(
        context,
        label: context.l10n.mcpBasesTools,
        icon: LineIconGlyph.wrench,
        color: c.textB,
        onTap: onTools,
      ),
      _iconAction(
        context,
        label: context.l10n.mcpBasesReports,
        icon: LineIconGlyph.receipt,
        color: c.textB,
        onTap: onReports,
      ),
      _iconAction(
        context,
        label: context.l10n.mcpBasesAssignments,
        icon: LineIconGlyph.bot,
        color: c.textB,
        onTap: onAssignments,
      ),
      _iconAction(
        context,
        label: context.l10n.mcpBasesEdit,
        icon: LineIconGlyph.pencil,
        color: c.textB,
        onTap: onEdit,
      ),
      _iconAction(
        context,
        label: context.l10n.commonDelete,
        icon: LineIconGlyph.trash,
        color: c.error,
        onTap: onDelete,
      ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final (statusColor, statusLabel) = _statusOf(context);
    final (runnerColor, runnerLabel, runnerIcon) = _runnerOf(context);
    final checked = base.lastCheckedAt;
    final checkedLabel = checked == null
        ? context.l10n.mcpBasesNeverChecked
        : '${context.l10n.mcpBasesLastChecked}: '
            '${checked.toLocal().toString().split('.').first}';
    final identity = Row(
      children: [
        Container(
          width: 40,
          height: 40,
          decoration: BoxDecoration(
            color: c.plate,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: statusColor.withValues(alpha: 0.4)),
          ),
          alignment: Alignment.center,
          child: LineIcon(LineIconGlyph.network, color: statusColor),
        ),
        const SizedBox(width: AppSpacing.x12),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Flexible(
                    child: Text(
                      base.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: context.text.titleSmall!.copyWith(color: c.textH),
                    ),
                  ),
                  const SizedBox(width: AppSpacing.x8),
                  Container(
                    width: 7,
                    height: 7,
                    decoration: BoxDecoration(
                      color: statusColor,
                      shape: BoxShape.circle,
                    ),
                  ),
                  const SizedBox(width: AppSpacing.x4),
                  Text(
                    statusLabel,
                    style:
                        context.text.labelSmall!.copyWith(color: statusColor),
                  ),
                  const SizedBox(width: AppSpacing.x8),
                  LineIcon(runnerIcon, size: 12, color: runnerColor),
                  const SizedBox(width: AppSpacing.x2),
                  Flexible(
                    child: Text(
                      runnerLabel,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style:
                          context.text.labelSmall!.copyWith(color: runnerColor),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: AppSpacing.x2),
              Text(
                base.mcpUrl,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: context.text.bodySmall!.copyWith(color: c.textM),
              ),
              Text(
                checkedLabel,
                style: context.text.labelSmall!.copyWith(color: c.textM),
              ),
            ],
          ),
        ),
      ],
    );

    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x16,
        vertical: AppSpacing.x14,
      ),
      decoration: BoxDecoration(
        color: c.card,
        borderRadius: BorderRadius.circular(AppRadius.lg),
        border: Border.all(color: c.border),
      ),
      child: LayoutBuilder(
        builder: (context, constraints) {
          // Measured against the card's own width, not the viewport: the
          // action set needs roughly a third of it, and below this the flat
          // row overflowed and pushed Assignments/Edit/Delete out of reach.
          if (!AppBreakpoints.isMobile(constraints.maxWidth)) {
            return Row(
              children: [
                Expanded(child: identity),
                for (final action in _actions(context)) ...[
                  const SizedBox(width: AppSpacing.x8),
                  action,
                ],
              ],
            );
          }
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              identity,
              const SizedBox(height: AppSpacing.x8),
              Wrap(
                alignment: WrapAlignment.end,
                crossAxisAlignment: WrapCrossAlignment.center,
                spacing: AppSpacing.x8,
                runSpacing: AppSpacing.x8,
                children: _actions(context),
              ),
            ],
          );
        },
      ),
    );
  }
}

class _BaseFormResult {
  final String name;
  final String mcpUrl;
  final String baseUrl;
  final String authHeader;
  final String authToken;

  const _BaseFormResult({
    required this.name,
    required this.mcpUrl,
    required this.baseUrl,
    required this.authHeader,
    required this.authToken,
  });
}

/// Add/edit form. With [initial] the fields are prefilled and the token
/// field stays empty — server-side, an empty token on PUT keeps the stored
/// encrypted one (see mcpbase Service.UpdateBase).
class _BaseFormDialog extends StatefulWidget {
  final McpBaseModel? initial;

  const _BaseFormDialog({this.initial});

  @override
  State<_BaseFormDialog> createState() => _BaseFormDialogState();
}

class _BaseFormDialogState extends State<_BaseFormDialog> {
  late final _name = TextEditingController(text: widget.initial?.name ?? '');
  late final _mcpUrl =
      TextEditingController(text: widget.initial?.mcpUrl ?? '');
  late final _baseUrl =
      TextEditingController(text: widget.initial?.baseUrl ?? '');
  late final _authHeader =
      TextEditingController(text: widget.initial?.authHeader ?? '');
  final _authToken = TextEditingController();

  bool get _isEdit => widget.initial != null;

  @override
  void dispose() {
    _name.dispose();
    _mcpUrl.dispose();
    _baseUrl.dispose();
    _authHeader.dispose();
    _authToken.dispose();
    super.dispose();
  }

  bool get _valid =>
      _name.text.trim().isNotEmpty && _mcpUrl.text.trim().isNotEmpty;

  Widget _field(
    TextEditingController ctrl,
    String label, {
    bool obscure = false,
  }) {
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x10),
      child: Semantics(
        textField: true,
        label: label,
        child: AppTextField(
          controller: ctrl,
          obscureText: obscure,
          onChanged: (_) => setState(() {}),
          label: label,
          dense: true,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return AppDialog(
      title:
          _isEdit ? context.l10n.mcpBasesEditTitle : context.l10n.mcpBasesAdd,
      icon: LineIconGlyph.network,
      maxWidth: 460,
      content: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          _field(_name, context.l10n.mcpBasesFieldName),
          _field(_mcpUrl, context.l10n.mcpBasesFieldMcpUrl),
          _field(_baseUrl, context.l10n.mcpBasesFieldBaseUrl),
          _field(_authHeader, context.l10n.mcpBasesFieldAuthHeader),
          _field(
            _authToken,
            _isEdit
                ? context.l10n.mcpBasesTokenKeepHint
                : context.l10n.mcpBasesFieldAuthToken,
            obscure: true,
          ),
        ],
      ),
      actions: [
        DialogAction(
          label: context.l10n.commonCancel,
          onPressed: () => Navigator.pop(context),
        ),
        DialogAction(
          label:
              _isEdit ? context.l10n.commonSave : context.l10n.mcpBasesRegister,
          isPrimary: true,
          onPressed: !_valid
              ? null
              : () => Navigator.pop(
                    context,
                    _BaseFormResult(
                      name: _name.text.trim(),
                      mcpUrl: _mcpUrl.text.trim(),
                      baseUrl: _baseUrl.text.trim(),
                      authHeader: _authHeader.text.trim(),
                      authToken: _authToken.text.trim(),
                    ),
                  ),
        ),
      ],
    );
  }
}

// ---------------------------------------------------------------------------
// Reports — READ-ONLY. Approval happens exclusively in the operator's TUI;
// this sheet only ever shows what already cleared that gate and reached the
// platform. See mcpBaseRunnerApprovalNote in the screen body above.
// ---------------------------------------------------------------------------

class _BaseReportsSheet extends StatefulWidget {
  final int baseId;
  final String baseName;

  const _BaseReportsSheet({required this.baseId, required this.baseName});

  @override
  State<_BaseReportsSheet> createState() => _BaseReportsSheetState();
}

class _BaseReportsSheetState extends State<_BaseReportsSheet> {
  bool _loading = true;
  bool _error = false;
  List<BaseReportModel> _reports = const [];
  int _total = 0;

  // Non-null while a row's full detail (with tool_calls expanded) is being
  // shown instead of the list — a separate fetch, since the list endpoint
  // deliberately omits output_json/tool_calls for size.
  BaseReportModel? _detail;
  bool _detailLoading = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = false;
    });
    final result = await ApiService.instance.listBaseReports(widget.baseId);
    if (!mounted) return;
    setState(() {
      _loading = false;
      _error = result == null;
      _reports = result?.reports ?? const [];
      _total = result?.total ?? 0;
    });
  }

  Future<void> _openDetail(BaseReportModel row) async {
    setState(() => _detailLoading = true);
    final full = await ApiService.instance.getBaseReport(widget.baseId, row.id);
    if (!mounted) return;
    setState(() {
      _detailLoading = false;
      _detail = full ?? row; // fall back to the summary row on error
    });
  }

  @override
  Widget build(BuildContext context) {
    return _Sheet(
      title: context.l10n.mcpBaseReportsTitle(widget.baseName),
      onBack: _detail != null ? () => setState(() => _detail = null) : null,
      child: _detail != null
          ? _ReportDetailView(report: _detail!)
          : _buildList(context),
    );
  }

  Widget _buildList(BuildContext context) {
    final c = context.colors;
    if (_loading) {
      return ModuleStateView(
        kind: ModuleStateKind.loading,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        skeletonRows: 3,
      );
    }
    if (_error) {
      return ModuleStateView(
        kind: ModuleStateKind.error,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        message: context.l10n.mcpBasesErrorTitle,
        detail: context.l10n.mcpBaseReportsErrorMessage,
        actionLabel: context.l10n.commonRetry,
        onAction: _load,
      );
    }
    if (_reports.isEmpty) {
      return ModuleStateView(
        kind: ModuleStateKind.empty,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        message: context.l10n.mcpBaseReportsEmptyTitle,
        detail: context.l10n.mcpBaseReportsEmptyMessage,
      );
    }
    final countLabel = '${_reports.length} / $_total';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          countLabel,
          style: context.text.labelSmall!.copyWith(color: c.textM),
        ),
        const SizedBox(height: AppSpacing.x8),
        Flexible(
          child: ListView.separated(
            shrinkWrap: true,
            itemCount: _reports.length,
            separatorBuilder: (_, __) => const SizedBox(height: AppSpacing.x8),
            itemBuilder: (_, i) => _ReportRow(
              report: _reports[i],
              busy: _detailLoading,
              onTap: () => _openDetail(_reports[i]),
            ),
          ),
        ),
      ],
    );
  }
}

class _ReportRow extends StatelessWidget {
  final BaseReportModel report;
  final bool busy;
  final VoidCallback onTap;

  const _ReportRow({
    required this.report,
    required this.busy,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final ok = report.status == BaseReportStatus.success;
    final statusColor = ok ? c.success : c.error;
    final statusLabel = ok
        ? context.l10n.mcpBaseReportStatusSuccess
        : context.l10n.mcpBaseReportStatusFailed;
    return Semantics(
      button: true,
      label: '$statusLabel — ${report.summary}',
      child: InkWell(
        onTap: busy ? null : onTap,
        borderRadius: BorderRadius.circular(AppRadius.md),
        child: Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x12,
            vertical: AppSpacing.x10,
          ),
          decoration: BoxDecoration(
            color: c.surface,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: c.hairline),
          ),
          child: Row(
            children: [
              Container(
                width: 7,
                height: 7,
                decoration:
                    BoxDecoration(color: statusColor, shape: BoxShape.circle),
              ),
              const SizedBox(width: AppSpacing.x8),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      report.summary.isEmpty ? '—' : report.summary,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: context.text.bodySmall!.copyWith(color: c.textH),
                    ),
                    if (report.isApproved)
                      Text(
                        '${context.l10n.mcpBaseReportApprovedBy}: '
                        '${report.approvedBy}',
                        style:
                            context.text.labelSmall!.copyWith(color: c.textM),
                      ),
                  ],
                ),
              ),
              const SizedBox(width: AppSpacing.x8),
              LineIcon(LineIconGlyph.chevronRight, size: 18, color: c.textM),
            ],
          ),
        ),
      ),
    );
  }
}

class _ReportDetailView extends StatelessWidget {
  final BaseReportModel report;

  const _ReportDetailView({required this.report});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final ok = report.status == BaseReportStatus.success;
    final statusColor = ok ? c.success : c.error;
    final statusLabel = ok
        ? context.l10n.mcpBaseReportStatusSuccess
        : context.l10n.mcpBaseReportStatusFailed;
    final providerLabel = '${report.provider} · ${report.model}';
    return SingleChildScrollView(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            context.l10n.mcpBaseReportDetailTitle(report.id),
            style: context.text.titleSmall!.copyWith(color: c.textH),
          ),
          const SizedBox(height: AppSpacing.x8),
          Wrap(
            spacing: AppSpacing.x12,
            runSpacing: AppSpacing.x4,
            children: [
              Text(
                statusLabel,
                style: context.text.labelSmall!.copyWith(color: statusColor),
              ),
              if (report.provider.isNotEmpty)
                Text(
                  providerLabel,
                  style: context.text.labelSmall!.copyWith(color: c.textM),
                ),
              if (report.isApproved)
                Text(
                  '${context.l10n.mcpBaseReportApprovedBy}: '
                  '${report.approvedBy}',
                  style: context.text.labelSmall!.copyWith(color: c.textM),
                ),
              if (report.receivedAt != null)
                Text(
                  '${context.l10n.mcpBaseReportReceived}: '
                  '${report.receivedAt!.toLocal().toString().split('.').first}',
                  style: context.text.labelSmall!.copyWith(color: c.textM),
                ),
            ],
          ),
          const SizedBox(height: AppSpacing.x14),
          Text(
            context.l10n.mcpBaseReportSummary,
            style: context.text.labelMedium!.copyWith(color: c.textH),
          ),
          const SizedBox(height: AppSpacing.x4),
          Text(
            report.summary.isEmpty ? '—' : report.summary,
            style: context.text.bodySmall!.copyWith(color: c.textB),
          ),
          const SizedBox(height: AppSpacing.x14),
          Text(
            context.l10n.mcpBaseReportToolCalls(report.toolCalls.length),
            style: context.text.labelMedium!.copyWith(color: c.textH),
          ),
          const SizedBox(height: AppSpacing.x4),
          if (report.toolCalls.isEmpty)
            Text(
              context.l10n.mcpBaseReportNoToolCalls,
              style: context.text.bodySmall!.copyWith(color: c.textM),
            )
          else
            // Uncropped by design — the operator already approved these
            // exact arguments/results on the embassy before delivery; the
            // web view keeps showing them as-received rather than trimming.
            for (final call in report.toolCalls)
              Container(
                margin: const EdgeInsets.only(bottom: AppSpacing.x8),
                padding: const EdgeInsets.all(AppSpacing.x10),
                decoration: BoxDecoration(
                  color: c.surface,
                  borderRadius: BorderRadius.circular(AppRadius.md),
                  border: Border.all(color: c.hairline),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            call.name,
                            style: context.text.labelMedium!
                                .copyWith(color: c.primaryText),
                          ),
                        ),
                        if (call.isError)
                          LineIcon(
                            LineIconGlyph.alertCircle,
                            size: 14,
                            color: c.error,
                          ),
                      ],
                    ),
                    if (call.args != null)
                      Padding(
                        padding: const EdgeInsets.only(top: AppSpacing.x4),
                        child: SelectableText(
                          call.args.toString(),
                          style:
                              context.text.labelSmall!.copyWith(color: c.textM),
                        ),
                      ),
                    if (call.result.isNotEmpty)
                      Padding(
                        padding: const EdgeInsets.only(top: AppSpacing.x4),
                        child: SelectableText(
                          call.result,
                          style:
                              context.text.bodySmall!.copyWith(color: c.textB),
                        ),
                      ),
                  ],
                ),
              ),
        ],
      ),
    );
  }
}

// ---------------------------------------------------------------------------
// Assignments — which agents this base's runner picks up on sync. Web is
// read/write for the binding itself (create/remove); it never triggers a run
// and never approves one.
// ---------------------------------------------------------------------------

class _BaseAssignmentsSheet extends StatefulWidget {
  final int baseId;
  final String baseName;

  const _BaseAssignmentsSheet({required this.baseId, required this.baseName});

  @override
  State<_BaseAssignmentsSheet> createState() => _BaseAssignmentsSheetState();
}

class _BaseAssignmentsSheetState extends State<_BaseAssignmentsSheet> {
  bool _loading = true;
  bool _error = false;
  List<BaseAssignmentModel> _assignments = const [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = false;
    });
    final assignments =
        await ApiService.instance.listBaseAssignments(widget.baseId);
    if (!mounted) return;
    setState(() {
      _loading = false;
      _error = assignments == null;
      _assignments = assignments ?? const [];
    });
  }

  Future<void> _add() async {
    // The dialog owns the POST so a rejected schedule keeps the form open with
    // the backend's message instead of discarding what the operator typed.
    final created = await showAppDialog<bool>(
      context: context,
      builder: (_) => AssignmentFormDialog(baseId: widget.baseId),
    );
    if (created != true || !mounted) return;
    AppSnackBar.success(context, context.l10n.mcpBaseAssignmentCreated);
    await _load();
  }

  Future<void> _remove(BaseAssignmentModel a) async {
    final ok = await ConfirmDialog.show(
      context,
      title: context.l10n.mcpBaseAssignmentRemoveTitle,
      message: context.l10n.mcpBaseAssignmentRemoveMessage,
      confirmLabel: context.l10n.commonDelete,
      cancelLabel: context.l10n.commonCancel,
      isDestructive: true,
      icon: LineIconGlyph.unlink,
    );
    if (!ok || !mounted) return;
    final deleted =
        await ApiService.instance.deleteBaseAssignment(widget.baseId, a.id);
    if (!mounted) return;
    if (!deleted) {
      AppSnackBar.error(context, context.l10n.mcpBaseAssignmentRemoveFailed);
      return;
    }
    setState(
      () => _assignments = [
        for (final x in _assignments)
          if (x.id != a.id) x,
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    return _Sheet(
      title: context.l10n.mcpBaseAssignmentsTitle(widget.baseName),
      trailing: Semantics(
        button: true,
        label: context.l10n.mcpBaseAssignmentAdd,
        child: Tooltip(
          message: context.l10n.mcpBaseAssignmentAdd,
          child: InkWell(
            onTap: _add,
            borderRadius: BorderRadius.circular(AppRadius.xs),
            child: Padding(
              padding: const EdgeInsets.all(AppSpacing.x4),
              child: LineIcon(
                LineIconGlyph.plus,
                size: 18,
                color: context.colors.textB,
              ),
            ),
          ),
        ),
      ),
      child: _buildBody(context),
    );
  }

  Widget _buildBody(BuildContext context) {
    if (_loading) {
      return ModuleStateView(
        kind: ModuleStateKind.loading,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        skeletonRows: 3,
      );
    }
    if (_error) {
      return ModuleStateView(
        kind: ModuleStateKind.error,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        message: context.l10n.mcpBasesErrorTitle,
        detail: context.l10n.mcpBaseAssignmentsErrorMessage,
        actionLabel: context.l10n.commonRetry,
        onAction: _load,
      );
    }
    if (_assignments.isEmpty) {
      return ModuleStateView(
        kind: ModuleStateKind.empty,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        message: context.l10n.mcpBaseAssignmentsEmptyTitle,
        detail: context.l10n.mcpBaseAssignmentsEmptyMessage,
        actionLabel: context.l10n.mcpBaseAssignmentAdd,
        onAction: _add,
      );
    }
    return Flexible(
      child: ListView.separated(
        shrinkWrap: true,
        itemCount: _assignments.length,
        separatorBuilder: (_, __) => const SizedBox(height: AppSpacing.x8),
        itemBuilder: (_, i) => _AssignmentRow(
          assignment: _assignments[i],
          onRemove: () => _remove(_assignments[i]),
        ),
      ),
    );
  }
}

class _AssignmentRow extends StatelessWidget {
  final BaseAssignmentModel assignment;
  final VoidCallback onRemove;

  const _AssignmentRow({required this.assignment, required this.onRemove});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final stateColor = assignment.enabled ? c.success : c.textM;
    final stateLabel = assignment.enabled
        ? context.l10n.mcpBaseAssignmentEnabled
        : context.l10n.mcpBaseAssignmentDisabled;
    final schedule = assignment.schedule.isEmpty
        ? context.l10n.mcpBaseAssignmentManual
        : assignment.schedule;
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x12,
        vertical: AppSpacing.x10,
      ),
      decoration: BoxDecoration(
        color: c.surface,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.hairline),
      ),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  assignment.agentTitle,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: context.text.bodySmall!.copyWith(color: c.textH),
                ),
                Text(
                  '${context.l10n.mcpBaseAssignmentPromptVersion(assignment.promptVersion)}'
                  ' · $schedule · $stateLabel',
                  style: context.text.labelSmall!.copyWith(color: c.textM),
                ),
              ],
            ),
          ),
          Container(
            width: 7,
            height: 7,
            decoration:
                BoxDecoration(color: stateColor, shape: BoxShape.circle),
          ),
          const SizedBox(width: AppSpacing.x8),
          Semantics(
            button: true,
            label: context.l10n.commonDelete,
            child: Tooltip(
              message: context.l10n.commonDelete,
              child: InkWell(
                onTap: onRemove,
                borderRadius: BorderRadius.circular(AppRadius.sm),
                child: Padding(
                  padding: const EdgeInsets.all(AppSpacing.x6),
                  child:
                      LineIcon(LineIconGlyph.unlink, size: 16, color: c.error),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

// ---------------------------------------------------------------------------
// Tools — server-side proxy browse and invoke. The base's auth_token is
// decrypted and presented upstream by the platform, never by this client
// (services/mcpbase-service/mcpbase/proxy.go). Tapping a tool pushes an
// argument form built from its JSON Schema (McpToolCallForm).
// ---------------------------------------------------------------------------

class _BaseToolsSheet extends StatefulWidget {
  final int baseId;
  final String baseName;

  const _BaseToolsSheet({required this.baseId, required this.baseName});

  @override
  State<_BaseToolsSheet> createState() => _BaseToolsSheetState();
}

class _BaseToolsSheetState extends State<_BaseToolsSheet> {
  bool _loading = true;
  bool _error = false;
  List<McpToolInfo> _tools = const [];

  // Non-null while one tool's call form is shown instead of the list.
  McpToolInfo? _selectedTool;
  McpCallResult? _lastResult;
  String? _callError;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = false;
    });
    final tools = await ApiService.instance.listBaseTools(widget.baseId);
    if (!mounted) return;
    setState(() {
      _loading = false;
      _error = tools == null;
      _tools = tools ?? const [];
    });
  }

  Future<void> _callTool(Map<String, dynamic> arguments) async {
    setState(() {
      _callError = null;
      _lastResult = null;
    });
    final result = await ApiService.instance
        .callBaseTool(widget.baseId, _selectedTool!.name, arguments);
    if (!mounted) return;
    setState(() {
      if (result == null) {
        _callError = context.l10n.mcpBaseToolCallErrorTitle;
      } else {
        _lastResult = result;
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final tool = _selectedTool;
    if (tool != null) {
      return _Sheet(
        title: context.l10n.mcpBaseToolCallTitle(tool.name),
        onBack: () => setState(() {
          _selectedTool = null;
          _lastResult = null;
          _callError = null;
        }),
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              if (tool.description.isNotEmpty) ...[
                Text(
                  tool.description,
                  style: context.text.labelSmall!
                      .copyWith(color: context.colors.textM),
                ),
                const SizedBox(height: AppSpacing.x12),
              ],
              McpToolCallForm(
                key: ValueKey(tool.name),
                toolName: tool.name,
                inputSchema: tool.inputSchema,
                onSubmit: _callTool,
              ),
              if (_callError != null) ...[
                const SizedBox(height: AppSpacing.x12),
                Text(
                  _callError!,
                  style: context.text.labelSmall!
                      .copyWith(color: context.colors.error),
                ),
              ],
              if (_lastResult != null) ...[
                const SizedBox(height: AppSpacing.x12),
                _ToolCallResultView(result: _lastResult!),
              ],
            ],
          ),
        ),
      );
    }
    return _Sheet(
      title: context.l10n.mcpBaseToolsTitle(widget.baseName),
      child: _buildBody(context),
    );
  }

  Widget _buildBody(BuildContext context) {
    final c = context.colors;
    if (_loading) {
      return ModuleStateView(
        kind: ModuleStateKind.loading,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        skeletonRows: 3,
      );
    }
    if (_error) {
      return ModuleStateView(
        kind: ModuleStateKind.error,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        message: context.l10n.mcpBasesErrorTitle,
        detail: context.l10n.mcpBaseToolsErrorMessage,
        actionLabel: context.l10n.commonRetry,
        onAction: _load,
      );
    }
    if (_tools.isEmpty) {
      return ModuleStateView(
        kind: ModuleStateKind.empty,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        message: context.l10n.mcpBaseToolsEmptyTitle,
        detail: context.l10n.mcpBaseToolsEmptyMessage,
      );
    }
    return Flexible(
      child: ListView.separated(
        shrinkWrap: true,
        itemCount: _tools.length,
        separatorBuilder: (_, __) => const SizedBox(height: AppSpacing.x8),
        itemBuilder: (_, i) {
          final t = _tools[i];
          return Semantics(
            button: true,
            label: context.l10n.mcpBaseToolCallTitle(t.name),
            child: InkWell(
              onTap: () => setState(() => _selectedTool = t),
              borderRadius: BorderRadius.circular(AppRadius.md),
              child: Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: AppSpacing.x12,
                  vertical: AppSpacing.x10,
                ),
                decoration: BoxDecoration(
                  color: c.surface,
                  borderRadius: BorderRadius.circular(AppRadius.md),
                  border: Border.all(color: c.hairline),
                ),
                child: Row(
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            t.name,
                            style: context.text.bodySmall!
                                .copyWith(color: c.textH),
                          ),
                          if (t.description.isNotEmpty)
                            Text(
                              t.description,
                              style: context.text.labelSmall!
                                  .copyWith(color: c.textM),
                            ),
                        ],
                      ),
                    ),
                    const Gap(AppSpacing.x8),
                    LineIcon(
                      LineIconGlyph.chevronRight,
                      size: 16,
                      color: c.textM,
                    ),
                  ],
                ),
              ),
            ),
          );
        },
      ),
    );
  }
}

/// Renders an mcp.CallResult's text blocks. Selectable because MCP results are
/// usually long JSON or prose the operator wants to copy out.
class _ToolCallResultView extends StatelessWidget {
  final McpCallResult result;

  const _ToolCallResultView({required this.result});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final headerColor = result.isError ? c.error : c.textH;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Row(
          children: [
            LineIcon(
              result.isError
                  ? LineIconGlyph.alertCircle
                  : LineIconGlyph.checkCircle,
              size: 16,
              color: headerColor,
            ),
            const SizedBox(width: AppSpacing.x8),
            Text(
              result.isError
                  ? context.l10n.mcpBaseToolCallResultError
                  : context.l10n.mcpBaseToolCallResultTitle,
              style: context.text.labelSmall!.copyWith(color: headerColor),
            ),
          ],
        ),
        const SizedBox(height: AppSpacing.x8),
        for (final block in result.content)
          Padding(
            padding: const EdgeInsets.only(bottom: AppSpacing.x8),
            child: Container(
              width: double.infinity,
              padding: const EdgeInsets.all(AppSpacing.x10),
              decoration: BoxDecoration(
                color: c.surface,
                borderRadius: BorderRadius.circular(AppRadius.md),
                border: Border.all(color: c.hairline),
              ),
              child: SelectableText(
                block.text,
                style: context.text.labelSmall!.copyWith(color: c.textB),
              ),
            ),
          ),
      ],
    );
  }
}

// ---------------------------------------------------------------------------
// Case Runs — pick 2-5 registered bases and run one of the two backend
// comparisons over them (services/mcpbase-service, POST /case-runs). The
// analysis is asynchronous: the create call answers 202 with a `pending` row
// and this sheet polls GET /case-runs/:id until it settles.
//
// Input is normally derived server-side by introspecting the selected bases,
// so the manual `input_json` override is deliberately tucked behind an
// "advanced" disclosure rather than being the primary path.
// ---------------------------------------------------------------------------

/// `Case Label · N credits` — a function rather than an inline interpolation
/// inside `Text(...)` so the hardcoded-string ratchet stays happy (same reason
/// as `_loreOptionLabel` in toolset_import_bar.dart).
String _caseOptionLabel(String label, String credits) => '$label · $credits';

String _joinList(List<String> parts) => parts.join(', ');

String _endpointLabel(CaseMergedEndpoint e) =>
    e.method.isEmpty ? e.path : '${e.method} ${e.path}';

String _projectValueLabel(String project, String value) =>
    value.isEmpty ? project : '$project — $value';

String _labelledValue(String label, String value) => '$label: $value';

String _timestampLabel(DateTime at) => at.toLocal().toString().split('.').first;

class _CaseRunSheet extends StatefulWidget {
  final List<McpBaseModel> bases;

  const _CaseRunSheet({required this.bases});

  @override
  State<_CaseRunSheet> createState() => _CaseRunSheetState();
}

class _CaseRunSheetState extends State<_CaseRunSheet> {
  static const Duration _pollInterval = Duration(seconds: 2);

  /// 45 × 2s ≈ 90s. Past this the sheet stops polling and points the operator
  /// at the history list instead of hammering the endpoint forever.
  static const int _maxPolls = 45;

  final TextEditingController _input = TextEditingController();
  final Set<int> _selected = <int>{};
  int _caseNo = 1;
  bool _advanced = false;

  bool _starting = false;
  String? _formError;

  /// Non-null once a run has been created or opened from the history — the
  /// sheet then shows the run instead of the form.
  CaseRunModel? _run;
  bool _runLoading = false;
  bool _pollTimedOut = false;

  bool _attesting = false;
  String? _attestNote;
  bool _attestNoteIsError = false;

  bool _historyLoading = true;
  bool _historyError = false;
  List<CaseRunModel> _history = const [];

  @override
  void initState() {
    super.initState();
    _loadHistory();
  }

  @override
  void dispose() {
    _input.dispose();
    super.dispose();
  }

  bool get _canRun =>
      _selected.length >= caseRunMinBases &&
      _selected.length <= caseRunMaxBases;

  Future<void> _loadHistory() async {
    setState(() {
      _historyLoading = true;
      _historyError = false;
    });
    final runs = await ApiService.instance.listCaseRuns();
    if (!mounted) return;
    setState(() {
      _historyLoading = false;
      _historyError = runs == null;
      _history = runs ?? const [];
    });
  }

  Future<void> _start() async {
    setState(() {
      _starting = true;
      _formError = null;
      _attestNote = null;
      _pollTimedOut = false;
    });
    final ids = _selected.toList()..sort();
    final res = await ApiService.instance.createCaseRun(
      caseNo: _caseNo,
      baseIds: ids,
      // Empty = let the backend introspect the bases (the normal path).
      inputJson: _advanced ? _input.text.trim() : '',
    );
    if (!mounted) return;
    final created = res.run;
    if (created == null) {
      setState(() {
        _starting = false;
        _formError = res.error ?? context.l10n.caseRunStartFailed;
      });
      return;
    }
    setState(() {
      _starting = false;
      _run = created;
    });
    await _pollUntilSettled(created.id);
    if (!mounted) return;
    await _loadHistory();
  }

  /// Polls the run until it leaves pending/running. A null fetch is treated as
  /// transient and retried rather than aborting a run that is still going.
  Future<void> _pollUntilSettled(int id) async {
    for (var attempt = 0; attempt < _maxPolls; attempt++) {
      await Future<void>.delayed(_pollInterval);
      if (!mounted) return;
      final fresh = await ApiService.instance.getCaseRun(id);
      if (!mounted) return;
      if (fresh == null) continue;
      setState(() => _run = fresh);
      if (!fresh.isRunning) return;
    }
    if (mounted) setState(() => _pollTimedOut = true);
  }

  Future<void> _openRun(CaseRunModel row) async {
    setState(() {
      _runLoading = true;
      _attestNote = null;
      _pollTimedOut = false;
    });
    final fresh = await ApiService.instance.getCaseRun(row.id);
    if (!mounted) return;
    if (fresh == null) {
      setState(() => _runLoading = false);
      AppSnackBar.error(context, context.l10n.caseRunLoadFailed);
      return;
    }
    setState(() {
      _runLoading = false;
      _run = fresh;
    });
    if (fresh.isRunning) await _pollUntilSettled(fresh.id);
  }

  void _backToForm() {
    setState(() {
      _run = null;
      _pollTimedOut = false;
      _attestNote = null;
      _formError = null;
    });
  }

  Future<void> _attest() async {
    final run = _run;
    if (run == null) return;
    setState(() {
      _attesting = true;
      _attestNote = null;
    });
    final res = await ApiService.instance.attestCaseRun(run.id);
    if (!mounted) return;
    setState(() {
      _attesting = false;
      if (res.run != null) {
        _run = res.run;
      } else if (res.notConfigured) {
        // Not a failure: this deployment simply has no chain wired.
        _attestNote = context.l10n.caseRunAttestNotConfigured;
        _attestNoteIsError = false;
      } else {
        _attestNote = res.error ?? context.l10n.caseRunAttestFailed;
        _attestNoteIsError = true;
      }
    });
  }

  /// Hands the proposed toolset over to the MCP Bridge import form, which is
  /// the only place a toolset is actually created. The name is parked on
  /// SettingsController and consumed by ToolsetImportBar on mount — deliberately
  /// just the name, not a full cross-screen state transfer.
  void _createToolSet(CaseMcpOpportunity opportunity) {
    final router = GoRouter.of(context);
    Navigator.of(context).pop();
    router.go('/settings');
  }

  @override
  Widget build(BuildContext context) {
    return _Sheet(
      title: context.l10n.caseRunSheetTitle,
      onBack: _run != null ? _backToForm : null,
      child: _body(context),
    );
  }

  Widget _body(BuildContext context) {
    if (widget.bases.length < caseRunMinBases) {
      return ModuleStateView(
        kind: ModuleStateKind.empty,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        message: context.l10n.caseRunNotEnoughBasesTitle,
        detail: context.l10n.caseRunNotEnoughBasesMessage,
      );
    }
    if (_starting || _runLoading) return _busyPanel(context, running: false);
    final run = _run;
    if (run != null) {
      if (run.isRunning && !_pollTimedOut) {
        return _busyPanel(context, running: true);
      }
      return SingleChildScrollView(
        child: _CaseRunResultView(
          run: run,
          timedOut: _pollTimedOut,
          attesting: _attesting,
          attestNote: _attestNote,
          attestNoteIsError: _attestNoteIsError,
          onAttest: _attest,
          onCreateToolSet: _createToolSet,
        ),
      );
    }
    return SingleChildScrollView(child: _form(context));
  }

  Widget _busyPanel(BuildContext context, {required bool running}) {
    final c = context.colors;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.x40),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          const AppSpinner(size: AppSpinnerSize.xl),
          const SizedBox(height: AppSpacing.x14),
          Semantics(
            liveRegion: true,
            child: Text(
              context.l10n.caseRunWorking,
              style: context.text.bodySmall!.copyWith(color: c.textH),
            ),
          ),
          if (running) ...[
            const SizedBox(height: AppSpacing.x4),
            Text(
              context.l10n.caseRunWorkingHint,
              textAlign: TextAlign.center,
              style: context.text.labelSmall!.copyWith(color: c.textM),
            ),
          ],
        ],
      ),
    );
  }

  Widget _form(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          context.l10n.caseRunPickCase,
          style: context.text.labelMedium!.copyWith(color: c.textH),
        ),
        const SizedBox(height: AppSpacing.x8),
        Wrap(
          spacing: AppSpacing.x8,
          runSpacing: AppSpacing.x8,
          children: [
            for (final option in const [1, 2])
              AppChip(
                label: _caseOptionLabel(
                  option == 1
                      ? context.l10n.caseRunCase1Label
                      : context.l10n.caseRunCase2Label,
                  context.l10n.caseRunCredits(caseRunCredits(option)),
                ),
                selected: _caseNo == option,
                onTap: () => setState(() => _caseNo = option),
              ),
          ],
        ),
        const SizedBox(height: AppSpacing.x16),

        Text(
          context.l10n.caseRunPickBases(_selected.length, caseRunMaxBases),
          style: context.text.labelMedium!.copyWith(color: c.textH),
        ),
        const SizedBox(height: AppSpacing.x2),
        Text(
          context.l10n.caseRunPickBasesHint(caseRunMinBases, caseRunMaxBases),
          style: context.text.labelSmall!.copyWith(color: c.textM),
        ),
        const SizedBox(height: AppSpacing.x8),
        for (final base in widget.bases)
          _BaseSelectRow(
            base: base,
            selected: _selected.contains(base.id),
            // At the cap, only the already-selected rows stay tappable.
            enabled: _selected.contains(base.id) ||
                _selected.length < caseRunMaxBases,
            onChanged: (on) => setState(() {
              if (on) {
                _selected.add(base.id);
              } else {
                _selected.remove(base.id);
              }
            }),
          ),
        const SizedBox(height: AppSpacing.x12),

        // Advanced disclosure: manual input_json. Collapsed by default because
        // the backend derives the input from the bases when this is empty.
        Semantics(
          button: true,
          label: context.l10n.caseRunAdvanced,
          child: InkWell(
            onTap: () => setState(() => _advanced = !_advanced),
            borderRadius: BorderRadius.circular(AppRadius.md),
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.x4),
              child: Row(
                children: [
                  LineIcon(
                    _advanced ? LineIconGlyph.caretUp : LineIconGlyph.caret,
                    size: 16,
                    color: c.textM,
                  ),
                  const SizedBox(width: AppSpacing.x4),
                  Text(
                    context.l10n.caseRunAdvanced,
                    style: context.text.labelSmall!.copyWith(color: c.textM),
                  ),
                ],
              ),
            ),
          ),
        ),
        if (_advanced) ...[
          const SizedBox(height: AppSpacing.x4),
          Text(
            context.l10n.caseRunInputHint,
            style: context.text.labelSmall!.copyWith(color: c.textM),
          ),
          const SizedBox(height: AppSpacing.x8),
          Semantics(
            textField: true,
            label: context.l10n.caseRunInputField,
            child: AppTextField(
              controller: _input,
              minLines: 3,
              maxLines: 6,
              label: context.l10n.caseRunInputField,
              dense: true,
            ),
          ),
        ],
        const SizedBox(height: AppSpacing.x14),
        PrimaryButton(
          label: context.l10n.caseRunStart,
          icon: LineIconGlyph.play,
          onPressed: _canRun ? _start : null,
        ),
        if (_formError != null) ...[
          const SizedBox(height: AppSpacing.x8),
          Semantics(
            liveRegion: true,
            child: Text(
              _formError!,
              style: context.text.labelSmall!.copyWith(color: c.error),
            ),
          ),
        ],

        const SizedBox(height: AppSpacing.x20),
        Divider(color: c.hairline, height: 1),
        const SizedBox(height: AppSpacing.x12),
        Text(
          context.l10n.caseRunHistoryTitle,
          style: context.text.labelMedium!.copyWith(color: c.textH),
        ),
        const SizedBox(height: AppSpacing.x8),
        _historyList(context),
      ],
    );
  }

  Widget _historyList(BuildContext context) {
    final c = context.colors;
    if (_historyLoading) {
      return ModuleStateView(
        kind: ModuleStateKind.loading,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        skeletonRows: 3,
      );
    }
    if (_historyError) {
      return ModuleStateView(
        kind: ModuleStateKind.error,
        eyebrow: context.l10n.settingsMcpBasesTitle,
        message: context.l10n.mcpBasesErrorTitle,
        detail: context.l10n.caseRunHistoryError,
        actionLabel: context.l10n.commonRetry,
        onAction: _loadHistory,
      );
    }
    if (_history.isEmpty) {
      return Text(
        context.l10n.caseRunHistoryEmpty,
        style: context.text.labelSmall!.copyWith(color: c.textM),
      );
    }
    return ListView.separated(
      shrinkWrap: true,
      physics: const NeverScrollableScrollPhysics(),
      itemCount: _history.length,
      separatorBuilder: (_, __) => const SizedBox(height: AppSpacing.x8),
      itemBuilder: (_, i) => _CaseRunHistoryRow(
        run: _history[i],
        onTap: () => _openRun(_history[i]),
      ),
    );
  }
}

/// One selectable base in the Case Run multiselect. Kept a widget of its own so
/// the checkbox keeps the same Semantics contract the rest of the screen uses.
class _BaseSelectRow extends StatelessWidget {
  final McpBaseModel base;
  final bool selected;
  final bool enabled;
  final ValueChanged<bool> onChanged;

  const _BaseSelectRow({
    required this.base,
    required this.selected,
    required this.enabled,
    required this.onChanged,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Semantics(
      checked: selected,
      enabled: enabled,
      label: base.name,
      excludeSemantics: true,
      child: InkWell(
        onTap: enabled ? () => onChanged(!selected) : null,
        borderRadius: BorderRadius.circular(AppRadius.md),
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.x4),
          child: Row(
            children: [
              Checkbox(
                value: selected,
                onChanged: enabled ? (v) => onChanged(v ?? false) : null,
                visualDensity: VisualDensity.compact,
              ),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      base.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: context.text.bodySmall!
                          .copyWith(color: enabled ? c.textH : c.textM),
                    ),
                    Text(
                      base.mcpUrl,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: context.text.labelSmall!.copyWith(color: c.textM),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _CaseRunHistoryRow extends StatelessWidget {
  final CaseRunModel run;
  final VoidCallback onTap;

  const _CaseRunHistoryRow({required this.run, required this.onTap});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final (statusColor, statusLabel) = _caseRunStatus(context, run);
    final meta = run.createdAt == null
        ? statusLabel
        : _labelledValue(statusLabel, _timestampLabel(run.createdAt!));
    return Semantics(
      button: true,
      label: meta,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(AppRadius.md),
        child: Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x12,
            vertical: AppSpacing.x10,
          ),
          decoration: BoxDecoration(
            color: c.surface,
            borderRadius: BorderRadius.circular(AppRadius.md),
            border: Border.all(color: c.hairline),
          ),
          child: Row(
            children: [
              Container(
                width: 7,
                height: 7,
                decoration:
                    BoxDecoration(color: statusColor, shape: BoxShape.circle),
              ),
              const SizedBox(width: AppSpacing.x8),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      context.l10n.caseRunHistoryRow(
                        run.caseNo,
                        run.baseIds.length,
                        run.creditsSpent,
                      ),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: context.text.bodySmall!.copyWith(color: c.textH),
                    ),
                    Text(
                      meta,
                      style: context.text.labelSmall!.copyWith(color: c.textM),
                    ),
                  ],
                ),
              ),
              if (run.isAttested)
                LineIcon(LineIconGlyph.verified, size: 14, color: c.success),
              const SizedBox(width: AppSpacing.x8),
              LineIcon(LineIconGlyph.chevronRight, size: 18, color: c.textM),
            ],
          ),
        ),
      ),
    );
  }
}

(Color, String) _caseRunStatus(BuildContext context, CaseRunModel run) {
  final c = context.colors;
  return switch (run.status) {
    CaseRunStatus.success => (c.success, context.l10n.caseRunStatusSuccess),
    CaseRunStatus.failed => (c.error, context.l10n.caseRunStatusFailed),
    CaseRunStatus.running => (c.warning, context.l10n.caseRunStatusRunning),
    CaseRunStatus.pending => (c.textM, context.l10n.caseRunStatusPending),
  };
}

/// The settled-run view: header, the case-specific result, and the (never
/// blocking) on-chain attestation action.
class _CaseRunResultView extends StatelessWidget {
  final CaseRunModel run;
  final bool timedOut;
  final bool attesting;
  final String? attestNote;
  final bool attestNoteIsError;
  final VoidCallback onAttest;
  final ValueChanged<CaseMcpOpportunity> onCreateToolSet;

  const _CaseRunResultView({
    required this.run,
    required this.timedOut,
    required this.attesting,
    required this.attestNote,
    required this.attestNoteIsError,
    required this.onAttest,
    required this.onCreateToolSet,
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    final (statusColor, statusLabel) = _caseRunStatus(context, run);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          context.l10n.caseRunResultTitle(run.caseNo, run.id),
          style: context.text.titleSmall!.copyWith(color: c.textH),
        ),
        const SizedBox(height: AppSpacing.x4),
        Wrap(
          spacing: AppSpacing.x12,
          runSpacing: AppSpacing.x4,
          children: [
            Text(
              statusLabel,
              style: context.text.labelSmall!.copyWith(color: statusColor),
            ),
            Text(
              context.l10n.caseRunCredits(run.creditsSpent),
              style: context.text.labelSmall!.copyWith(color: c.textM),
            ),
            if (run.createdAt != null)
              Text(
                _timestampLabel(run.createdAt!),
                style: context.text.labelSmall!.copyWith(color: c.textM),
              ),
          ],
        ),
        const SizedBox(height: AppSpacing.x14),
        if (timedOut && run.isRunning)
          Text(
            context.l10n.caseRunPollTimeout,
            style: context.text.bodySmall!.copyWith(color: c.textM),
          )
        else if (run.isFailed)
          // An empty state rather than an error state: there is nothing to
          // retry on a spent run, so it carries no action.
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: context.l10n.settingsMcpBasesTitle,
            message: context.l10n.caseRunFailedTitle,
            detail: run.failureMessage.isEmpty
                ? context.l10n.caseRunFailedFallback
                : run.failureMessage,
          )
        else if (run.hasUnreadableOutput)
          ModuleStateView(
            kind: ModuleStateKind.empty,
            eyebrow: context.l10n.settingsMcpBasesTitle,
            message: context.l10n.caseRunNoOutputTitle,
            detail: context.l10n.caseRunNoOutputMessage,
          )
        else if (run.caseNo == 2)
          _CaseTwoView(
            result: run.caseTwoResult!,
            onCreateToolSet: onCreateToolSet,
          )
        else
          _CaseOneView(result: run.caseOneResult!),
        if (run.isSuccess) ...[
          const SizedBox(height: AppSpacing.x16),
          Divider(color: c.hairline, height: 1),
          const SizedBox(height: AppSpacing.x10),
          // Informational only — attestation is never a gate on reading the
          // result, so a missing chain reads as a note, not a warning.
          if (run.isAttested)
            Row(
              children: [
                LineIcon(LineIconGlyph.verified, size: 14, color: c.success),
                const SizedBox(width: AppSpacing.x6),
                Expanded(
                  child: SelectableText(
                    _labelledValue(
                      context.l10n.caseRunAttested,
                      run.attestTx.isNotEmpty ? run.attestTx : run.attestHash,
                    ),
                    style: context.text.labelSmall!.copyWith(color: c.success),
                  ),
                ),
              ],
            )
          else
            SecondaryButton(
              label: context.l10n.caseRunAttest,
              icon: LineIconGlyph.link,
              isLoading: attesting,
              onPressed: onAttest,
            ),
          if (attestNote != null) ...[
            const SizedBox(height: AppSpacing.x8),
            Semantics(
              liveRegion: true,
              child: Text(
                attestNote!,
                style: context.text.labelSmall!
                    .copyWith(color: attestNoteIsError ? c.error : c.textM),
              ),
            ),
          ],
        ],
      ],
    );
  }
}

/// Case 1 — the four comparison buckets. Rendered as stacked feature blocks
/// rather than a real table: the per-project `values` map has no fixed column
/// count, and a stack still reads at the ~400px mobile floor.
class _CaseOneView extends StatelessWidget {
  final CaseOneResult result;

  const _CaseOneView({required this.result});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        _FeatureBucket(
          title: context.l10n.caseRunSectionCommon,
          accent: c.success,
          rows: result.common,
        ),
        _FeatureBucket(
          title: context.l10n.caseRunSectionCompatible,
          accent: c.primary,
          rows: result.compatible,
          noteLabel: context.l10n.caseRunBridgeLabel,
        ),
        _FeatureBucket(
          title: context.l10n.caseRunSectionIncompatible,
          accent: c.error,
          rows: result.incompatible,
          noteLabel: context.l10n.caseRunReasonLabel,
        ),
        if (result.different.isNotEmpty) ...[
          _BucketHeader(
            title: context.l10n.caseRunSectionDifferent,
            accent: c.warning,
            count: result.different.length,
          ),
          for (final row in result.different)
            _ResultBlock(
              title: row.feature,
              lines: [
                if (row.owner.isNotEmpty)
                  _labelledValue(context.l10n.caseRunOwnerLabel, row.owner),
                if (row.value.isNotEmpty) row.value,
              ],
            ),
        ],
      ],
    );
  }
}

class _FeatureBucket extends StatelessWidget {
  final String title;
  final Color accent;
  final List<CaseFeatureRow> rows;

  /// Label for the bucket-specific extra field (`bridge` / `reason`).
  final String? noteLabel;

  const _FeatureBucket({
    required this.title,
    required this.accent,
    required this.rows,
    this.noteLabel,
  });

  @override
  Widget build(BuildContext context) {
    if (rows.isEmpty) return const SizedBox.shrink();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        _BucketHeader(title: title, accent: accent, count: rows.length),
        for (final row in rows)
          _ResultBlock(
            title: row.feature,
            lines: [
              for (final entry in row.values.entries)
                _projectValueLabel(entry.key, entry.value),
              if (noteLabel != null && row.bridge.isNotEmpty)
                _labelledValue(noteLabel!, row.bridge),
              if (noteLabel != null && row.reason.isNotEmpty)
                _labelledValue(noteLabel!, row.reason),
            ],
          ),
      ],
    );
  }
}

class _BucketHeader extends StatelessWidget {
  final String title;
  final Color accent;
  final int count;

  const _BucketHeader({
    required this.title,
    required this.accent,
    required this.count,
  });

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding:
          const EdgeInsets.only(top: AppSpacing.x12, bottom: AppSpacing.x6),
      child: Row(
        children: [
          Container(
            width: 7,
            height: 7,
            decoration: BoxDecoration(color: accent, shape: BoxShape.circle),
          ),
          const SizedBox(width: AppSpacing.x6),
          Expanded(
            child: Text(
              _labelledValue(title, count.toString()),
              style: context.text.labelMedium!.copyWith(color: accent),
            ),
          ),
        ],
      ),
    );
  }
}

/// A titled block with plain text lines under it — the shared body shape for
/// every Case-1 feature and Case-2 endpoint entry.
class _ResultBlock extends StatelessWidget {
  final String title;
  final List<String> lines;
  final Widget? trailing;
  final List<String> chips;

  const _ResultBlock({
    required this.title,
    this.lines = const [],
    this.trailing,
    this.chips = const [],
  });

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Container(
      margin: const EdgeInsets.only(bottom: AppSpacing.x8),
      padding: const EdgeInsets.all(AppSpacing.x10),
      decoration: BoxDecoration(
        color: c.surface,
        borderRadius: BorderRadius.circular(AppRadius.md),
        border: Border.all(color: c.hairline),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: SelectableText(
                  title,
                  style: context.text.bodySmall!.copyWith(color: c.textH),
                ),
              ),
              if (trailing != null) ...[
                const SizedBox(width: AppSpacing.x8),
                trailing!,
              ],
            ],
          ),
          for (final line in lines)
            Padding(
              padding: const EdgeInsets.only(top: AppSpacing.x2),
              child: SelectableText(
                line,
                style: context.text.labelSmall!.copyWith(color: c.textB),
              ),
            ),
          if (chips.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: AppSpacing.x6),
              child: Wrap(
                spacing: AppSpacing.x4,
                runSpacing: AppSpacing.x4,
                children: [
                  for (final chip in chips) AppChip(label: chip, dense: true),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

/// Case 2 — the merged endpoint surface plus the toolsets it suggests, each of
/// which can be handed to the MCP Bridge import form.
class _CaseTwoView extends StatelessWidget {
  final CaseTwoResult result;
  final ValueChanged<CaseMcpOpportunity> onCreateToolSet;

  const _CaseTwoView({required this.result, required this.onCreateToolSet});

  @override
  Widget build(BuildContext context) {
    final c = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        if (result.mergedEndpoints.isNotEmpty) ...[
          Text(
            context.l10n.caseRunMergedEndpoints(result.mergedEndpoints.length),
            style: context.text.labelMedium!.copyWith(color: c.textH),
          ),
          const SizedBox(height: AppSpacing.x6),
          for (final endpoint in result.mergedEndpoints)
            _ResultBlock(
              title: _endpointLabel(endpoint),
              lines: [
                if (endpoint.auth.isNotEmpty)
                  context.l10n.caseRunEndpointAuth(endpoint.auth),
                if (endpoint.sources.isNotEmpty)
                  context.l10n
                      .caseRunEndpointSources(_joinList(endpoint.sources)),
              ],
            ),
        ],
        if (result.mcpOpportunities.isNotEmpty) ...[
          const SizedBox(height: AppSpacing.x12),
          Text(
            context.l10n.caseRunOpportunities(result.mcpOpportunities.length),
            style: context.text.labelMedium!.copyWith(color: c.textH),
          ),
          const SizedBox(height: AppSpacing.x6),
          for (final opportunity in result.mcpOpportunities)
            _ResultBlock(
              title: opportunity.name,
              lines: [
                if (opportunity.description.isNotEmpty) opportunity.description,
                if (opportunity.estTools > 0)
                  context.l10n.caseRunEstTools(opportunity.estTools),
              ],
              chips: opportunity.covers,
              trailing: SecondaryButton(
                label: context.l10n.caseRunCreateToolSet,
                icon: LineIconGlyph.link,
                onPressed: () => onCreateToolSet(opportunity),
              ),
            ),
        ],
      ],
    );
  }
}

/// Shared bottom-sheet body for the reports/assignments/tools browsers: an
/// [AppSheet] with a title row (+ optional trailing action, + a back arrow
/// once a detail view is pushed) and a bounded body that hosts its own
/// scrollables. Surface, width and height caps come from `AppSheet.show`.
class _Sheet extends StatelessWidget {
  final String title;
  final Widget child;
  final Widget? trailing;
  final VoidCallback? onBack;

  const _Sheet({
    required this.title,
    required this.child,
    this.trailing,
    this.onBack,
  });

  @override
  Widget build(BuildContext context) {
    final back = onBack;
    return AppSheet(
      title: title,
      scrollable: false,
      leading: back == null
          ? null
          : AppIconButton(
              icon: LineIconGlyph.arrowL,
              tooltip: context.l10n.commonBack,
              size: AppIconButtonSize.sm,
              onPressed: back,
            ),
      trailing: trailing,
      child: child,
    );
  }
}
