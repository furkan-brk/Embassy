// Approval queue & report review pieces (F-UI-13, F-DLV-01..03, NFR-U1,
// SDD Fig 22): queue row, validation/egress/hash badges, paginated raw content
// viewer, template coverage diff, and the two-step EIP-712 Officer decision.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_approval_models.dart';
import '../../../model/node/node_models.dart';
import '../../../model/node/node_run_models.dart';
import '../../../service/node/node_api.dart';
import '../../../service/node/node_api_approvals.dart';
import '../../../service/node/node_session.dart';
import 'node_design.dart';
import 'node_detail_row.dart';
import 'node_names.dart';
import 'node_report_table.dart';
import 'node_role_labels.dart';
import 'node_run_widgets.dart';
import 'node_scope.dart';
import 'sign_summary_sheet.dart';

bool isApprovalEvent(NodeEvent e) =>
    e.type.startsWith('report') || e.type == 'run.finished';

String nodeApprovalDecisionLabel(
  BuildContext context,
  String decision, {
  bool rerun = false,
}) {
  final l = context.l10n;
  if (decision == 'reject_rerun' || (decision == 'reject' && rerun)) {
    return l.embassyAppRejectRerunCta;
  }
  return switch (decision) {
    'approve' => l.embassyAppApproveCta,
    'reject' => l.embassyAppRejectCta,
    _ => decision,
  };
}

/// One pending report row in the paginated Officer approval queue.
class NodeApprovalRow extends StatelessWidget {
  const NodeApprovalRow({super.key, required this.report, this.onTap});
  final NodeRun report;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final r = report;
    final stamp = r.finishedAt ?? r.startedAt;
    final name = nodeRunName(context, r);
    return ListRow(
      adaptiveTrailing: true,
      title: name ?? shortAddress(r.id),
      subtitle: [
        if (name != null)
          shortAddress(r.id)
        else if (r.agreementId.isNotEmpty)
          shortAddress(r.agreementId),
        if (r.assignmentId > 0) l.embassyRunAssignment(r.assignmentId),
        l.embassyRunToolCalls(r.toolCallCount),
        if (r.format.isNotEmpty) r.format.toUpperCase(),
        nodeDateTime(context, stamp),
      ].join(' · '),
      trailing: FittedBox(fit: BoxFit.scaleDown, child: NodeRunStatePill(r)),
      onTap: onTap,
    );
  }
}

/// Schema validation, egress policy, and local reportHash verification badges.
class NodeApprovalBadges extends StatelessWidget {
  const NodeApprovalBadges({super.key, required this.report});
  final NodeRun report;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final hashOk = verifyReportContentHash(report);

    final (hashLabel, hashColor, hashIcon) = switch (hashOk) {
      true => (l.embassyAppHashOk, c.success, LineIconGlyph.checkCircle),
      false => (l.embassyAppHashMismatch, c.error, LineIconGlyph.alertCircle),
      null => (l.embassyAppHashUnavailable, c.textM, LineIconGlyph.clock),
    };

    return Wrap(
      spacing: AppSpacing.x16,
      runSpacing: AppSpacing.x8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        NodeStatusLabel(
          label: report.schemaPassed
              ? l.embassyAppSchemaOk
              : l.embassyAppSchemaFail,
          color: report.schemaPassed ? c.success : c.error,
          icon: report.schemaPassed
              ? LineIconGlyph.checkCircle
              : LineIconGlyph.alertCircle,
        ),
        NodeStatusLabel(
          label: report.egressPassed
              ? l.embassyAppEgressOk
              : l.embassyAppEgressFail,
          color: report.egressPassed ? c.success : c.error,
          icon: report.egressPassed
              ? LineIconGlyph.checkCircle
              : LineIconGlyph.alertCircle,
        ),
        NodeStatusLabel(label: hashLabel, color: hashColor, icon: hashIcon),
      ],
    );
  }
}

/// Paginated Officer-only raw content viewer so large JSON/CSV reports render
/// one bounded page at a time (`F-UI-13 §6`).
class NodePaginatedContentViewer extends StatefulWidget {
  const NodePaginatedContentViewer({
    super.key,
    required this.rawContent,
    this.format = '',
    this.pageSize = 40,
    this.framed = true,
  });

