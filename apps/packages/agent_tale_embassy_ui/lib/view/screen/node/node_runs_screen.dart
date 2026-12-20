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
import '../../widget/node/node_link_terms.dart';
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

  List<Map<String, dynamic>> _items = [];
  bool _executionEnabled = true;
  int _request = 0;
  bool _running = false;
  NodeBindResult? _verdict;
  Future<void> _trigger(Map<String, dynamic> a, bool dry) async {
    final label = dry
        ? embassyText(context, 'Deneme çalıştırması', 'Dry run')
        : embassyText(context, 'Şimdi çalıştır', 'Run now');
    final ok = await ConfirmDialog.show(
      context,
      title: label,
      message: '${a['agent_title']} · #${a['id']}',
      confirmLabel: label,
    );
    if (!mounted || ok != true) return;
    setState(() => _running = true);
    final r = await NodeScope.of(context)
        .session
        .api
        .triggerAssignment(a['id'] as int, dryRun: dry);
    if (!mounted) return;
    setState(() {
      _running = false;
      _verdict = dry ? r.data : null;
      _error = r.error;
    });
    if (r.ok) {
      await _load();
    }
  }

  Future<void> _load() async {
    final request = ++_request;
    final session = NodeScope.of(context).session;
    final assignments =
        session.has(NodeRole.operator) ? session.api.assignments() : null;
    final r = await session.api.runs(assignment: widget.assignment);
    final a = await assignments;
    if (!mounted || request != _request) return;
    setState(() {
      _error = r.error ?? a?.error;
      _executionEnabled = r.data?.executionEnabled != false &&
          a?.data?.executionEnabled != false;
      _items = _executionEnabled ? a?.data?.items ?? [] : [];
      if (!_executionEnabled) {
        _runs = const [];
        _verdict = null;
        return;
      }
      if (r.ok) {
        _runs = [...r.data!.items]..sort(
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
    final session = NodeScope.of(context).session;
    final canViewDelivery =
        session.has(NodeRole.operator) || session.has(NodeRole.officer);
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
          for (final a in _items)
            if (widget.assignment == 0 || widget.assignment == a['id'])
              ExpansionTile(
                title: Text([a['agent_title'], '#${a['id']}'].join(' · ')),
                subtitle: Text(
                  [a['schedule'] ?? '', 'v${a['prompt_version']}'].join(' · '),
                ),
                children: [
                  SelectableText(a['prompt']?.toString() ?? ''),
                  SelectableText(
                    a['prompt_hash']?.toString() ?? '',
                    style: context.type.monoSmall,
                  ),
                  Text(
                    [
                      a['allow_list'] ?? [],
                      '${embassyText(context, 'Tur sınırı', 'Turn limit')} ${a['max_turns']}',
                    ].join(' · '),
                  ),
                  if (_verdict?.assignmentId == a['id'] && _verdict != null)
                    NodeDryRunVerdict(result: _verdict!),
                  Wrap(
                    spacing: AppSpacing.x8,
                    children: [
                      TextLinkButton(
                        label: embassyText(context, 'Geçmiş', 'History'),
                        onPressed: () =>
                            context.goNode('/runs?assignment=${a['id']}'),
                      ),
                      if (a['local'] == true)
                        TextLinkButton(
                          label: embassyText(context, 'Deneme', 'Dry run'),
                          onPressed: _running ? null : () => _trigger(a, true),
                        ),
                      PrimaryButton(
                        label:
                            embassyText(context, 'Şimdi çalıştır', 'Run now'),
                        onPressed: _running || a['enabled'] != true
                            ? null
                            : () => _trigger(a, false),
                      ),
                    ],
                  ),
                ],
              ),
          if (_error != null) EmbassyErrorNote(_error!, onRetry: _load),
          if (!_executionEnabled && _error == null)
            ModuleStateView(
              kind: ModuleStateKind.empty,
              eyebrow: l.embassyNodeNavRuns,
              message: l.embassyRunDisabled,
              detail: canViewDelivery
                  ? '${l.embassyRunRequester} ${l.embassyRunDeliveryHint}'
                  : l.embassyRunRequester,
              actionLabel: canViewDelivery ? l.embassyRunViewDelivery : null,
              onAction: canViewDelivery
                  ? () => context.goNode('/delivery?tab=inbound')
                  : null,
            )
          else if (runs == null)
            const ModuleStateView(kind: ModuleStateKind.loading, eyebrow: '')
          else if (runs.isEmpty && _error == null)
            ModuleStateView(
              kind: ModuleStateKind.empty,
              eyebrow: l.embassyNodeNavRuns,
              message: widget.assignment > 0
                  ? l.embassyNodeFilteredEmpty
                  : l.embassyRunEmpty,
              showMark: false,
            ),
        ],
      ),
    );
  }
}
