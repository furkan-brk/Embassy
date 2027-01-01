// Report review & Officer decision (F-UI-13, F-DLV-02/03, NFR-U1, SDD Fig 22):
// - Officer-only paginated raw report content
// - Template coverage diff (JSON Schema / CSV columns)
// - Schema validation, egress policy & local reportHash verification badges
// - Digest-only tool trace and content/trace/prompt hashes
// - Approve / Reject / Reject & rerun in <= 3 actions via EIP-712 signing.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_approval_models.dart';
import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_run_models.dart';
import '../../../../service/node/node_api_approvals.dart';
import '../../../../service/node/node_api_fed.dart';
import '../../../../service/node/node_event_stream.dart';
import '../../../widget/node/agreements/node_agreement_widgets.dart';
import '../../../widget/node/common/embassy_error_note.dart';
import '../../../widget/node/common/node_expandable_section.dart';
import '../../../widget/node/common/node_feedback.dart';
import '../../../widget/node/common/node_names.dart';
import '../../../widget/node/delivery/node_approval_widgets.dart';
import '../../../widget/node/delivery/node_delivery_path.dart';
import '../../../widget/node/delivery/node_report_excel.dart';
import '../../../widget/node/jobs/node_run_widgets.dart';
import '../../../widget/node/shell/node_role_labels.dart';
import '../../../widget/node/shell/node_scope.dart';

class NodeApprovalDetailScreen extends StatefulWidget {
  const NodeApprovalDetailScreen({
    super.key,
    required this.id,
    this.contentPageSize = 40,
  });

  final String id;
  final int contentPageSize;

  @override
  State<NodeApprovalDetailScreen> createState() =>
      _NodeApprovalDetailScreenState();
}

class _NodeApprovalDetailScreenState extends State<NodeApprovalDetailScreen> {
  final _decisionKey = GlobalKey();
  NodeRun? _report;
  NodeTemplate? _template;
  NodeError? _error;
  String _busy = '';
  NodeRun? _rerunReport;
  NodeLiveRefresher? _live;