  /// False inside a panel, which already draws the frame.
  final bool framed;
  final String rawContent;
  final String format;
  final int pageSize;

  @override
  State<NodePaginatedContentViewer> createState() =>
      _NodePaginatedContentViewerState();
}

class _NodePaginatedContentViewerState
    extends State<NodePaginatedContentViewer> {
  int _page = 1;

  @override
  void didUpdateWidget(covariant NodePaginatedContentViewer old) {
    super.didUpdateWidget(old);
    if (old.rawContent != widget.rawContent || old.format != widget.format) {
      _page = 1;
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    if (widget.rawContent.isEmpty) {
      return ModuleStateView.inline(
        kind: ModuleStateKind.empty,
        message: l.embassyAppContentEmpty,
      );
    }
    final slice = paginateReportContent(
      widget.rawContent,
      format: widget.format,
      page: _page,
      pageSize: widget.pageSize,
    );
    final fmtLabel = widget.format.isNotEmpty
        ? widget.format.toUpperCase()
        : (widget.rawContent.trimLeft().startsWith('{') ||
                widget.rawContent.trimLeft().startsWith('['))
            ? context.l10n.embassyUiJson
            : context.l10n.embassyUiText;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          spacing: AppSpacing.x12,
          runSpacing: AppSpacing.x8,
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Text(
              l.embassyAppContentMeta(
                fmtLabel,
                slice.totalBytes,
                slice.page,
                slice.totalPages,
              ),
              style: context.type.small,
            ),
            if (slice.totalPages > 1)
              Wrap(
                spacing: AppSpacing.x8,
                runSpacing: AppSpacing.x6,
                children: [
                  SecondaryButton(
                    label: l.embassyAppPrevPage,
                    size: AppButtonSize.compact,
                    onPressed: slice.hasPrev
                        ? () => setState(() => _page = slice.page - 1)
                        : null,
                  ),
                  SecondaryButton(
                    label: l.embassyAppNextPage,
                    size: AppButtonSize.compact,
                    onPressed: slice.hasNext
                        ? () => setState(() => _page = slice.page + 1)
                        : null,
                  ),
                ],
              ),
          ],
        ),
        const Gap(AppSpacing.x8),
        Container(
          padding: widget.framed ? const EdgeInsets.all(AppSpacing.x12) : null,
          decoration: widget.framed
              ? BoxDecoration(
                  color: c.card,
                  borderRadius: BorderRadius.circular(AppRadius.md),
                  border: Border.all(color: c.border),
                )
              : null,
          child: SelectableText(slice.text, style: context.type.monoSmall),
        ),
      ],
    );
  }
}

/// A report as named values and a table, or as text when it has another shape.
class NodeReportView extends StatelessWidget {
  const NodeReportView({
    super.key,
    required this.content,
    this.format = '',
    this.pageSize = 40,
    this.framed = true,
    this.readableNames = false,
    this.onGrid = false,
  });
  final String content;
  final String format;
  final int pageSize;
  final bool framed;

  /// Shows field names through [reportFieldLabel].
  final bool readableNames;

  /// Lines values and the table's second column up with [NodeDetailRow].
  final bool onGrid;

  @override
  Widget build(BuildContext context) {
    final report = ReportDocument.parse(content, format);
    if (report == null) {
      return NodePaginatedContentViewer(
        rawContent: content,
        format: format,
        pageSize: pageSize,
        framed: framed,
      );
    }
    final table = report.table;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (report.facts.isNotEmpty && onGrid)
          NodeDetailRows([
            for (final (name, value) in report.facts)
              NodeDetailRow(
                label: readableNames ? reportFieldLabel(context, name) : name,
                value: value,
                selectable: true,
              ),
          ])
        else if (report.facts.isNotEmpty)
          KeyValueList(
            adaptive: true,
            rows: [
              for (final (name, value) in report.facts)
                (
                  readableNames ? reportFieldLabel(context, name) : name,
                  SelectableText(value.isEmpty ? '—' : value),
                ),
            ],
          ),
        if (report.facts.isNotEmpty && table != null) const Gap(AppSpacing.x16),
        if (table != null)
          NodeReportTable(
            table,
            pageSize: pageSize,
            readableNames: readableNames,
            secondColumnAt: onGrid ? NodeDetailRow.valueStart : null,
          ),
      ],
    );
  }
}

