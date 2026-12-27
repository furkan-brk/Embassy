// One agreement (F-UI-09, F-UI-11, F-UI-18) as a readable document: parties,
// what the report contains, term and conditions with their hash checked on
// this device, what this node cannot do yet (feasibility), live SSE updates,
// and the Officer's signed decisions. Hashes and transactions are folded away.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_fed_models.dart';
import '../../../../model/node/node_models.dart';
import '../../../../service/node/node_api_fed.dart';
import '../../../../service/node/node_event_stream.dart';
import '../../../widget/node/agreements/node_agreement_dialogs.dart';
import '../../../widget/node/agreements/node_agreement_report.dart';
import '../../../widget/node/agreements/node_agreement_widgets.dart';
import '../../../widget/node/common/embassy_error_note.dart';
import '../../../widget/node/common/node_feedback.dart';
import '../../../widget/node/common/node_names.dart';
import '../../../widget/node/jobs/node_run_widgets.dart';
import '../../../widget/node/shell/node_role_labels.dart';
import '../../../widget/node/shell/node_scope.dart';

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

  /// Kept apart from [_a]: decision answers come without the template.
  NodeTemplate? _template;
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
      if (r.ok) {
        _a = r.data;
        _template = r.data?.template ?? _template;
      }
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
              eyebrow: '',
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
    final template = _template ?? nodeResolveTemplate(a, names.templates);
    final officer =
        NodeScope.of(context).session.roles.contains(NodeRole.officer);
    String party(String wallet, String name, {required bool self}) {
      if (!self) return names.peer(wallet, fallbackName: name);
      final own = names.selfName.isNotEmpty ? names.selfName : name;
      return l.embassyAgrYouSuffix(own.isEmpty ? shortAddress(wallet) : own);
    }

    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ModulePageHeader(
            backLabel: l.embassyNodeNavAgreements,
            onBack: widget.onClose ??
                () => context
                    .backToNodeList('/agreements', const ['status', 'partner']),
            eyebrow: '',
            title: nodeAgreementReportName(a, template),
            subtitle: [
              names.peer(a.counterparty, fallbackName: a.counterpartyName),
              a.isProvider
                  ? l.embassyAgrRoleProvider
                  : l.embassyAgrRoleRequester,
            ].join(' · '),
            actions: [
              NodeAgreementStatusPill(
                a,
                needsDecision: nodeAgreementNeedsDecision(
                  a,
                  isOfficer: officer,
                ),
              ),
            ],
          ),
          if (a.suspended)
            InlineNote(l.embassyAgrSuspendedNote, tone: NoteTone.error),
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
            label: l.embassyAgrParties,
            child: KeyValueList(
              adaptive: true,
              rows: [
                (
                  l.embassyAgrPartyRequester,
                  Text(
                    party(
                      a.requester,
                      a.isProvider && a.requesterName.isEmpty
                          ? a.counterpartyName
                          : a.requesterName,
                      self: a.isRequester,
                    ),
                  ),
                ),
                (
                  l.embassyAgrPartyProvider,
                  Text(
                    party(
                      a.provider,
                      a.isRequester && a.providerName.isEmpty
                          ? a.counterpartyName
                          : a.providerName,
                      self: a.isProvider,
                    ),
                  ),
                ),
              ],
            ),
          ),
          NodeAgreementReportSection(agreement: a, template: template),
          ModuleSection(
            label: l.embassyAgrTermAndUsage,
            child: KeyValueList(
              adaptive: true,
              rows: [
                (
                  l.embassyAgrStarts,
                  Text(
                    a.validFrom == null
                        ? '—'
                        : MaterialLocalizations.of(context)
                            .formatShortDate(a.validFrom!.toLocal()),
                  ),
                ),
                (l.embassyAgrColEnds, Text(nodeAgreementEndDate(context, a))),
                (
                  l.embassyAgrColUsage,
                  Text(l.embassyAgrRuns(a.runsConfirmed, a.maxRuns)),
                ),
                if (a.schedule.isNotEmpty)
                  (l.embassyAgrSchedule, Text(a.schedule)),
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
          NodeAgreementTechnicalSection(agreement: a, template: template),
        ],
      ),
    );
  }
}
