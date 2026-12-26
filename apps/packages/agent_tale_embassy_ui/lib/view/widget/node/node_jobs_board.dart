// Jobs board (F-UI-12, F-UI-16, F-FED-12..15): local agent runs and the
// remote tool jobs this node sent to peers in one table, newest first, with
// its figures in the heading and kind/state filters. A row opens its own page. Remote data
// is refreshed by `job.*` SSE events; local runs come from the screen. Inbound
// job approvals stay on Approvals.
import 'dart:async';

import 'package:agent_tale_core/agent_tale_core.dart';
import 'package:flutter/material.dart';

import '../../../model/embassy_logic.dart';
import '../../../model/embassy_models.dart';
import '../../../model/node/node_links_jobs_models.dart';
import '../../../model/node/node_models.dart';
import '../../../model/node/node_run_models.dart';
import '../../../service/node/node_api_links_jobs.dart';
import '../embassy/embassy_shared.dart';
import 'embassy_error_note.dart';
import 'node_design.dart';
import 'node_feedback.dart';
import 'node_link_terms.dart';
import 'node_names.dart';
import 'node_run_widgets.dart';
import 'node_schedule.dart';
import 'node_scope.dart';
import 'node_table.dart';

/// Where a job sits in its life, for the stat strip and the state filter.
enum NodeJobBucket { running, waiting, done, failed }

NodeJobBucket nodeRunBucket(NodeRun r) => switch (r.state) {
      'running' ||
      'approved' ||
      'anchoring' ||
      'delivering' =>
        NodeJobBucket.running,
      'pending_approval' => NodeJobBucket.waiting,
      'failed' ||
      'dead' ||
      'rejected' ||
      'void' ||
      'tampered' =>
        NodeJobBucket.failed,
      _ => NodeJobBucket.done,
    };

NodeJobBucket nodeRemoteBucket(EmbassyJob j) => j.isWaitingApproval
    ? NodeJobBucket.waiting
    : !j.isTerminal
        ? NodeJobBucket.running
        : j.state == 'completed'
            ? NodeJobBucket.done
            : NodeJobBucket.failed;

/// What a row of the history is: a dry run, a report run or a remote job.
enum NodeJobKind { report, dryRun, remote }

NodeJobKind nodeRunKind(NodeRun r) =>
    r.dryRun ? NodeJobKind.dryRun : NodeJobKind.report;

String nodeJobKindLabel(BuildContext context, NodeJobKind kind) =>
    switch (kind) {
      NodeJobKind.report => embassyText(context, 'Rapor', 'Report'),
      NodeJobKind.dryRun => embassyText(context, 'Deneme', 'Dry run'),
      NodeJobKind.remote => embassyText(context, 'Uzak iş', 'Remote job'),
    };

/// One row of the jobs table: a local run or a remote job.
class NodeJobItem {
  const NodeJobItem.local(NodeRun this.run) : job = null;
  const NodeJobItem.remote(EmbassyJob this.job) : run = null;
  final NodeRun? run;
  final EmbassyJob? job;

  bool get isLocal => run != null;
  NodeJobKind get kind => run != null ? nodeRunKind(run!) : NodeJobKind.remote;
  String get id => run?.id ?? 'job-${job!.id}';
  DateTime? get at => run?.startedAt ?? job?.createdAt;
  NodeJobBucket get bucket =>
      run != null ? nodeRunBucket(run!) : nodeRemoteBucket(job!);
}

/// Merges [runs] and [jobs], newest first.
List<NodeJobItem> nodeJobItems(List<NodeRun> runs, List<EmbassyJob> jobs) => [
      for (final r in runs) NodeJobItem.local(r),
      for (final j in jobs) NodeJobItem.remote(j),
    ]..sort((a, b) => (b.at ?? DateTime(0)).compareTo(a.at ?? DateTime(0)));

/// Sliver group of the Jobs page: [assignments] (the screen's
/// local assignment sections), filters, the merged table and "Load more".
class NodeJobsBoard extends StatefulWidget {
  const NodeJobsBoard({
    super.key,
    required this.runs,
    required this.localEnabled,
    required this.showRemote,
    required this.onOpenRun,
    required this.onOpenJob,
    this.refreshTrigger,
    this.assignments,
    this.filtered = false,
  });

  /// Local runs; null while loading. Ignored when [localEnabled] is false.
  final List<NodeRun>? runs;
  final bool localEnabled;

  /// Remote jobs need the Operator or Officer role.
  final bool showRemote;

  final void Function(NodeRun) onOpenRun;
  final void Function(EmbassyJob) onOpenJob;

  /// Fires when the page wants the remote jobs read again.
  final Listenable? refreshTrigger;
  final Widget? assignments;