/// The Officer's decision: approve, or reject with a reason. The reason only
/// appears once "Reject" is chosen.
class NodeDecisionPanel extends StatefulWidget {
  const NodeDecisionPanel({
    super.key,
    required this.busy,
    required this.enabled,
    required this.onDecide,
    this.organisation = '',
  });

  /// The decision being sent: `approve`, `reject`, `reject_rerun` or empty.
  final String busy;
  final bool enabled;
  final String organisation;
  final void Function(String decision, {bool rerun, String reason}) onDecide;

  @override
  State<NodeDecisionPanel> createState() => _NodeDecisionPanelState();
}

class _NodeDecisionPanelState extends State<NodeDecisionPanel> {
  final _reason = TextEditingController();
  bool _rejecting = false;
  bool _reasonMissing = false;

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  void _reject({required bool rerun}) {
    final reason = _reason.text.trim();
    if (reason.isEmpty) {
      setState(() => _reasonMissing = true);
      return;
    }
    widget.onDecide('reject', rerun: rerun, reason: reason);
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final ready = widget.enabled && widget.busy.isEmpty;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (!_rejecting)
          Text(
            widget.organisation.isEmpty
                ? l.embassyAppDecisionLede
                : l.embassyAppDecisionLedeTo(widget.organisation),
            style: context.type.small,
          )
        else ...[
          AppTextField(
            controller: _reason,
            label: l.embassyAppReasonLabel,
            maxLines: 3,
            minLines: 1,
            enabled: ready,
            onChanged: (_) {
              if (_reasonMissing) setState(() => _reasonMissing = false);
            },
          ),
          if (_reasonMissing)
            InlineNote(l.embassyAppReasonRequired, tone: NoteTone.warn),
        ],
        const Gap(AppSpacing.x12),
        Wrap(
          spacing: AppSpacing.x12,
          runSpacing: AppSpacing.x8,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: _rejecting
              ? [
                  SecondaryButton(
                    label: l.embassyAppRejectCta,
                    icon: LineIconGlyph.close,
                    isLoading: widget.busy == 'reject',
                    onPressed: ready ? () => _reject(rerun: false) : null,
                  ),
                  SecondaryButton(
                    label: l.embassyAppRejectRerunCta,
                    icon: LineIconGlyph.refresh,
                    isLoading: widget.busy == 'reject_rerun',
                    onPressed: ready ? () => _reject(rerun: true) : null,
                  ),
                  TextLinkButton(
                    label: l.embassySignCancel,
                    onPressed: widget.busy.isEmpty
                        ? () => setState(() {
                              _rejecting = false;
                              _reasonMissing = false;
                            })
                        : null,
                  ),
                ]
              : [
                  PrimaryButton(
                    label: l.embassyAppApproveCta,
                    icon: LineIconGlyph.check,
                    isLoading: widget.busy == 'approve',
                    onPressed: ready ? () => widget.onDecide('approve') : null,
                  ),
                  SecondaryButton(
                    label: l.embassyAppRejectCta,
                    icon: LineIconGlyph.close,
                    onPressed:
                        ready ? () => setState(() => _rejecting = true) : null,
                  ),
                ],
        ),
      ],
    );
  }
}

/// Template coverage diff comparing declared JSON Schema fields / CSV columns
/// against the Officer's report content (`F-UI-13 §3`).
class NodeTemplateCoverageView extends StatelessWidget {
  const NodeTemplateCoverageView({super.key, required this.diff});
  final TemplateCoverageDiff? diff;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final d = diff;
    if (d == null) {
      return InlineNote(l.embassyAppCoverageNoTemplate);
    }
    if (d.parseFailed) {
      return InlineNote(l.embassyAppCoverageParseError, tone: NoteTone.warn);
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          spacing: AppSpacing.x8,
          runSpacing: AppSpacing.x6,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Text(
              l.embassyAppCoverageSummary(
                d.templateName,
                d.templateVersion,
                d.coveredCount,
                d.expectedCount,
              ),
              style: context.type.small,
            ),
            if (d.missingRequiredCount > 0)
              NodeStatusLabel(
                label: l.embassyAppCoverageMissingReq(d.missingRequiredCount),
                color: c.error,
                icon: LineIconGlyph.alertCircle,
              ),
            if (d.extraCount > 0)
              NodeStatusLabel(
                label: l.embassyAppCoverageExtra(d.extraCount),
                color: c.warning,
              ),
          ],
        ),
        const Gap(AppSpacing.x8),
        for (final item in d.items) _CoverageRow(item: item),
      ],
    );
  }
}

