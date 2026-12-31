// Jobs (F-UI-12, F-UI-16, F-UI-18) in two views: the agent assignments with
// the selected one's next step, and the history of local runs and remote jobs
// (NodeJobsBoard). Only an Operator reads assignments, so other roles and
// requester nodes get the history alone. Runs refresh on live `run.*` /
// `report.*` / `delivery.*` SSE events and on reconnect.
// A run is followed in the assignment's panel, not on its own page.
// Served at `/jobs`; `/runs` and `/links-jobs?tab=jobs` open the same page.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../../model/node/node_models.dart';
import '../../../../model/node/node_run_models.dart';
import '../../../../service/node/node_api_runs.dart';
import '../../../../service/node/node_event_stream.dart';
import '../../../widget/node/common/embassy_error_note.dart';
import '../../../widget/node/common/node_design.dart';
import '../../../widget/node/common/node_feedback.dart';
import '../../../widget/node/common/node_table.dart';
import '../../../widget/node/jobs/node_jobs_board.dart';
import '../../../widget/node/jobs/node_runner_widgets.dart';
import '../../../widget/node/jobs/node_send_job_dialog.dart';
import '../../../widget/node/shell/node_scope.dart';

bool isRunEvent(NodeEvent e) =>
    e.type.startsWith('run') ||
    e.type.startsWith('report') ||
    e.type.startsWith('delivery');

/// The run or report [e] is about, or empty when it names none.
String runEventRef(NodeEvent e) =>
    e.refs['run_id'] ?? e.refs['report_uid'] ?? e.refs['report_id'] ?? '';

/// True when [e] carries no specific run/report identifier or matches [id].
bool runEventMatchesId(NodeEvent e, String id) {
  final ref = runEventRef(e);
  return ref.isEmpty || ref == id;
}

class NodeRunsScreen extends StatefulWidget {
  const NodeRunsScreen({
    super.key,
    this.assignment = 0,
    this.history = false,
    this.openSendForm = false,
  });

  /// Shows the history of this assignment only; 0 for no filter.
  final int assignment;

  /// Opens on the history (`?tab=history`).
  final bool history;

  /// Opens the remote job dialog on first build (`?tab=send`).
  final bool openSendForm;

  @override
  State<NodeRunsScreen> createState() => _NodeRunsScreenState();
}

class _NodeRunsScreenState extends State<NodeRunsScreen> {
  late bool _history = widget.history;

  /// The assignment in the panel. Kept while a refresh reorders the list.
  int? _selected;

  /// The run followed in the panel. It stays there after it ends, until
  /// another assignment is selected.
  String? _watched;