  /// The page shows one assignment: remote jobs are hidden.
  final bool filtered;

  @override
  State<NodeJobsBoard> createState() => _NodeJobsBoardState();
}

class _NodeJobsBoardState extends State<NodeJobsBoard> {
  List<EmbassyJob>? _rows;
  NodeError? _error;
  int? _before;
  int _pages = 0;
  int _request = 0;
  bool _loading = false;

  bool _filtersOpen = false;
  String _kind = '';
  String _bucket = '';

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;
  Timer? _debounce;

  void _onRefreshTrigger() {
    if (_remote) _loadJobs();
  }

  @override
  void initState() {
    super.initState();
    widget.refreshTrigger?.addListener(_onRefreshTrigger);
  }

  @override
  void didUpdateWidget(covariant NodeJobsBoard oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.refreshTrigger != widget.refreshTrigger) {
      oldWidget.refreshTrigger?.removeListener(_onRefreshTrigger);
      widget.refreshTrigger?.addListener(_onRefreshTrigger);
    }
    // Clearing the assignment filter brings the remote jobs in.
    _startRemote();
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _startRemote();
  }

  void _startRemote() {
    if (_sub != null || !_remote) return;
    final stream = NodeScope.of(context).events;
    _sub = stream.events.listen((e) {
      if (isJobEvent(e)) _schedule();
    });
    _reconnectSub = stream.reconnected.listen((_) => _schedule());
    _loadJobs();
  }

  @override
  void dispose() {
    widget.refreshTrigger?.removeListener(_onRefreshTrigger);
    _sub?.cancel();
    _reconnectSub?.cancel();
    _debounce?.cancel();
    super.dispose();
  }

  bool get _remote => widget.showRemote && !widget.filtered;

  void _schedule() {
    _debounce?.cancel();
    _debounce = Timer(const Duration(seconds: 1), _loadJobs);
  }

  Future<void> _loadJobs({bool more = false}) async {
    if (more && (_loading || _before == null)) return;
    final seq = ++_request;
    final api = NodeScope.of(context).session.api;
    setState(() => _loading = true);
    // Rebuild the loaded window on refresh so the user keeps their place.
    final depth = more || _pages == 0 ? 1 : _pages;
    var cursor = more ? _before : null;
    final rows = {
      if (more)
        for (final row in _rows ?? const <EmbassyJob>[]) row.id: row,
    };
    for (var i = 1; i <= depth; i++) {
      final res = await api.jobPage(direction: 'out', before: cursor);
      if (!mounted || seq != _request) return;
      if (!res.ok) {
        // "Load more" was asked for: a repeated failure shows again.
        final previous = more ? null : _error;
        setState(() {
          _loading = false;
          _error = res.error;
        });
        if (_rows != null) {
          showEmbassyRefreshError(context, res.error, previous: previous);
        }
        return;
      }
      final page = res.data!;
      for (final row in page.jobs) {
        if (row.direction == 'out') rows[row.id] = row;
      }
      final next = page.nextBefore;
      cursor = next != null && (cursor == null || next < cursor) ? next : null;
      if (cursor == null || i == depth) {
        setState(() {
          _loading = false;
          _error = null;
          _before = cursor;
          _pages = more ? _pages + 1 : i;
          _rows = rows.values.toList(growable: false);
        });
        break;
      }
    }
  }

  NodeTableRow _localRow(BuildContext context, NodeRun r) {
    String t(String tr, String en) => embassyText(context, tr, en);
    final names = NodeNames.of(context);
    final template = names.template(
      templateHash: r.templateHash,
      agreementId: r.agreementId,
    );
    final org = names.organisation(r.agreementId);
    return NodeTableRow(
      key: ValueKey(r.id),
      onTap: () => widget.onOpenRun(r),
      cells: [
        NodeCellText(
          template.isEmpty ? shortAddress(r.id) : template,
          sub: [
            nodeJobKindLabel(context, nodeRunKind(r)),
            if (r.failureReason.isNotEmpty)
              nodeRunFailure(context, r)
            else if (r.violations.isNotEmpty)
              t(
                '${r.violations.length} ihlal',
                '${r.violations.length} violations',
              ),
          ].join(' · '),
          mono: template.isEmpty,
        ),
        Text(
          org.isNotEmpty
              ? org
              : r.agreementId.isEmpty
                  ? '—'
                  : '${t('Anlaşma', 'Agreement')} ${shortAddress(r.agreementId)}',
        ),
        Text(
          [
            nodeDateTime(context, r.startedAt),
            if (r.startedAt != null && r.finishedAt != null)
              nodeDuration(context, r.finishedAt!.difference(r.startedAt!)),
          ].join(' · '),
        ),
        Align(
          alignment: Alignment.centerLeft,
          // "Dry run" is the kind here, so the state says how it ended.
          child: r.state == 'dry_run'
              ? NodeStatusLabel(
                  label: t('Geçti', 'Passed'),
                  color: context.colors.success,
                  icon: LineIconGlyph.checkCircle,
                )
              : NodeRunStatePill(r),
        ),
      ],
    );
  }

  NodeTableRow _remoteRow(BuildContext context, EmbassyJob j) {
    String t(String tr, String en) => embassyText(context, tr, en);
    final decided = switch (j.decidedBy.trim().toLowerCase()) {
      '' => j.isWaitingApproval
          ? t('Karşı tarafın onayı bekleniyor', 'Awaiting peer approval')
          : null,
      'policy' ||
      'auto' ||
      'link' =>
        t('Bağlantı kuralıyla otomatik', 'Auto by link'),
      final who => '${t('Karar veren', 'Decided by')} ${shortAddress(who)}',
    };
    return NodeTableRow(
      key: ValueKey('job-${j.id}'),
      onTap: () => widget.onOpenJob(j),
      cells: [
        NodeCellText(
          j.tool.isEmpty ? '#${j.id}' : j.tool,
          sub: nodeJobKindLabel(context, NodeJobKind.remote),
          mono: true,
        ),
        NodeCellText(
          j.peer.isEmpty ? '—' : peerLabel(j.peerName, j.peer),
          sub: decided,
        ),
        Text(
          [
            nodeDateTime(context, j.createdAt),
            if (j.shreddedAt != null)
              '${t('veri silindi', 'data deleted')} ${nodeDateTime(context, j.shreddedAt)}',
          ].join(' · '),
        ),
        Align(
          alignment: Alignment.centerLeft,
          child: NodeStatusLabel(
            label: jobStateLabel(context, j.state),
            color: embassyStateColor(context, j.state),
          ),
        ),
      ],
    );
  }

  Widget _filters(BuildContext context) {
    final l = context.l10n;
    String t(String tr, String en) => embassyText(context, tr, en);
    Widget drop(
      String label,
      String value,
      Map<String, String> options,
      void Function(String) select,
    ) =>
        NodeFilterSelect(
          label: label,
          value: value,
          allLabel: l.embassyAgrFilterAll,
          options: options,
          onChanged: (v) => setState(() {
            // Stays open after the choice is cleared.
            _filtersOpen = true;
            select(v);
          }),
        );
    return NodeFilterBar(
      selects: [
        if (widget.localEnabled)
          drop(
            t('Tür', 'Kind'),
            _kind,
            {
              for (final k in NodeJobKind.values)
                if (k != NodeJobKind.remote || _remote)
                  k.name: nodeJobKindLabel(context, k),
            },
            (v) => _kind = v,
          ),
        drop(
          t('Durum', 'State'),
          _bucket,
          {
            NodeJobBucket.running.name: t('Sürüyor', 'Running'),
            NodeJobBucket.waiting.name: t('Onay bekliyor', 'Awaiting approval'),
            NodeJobBucket.done.name: t('Tamamlandı', 'Done'),
            NodeJobBucket.failed.name: t('Başarısız', 'Failed'),
          },
          (v) => _bucket = v,
        ),
      ],
      trailing: _kind.isEmpty && _bucket.isEmpty
          ? null
          : TextLinkButton(
              label: l.embassyAuditClearFilters,
              onPressed: () => setState(() {
                _kind = '';
                _bucket = '';
              }),
            ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    String t(String tr, String en) => embassyText(context, tr, en);
    final roles = NodeScope.of(context).session.roles;
    final isOperator = roles.contains(NodeRole.operator);
    final remote = _remote;
    final local = widget.localEnabled;
    final runs = local ? widget.runs : const <NodeRun>[];
    // When the remote jobs cannot be read, the local runs still show.
    final remoteFailed = remote && _rows == null && _error != null;
    final jobs = remote && !remoteFailed ? _rows : const <EmbassyJob>[];
    final ready = runs != null && jobs != null;
    final all = ready ? nodeJobItems(runs, jobs) : const <NodeJobItem>[];
    final shown = [
      for (final i in all)
        if ((_kind.isEmpty || i.kind.name == _kind) &&
            (_bucket.isEmpty || i.bucket.name == _bucket))
          i,
    ];
    // Older remote jobs wait behind "Load more", so the figures are a minimum.
    final more = remote && _before != null ? '+' : '';
    int count(NodeJobBucket b) => all.where((i) => i.bucket == b).length;
    final running = count(NodeJobBucket.running);
    final waiting = count(NodeJobBucket.waiting);
    // A dry run that did not pass is the assignment's business, not a lost
    // report.
    final failed = all
        .where(
          (i) =>
              i.bucket == NodeJobBucket.failed && i.kind != NodeJobKind.dryRun,
        )
        .length;
    final figures = [
      if (running > 0) t('$running$more sürüyor', '$running$more running'),
      if (waiting > 0)
        t('$waiting$more onay bekliyor', '$waiting$more awaiting approval'),
      if (failed > 0) t('$failed$more başarısız', '$failed$more failed'),
      shown.length == all.length
          ? t(
              '${all.length}$more kayıt',
              all.length == 1 && more.isEmpty
                  ? '1 record'
                  : '${all.length}$more records',
            )
          : '${shown.length} / ${all.length}$more',
    ].join(' · ');
    final filtering = _kind.isNotEmpty || _bucket.isNotEmpty;

    return SliverMainAxisGroup(
      slivers: [
        if (widget.assignments != null)
          SliverToBoxAdapter(child: widget.assignments!),
        SliverToBoxAdapter(
          child: ModuleSection(
            label: t('Geçmiş', 'History'),
            trailing: ready && all.isNotEmpty
                ? Wrap(
                    spacing: AppSpacing.x12,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: [
                      Text(figures, style: context.type.small),
                      if (!filtering)
                        Semantics(
                          expanded: _filtersOpen,
                          child: TextLinkButton(
                            label: t('Filtrele', 'Filter'),
                            icon: LineIconGlyph.filter,
                            onPressed: () =>
                                setState(() => _filtersOpen = !_filtersOpen),
                          ),
                        ),
                    ],
                  )
                : null,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (ready && all.isNotEmpty && (_filtersOpen || filtering)) ...[
                  _filters(context),
                  const Gap(AppSpacing.x12),
                ],
                if (_error != null && _rows == null)
                  EmbassyErrorNote(_error!, onRetry: _loadJobs),
              ],
            ),
          ),
        ),
        SliverToBoxAdapter(
          child: NodeJobsTable(
            items: shown,
            placeholder: !ready
                ? (_error == null ? const NodeTableSkeleton() : null)
                : all.isEmpty && remoteFailed
                    ? null
                    : all.isEmpty
                        ? NodeTableNote(
                            widget.filtered
                                ? l.embassyNodeFilteredEmpty
                                : t('Henüz iş yok.', 'No jobs yet.'),
                            hint: widget.filtered
                                ? null
                                : [
                                    if (local)
                                      t(
                                        'Zamanlanmış bir görev çalışınca burada görünür.',
                                        'A scheduled assignment shows up here when it runs.',
                                      ),
                                    if (remote && isOperator)
                                      t(
                                        'Karşı tarafın aracına iş göndermek için “Uzak iş gönder”i kullanın.',
                                        'Use “Send remote job” to call a peer’s tool.',
                                      ),
                                  ].join(' '),
                          )
                        : NodeTableNote(
                            l.embassyNodeFilteredEmpty,
                            action: SecondaryButton(
                              label: l.embassyAuditClearFilters,
                              size: AppButtonSize.compact,
                              onPressed: () => setState(() {
                                _kind = '';
                                _bucket = '';
                              }),
                            ),
                          ),
            rowBuilder: (i) => i.isLocal
                ? _localRow(context, i.run!)
                : _remoteRow(context, i.job!),
          ),
        ),
        if (remote && _before != null)
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.only(top: AppSpacing.x12),
              child: Align(
                alignment: Alignment.centerLeft,
                child: SecondaryButton(
                  label: l.embassyLoadMore,
                  onPressed: _loading ? null : () => _loadJobs(more: true),
                ),
              ),
            ),
          ),
      ],
    );
  }
}

/// The merged jobs table: Job, Counterparty, Started, State.
class NodeJobsTable extends StatelessWidget {
  const NodeJobsTable({
    super.key,
    required this.items,
    required this.rowBuilder,
    this.placeholder,
  });
  final List<NodeJobItem> items;
  final NodeTableRow Function(NodeJobItem) rowBuilder;
  final Widget? placeholder;

  @override
  Widget build(BuildContext context) {
    String t(String tr, String en) => embassyText(context, tr, en);
    return NodeTable(
      columns: [
        NodeColumn(t('İş', 'Job'), flex: 3),
        NodeColumn(t('Karşı taraf', 'Counterparty'), flex: 3),
        NodeColumn(t('Başlangıç', 'Started'), flex: 3),
        NodeColumn(t('Durum', 'State')),
      ],
      rows: [for (final i in items) rowBuilder(i)],
      placeholder: placeholder,
    );
  }
}
