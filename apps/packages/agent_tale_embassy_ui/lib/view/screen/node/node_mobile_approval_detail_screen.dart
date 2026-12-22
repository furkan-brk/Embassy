// Compact, privacy-first mobile approval review & EIP-712 signing screen
// (EPIC 9, F-MOB-01 / F-MOB-03, SDD Fig 24, SCN-10):
// - Displays ONLY compact summary metadata (agreement, template/format,
//   validation/egress/hash badges, reportHash). Raw report content is NEVER
//   requested (`?view=summary`) or rendered on mobile.
// - Officer signs `ReportApproval` / `ReportDecision` in <= 3 actions via the
//   shared EIP-712 builder + SignSummarySheet + WalletConnect v2 (`NodeWallet`),
//   forwarding `device_id` alongside the signature.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_run_models.dart';
import '../../../service/node/mobile_walletconnect_wallet.dart';
import '../../../service/node/node_api_approvals.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_widgets.dart';
import '../../widget/node/node_approval_widgets.dart';
import '../../widget/node/node_design.dart';
import '../../widget/node/node_devices_widgets.dart';
import '../../widget/node/node_role_labels.dart';
import '../../widget/node/node_run_widgets.dart';
import '../../widget/node/node_scope.dart';

class NodeMobileApprovalDetailScreen extends StatefulWidget {
  const NodeMobileApprovalDetailScreen({
    super.key,
    required this.id,
    this.onDecisionCompleted,
  });

  final String id;

  /// Notifies the mobile shell after a signed approval/rejection completes so
  /// the approval queue refreshes immediately.
  final VoidCallback? onDecisionCompleted;

  @override
  State<NodeMobileApprovalDetailScreen> createState() =>
      _NodeMobileApprovalDetailScreenState();
}

