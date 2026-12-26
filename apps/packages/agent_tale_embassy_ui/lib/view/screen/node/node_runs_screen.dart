// Jobs (F-UI-12, F-UI-16, F-UI-18): local agent assignments, then local runs
// and remote jobs sent to peers in one table (NodeJobsBoard). Runs refresh on
// live `run.*` / `report.*` / `delivery.*` SSE events and on reconnect.
// Served at `/jobs`; `/runs` and `/links-jobs?tab=jobs` open the same page.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/node/node_models.dart';
import '../../../model/node/node_run_models.dart';
import '../../../service/node/node_api_runs.dart';
import '../../../service/node/node_event_stream.dart';
import '../../widget/node/embassy_error_note.dart';
import '../../widget/node/node_feedback.dart';
import '../../widget/node/node_jobs_board.dart';
import '../../widget/node/node_link_terms.dart';
import '../../widget/node/node_runner_widgets.dart';
import '../../widget/node/node_scope.dart';
import '../../widget/node/node_send_job_dialog.dart';
import '../../widget/node/node_table.dart';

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
  const NodeRunsScreen({
    super.key,
    this.assignment = 0,
    this.openSendForm = false,
  });
  final int assignment;

  /// Opens the remote job dialog on first build (`?tab=send`).
  final bool openSendForm;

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
      if (widget.openSendForm) _openFromAddress();
    }
  }

  /// `?tab=send` opens the dialog, also while this page is already showing.
  void _openFromAddress() {
    if (!NodeScope.of(context).session.has(NodeRole.operator)) return;
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      if (!mounted) return;
      await _sendRemote();
      // Drop the tab, so the same address opens the dialog again.
      if (mounted && widget.openSendForm) context.selectNodeTab('/jobs', '');
    });
  }

  @override
  void didUpdateWidget(NodeRunsScreen old) {
    super.didUpdateWidget(old);
    if (old.assignment != widget.assignment) _load();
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
  }

  void _refreshAll() {
    // Asked for by hand: a repeated failure shows again.
    _error = null;
    _load();
    _jobsRefresh.value++;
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
  /// opens as soon as the node lists it.
  (int, Set<String>)? _starting;
  Timer? _startPoll;
  Timer? _runPoll;

  Future<void> _trigger(Map<String, dynamic> a, bool dry) async {
    // A dry run sends nothing, so only a real run asks first.
    if (!dry) {
      final label = embassyText(context, 'Şimdi çalıştır', 'Run now');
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
    if (!dry) {
      AppSnackBar.info(context, context.l10n.embassyBindRunStarted);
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
    String t(String tr, String en) => embassyText(context, tr, en);
    final ok = await ConfirmDialog.show(
      context,
      title: t('Görevi sil', 'Remove assignment'),
      message: '${_name(a)}\n\n${t(
        'Görev bir daha çalışmaz. Geçmişi ve denetim kaydı kalır.',
        'It will not run again. Its history and audit entries stay.',
      )}',
      confirmLabel: t('Sil', 'Remove'),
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
    AppSnackBar.success(context, t('Görev silindi', 'Assignment removed'));
    await _load();
  }

  void _openRun(NodeRun r) => context.pushNode(
        context.nodeListPath(
          '/jobs/${Uri.encodeComponent(r.id)}',
          {if (widget.assignment > 0) 'assignment': '${widget.assignment}'},
        ),
      );

  void _openStarted() {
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
    // Leaving the page before the run is listed means it was not wanted.
    if (ModalRoute.isCurrentOf(context) == false) return;
    context.pushNode('/jobs/${Uri.encodeComponent(run.id)}');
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
    });
    if (_loaded) showEmbassyRefreshError(context, error, previous: previous);
    _openStarted();
    // Covers a broken live stream while something runs.
    _runPoll?.cancel();
    if (_runs?.any((r) => r.running) ?? false) {
      _runPoll = Timer(const Duration(seconds: 5), _load);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    String t(String tr, String en) => embassyText(context, tr, en);
    final session = NodeScope.of(context).session;
    final canViewDelivery =
        session.has(NodeRole.operator) || session.has(NodeRole.officer);
    final showRemote = canViewDelivery;
    final isOperator = session.has(NodeRole.operator);
    final items = [
      for (final a in _items)
        if (widget.assignment == 0 || widget.assignment == a['id']) a,
    ];

    // A requester node runs nothing here: one line says so, above the figures.
    final failed = _error != null && !_loaded;
    final requester = !_executionEnabled && !failed;
    // Only an Operator can read the assignments; others get no "none" line.
    final noteLine = isOperator &&
            _executionEnabled &&
            items.isEmpty &&
            !failed &&
            _runs != null
        ? NodeTableNote(
            widget.assignment > 0
                ? l.embassyNodeFilteredEmpty
                : t('Bağlı ajan görevi yok.', 'No agent assignment bound.'),
            hint: widget.assignment > 0
                ? null
                : t(
                    'Bir anlaşmayı ajan görevine bağlayınca burada zamanlaması ve sınırlarıyla görünür.',
                    'Bind an agreement to an agent assignment to see its schedule and limits here.',
                  ),
            action: widget.assignment == 0
                ? SecondaryButton(
                    label: t('Anlaşmalara git', 'Go to agreements'),
                    size: AppButtonSize.compact,
                    onPressed: () => context.goNode('/agreements'),
                  )
                : null,
          )
        : null;
    final assignments = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (failed) EmbassyErrorNote(_error!, onRetry: _load),
        if (noteLine != null || items.isNotEmpty)
          ModuleSection(
            label: t('Görevler', 'Assignments'),
            child: noteLine != null
                ? DecoratedBox(
                    decoration: BoxDecoration(
                      border: Border(
                        bottom: BorderSide(color: context.colors.border),
                      ),
                    ),
                    child: Padding(
                      padding: const EdgeInsets.only(bottom: AppSpacing.x16),
                      child: noteLine,
                    ),
                  )
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (final a in items)
                        NodeAssignmentRow(
                          key: ValueKey('asn-${a['id']}'),
                          assignment: a,
                          runs: [
                            for (final r in _runs ?? const <NodeRun>[])
                              if (r.assignmentId == a['id']) r,
                          ],
                          busy: _running,
                          showId: items
                                  .where(
                                    (x) => x['agent_title'] == a['agent_title'],
                                  )
                                  .length >
                              1,
                          initiallyOpen: widget.assignment > 0,
                          onOpenRun: _openRun,
                          onRemove: () => _remove(a),
                          onHistory: () =>
                              context.goNode('/jobs?assignment=${a['id']}'),
                          onDryRun: () => _trigger(a, true),
                          onRun: () => _trigger(a, false),
                        ),
                    ],
                  ),
          ),
      ],
    );

    return ModulePage(
      slivers: [
        NodeJobsBoard(
          runs: _runs,
          localEnabled: _executionEnabled,
          showRemote: showRemote,
          filtered: widget.assignment > 0,
          // `go`, not `push`: the address bar then names the job.
          onOpenJob: (j) => context.goNode('/jobs/remote/${j.id}'),
          refreshTrigger: _jobsRefresh,
          assignments: assignments,
          onOpenRun: _openRun,
        ),
      ],
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ModulePageHeader(
            eyebrow: t('Yerel çalışma', 'Local work'),
            title: l.embassyNodeNavRuns,
            subtitle: widget.assignment > 0
                ? l.embassyRunAssignment(widget.assignment)
                : requester
                    ? t(
                        'Eş düğümlerin araçlarına gönderilen uzak işler.',
                        'Remote jobs sent to peer nodes’ tools.',
                      )
                    : t(
                        'Görevler bu düğümde rapor üretir. Uzak iş, bir ortağın aracını çağırır.',
                        'Assignments produce reports on this node. A remote job calls a partner’s tool.',
                      ),
            actions: [
              if (widget.assignment > 0)
                TextLinkButton(
                  label: l.embassyAuditClearFilters,
                  onPressed: () => context.goNode('/jobs'),
                ),
              TextLinkButton(
                label: l.embassyAppRefresh,
                icon: LineIconGlyph.refresh,
                onPressed: _refreshAll,
              ),
              if (_executionEnabled && isOperator)
                SecondaryButton(
                  label: t(
                    'Anlaşmadan görev oluştur',
                    'New assignment from agreement',
                  ),
                  icon: LineIconGlyph.link,
                  onPressed: () => context.goNode('/agreements'),
                ),
              if (showRemote && isOperator && widget.assignment == 0)
                TextLinkButton(
                  label: t('Uzak iş gönder', 'Send remote job'),
                  icon: LineIconGlyph.send,
                  onPressed: _sendRemote,
                ),
            ],
          ),
          if (requester) ...[
            InlineNote(l.embassyRunRequester, tone: NoteTone.info),
            if (canViewDelivery)
              Align(
                alignment: Alignment.centerLeft,
                child: TextLinkButton(
                  label: l.embassyRunViewDelivery,
                  flush: true,
                  onPressed: () => context.goNode('/delivery?tab=inbound'),
                ),
              ),
          ],
        ],
      ),
    );
  }
}