  bool _isOfficer(BuildContext context) =>
      NodeScope.of(context).session.roles.contains(NodeRole.officer);

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_live == null && _isOfficer(context)) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: (e) {
          if (!isApprovalEvent(e)) return false;
          final ref = e.refs['report_uid'] ?? e.refs['report_id'] ?? '';
          return ref.isEmpty || ref == widget.id;
        },
        debounce: Duration.zero,
        onRefresh: _load,
      );
      _load();
    }
  }

  @override
  void dispose() {
    _live?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    final api = NodeScope.of(context).session.api;
    final res = await api.approval(widget.id);
    if (!mounted) return;
    if (!res.ok) {
      final previous = _error;
      setState(() => _error = res.error);
      if (_report != null) {
        showEmbassyRefreshError(context, res.error, previous: previous);
      }
      return;
    }
    final report = res.data!;
    setState(() {
      _report = report;
      _error = null;
    });
    if (report.templateHash.isNotEmpty) {
      await _loadMatchingTemplate(report.templateHash);
    }
  }

  Future<void> _loadMatchingTemplate(String templateHash) async {
    final res = await NodeScope.of(context).session.api.templates();
    if (!mounted || !res.ok) return;
    NodeTemplate? matched;
    for (final t in res.data ?? const <NodeTemplate>[]) {
      if (sameHex(t.templateHash, templateHash)) {
        matched = t;
        break;
      }
    }
    if (matched != null) {
      setState(() => _template = matched);
    }
  }

  Future<void> _decide(
    String decision, {
    bool rerun = false,
    String reason = '',
  }) async {
    final r = _report;
    if (r == null) return;
    final busyKey = rerun ? 'reject_rerun' : decision;
    NodeError? error;
    setState(() {
      _busy = busyKey;
      _rerunReport = null;
    });
    final done = await runNodeApprovalDecision(
      context,
      report: r,
      decision: decision,
      rerun: rerun,
      reason: reason,
      onError: (e) => error = e,
    );
    if (!mounted) return;
    setState(() {
      _busy = '';
      if (done != null) {
        if (done.report != null) {
          _report = _mergeUpdatedState(r, done.report!);
        }
        _rerunReport = done.rerun;
      }
    });
    if (error case final e?) showEmbassyError(context, e);
    if (done == null) return;
    final l = context.l10n;
    switch (done.decision.isNotEmpty ? done.decision : busyKey) {
      case 'approve':
        AppSnackBar.success(context, l.embassyAppApprovedNotice);
      case 'reject':
        AppSnackBar.warning(context, l.embassyAppRejectedNotice);
      case 'reject_rerun':
        AppSnackBar.success(context, l.embassyAppRerunNotice);
    }
  }

  /// Preserves Officer detail fields (content, trace, hashes) while updating
  /// lifecycle state from the decision summary response.
  NodeRun _mergeUpdatedState(NodeRun current, NodeRun updated) => NodeRun(
        id: current.id,
        state: updated.state.isNotEmpty ? updated.state : current.state,
        assignmentId: current.assignmentId,
        agreementId: current.agreementId,
        status: updated.status.isNotEmpty ? updated.status : current.status,
        provider: current.provider,
        model: current.model,
        startedAt: current.startedAt,
        finishedAt: current.finishedAt,
        toolCallCount: current.toolCallCount,
        lastError: updated.lastError.isNotEmpty
            ? updated.lastError
            : current.lastError,
        failureReason: current.failureReason,
        dryRun: current.dryRun,
        rerunCount:
            updated.rerunCount > 0 ? updated.rerunCount : current.rerunCount,
        format: current.format,
        templateHash: current.templateHash,
        summary: current.summary,
        outputJson: current.outputJson,
        toolCalls: current.toolCalls,
        violations: current.violations,
        contentHash: current.contentHash,
        traceDigest: current.traceDigest,
        promptHash: current.promptHash,
        rerunOf: current.rerunOf,
        rerunNote: current.rerunNote,
        approvedHash: updated.approvedHash.isNotEmpty
            ? updated.approvedHash
            : current.approvedHash,
        decisionBy: updated.decisionBy.isNotEmpty
            ? updated.decisionBy
            : current.decisionBy,
        anchorTx:
            updated.anchorTx.isNotEmpty ? updated.anchorTx : current.anchorTx,
        voidReason: current.voidReason,
        officeViewer: current.officeViewer,
      );

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    if (!_isOfficer(context)) {
      return ModulePage(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ModulePageHeader(
              eyebrow: '',
              title: l.embassyNodeNavApprovals,
            ),
            InlineNote(l.embassyAppOfficerOnly, tone: NoteTone.error),
          ],
        ),
      );
    }

    final r = _report;
    if (r == null) {
      return ModulePage(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ModulePageHeader(
              eyebrow: '',
              title: l.embassyAppBackToQueue,
              backLabel: l.embassyAppBackToQueue,
              onBack: () => context
                  .backToNodeList('/approvals', const ['page', 'status']),
            ),
            _error != null
                ? EmbassyErrorNote(_error!, onRetry: _load)
                : const ModuleStateView(
                    kind: ModuleStateKind.loading,
                    eyebrow: '',
                  ),
          ],
        ),
      );
    }

    final hashOk = verifyReportContentHash(r);
    final tampered = hashOk == false || r.state == 'tampered';
    final coverage = _template != null && r.rawContent.isNotEmpty
        ? computeTemplateCoverage(_template!, r.rawContent)
        : null;
    // Coverage only needs the Officer's eye when a field is missing or extra.
    final coverageClean = coverage != null &&
        !coverage.parseFailed &&
        coverage.missingRequiredCount == 0 &&
        coverage.extraCount == 0;
    final coverageSection = ModuleSection(
      label: l.embassyAppCoverageSection,
      child: NodeTemplateCoverageView(diff: coverage),
    );
    final model = [r.provider, r.model].where((s) => s.isNotEmpty).join(' · ');
    final onchainId = embassyReportId32(r.id);
    final name = nodeRunName(context, r);

    final content = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ModulePageHeader(
          backLabel: l.embassyAppBackToQueue,
          onBack: () =>
              context.backToNodeList('/approvals', const ['page', 'status']),
          eyebrow: '',
          title: name ?? shortAddress(r.id),
          subtitle: [
            if (name != null) shortAddress(r.id),
            if (r.assignmentId > 0) l.embassyRunAssignment(r.assignmentId),
          ].join(' · '),
          actions: [
            FittedBox(
              fit: BoxFit.scaleDown,
              child: NodeRunStatePill(r),
            ),
          ],
        ),
        if (_rerunReport != null && _rerunReport!.id.isNotEmpty) ...[
          const Gap(AppSpacing.x12),
          Align(
            alignment: Alignment.centerLeft,
            child: TextLinkButton(
              label: l.embassyAppViewRerunCta,
              onPressed: () => context.pushNode(
                '/jobs/${Uri.encodeComponent(_rerunReport!.id)}',
              ),
            ),
          ),
        ],
        if (tampered)
          InlineNote(l.embassyAppTamperWarning, tone: NoteTone.error),
        if (r.failureReason.isNotEmpty)
          InlineNote(
            nodeFailureLabel(context, r.failureReason),
            tone: NoteTone.error,
          ),
        if (r.voidReason.isNotEmpty)
          InlineNote(r.voidReason, tone: NoteTone.warn),
        for (final v in r.violations)
          InlineNote(
            l.embassyRunViolation(v.kind, v.path),
            tone: NoteTone.warn,
          ),
        ModuleSection(
          label: l.embassyAppVerificationSection,
          child: NodeApprovalBadges(report: r),
        ),
        if (!coverageClean) coverageSection,
        NodeReportSection(
          label: l.embassyAppReportSection,
          actions: [
            if (NodeReportExcel.supports(effectiveReportFormat(r)))
              NodeReportExcel(reportId: r.id, viewer: r.officeViewer),
          ],
          child: NodeReportView(
            content: r.rawContent,
            format: effectiveReportFormat(r),
            pageSize: widget.contentPageSize,
          ),
        ),
        NodeExpandableSection(
          label: l.embassyTechnicalDetails,
          initiallyOpen: false,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              KeyValueList(
                adaptive: true,
                rows: [
                  if (r.contentHash.isNotEmpty)
                    (
                      l.embassyAppReportHashLabel,
                      SelectableText(
                        r.contentHash,
                        style: context.type.monoSmall,
                      ),
                    ),
                  (
                    l.embassyAppOnchainReportId,
                    SelectableText(onchainId, style: context.type.monoSmall),
                  ),
                  if (r.agreementId.isNotEmpty)
                    (
                      l.embassyAgrSignAgreement,
                      SelectableText(
                        r.agreementId,
                        style: context.type.monoSmall,
                      ),
                    ),
                  (
                    l.embassyAppFormatLabel,
                    Text(effectiveReportFormat(r).toUpperCase()),
                  ),
                  if (r.templateHash.isNotEmpty)
                    (
                      l.embassyAppTemplateHashLabel,
                      SelectableText(
                        r.templateHash,
                        style: context.type.monoSmall,
                      ),
                    ),
                  if (r.traceDigest.isNotEmpty)
                    (
                      l.embassyRunTraceDigest,
                      SelectableText(
                        r.traceDigest,
                        style: context.type.monoSmall,
                      ),
                    ),
                  if (r.promptHash.isNotEmpty)
                    (
                      l.embassyRunPromptHash,
                      SelectableText(
                        r.promptHash,
                        style: context.type.monoSmall,
                      ),
                    ),
                  if (model.isNotEmpty) (l.embassyRunModel, Text(model)),
                  (l.embassyRunStarted, Text(nodeDate(context, r.startedAt))),
                  (l.embassyRunFinished, Text(nodeDate(context, r.finishedAt))),
                  if (r.rerunOf.isNotEmpty)
                    (l.embassyRunRerunOf, SelectableText(r.rerunOf)),
                  if (r.rerunCount > 0)
                    (l.embassyAppRerunCountLabel, Text('${r.rerunCount}')),
                  if (r.decisionBy.isNotEmpty)
                    (
                      l.embassyAppDecisionByLabel,
                      SelectableText(
                        r.decisionBy,
                        style: context.type.monoSmall,
                      ),
                    ),
                  if (r.anchorTx.isNotEmpty)
                    (
                      l.embassyAgrTx,
                      NodeAgreementTxLink(txHash: r.anchorTx),
                    ),
                ],
              ),
              if (coverageClean) coverageSection,
              ModuleSection(
                label: l.embassyRunTrace,
                child: NodeRunTrace(calls: r.toolCalls),
              ),
              ModuleSection(
                label: l.embassyAppRawContent,
                child: NodePaginatedContentViewer(
                  rawContent: r.rawContent,
                  format: effectiveReportFormat(r),
                  pageSize: widget.contentPageSize,
                ),
              ),
            ],
          ),
        ),
      ],
    );
    if (!r.pendingApproval) return ModulePage(child: content);

    final decision = NodeDecisionPanel(
      key: _decisionKey,
      busy: _busy,
      enabled: !tampered,
      organisation: NodeNames.of(context).organisation(r.agreementId),
      onDecide: _decide,
    );
    return LayoutBuilder(
      builder: (context, box) {
        final width = box.maxWidth / MediaQuery.textScalerOf(context).scale(1);
        // The decision stays in view: beside the report when there is room,
        // pinned under it otherwise.
        if (!AppBreakpoints.isDesktop(width)) {
          return ModulePage(
            footer: DecoratedBox(
              decoration: BoxDecoration(
                border: Border(
                  top: BorderSide(color: context.colors.hairline),
                ),
              ),
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: AppSpacing.x12),
                child: decision,
              ),
            ),
            child: content,
          );
        }
        return ModulePage(
          scrollable: false,
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Expanded(child: SingleChildScrollView(child: content)),
              const Gap(AppSpacing.x40),
              SizedBox(
                width: AppSizing.assistantPanel,
                child: SingleChildScrollView(
                  primary: false,
                  child: ModuleSection(
                    label: l.embassyAppDecisionSection,
                    child: decision,
                  ),
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}