class _NodeMobileApprovalDetailScreenState
    extends State<NodeMobileApprovalDetailScreen> {
  final _reason = TextEditingController();
  NodeRun? _report;
  NodeError? _error;
  bool _loading = false;
  bool _loaded = false;
  bool _rejectFormOpen = false;
  String _busy = '';
  String _reasonHint = '';
  String _completedDecision = '';

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (!_loaded) {
      _loaded = true;
      _load();
    }
  }

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    final res = await NodeScope.of(context)
        .session
        .api
        .approval(widget.id, summaryOnly: true);
    if (!mounted) return;
    setState(() {
      _loading = false;
      _error = res.error;
      if (res.ok) _report = res.data;
    });
  }

  Future<void> _decide(String decision) async {
    final report = _report;
    if (report == null) return;
    final reason = decision == 'approve' ? '' : _reason.text.trim();
    if (decision != 'approve' && reason.isEmpty) {
      setState(() => _reasonHint = context.l10n.embassyMobRejectReasonRequired);
      return;
    }

    setState(() {
      _busy = decision;
      _error = null;
      _reasonHint = '';
    });

    NodeError? err;
    final done = await runNodeApprovalDecision(
      context,
      report: report,
      decision: decision,
      reason: reason,
      onError: (e) => err = e,
    );
    if (!mounted) return;
    setState(() {
      _busy = '';
      if (err != null) {
        _error = err;
      }
      if (done != null) {
        _completedDecision =
            done.decision.isNotEmpty ? done.decision : decision;
        _rejectFormOpen = false;
        if (done.report != null) {
          _report = _mergeSummaryState(report, done.report!);
        }
      }
    });
    if (done != null) {
      widget.onDecisionCompleted?.call();
    }
  }

  /// Preserves compact summary metadata (never copying raw report bodies) while
  /// updating lifecycle state from the node's decision response.
  NodeRun _mergeSummaryState(NodeRun current, NodeRun updated) => NodeRun(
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
        violations: current.violations,
        contentHash: current.contentHash,
        traceDigest: current.traceDigest,
        promptHash: current.promptHash,
        approvedHash: updated.approvedHash.isNotEmpty
            ? updated.approvedHash
            : current.approvedHash,
        decisionBy: updated.decisionBy.isNotEmpty
            ? updated.decisionBy
            : current.decisionBy,
        anchorTx:
            updated.anchorTx.isNotEmpty ? updated.anchorTx : current.anchorTx,
        voidReason: current.voidReason,
      );

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final c = context.colors;
    final session = NodeScope.of(context).session;
    final wallet = session.wallet;
    final walletConfigured =
        wallet is! MobileSigningWallet || wallet.isConfigured;
    final connectedAddr =
        wallet is MobileSigningWallet ? wallet.connectedAddress : null;
    final deviceId = (session.deviceId ?? '').trim().isNotEmpty
        ? session.deviceId!.trim()
        : shortAddress(session.address ?? '');
    final report = _report;
    final tampered = report != null && report.state == 'tampered';
    final canSign = report != null &&
        report.pendingApproval &&
        _completedDecision.isEmpty &&
        !tampered &&
        walletConfigured &&
        _busy.isEmpty;

    final templateLabel = report == null
        ? ''
        : [
            if (report.format.isNotEmpty) report.format.toUpperCase(),
            if (report.templateHash.isNotEmpty)
              shortAddress(report.templateHash),
          ].join(' · ');

    return ModulePage(
      maxWidth: 640,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyMobEyebrow,
            title: l.embassyMobReviewTitle,
            subtitle: shortAddress(widget.id),
            actions: [
              SecondaryButton(
                label: l.embassyMobReviewBack,
                icon: LineIconGlyph.arrowL,
                size: AppButtonSize.compact,
                onPressed: () => context.goNode('/approvals'),
              ),
            ],
          ),
          if (_error != null)
            EmbassyErrorNote(_error!, onRetry: report == null ? _load : null),
          if (_loading && report == null)
            const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
          else if (report != null) ...[
            InlineNote(l.embassyMobReviewHashOnlyNote, tone: NoteTone.info),
            const Gap(AppSpacing.x12),
            if (_completedDecision == 'approve') ...[
              InlineNote(
                l.embassyMobDecisionSigned(deviceId),
                tone: NoteTone.ok,
              ),
              const Gap(AppSpacing.x12),
            ] else if (_completedDecision == 'reject') ...[
              InlineNote(
                l.embassyMobDecisionRejected(deviceId),
                tone: NoteTone.warn,
              ),
              const Gap(AppSpacing.x12),
            ],
            if (tampered) ...[
              InlineNote(l.embassyAppTamperWarning, tone: NoteTone.error),
              const Gap(AppSpacing.x12),
            ],
            if (report.failureReason.isNotEmpty) ...[
              InlineNote(
                nodeFailureLabel(context, report.failureReason),
                tone: NoteTone.error,
              ),
              const Gap(AppSpacing.x8),
            ],
            for (final v in report.violations) ...[
              InlineNote(
                l.embassyRunViolation(v.kind, v.path),
                tone: NoteTone.warn,
              ),
              const Gap(AppSpacing.x6),
            ],
            Wrap(
              spacing: AppSpacing.x12,
              runSpacing: AppSpacing.x8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                NodeRunStatePill(report),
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
                NodeStatusLabel(
                  label: report.contentHash.isNotEmpty
                      ? l.embassyMobHashReadyBadge
                      : l.embassyAppHashUnavailable,
                  color: report.contentHash.isNotEmpty ? c.success : c.textM,
                  icon: report.contentHash.isNotEmpty
                      ? LineIconGlyph.checkCircle
                      : LineIconGlyph.clock,
                ),
                NodeStatusLabel(
                  label: l.embassyMobPrivacyBadge,
                  color: c.primary,
                  icon: LineIconGlyph.lock,
                ),
              ],
            ),
            const Gap(AppSpacing.x16),
            if (report.agreementId.isNotEmpty)
              NodeMobileMetaRow(
                label: l.embassyNodeNavAgreements,
                value: report.agreementId,
                mono: true,
              ),
            if (templateLabel.isNotEmpty)
              NodeMobileMetaRow(
                label: l.embassyMobTemplateLabel,
                value: templateLabel,
                mono: true,
              ),
            NodeMobileMetaRow(
              label: l.embassyAppReportHashLabel,
              value: report.contentHash.isNotEmpty
                  ? report.contentHash
                  : l.embassyAppHashUnavailable,
              mono: true,
            ),
            NodeMobileMetaRow(
              label: l.embassyRunToolCalls(report.toolCallCount),
              value: nodeDate(context, report.finishedAt ?? report.startedAt),
            ),
            const Gap(AppSpacing.x12),
            if (!walletConfigured) ...[
              InlineNote(
                l.embassyMobWalletConnectNotConfigured,
                tone: NoteTone.warn,
              ),
              const Gap(AppSpacing.x12),
            ] else ...[
              NodeStatusLabel(
                label: connectedAddr != null && connectedAddr.isNotEmpty
                    ? l.embassyMobWalletConnectConnected(
                        shortAddress(connectedAddr),
                      )
                    : l.embassyMobWalletConnectReady,
                color: c.primary,
                icon: LineIconGlyph.wallet,
              ),
              const Gap(AppSpacing.x12),
            ],
            if (report.pendingApproval && _completedDecision.isEmpty) ...[
              if (_rejectFormOpen) ...[
                AppTextField(
                  controller: _reason,
                  label: l.embassyMobRejectReasonLabel,
                  hint: l.embassyMobRejectReasonHint,
                  maxLines: 3,
                  minLines: 1,
                  enabled: _busy.isEmpty && walletConfigured && !tampered,
                  onChanged: (_) {
                    if (_reasonHint.isNotEmpty) {
                      setState(() => _reasonHint = '');
                    }
                  },
                ),
                if (_reasonHint.isNotEmpty) ...[
                  const Gap(AppSpacing.x8),
                  InlineNote(_reasonHint, tone: NoteTone.warn),
                ],
                const Gap(AppSpacing.x12),
              ],
              Wrap(
                spacing: AppSpacing.x12,
                runSpacing: AppSpacing.x8,
                children: [
                  if (_rejectFormOpen)
                    TextLinkButton(
                      label: l.embassyCancelRejection,
                      onPressed: _busy.isNotEmpty
                          ? null
                          : () => setState(() {
                                _rejectFormOpen = false;
                                _reason.clear();
                                _reasonHint = '';
                                _error = null;
                              }),
                    )
                  else
                    PrimaryButton(
                      label: l.embassyMobApproveAndSign,
                      icon: LineIconGlyph.check,
                      isLoading: _busy == 'approve',
                      onPressed: canSign ? () => _decide('approve') : null,
                    ),
                  SecondaryButton(
                    label: l.embassyMobRejectAndSign,
                    icon: LineIconGlyph.close,
                    isLoading: _busy == 'reject',
                    onPressed: canSign
                        ? () {
                            if (!_rejectFormOpen) {
                              setState(() {
                                _rejectFormOpen = true;
                                _reasonHint = '';
                              });
                              return;
                            }
                            _decide('reject');
                          }
                        : null,
                  ),
                ],
              ),
            ] else if (_completedDecision.isEmpty) ...[
              InlineNote(
                l.embassyMobAlreadyDecided(report.state),
                tone: NoteTone.info,
              ),
            ],
          ],
        ],
      ),
    );
  }
}
