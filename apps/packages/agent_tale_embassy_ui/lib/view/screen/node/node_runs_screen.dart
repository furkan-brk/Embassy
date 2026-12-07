// Runs (F-UI-12): every report run on this node, newest first, optionally
// for one assignment; refreshed by live `run.*` / `report.*` events.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_run_models.dart';
import '../../../service/node/node_api_runs.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_run_widgets.dart';
import '../../widget/node/node_scope.dart';

bool isRunEvent(NodeEvent e) =>
    e.type.startsWith('run') || e.type.startsWith('report');

class NodeRunsScreen extends StatefulWidget {
  const NodeRunsScreen({super.key, this.assignment = 0});
  final int assignment;

  @override
  State<NodeRunsScreen> createState() => _NodeRunsScreenState();
}

class _NodeRunsScreenState extends State<NodeRunsScreen> {
  List<NodeRun>? _runs;
  NodeError? _error;
  StreamSubscription<NodeEvent>? _sub;
  Timer? _debounce;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub == null) {
      _sub = NodeScope.of(context).events.events.listen((e) {
        if (!isRunEvent(e)) return;
        _debounce?.cancel();
        _debounce = Timer(const Duration(seconds: 1), _load);
      });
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
    _sub?.cancel();
    _debounce?.cancel();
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
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: l.embassyNodeAppTitle,
            title: l.embassyNodeNavRuns,
            subtitle: widget.assignment > 0
                ? l.embassyRunAssignment(widget.assignment)
                : null,
          ),
          if (_error != null) EmbassyErrorNote(_error!),
          if (runs == null)
            const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
          else if (runs.isEmpty)
            ModuleStateView(
              kind: ModuleStateKind.empty,
              eyebrow: l.embassyNodeNavRuns,
              message: l.embassyRunEmpty,
            )
          else
            for (final r in runs)
              NodeRunRow(
                run: r,
                onTap: () => context.push('/runs/${Uri.encodeComponent(r.id)}'),
              ),
        ],
      ),
    );
  }
}