  /// Live events by run, so a run opened late still shows its earlier turns.
  final _events = <String, List<NodeEvent>>{};
  static const _runsKept = 20;
  static const _eventsKept = 25;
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
        onEvent: _keepEvent,
        onRefresh: _load,
      );
      _load();
      if (widget.openSendForm) _openFromAddress();
    }
  }

  void _keepEvent(NodeEvent e) {
    final id = runEventRef(e);
    if (id.isEmpty || !mounted) return;
    final known = _events[id] ?? const <NodeEvent>[];
    // A reconnect can send an event again.
    if (e.id.isNotEmpty && known.any((x) => x.id == e.id)) return;
    setState(() {
      // Last in the map is the run heard from last.
      _events.remove(id);
      _events[id] = [
        ...known.skip(known.length < _eventsKept ? 0 : 1),
        e,
      ];
      if (_events.length > _runsKept) _events.remove(_events.keys.first);
    });
  }

  /// `?tab=send` opens the dialog, also while this page is already showing.
  void _openFromAddress() {
    if (!NodeScope.of(context).session.has(NodeRole.operator)) return;
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      if (!mounted) return;
      await _sendRemote();
      // Drop the tab, so the same address opens the dialog again.
      if (mounted && widget.openSendForm) {
        context.selectNodeTab('/jobs', _history ? 'history' : '');
      }
    });
  }

  @override
  void didUpdateWidget(NodeRunsScreen old) {
    super.didUpdateWidget(old);
    if (old.assignment != widget.assignment) _load();
    if (old.history != widget.history) _history = widget.history;
    if (widget.openSendForm && !old.openSendForm) _openFromAddress();
  }

  final _jobsRefresh = ValueNotifier<int>(0);

  Future<void> _sendRemote() async {
    final sent = await NodeSendJobDialog.show(
      context,
      NodeScope.of(context).session.api,
    );
    if (!sent || !mounted) return;
    AppSnackBar.success(context, context.l10n.embassyJobSubmitted);
    _jobsRefresh.value++;
    // The sent job is listed there.
    _show(history: true);
  }

  void _show({required bool history}) {
    setState(() => _history = history);
    context.selectNodeTab('/jobs', history ? 'history' : '');
  }

  @override
  void dispose() {
    _live?.cancel();
    _startPoll?.cancel();
    _runPoll?.cancel();
    _jobsRefresh.dispose();
    super.dispose();
  }

  List<Map<String, dynamic>> _items = [];
  bool _executionEnabled = true;
  bool _loaded = false;
  int _request = 0;
  bool _running = false;

  /// The assignment just started and the runs known before it; its new run
  /// shows in the panel as soon as the node lists it.
  (int, Set<String>)? _starting;
  Timer? _startPoll;
  Timer? _runPoll;

  Future<void> _trigger(Map<String, dynamic> a, bool dry) async {
    // A dry run sends nothing, so only a real run asks first.
    if (!dry) {
      final label = context.l10n.embassyBindRunNow;
      final ok = await ConfirmDialog.show(
        context,
        title: label,
        message: _name(a),
        confirmLabel: label,
        cancelLabel: context.l10n.commonCancel,
      );
      if (!mounted || !ok) return;
    }
    setState(() => _running = true);
    final known = {for (final r in _runs ?? const <NodeRun>[]) r.id};
    final r = await NodeScope.of(context)
        .session
        .api
        .triggerAssignment(a['id'] as int, dryRun: dry);
    if (!mounted) return;
    setState(() => _running = false);
    if (!r.ok) return showEmbassyError(context, r.error!);
    if (dry) {
      // Null from an older node; the list then shows the running one.
      _watched = r.data?.dryRun?.id;
    } else {
      AppSnackBar.info(context, context.l10n.embassyRunLiveEventStarted);
      _starting = (a['id'] as int, known);
      // The live stream usually reports the run first. Without it, look for
      // up to half a minute.
      _startPoll?.cancel();
      _startPoll = Timer.periodic(const Duration(seconds: 3), (timer) {
        if (_starting == null) return timer.cancel();
        if (timer.tick >= 10) {
          timer.cancel();
          _starting = null;
        }
        _load();
      });
    }
    await _load();
  }

  String _name(Map<String, dynamic> a) => [
        if ('${a['agent_title'] ?? ''}'.isNotEmpty) a['agent_title'],
        '#${a['id']}',
      ].join(' · ');

  Future<void> _remove(Map<String, dynamic> a) async {
    final ok = await ConfirmDialog.show(
      context,
      title: context.l10n.embassyRunsRemoveAssignment,
      message: '${_name(a)}\n\n${context.l10n.embassyRunsDisableWarning}',
      confirmLabel: context.l10n.embassyRunsRemove,
      cancelLabel: context.l10n.commonCancel,
      isDestructive: true,
    );
    if (!mounted || !ok) return;
    setState(() => _running = true);
    final r = await NodeScope.of(context)
        .session
        .api
        .removeAssignment(a['id'] as int);
    if (!mounted) return;
    setState(() => _running = false);
    if (!r.ok) return showEmbassyError(context, r.error!);
    AppSnackBar.success(context, context.l10n.embassyEventAgentUnbound);
    await _load();
  }

  void _openRun(NodeRun r) => context.pushNode(
        context.nodeListPath(
          '/jobs/${Uri.encodeComponent(r.id)}',
          {
            if (widget.assignment > 0)
              'assignment': '${widget.assignment}'
            else if (_history)
              'tab': 'history',
          },
        ),
      );

  void _watchStarted() {
    final (assignment, known) = _starting ?? (0, const <String>{});
    final run = _runs
        ?.where(
          (r) =>
              r.assignmentId == assignment &&
              !r.dryRun &&
              !known.contains(r.id),
        )
        .firstOrNull;
    if (_starting == null || run == null) return;
    _starting = null;
    _startPoll?.cancel();
    // Another assignment was selected in the meantime: leave it on screen.
    if (_selected == assignment) _watched = run.id;
  }

  Future<void> _load() async {
    final request = ++_request;
    final session = NodeScope.of(context).session;
    final assignments =
        session.has(NodeRole.operator) ? session.api.assignments() : null;
    final r = await session.api.runs(assignment: widget.assignment);
    final a = await assignments;
    if (!mounted || request != _request) return;
    final previous = _error;
    final error = r.error ?? a?.error;
    setState(() {
      _error = error;
      // A failed refresh keeps the assignments that are on screen.
      if (error == null || !_loaded) {
        _executionEnabled = r.data?.executionEnabled != false &&
            a?.data?.executionEnabled != false;
        _items = _executionEnabled ? a?.data?.items ?? [] : [];
      }
      if (error == null) _loaded = true;
      if (!_executionEnabled) {
        _runs = const [];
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
      _watchStarted();
    });
    if (_loaded) showEmbassyRefreshError(context, error, previous: previous);
    // Covers a broken live stream while something runs.
    _runPoll?.cancel();
    if (_runs?.any((r) => r.running) ?? false) {
      _runPoll = Timer(const Duration(seconds: 5), _load);
    }
  }

  Widget _assignments(BuildContext context) {
    final runs = _runs;
    if (runs == null) return const NodeTableSkeleton();
    final items = nodeAssignmentItems(_items, runs);
    if (items.isEmpty) {
      return NodePanel(
        padding: AppSpacing.x32,
        child: ModuleStateView(
          kind: ModuleStateKind.empty,
          eyebrow: '',
          message: context.l10n.embassyRunsNoAssignmentsYet,
          detail: context.l10n.embassyRunsAssignmentHelp,
          showMark: false,
        ),
      );
    }
    final selected = items.where((i) => i.id == _selected).firstOrNull;
    // Pinned, so a state change that reorders the list keeps the panel.
    final item = selected ?? items.first;
    _selected = item.id;
    if (item.step == NodeAssignmentStep.running) _watched = item.stepRun!.id;
    final live = item.runs.where((r) => r.id == _watched).firstOrNull;
    final table = NodeAssignmentTable(
      items: items,
      selectedId: item.id,
      onSelect: (i) => setState(() {
        if (i.id != item.id) _watched = null;
        _selected = i.id;
      }),
    );
    final panel = NodeAssignmentPanel(
      key: ValueKey('panel-${item.id}'),
      item: item,
      busy: _running,
      live: live,
      events: _events[live?.id] ?? const [],
      onDryRun: () => _trigger(item.data, true),
      onRun: () => _trigger(item.data, false),
      onOpenRun: _openRun,
      onHistory: () => context.goNode('/jobs?assignment=${item.id}'),
      onOpenAgreement: () => context.goNode(
        '/agreements/${Uri.encodeComponent(item.agreementId)}',
      ),
      onRemove: () => _remove(item.data),
    );
    return LayoutBuilder(
      builder: (context, box) {
        final wide = AppBreakpoints.isDesktop(
          box.maxWidth / MediaQuery.textScalerOf(context).scale(1),
        );
        return wide
            ? Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(flex: 11, child: table),
                  const Gap(AppSpacing.x16),
                  Expanded(flex: 6, child: panel),
                ],
              )
            : Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [table, const Gap(AppSpacing.x16), panel],
              );
      },
    );
  }

  /// Says that the history is one assignment's, with a way out.
  Widget _filterLine(BuildContext context) {
    final a = _items.where((a) => a['id'] == widget.assignment).firstOrNull;
    final title = '${a?['agent_title'] ?? ''}';
    final number = context.l10n.embassyRunAssignment(widget.assignment);
    return Wrap(
      spacing: AppSpacing.x12,
      runSpacing: AppSpacing.x8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        Text(
          title.isEmpty ? number : '$title · $number',
          style: context.type.h3,
        ),
        TextLinkButton(
          label: context.l10n.embassyRunsShowAllHistory,
          onPressed: () => context.goNode('/jobs?tab=history'),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;

    final session = NodeScope.of(context).session;
    final isOperator = session.has(NodeRole.operator);
    final showRemote = isOperator || session.has(NodeRole.officer);
    final failed = _error != null && !_loaded;
    // A requester node runs nothing here: one line says so.
    final requester = !_executionEnabled && !failed;
    final views = isOperator && _executionEnabled;
    final filtered = widget.assignment > 0;
    final history = !views || filtered || _history;

    return ModulePage(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: '',
            title: l.embassyNodeNavRuns,
            subtitle: requester
                ? context.l10n.embassyRunsRemoteJobsSentToPeerNodesTools
                : context.l10n.embassyRunsSubtitle,
            actions: [
              if (showRemote && isOperator)
                SecondaryButton(
                  label: context.l10n.embassySendJobTitle,
                  icon: LineIconGlyph.send,
                  onPressed: _sendRemote,
                ),
            ],
            ctaLabel: views
                ? context.l10n.embassyRunsNewAssignmentFromAgreement
                : null,
            onCta: views ? () => context.goNode('/agreements') : null,
          ),
          if (requester) ...[
            InlineNote(l.embassyRunRequester, tone: NoteTone.info),
            if (showRemote)
              Align(
                alignment: Alignment.centerLeft,
                child: TextLinkButton(
                  label: l.embassyRunViewDelivery,
                  onPressed: () => context.goNode('/delivery?tab=inbound'),
                ),
              ),
          ],
          if (views) ...[
            const Gap(AppSpacing.x12),
            AppTabs(
              tabs: [
                AppTab(label: context.l10n.embassyRunsAssignments),
                AppTab(label: context.l10n.embassyRunsHistory),
              ],
              selected: history ? 1 : 0,
              onChanged: (i) => _show(history: i == 1),
            ),
          ],
          const Gap(AppSpacing.x20),
          if (failed) ...[
            EmbassyErrorNote(
              _error!,
              onRetry: () {
                // Asked for by hand: a repeated failure shows again.
                _error = null;
                _load();
              },
            ),
            const Gap(AppSpacing.x16),
          ],
          if (filtered) ...[
            _filterLine(context),
            const Gap(AppSpacing.x16),
          ],
          if (history)
            NodeJobsBoard(
              runs: _runs,
              localEnabled: _executionEnabled,
              showRemote: showRemote,
              filtered: filtered,
              // `go`, not `push`: the address bar then names the job.
              onOpenJob: (j) => context.goNode('/jobs/remote/${j.id}'),
              refreshTrigger: _jobsRefresh,
              // Only an Operator's page knows which assignments exist.
              removedAssignment: views && _loaded
                  ? (r) =>
                      r.assignmentId > 0 &&
                      !_items.any((a) => a['id'] == r.assignmentId)
                  : null,
              onOpenRun: _openRun,
            )
          else if (!failed)
            _assignments(context),
        ],
      ),
    );
  }
}
