// Runs (F-UI-12, F-UI-18): every report run on this node, newest first,
// optionally for one assignment; refreshed by live `run.*` / `report.*` /
// `delivery.*` SSE events and resynced on reconnect.
import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_run_models.dart';
import '../../../service/node/node_api_runs.dart';
import '../../../service/node/node_event_stream.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_run_widgets.dart';
import '../../widget/node/node_scope.dart';

bool isRunEvent(NodeEvent e) =>
    e.type.startsWith('run') ||
    e.type.startsWith('report') ||
    e.type.startsWith('delivery');

/// True when [e] carries no specific run/report identifier or matches [id].
bool runEventMatchesId(NodeEvent e, String id) {
  final ref =
      e.refs['run_id'] ?? e.refs['report_uid'] ?? e.refs['report_id'] ?? '';
  return ref.isEmpty || ref == id;
}

class NodeRunsScreen extends StatefulWidget {
  const NodeRunsScreen({super.key, this.assignment = 0});
  final int assignment;

  @override
  State<NodeRunsScreen> createState() => _NodeRunsScreenState();
}

class _NodeRunsScreenState extends State<NodeRunsScreen> {
  List<NodeRun>? _runs;
  NodeError? _error;
  NodeLiveRefresher? _live;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_live == null) {
      _live = NodeLiveRefresher(
        stream: NodeScope.of(context).events,
        matches: isRunEvent,
        onRefresh: _load,
      );
      _load();
    }
  }

  @override
  void didUpdateWidget(NodeRunsScreen old) {
    super.didUpdateWidget(old);
    if (old.assignment != widget.assignment) _load();
  }

  @override
  void dispose() {
    _live?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    final r = await NodeScope.of(context)
        .session
        .api
        .runs(assignment: widget.assignment);
    if (!mounted) return;
    setState(() {
      _error = r.error;
      if (r.ok) {
        _runs = [...r.data!]..sort(
            (a, b) => (b.startedAt ?? DateTime(0))
                .compareTo(a.startedAt ?? DateTime(0)),
          );
      } else {
        _runs ??= const [];
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final runs = _runs;
    return ModulePage(
      slivers: [
        if (runs != null && runs.isNotEmpty)
          SliverList.builder(
            itemCount: runs.length,
            itemBuilder: (_, index) {
              final r = runs[index];
              return NodeRunRow(
                key: ValueKey(r.id),
                run: r,
                onTap: () => context.pushNode(
                  context.nodeListPath('/runs/${Uri.encodeComponent(r.id)}', {
                    if (widget.assignment > 0)
                      'assignment': '${widget.assignment}',
                  }),
                ),
              );
            },
          ),
      ],
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: l.embassyNodeNavRuns,
            subtitle: widget.assignment > 0
                ? l.embassyRunAssignment(widget.assignment)
                : null,
            actions: [
              if (widget.assignment > 0)
                TextLinkButton(
                  label: l.embassyAuditClearFilters,
                  onPressed: () => context.goNode('/runs'),
                ),
            ],
          ),
          if (_error != null) EmbassyErrorNote(_error!, onRetry: _load),
          if (runs == null)
            const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
          else if (runs.isEmpty && _error == null)
            ModuleStateView(
              kind: ModuleStateKind.empty,
              eyebrow: l.embassyNodeNavRuns,
              message: widget.assignment > 0
                  ? l.embassyNodeFilteredEmpty
                  : l.embassyRunEmpty,
            ),
        ],
      ),
    );
  }
}