class _CoverageRow extends StatelessWidget {
  const _CoverageRow({required this.item});
  final TemplateCoverageItem item;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final (glyph, color, label) = switch (item.status) {
      TemplateCoverageStatus.covered => (
          LineIconGlyph.check,
          c.success,
          l.embassyAppCoverageCovered,
        ),
      TemplateCoverageStatus.missingRequired => (
          LineIconGlyph.close,
          c.error,
          l.embassyAppCoverageMissingRequired,
        ),
      TemplateCoverageStatus.missingOptional => (
          LineIconGlyph.alert,
          c.textM,
          l.embassyAppCoverageMissingOptional,
        ),
      TemplateCoverageStatus.extra => (
          LineIconGlyph.plus,
          c.warning,
          l.embassyAppCoverageExtraField,
        ),
    };
    return ListRow(
      adaptiveTrailing: true,
      leading: LineIcon(glyph, color: color, size: 16),
      title: item.name,
      subtitle: item.typeHint.isNotEmpty ? item.typeHint : null,
      trailing: NodeStatusLabel(label: label, color: color),
    );
  }
}

/// Two-step Officer report decision (`F-UI-13 §3`, `F-DLV-02/03`, `NFR-U1`):
/// 1. Request `toSign` (`ReportApproval` or `ReportDecision`) from the node.
/// 2. Verify every EIP-712 field & digest locally against [report] — block
///    signing on any mismatch.
/// 3. Show `SignSummarySheet` (plain-language summary + raw typed data), ask
///    the wallet for `eth_signTypedData_v4`, and submit the signature.
Future<NodeApprovalDecisionStep?> runNodeApprovalDecision(
  BuildContext context, {
  required NodeRun report,
  required String decision,
  bool rerun = false,
  String reason = '',
  required ValueChanged<NodeError> onError,
}) async {
  final scope = NodeScope.of(context);
  final api = scope.session.api;
  final generation = scope.session.chatGeneration;
  final deviceId = (scope.session.deviceId ?? '').trim();

  final step = await api.decideApproval(
    report.id,
    decision,
    rerun: rerun,
    reason: reason,
    deviceId: deviceId,
  );
  if (!step.ok) {
    onError(step.error!);
    return null;
  }
  final data = step.data!;
  if (!data.needsSignature) return data;

  final ch = data.challenge!;
  final td = ch.typedData;
  if (td == null) {
    onError(const NodeError(status: 200, code: NodeApi.badResponse));
    return null;
  }
  if (!verifyApprovalChallenge(
    report: report,
    challenge: ch,
    decision: decision,
    rerun: rerun,
    reason: reason,
  )) {
    onError(const NodeError(status: 0, code: NodeLocalError.digestMismatch));
    return null;
  }
  if (!context.mounted || generation != scope.session.chatGeneration) {
    return null;
  }
  final l = context.l10n;
  final cleanReason = normalizeApprovalReason(reason);
  final organisation = NodeNames.of(context).organisation(report.agreementId);
  final sig = await signNodeTypedData(
    context,
    data: td,
    wallet: scope.session.wallet,
    signer: scope.session.address,
    who: scope.session.address,
    what: nodeApprovalDecisionLabel(context, decision, rerun: rerun),
    summary: [
      (
        l.embassyAppSignReport,
        nodeRunName(context, report) ?? shortAddress(report.id),
      ),
      if (organisation.isNotEmpty) (l.embassyAppRecipient, organisation),
      if (deviceId.isNotEmpty) (l.embassyMobDeviceIdLabel, deviceId),
      if (cleanReason.isNotEmpty) (l.embassyAppSignReason, cleanReason),
    ],
  );
  if (sig == null ||
      !context.mounted ||
      generation != scope.session.chatGeneration) {
    return null;
  }

  final done = await api.decideApproval(
    report.id,
    decision,
    rerun: rerun,
    reason: cleanReason,
    signature: sig,
    deadline: ch.deadline,
    deviceId: deviceId,
  );
  if (!done.ok) {
    onError(done.error!);
    return null;
  }
  return done.data;
}
