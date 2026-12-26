// One job this node sent to a peer's tool: where it stands, who decided, what
// came back, and cancelling while the peer has not taken it. Follows the live
// `job.status` events. Served at `/jobs/remote/:id`.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/embassy_logic.dart';
import '../../../model/embassy_models.dart';
import '../../../model/node/node_links_jobs_models.dart';
import '../../../model/node/node_models.dart';
import '../../../service/node/node_api_links_jobs.dart';
import '../../../service/node/node_event_stream.dart';
import '../../widget/embassy/embassy_shared.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_widgets.dart';
import '../../widget/node/node_design.dart';
import '../../widget/node/node_expandable_section.dart';
import '../../widget/node/node_feedback.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_run_widgets.dart';
import '../../widget/node/node_schedule.dart';
import '../../widget/node/node_scope.dart';

class NodeRemoteJobScreen extends StatefulWidget {
  const NodeRemoteJobScreen({super.key, required this.id});
  final int id;

  @override
  State<NodeRemoteJobScreen> createState() => _NodeRemoteJobScreenState();
}

class _NodeRemoteJobScreenState extends State<NodeRemoteJobScreen> {
  EmbassyJob? _job;
  NodeError? _error;
  bool _cancelling = false;

  /// The cancel was sent but is not final on chain yet.
  bool _cancelPending = false;
  int _request = 0;
  NodeLiveRefresher? _live;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_live != null) return;
    _live = NodeLiveRefresher(
      stream: NodeScope.of(context).events,
      matches: isJobEvent,
      onRefresh: _load,
    );
    _load();
  }

  @override
  void dispose() {
    _live?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    final request = ++_request;
    final res = await NodeScope.of(context).session.api.job(widget.id);
    if (!mounted || request != _request) return;
    final previous = _error;
    setState(() {
      _error = res.error;
      if (res.ok) _job = res.data;
      if (_job?.isTerminal ?? false) _cancelPending = false;
    });
    if (_job != null) {
      showEmbassyRefreshError(context, res.error, previous: previous);
    }
  }

  Future<void> _cancel(EmbassyJob job) async {
    final l = context.l10n;
    final ok = await ConfirmDialog.show(
      context,
      title: l.embassyCancelJob,
      message: '${job.tool} · ${peerLabel(job.peerName, job.peer)}',
      confirmLabel: l.embassyCancelJob,
      cancelLabel: l.commonCancel,
      isDestructive: true,
    );
    if (!mounted || !ok) return;
    setState(() => _cancelling = true);
    final res = await NodeScope.of(context).session.api.cancelJob(job.id);
    if (!mounted) return;
    setState(() {
      _cancelling = false;
      _cancelPending = res.ok && res.data != 'cancelled';
    });
    if (!res.ok) return showEmbassyError(context, res.error!);
    if (!_cancelPending) AppSnackBar.success(context, l.embassyJobCancelled);
    await _load();
  }

  /// Who let the job run, or null when nobody has decided yet.
  String? _decision(EmbassyJob j) => switch (j.decidedBy.trim().toLowerCase()) {
        '' => null,
        'policy' || 'auto' || 'link' => embassyText(
            context,
            'Bağlantı kuralı (otomatik)',
            'Link rule (auto)',
          ),
        _ => j.decidedBy,
      };

  Widget _result(BuildContext context, EmbassyJob j) {
    final l = context.l10n;
    final result = j.result;
    final output = result?.output;
    final text = switch (j.state) {
      'completed' when result == null => l.embassyResultShredded,
      'completed' when result!.ok => l.embassyResultOk,
      'completed' => l.embassyResultFailed(result!.error),
      _ when j.isTerminal => l.embassyRemoteJobNoResult,
      _ => l.embassyRemoteJobWaiting,
    };
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(text, style: context.type.body),
        if (output != null) ...[
          const Gap(AppSpacing.x12),
          Container(
            padding: const EdgeInsets.all(AppSpacing.x12),
            color: context.colors.surface,
            child: SelectableText(
              prettyJson(output),
              style: context.type.monoSmall,
            ),
          ),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final j = _job;
    // Sent jobs are listed under History.
    void back() => context.selectNodeTab('/jobs', 'history');
    if (j == null) {
      return ModulePage(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ModulePageHeader(
              eyebrow: '',
              title: l.embassyRemoteJobTitle,
              backLabel: l.embassyNodeNavRuns,
              onBack: back,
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
    final isOperator = NodeScope.of(context).session.has(NodeRole.operator);
    final decision = _decision(j);
    final ended = j.terminalAt;
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            backLabel: l.embassyNodeNavRuns,
            onBack: back,
            eyebrow: '',
            title: j.tool.isEmpty ? l.embassyRemoteJobTitle : j.tool,
            subtitle: j.peer.isEmpty ? null : peerLabel(j.peerName, j.peer),
            actions: [
              NodeStatusLabel(
                label: jobStateLabel(context, j.state),
                color: embassyStateColor(context, j.state),
              ),
              if (isOperator && j.canCancel && !_cancelPending)
                DestructiveButton(
                  label: l.embassyCancelJob,
                  isLoading: _cancelling,
                  onPressed: _cancelling ? null : () => _cancel(j),
                ),
            ],
          ),
          if (_cancelPending)
            InlineNote(l.embassyPendingOnChain, tone: NoteTone.info),
          if (j.error.isNotEmpty) InlineNote(j.error, tone: NoteTone.error),
          ModuleSection(
            label: l.embassyRemoteJobProgress,
            child: KeyValueList(
              adaptive: true,
              rows: [
                (
                  embassyText(context, 'Gönderildi', 'Sent'),
                  Text(nodeDateTime(context, j.createdAt)),
                ),
                (
                  l.embassyAppDecisionByLabel,
                  decision == null
                      ? Text(
                          j.isWaitingApproval
                              ? embassyText(
                                  context,
                                  'Karşı tarafın onayı bekleniyor',
                                  'Awaiting peer approval',
                                )
                              : '—',
                        )
                      : SelectableText(decision),
                ),
                if (j.reasonCode > 0)
                  (
                    l.embassyLjSignReasonCode,
                    Text(reasonCodeLabel(context, j.reasonCode)),
                  ),
                if (ended != null)
                  (
                    embassyText(context, 'Bitti', 'Ended'),
                    Text(
                      [
                        nodeDateTime(context, ended),
                        if (j.createdAt case final sent?)
                          nodeDuration(context, ended.difference(sent)),
                      ].join(' · '),
                    ),
                  ),
              ],
            ),
          ),
          ModuleSection(label: l.embassyJobResults, child: _result(context, j)),
          NodeExpandableSection(
            label: l.embassyTechnicalDetails,
            initiallyOpen: false,
            child: KeyValueList(
              adaptive: true,
              rows: [
                (
                  l.embassyLjSignJob,
                  SelectableText(j.jobId.isEmpty ? '#${j.id}' : j.jobId),
                ),
                if (j.peer.isNotEmpty)
                  (
                    l.embassyLjSignPeer,
                    SelectableText(j.peer, style: context.type.monoSmall),
                  ),
                if (j.payloadSize > 0)
                  (
                    embassyText(context, 'Gönderilen veri', 'Payload'),
                    Text(
                      embassyText(
                        context,
                        '${j.payloadSize} bayt',
                        '${j.payloadSize} bytes',
                      ),
                    ),
                  ),
                if (j.shreddedAt != null)
                  (
                    embassyText(context, 'Veri silindi', 'Data deleted'),
                    Text(nodeDateTime(context, j.shreddedAt)),
                  ),
                if (j.createTxHash.isNotEmpty)
                  (l.embassyAgrTx, NodeAgreementTxLink(txHash: j.createTxHash)),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
