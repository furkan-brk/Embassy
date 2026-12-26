// One run (F-UI-12, F-UI-18): the report's path beside the report, why it
// failed and live SSE turn progress. The value-free tool trace and the hashes
// an auditor matches against the anchored report sit under technical details.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_run_models.dart';
import '../../../service/node/node_api_approvals.dart';
import '../../../service/node/node_api_runs.dart';
import '../../../service/node/node_event_stream.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_widgets.dart';
import '../../widget/node/node_approval_widgets.dart';
import '../../widget/node/node_delivery_path.dart';
import '../../widget/node/node_expandable_section.dart';
import '../../widget/node/node_feedback.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_report_path.dart';
import '../../widget/node/node_report_table.dart';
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

  /// The dry run with its report text. Only Officers may read report content.
  NodeRun? _dryReport;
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
    final session = NodeScope.of(context).session;
    final r = await session.api.run(widget.id);
    NodeRun? dry;
    if ((r.data?.dryRun ?? false) &&
        !r.data!.running &&
        !r.data!.failed &&
        session.has(NodeRole.officer)) {
      dry = (await session.api.approval(widget.id)).data;
    }
    if (!mounted) return;
    final previous = _error;
    setState(() {
      if (r.ok) _run = r.data;
      _dryReport = dry;
      _error = r.error;
    });
    if (_run != null) {
      showEmbassyRefreshError(context, r.error, previous: previous);
    }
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
                  context.backToNodeList('/jobs', const ['assignment', 'tab']),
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
    final steps = reportPathSteps(
      context,
      r,
      last: _liveEvents.lastOrNull,
      approval: nodeGoToApproval(context, r),
    );
    final path = ModuleSection(
      label: embassyText(context, 'Raporun yolu', 'Report path'),
      child: DeliveryPath(steps: steps),
    );
    final content = r.summary.isEmpty ? _dryReport?.summary ?? '' : r.summary;
    final format = r.format.isEmpty ? _dryReport?.format ?? '' : r.format;
    final report = content.isEmpty
        ? null
        : ModuleSection(
            label: r.dryRun
                ? embassyText(context, 'Deneme raporu', 'Dry-run report')
                : embassyText(context, 'Rapor', 'Report'),
            child: ReportDocument.parse(content, format) == null
                ? SelectableText(content)
                : NodeReportView(
                    content: content,
                    format: format,
                    readableNames: true,
                  ),
          );
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            backLabel: l.embassyNodeNavRuns,
            onBack: () =>
                context.backToNodeList('/jobs', const ['assignment', 'tab']),
            eyebrow: l.embassyNodeNavRuns,
            title: name ?? shortAddress(r.id),
            actions: [NodeRunStatePill(r)],
          ),
          // On a run that did not fail this is a note, such as a repaired output.
          if (r.lastError.isNotEmpty)
            r.lastError.startsWith('repaired output')
                ? InlineNote(
                    embassyText(
                      context,
                      'Model ilk yanıtı bir kez düzeltti; rapor kurallara uygun.',
                      'The model corrected its first answer once; the report passes the rules.',
                    ),
                  )
                : InlineNote(
                    r.lastError,
                    tone: r.failed ? NoteTone.error : NoteTone.warn,
                  ),
          if (r.dryRun && !r.running && !r.failed && content.isEmpty)
            InlineNote(
              embassyText(
                context,
                'Rapor içeriğini yalnız Yetkili görebilir.',
                'Only an Officer can see the report content.',
              ),
            ),
          for (final v in r.violations)
            InlineNote(
              l.embassyRunViolation(v.kind, v.path),
              tone: NoteTone.warn,
            ),
          LayoutBuilder(
            builder: (context, box) {
              final narrow = AppBreakpoints.isMedium(
                box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
              );
              if (report == null) return path;
              if (narrow) {
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [path, report],
                );
              }
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(child: path),
                  const Gap(AppSpacing.x40),
                  Expanded(flex: 2, child: report),
                ],
              );
            },
          ),
          NodeRunLiveProgress(events: _liveEvents, running: r.running),
          NodeExpandableSection(
            label: l.embassyTechnicalDetails,
            initiallyOpen: false,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                KeyValueList(
                  adaptive: true,
                  rows: [
                    (
                      embassyText(context, 'Rapor kimliği', 'Report ID'),
                      SelectableText(r.id),
                    ),
                    (
                      embassyText(context, 'Görev', 'Assignment'),
                      Text(l.embassyRunAssignment(r.assignmentId)),
                    ),
                    if (r.agreementId.isNotEmpty)
                      (
                        l.embassyAgrSignAgreement,
                        SelectableText(r.agreementId)
                      ),
                    if (model.isNotEmpty) (l.embassyRunModel, Text(model)),
                    (
                      l.embassyRunStarted,
                      Text(nodeDateTime(context, r.startedAt)),
                    ),
                    (
                      l.embassyRunFinished,
                      Text(nodeDateTime(context, r.finishedAt)),
                    ),
                    if (r.rerunOf.isNotEmpty)
                      (l.embassyRunRerunOf, SelectableText(r.rerunOf)),
                    if (r.contentHash.isNotEmpty)
                      (l.embassyRunContentHash, SelectableText(r.contentHash)),
                    if (r.traceDigest.isNotEmpty)
                      (l.embassyRunTraceDigest, SelectableText(r.traceDigest)),
                    if (r.promptHash.isNotEmpty)
                      (l.embassyRunPromptHash, SelectableText(r.promptHash)),
                    // The path links the transaction, except when it ends
                    // before the chain step (tampered, void).
                    if (r.anchorTx.isNotEmpty &&
                        !steps.any((s) => s.tx.isNotEmpty))
                      (l.embassyAgrTx, NodeAgreementTxLink(txHash: r.anchorTx)),
                  ],
                ),
                const Gap(AppSpacing.x20),
                Text(
                  l.embassyRunTrace.toUpperCase(),
                  style: context.type.label,
                ),
                const Gap(AppSpacing.x8),
                NodeRunTrace(calls: r.toolCalls),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
