// One agreement (F-UI-09, F-UI-11, F-UI-18): the terms with their hash checked
// on this device, chain state and transactions, what this node cannot do yet
// (feasibility), live SSE updates, and the Officer's signed decisions.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_fed_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_fed.dart';
import '../../../service/node/node_event_stream.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_dialogs.dart';
import '../../widget/node/node_agreement_widgets.dart';
import '../../widget/node/node_feedback.dart';
import '../../widget/node/node_names.dart';
import '../../widget/node/node_role_labels.dart';
import '../../widget/node/node_run_widgets.dart';
import '../../widget/node/node_scope.dart';

class NodeAgreementDetailScreen extends StatefulWidget {
  final VoidCallback? onClose;
  const NodeAgreementDetailScreen({super.key, required this.id, this.onClose});
  final String id;

  @override
  State<NodeAgreementDetailScreen> createState() =>
      _NodeAgreementDetailScreenState();
}

class _NodeAgreementDetailScreenState extends State<NodeAgreementDetailScreen> {
  final _reason = TextEditingController();
  NodeAgreement? _a;
  NodeError? _error;
  String _busy = '';
  NodeLiveRefresher? _live;

  bool _matchesAgreementEvent(NodeEvent e) {
    final relevant = e.type.startsWith('agreement') ||
        e.type == 'report.anchored' ||
        e.type == 'delivery.acked' ||
        e.type == 'inbound.verified';
    if (!relevant) return false;
    final ref = e.refs['agreement_id'] ?? e.refs['agreement'] ?? '';
    return ref.isEmpty || sameHex(ref, widget.id);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_live == null) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: _matchesAgreementEvent,
        debounce: Duration.zero,
        onRefresh: _load,
      );
      _load();
    }
  }

  @override
  void dispose() {
    _live?.cancel();
    _reason.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final r = await NodeScope.of(context).session.api.agreement(widget.id);
    if (!mounted) return;
    final previous = _error;
    setState(() {
      if (r.ok) _a = r.data;
      _error = r.error;
    });
    if (_a != null) {
      showEmbassyRefreshError(context, r.error, previous: previous);
    }
  }

  Future<void> _decide(String decision) async {
    final a = _a;
    if (a == null) return;
    NodeError? error;
    setState(() => _busy = decision);
    final reason = _reason.text.trim();
    final updated = await runNodeDecision(
      context,
      agreement: a,
      decision: decision,
      reason: reason,
      change: decision == 'change_request' && reason.isNotEmpty
          ? {'note': reason}
          : null,
      onError: (e) => error = e,
    );
    if (!mounted) return;
    setState(() {
      _busy = '';
      if (updated != null) _a = updated;
    });
    if (error case final e?) showEmbassyError(context, e);
    if (updated != null) {
      AppSnackBar.success(context, context.l10n.embassyAgrDecisionSent);
    }
  }

  List<Widget> _actions(BuildContext context, NodeAgreement a) {
    final officer =
        NodeScope.of(context).session.roles.contains(NodeRole.officer);
    if (!officer) return const [];
    final l = context.l10n;
    if (a.isProvider && a.chainProposed && a.hasTermsMismatch) {
      return [
        ModuleSection(
          label: l.embassyAgrDecide,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              InlineNote(l.embassyReviewHashMismatchLock, tone: NoteTone.error),
              const Gap(AppSpacing.x12),
              Wrap(
                spacing: AppSpacing.x12,
                runSpacing: AppSpacing.x8,
                children: [
                  PrimaryButton(
                    label: nodeDecisionLabel(context, 'accept'),
                    onPressed: null,
                  ),
                  SecondaryButton(
                    label: nodeDecisionLabel(context, 'reject'),
                    onPressed: null,
                  ),
                  SecondaryButton(
                    label: nodeDecisionLabel(context, 'change_request'),
                    onPressed: null,
                  ),
                ],
              ),
            ],
          ),
        ),
      ];
    }
    final decisions = [
      if (a.canAccept) 'accept',
      if (a.canReject) 'reject',
      if (a.canChangeRequest) 'change_request',
      if (a.canWithdraw) 'withdraw',
      if (a.canRequestCancel) 'request_cancellation',
    ];
    if (decisions.isEmpty) return const [];
    return [
      ModuleSection(
        label: l.embassyAgrDecide,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            AppTextField(
              controller: _reason,
              label: a.canChangeRequest
                  ? l.embassyAgrChangeNote
                  : l.embassyAgrReason,
              maxLines: 3,
              minLines: 1,
            ),
            const Gap(AppSpacing.x12),
            Wrap(
              spacing: AppSpacing.x12,
              runSpacing: AppSpacing.x8,
              children: [
                for (final d in decisions)
                  if (d == 'accept')
                    PrimaryButton(
                      label: nodeDecisionLabel(context, d),
                      isLoading: _busy == d,
                      onPressed: _busy.isEmpty ? () => _decide(d) : null,
                    )
                  else
                    SecondaryButton(
                      label: nodeDecisionLabel(context, d),
                      isLoading: _busy == d,
                      onPressed: _busy.isEmpty ? () => _decide(d) : null,
                    ),
                if (a.isProvider && a.chainProposed && !a.suspended)
                  TextLinkButton(
                    label: l.embassyAgrReviewDecide,
                    onPressed: _busy.isEmpty
                        ? () async {
                            final updated = await showNodeReviewIncomingDialog(
                              context,
                              agreement: a,
                            );
                            if (!mounted || updated == null) return;
                            setState(() => _a = updated);
                            AppSnackBar.success(
                              this.context,
                              l.embassyAgrDecisionSent,
                            );
                          }
                        : null,
                  ),
              ],
            ),
          ],
        ),
      ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final a = _a;
    if (a == null) {
      return ModulePage(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ModulePageHeader(
              eyebrow: l.embassyNodeAppTitle,
              title: l.embassyNodeNavAgreements,
              backLabel: l.embassyNodeNavAgreements,
              onBack: widget.onClose ??
                  () => context.backToNodeList(
                        '/agreements',
                        const ['status', 'partner'],
                      ),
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
    final change = a.changeRequest;
    final changeNote = change == null
        ? ''
        : '${(change['change'] is Map ? (change['change'] as Map)['note'] : null) ?? change['reason'] ?? ''}';
    final names = NodeNames.of(context);
    final template =
        names.template(templateHash: a.templateHash, agreementId: a.id);
    final validity = [
      nodeDate(context, a.validFrom),
      nodeDate(context, nodeValidUntilDay(a.validUntil)),
    ].join(' – ');
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ModulePageHeader(
            backLabel: l.embassyNodeNavAgreements,
            onBack: widget.onClose ??
                () => context
                    .backToNodeList('/agreements', const ['status', 'partner']),
            eyebrow: l.embassyNodeNavAgreements,
            title: names.peer(
              a.counterparty,
              fallbackName: a.counterpartyName,
            ),
            subtitle: [
              a.isProvider
                  ? l.embassyAgrRoleProvider
                  : l.embassyAgrRoleRequester,
              if (template.isNotEmpty) template,
            ].join(' · '),
            actions: [if (a.suspended) NodeAgreementStatusPill(a)],
          ),
          InlineNote(
            a.termsVerified
                ? l.embassyAgrTermsVerified
                : l.embassyAgrTermsNotVerified,
            tone: a.termsVerified ? NoteTone.ok : NoteTone.error,
          ),
          if (a.termsMismatch.isNotEmpty)
            InlineNote(
              l.embassyAgrMismatch(a.termsMismatch),
              tone: NoteTone.error,
            ),
          if (changeNote.isNotEmpty)
            InlineNote(
              l.embassyAgrChangeRequested(changeNote),
              tone: NoteTone.warn,
            ),
          if (a.cancelRequestedBy.isNotEmpty)
            InlineNote(
              l.embassyAgrCancelPending(
                a.cancelRequestedBy.map(shortAddress).join(', '),
                nodeDate(context, a.cancelWindowEndsAt),
              ),
              tone: NoteTone.warn,
            ),
          ModuleSection(
            label: l.embassyAgrDetailTitle,
            child: KeyValueList(
              adaptive: true,
              rows: [
                (l.embassyAgrCounterparty, SelectableText(a.counterparty)),
                (l.embassyAgrTemplate, SelectableText(a.templateHash)),
                (l.embassyAgrTermsHash, SelectableText(a.termsHash)),
                (l.embassyAgrValidity, Text(validity)),
                (
                  l.embassyAgrRunsLabel,
                  Text(l.embassyAgrRuns(a.runsConfirmed, a.maxRuns)),
                ),
                if (a.schedule.isNotEmpty)
                  (l.embassyAgrSchedule, Text(a.schedule)),
                (
                  l.embassyAgrChain,
                  Text(
                    a.chainStatus.isEmpty
                        ? '—'
                        : nodeAgreementStatusLabel(context, a.chainStatus),
                  ),
                ),
                if (a.proposeTx.isNotEmpty)
                  (
                    l.embassyAgrTxProposed,
                    NodeAgreementTxLink(txHash: a.proposeTx),
                  ),
                if (a.decisionTx.isNotEmpty)
                  (
                    a.effectiveStatus == 'rejected'
                        ? l.embassyAgrTxDecision
                        : l.embassyAgrTxAccepted,
                    NodeAgreementTxLink(txHash: a.decisionTx),
                  ),
                if (a.cancelTx.isNotEmpty)
                  (
                    l.embassyAgrTxCancelled,
                    NodeAgreementTxLink(txHash: a.cancelTx),
                  ),
              ],
            ),
          ),
          ModuleSection(
            label: l.embassyAgrConditions,
            child: KeyValueList(
              adaptive: true,
              rows: nodeConditionRows(context, a.conditions),
            ),
          ),
          if (a.isProvider)
            ModuleSection(
              label: l.embassyAgrFeasibility,
              child: a.feasibility.isEmpty
                  ? InlineNote(l.embassyAgrFeasibilityOk, tone: NoteTone.ok)
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        for (final f in a.feasibility)
                          InlineNote(f, tone: NoteTone.warn),
                      ],
                    ),
            ),
          ..._actions(context, a),
          if (a.isProvider &&
              a.chainActive &&
              !a.suspended &&
              NodeScope.of(context).session.roles.contains(NodeRole.operator))
            ModuleSection(
              label: l.embassyBindTitleSection,
              child: NodeBindPanel(agreement: a),
            ),
        ],
      ),
    );
  }
}
