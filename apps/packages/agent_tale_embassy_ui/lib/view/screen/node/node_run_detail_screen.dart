// One run (F-UI-12, F-UI-18): outcome, why it failed, live SSE turn progress,
// the value-free tool trace and the hashes an auditor matches against the
// anchored report.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_run_models.dart';
import '../../../service/node/node_api_runs.dart';
import '../../../service/node/node_event_stream.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_widgets.dart';
import '../../widget/node/node_approval_widgets.dart';
import '../../widget/node/node_report_table.dart';
import '../../widget/node/node_delivery_path.dart';
import '../../widget/node/node_report_path.dart';
import '../../widget/node/node_role_labels.dart';
import '../../widget/node/node_run_widgets.dart';
import '../../widget/node/node_scope.dart';
import 'node_runs_screen.dart';

class NodeRunDetailScreen extends StatefulWidget {
  const NodeRunDetailScreen({super.key, required this.id});
  final String id;

  @override
  State<NodeRunDetailScreen> createState() => _NodeRunDetailScreenState();
}

class _NodeRunDetailScreenState extends State<NodeRunDetailScreen> {
  NodeRun? _run;
  NodeError? _error;
  final List<NodeEvent> _liveEvents = [];
  NodeLiveRefresher? _live;

  /// Covers a broken live stream while the run is going.
  Timer? _poll;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_live == null) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: (e) => isRunEvent(e) && runEventMatchesId(e, widget.id),
        debounce: Duration.zero,
        onEvent: (e) {
          if (e.id.isNotEmpty && _liveEvents.any((x) => x.id == e.id)) return;
          if (!mounted) return;
          setState(() {
            _liveEvents.add(e);
            if (_liveEvents.length > 25) _liveEvents.removeAt(0);
          });
        },
        onRefresh: _load,
      );
      _load();
    }
  }

  @override
  void dispose() {
    _live?.cancel();
    _poll?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    final r = await NodeScope.of(context).session.api.run(widget.id);
    if (!mounted) return;
    setState(() {
      if (r.ok) _run = r.data;
      _error = r.error;
    });
    _poll?.cancel();
    if (_run?.running ?? false) {
      _poll = Timer(const Duration(seconds: 5), _load);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final r = _run;
    if (r == null) {
      return ModulePage(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ModulePageHeader(
              eyebrow: l.embassyNodeAppTitle,
              title: l.embassyNodeNavRuns,
              backLabel: l.embassyNodeNavRuns,
              onBack: () =>
                  context.backToNodeList('/jobs', const ['assignment']),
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
    final name = nodeRunName(context, r);
    final model = [r.provider, r.model].where((s) => s.isNotEmpty).join(' · ');
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            backLabel: l.embassyNodeNavRuns,
            onBack: () => context.backToNodeList('/jobs', const ['assignment']),
            eyebrow: l.embassyNodeNavRuns,
            title: name ?? shortAddress(r.id),
            subtitle: [
              if (name != null) shortAddress(r.id),
              l.embassyRunAssignment(r.assignmentId),
            ].join(' · '),
            actions: [NodeRunStatePill(r)],
          ),
          if (_error != null) EmbassyErrorNote(_error!),
          const Gap(AppSpacing.x20),
          DeliveryPath(
            steps: reportPathSteps(
              context,
              r,
              last: _liveEvents.lastOrNull,
              approval: nodeGoToApproval(context, r),
            ),
          ),
          NodeRunLiveProgress(events: _liveEvents, running: r.running),
          if (r.lastError.isNotEmpty)
            InlineNote(r.lastError, tone: NoteTone.error),
          for (final v in r.violations)
            InlineNote(
              l.embassyRunViolation(v.kind, v.path),
              tone: NoteTone.warn,
            ),
          ModuleSection(
            label: l.embassyRunDetails,
            child: KeyValueList(
              adaptive: true,
              rows: [
                if (r.agreementId.isNotEmpty)
                  (l.embassyAgrSignAgreement, SelectableText(r.agreementId)),
                if (model.isNotEmpty) (l.embassyRunModel, Text(model)),
                (l.embassyRunStarted, Text(nodeDate(context, r.startedAt))),
                (l.embassyRunFinished, Text(nodeDate(context, r.finishedAt))),
                if (r.rerunOf.isNotEmpty)
                  (l.embassyRunRerunOf, SelectableText(r.rerunOf)),
                if (r.contentHash.isNotEmpty)
                  (l.embassyRunContentHash, SelectableText(r.contentHash)),
                if (r.traceDigest.isNotEmpty)
                  (l.embassyRunTraceDigest, SelectableText(r.traceDigest)),
                if (r.promptHash.isNotEmpty)
                  (l.embassyRunPromptHash, SelectableText(r.promptHash)),
                if (r.anchorTx.isNotEmpty)
                  (l.embassyAgrTx, NodeAgreementTxLink(txHash: r.anchorTx)),
              ],
            ),
          ),
          if (r.summary.isNotEmpty)
            ModuleSection(
              label: l.embassyRunSummary,
              child: ReportDocument.parse(r.summary, r.format) == null
                  ? SelectableText(r.summary)
                  : NodeReportView(content: r.summary, format: r.format),
            ),
          ModuleSection(
            label: l.embassyRunTrace,
            child: NodeRunTrace(calls: r.toolCalls),
          ),
        ],
      ),
    );
  }
}
