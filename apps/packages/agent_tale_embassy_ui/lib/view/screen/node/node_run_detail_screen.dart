// One run (F-UI-12): outcome, why it failed, the value-free tool trace and
// the hashes an auditor matches against the anchored report.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_run_models.dart';
import '../../../service/node/node_api_runs.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_agreement_widgets.dart';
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
  StreamSubscription<NodeEvent>? _sub;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub == null) {
      _sub = NodeScope.of(context).events.events.listen((e) {
        if (isRunEvent(e) && (_run?.running ?? true)) _load();
      });
      _load();
    }
  }

  @override
  void dispose() {
    _sub?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    final r = await NodeScope.of(context).session.api.run(widget.id);
    if (!mounted) return;
    setState(() {
      if (r.ok) _run = r.data;
      _error = r.error;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final r = _run;
    if (r == null) {
      return ModulePage(
        child: _error != null
            ? EmbassyErrorNote(_error!)
            : const ModuleStateView(
                kind: ModuleStateKind.loading,
                eyebrow: '',
              ),
      );
    }
    final model = [r.provider, r.model].where((s) => s.isNotEmpty).join(' · ');
    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeNavRuns,
            title: shortAddress(r.id),
            subtitle: l.embassyRunAssignment(r.assignmentId),
            actions: [NodeRunStatePill(r)],
          ),
          if (_error != null) EmbassyErrorNote(_error!),
          if (r.failureReason.isNotEmpty)
            InlineNote(
              nodeFailureLabel(context, r.failureReason),
              tone: NoteTone.error,
            ),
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
                  (l.embassyAgrTx, SelectableText(r.anchorTx)),
              ],
            ),
          ),
          if (r.summary.isNotEmpty)
            ModuleSection(
              label: l.embassyRunSummary,
              child: SelectableText(r.summary),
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
