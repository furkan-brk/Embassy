// Jobs board (F-UI-12, F-UI-16, F-FED-12..15): local agent runs and the
// remote tool jobs this node sent to peers in one table, newest first, with
// a stat strip, kind/state filters, the send form and each remote job's
// detail. Remote data is refreshed by `link.*` / `job.*` SSE events; local
// runs come from the screen. Inbound job approvals stay on Links.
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
import 'node_link_terms.dart';
import 'node_links_jobs_widgets.dart';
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

/// One row of the jobs table: a local run or a remote job.
class NodeJobItem {
  const NodeJobItem.local(NodeRun this.run) : job = null;
  const NodeJobItem.remote(EmbassyJob this.job) : run = null;
  final NodeRun? run;
  final EmbassyJob? job;

  bool get isLocal => run != null;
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

/// Sliver group of the Jobs page: stat strip, [assignments] (the screen's
/// local assignment sections), the send form, filters, the merged table, the
/// opened remote job's detail and "Load more".
class NodeJobsBoard extends StatefulWidget {
  const NodeJobsBoard({
    super.key,
    required this.runs,
    required this.localEnabled,
    required this.showRemote,
    required this.formOpen,
    required this.onOpenRun,
    this.refreshTrigger,
    this.assignments,
    this.filtered = false,
  });

  /// Local runs; null while loading. Ignored when [localEnabled] is false.
  final List<NodeRun>? runs;
  final bool localEnabled;

  /// Remote jobs need the Operator or Officer role.
  final bool showRemote;

  /// Send form toggle, owned by the page header button.
  final ValueNotifier<bool> formOpen;
  final void Function(NodeRun) onOpenRun;

  /// Optional refresh trigger, owned by the page header Refresh button.
  final Listenable? refreshTrigger;
  final Widget? assignments;

  /// The page shows one assignment: remote jobs are hidden.
  final bool filtered;

  @override
  State<NodeJobsBoard> createState() => _NodeJobsBoardState();
}

class _NodeJobsBoardState extends State<NodeJobsBoard> {
  EmbassyLinks? _links;
  NodeError? _linksError;

  List<EmbassyJob>? _rows;
  NodeError? _error;
  int? _before;
  int _pages = 0;
  int _request = 0;
  bool _loading = false;

  bool _filtersOpen = false;
  String _kind = '';
  String _bucket = '';
  String? _selectedPeer;
  String? _selectedTool;
  final _manualTool = TextEditingController();
  final _args = TextEditingController();
  String? _toolError;
  String? _argsError;
  bool _submitting = false;
  String _notice = '';

  int? _expandedId;
  EmbassyJob? _detail;
  int? _loadingDetail;
  int? _cancelling;

  StreamSubscription<NodeEvent>? _sub;
  StreamSubscription<void>? _reconnectSub;
  Timer? _debounce;
  bool _dirtyLinks = false;
  bool _dirtyJobs = false;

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
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_sub != null || !_remote) return;
    final stream = NodeScope.of(context).events;
    _sub = stream.events.listen((e) {
      final links = isLinkEvent(e);
      final jobs = isJobEvent(e);
      if (links || jobs) _schedule(links: links, jobs: jobs);
    });
    _reconnectSub =
        stream.reconnected.listen((_) => _schedule(links: true, jobs: true));
    _loadLinks();
    _loadJobs();
  }

  @override
  void dispose() {
    widget.refreshTrigger?.removeListener(_onRefreshTrigger);
    _sub?.cancel();
    _reconnectSub?.cancel();
    _debounce?.cancel();
    _manualTool.dispose();
    _args.dispose();
    super.dispose();
  }

  bool get _remote => widget.showRemote && !widget.filtered;

  void _schedule({bool links = false, bool jobs = false}) {
    _dirtyLinks = _dirtyLinks || links;
    _dirtyJobs = _dirtyJobs || jobs;
    _debounce?.cancel();
    _debounce = Timer(const Duration(seconds: 1), () {
      if (_dirtyLinks) _loadLinks();
      if (_dirtyJobs) _loadJobs();
      _dirtyLinks = false;
      _dirtyJobs = false;
    });
  }

  Future<void> _loadLinks() async {
    final res = await NodeScope.of(context).session.api.links();
    if (!mounted) return;
    setState(() {
      _linksError = res.error;
      if (res.ok) _links = res.data ?? const EmbassyLinks();
    });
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
        setState(() {
          _loading = false;
          _error = res.error;
        });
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
          if (!rows.containsKey(_expandedId)) {
            _expandedId = null;
            _detail = null;
          }
        });
        break;
      }
    }
    if (!more && _expandedId != null) await _fetchJob(_expandedId!);
  }

  Future<void> _fetchJob(int id) async {
    setState(() {
      _loadingDetail = id;
      _detail = null;
      _error = null;
    });
    final res = await NodeScope.of(context).session.api.job(id);
    if (!mounted || _expandedId != id) return;
    setState(() {
      _loadingDetail = null;
      _detail = res.data;
      _error = res.error;
    });
  }

  void _toggle(EmbassyJob j) {
    setState(() {
      _expandedId = _expandedId == j.id ? null : j.id;
      _detail = null;
      _loadingDetail = null;
    });
    if (_expandedId != null) _fetchJob(j.id);
  }

  Future<void> _cancelJob(EmbassyJob job) async {
    final l = context.l10n;
    final ok = await ConfirmDialog.show(
      context,
      title: l.embassyCancelJob,
      message: '${job.tool} · ${job.peer}',
      confirmLabel: l.embassyCancelJob,
      cancelLabel: l.commonCancel,
      isDestructive: true,
    );
    if (!mounted || !ok) return;
    setState(() {
      _cancelling = job.id;
      _notice = '';
    });
    final result = await NodeScope.of(context).session.api.cancelJob(job.id);
    if (!mounted) return;
    setState(() {
      _cancelling = null;
      _error = result.error;
      if (result.ok) {
        _notice = result.data == 'cancelled'
            ? l.embassyJobCancelled
            : l.embassyPendingOnChain;
      }
    });
    if (result.ok) await _loadJobs();
  }

  Future<void> _submit(List<EmbassyLink> sendable) async {
    final l = context.l10n;
    EmbassyLink? link;
    for (final item in sendable) {
      if (item.peer == _selectedPeer) {
        link = item;
        break;
      }
    }
    link ??= sendable.isNotEmpty ? sendable.first : null;
    if (link == null) return;
    final scoped = link.effectiveTools ?? const <String>[];
    final tool = scoped.isNotEmpty
        ? (_selectedTool ?? scoped.first)
        : _manualTool.text.trim();
    final parsed = parseJobArgs(_args.text);
    setState(() {
      _error = null;
      _notice = '';
      _toolError = isToolRef(tool) ? null : l.embassyToolInvalid;
      _argsError = switch (parsed.issue) {
        null => null,
        ArgsIssue.notJson => l.embassyArgsNotJson,
        ArgsIssue.notObject => l.embassyArgsNotObject,
      };
    });
    if (_toolError != null || parsed.args == null) return;
    setState(() => _submitting = true);
    final res = await NodeScope.of(context).session.api.createJob(
          peer: link.peer,
          tool: tool,
          args: parsed.args!,
        );
    if (!mounted) return;
    setState(() {
      _submitting = false;
      _error = res.error;
      if (res.ok) {
        _args.clear();
        _notice = l.embassyJobSubmitted;
        widget.formOpen.value = false;
      }
    });
    if (res.ok) await _loadJobs();
  }

  Widget _form(BuildContext context) {
    final l = context.l10n;
    final sendable = sendableLinks(_links?.links ?? const <EmbassyLink>[]);
    if (_linksError != null) {
      return EmbassyErrorNote(_linksError!, onRetry: _loadLinks);
    }
    if (_links == null) return const AppSpinner();
    if (sendable.isEmpty) {
      return InlineNote(l.embassyNoSendablePeers, tone: NoteTone.info);
    }
    EmbassyLink? active;
    for (final item in sendable) {
      if (item.peer == _selectedPeer) {
        active = item;
        break;
      }
    }
    active ??= sendable.first;
    final scoped = active.effectiveTools ?? const <String>[];
    final picked = scoped.contains(_selectedTool)
        ? _selectedTool
        : (scoped.isNotEmpty ? scoped.first : null);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        EmbassyDropdown<String>(
          label: l.embassyPeerLabel,
          value: active.peer,
          items: [for (final s in sendable) s.peer],
          itemLabel: (addr) {
            final match = sendable.firstWhere(
              (e) => e.peer == addr,
              orElse: () => EmbassyLink(peer: addr),
            );
            return peerLabel(match.peerName, match.peer);
          },
          onChanged: (v) => setState(() {
            _selectedPeer = v;
            _selectedTool = null;
          }),
        ),
        const Gap(AppSpacing.x12),
        if (scoped.isNotEmpty)
          EmbassyDropdown<String>(
            label: l.embassyToolLabel,
            value: picked,
            items: scoped,
            itemLabel: (t) => t,
            mono: true,
            onChanged: (v) => setState(() => _selectedTool = v),
          )
        else
          EmbassyField(
            controller: _manualTool,
            label: l.embassyToolLabel,
            errorText: _toolError,
            enabled: !_submitting,
          ),
        const Gap(AppSpacing.x12),
        EmbassyField(
          controller: _args,
          label: l.embassyArgsLabel,
          errorText: _argsError,
          maxLines: 3,
          enabled: !_submitting,
        ),
        const Gap(AppSpacing.x12),
        Align(
          alignment: Alignment.centerLeft,
          child: PrimaryButton(
            label: l.embassySendAction,
            icon: LineIconGlyph.send,
            isLoading: _submitting,
            onPressed: _submitting ? null : () => _submit(sendable),
          ),
        ),
        const Gap(AppSpacing.x16),
      ],
    );
  }

  NodeTableRow _localRow(BuildContext context, NodeRun r) {
    final l = context.l10n;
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
          t('Yerel ajan', 'Local agent'),
          sub: l.embassyRunAssignment(r.assignmentId),
        ),
        NodeCellText(
          template.isEmpty ? shortAddress(r.id) : template,
          sub: [
            if (template.isNotEmpty) shortAddress(r.id),
            l.embassyRunToolCalls(r.toolCallCount),
            if (r.dryRun) l.embassyRunStateDryRun,
            if (r.failureReason.isNotEmpty)
              nodeFailureLabel(context, r.failureReason)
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
        Align(alignment: Alignment.centerLeft, child: NodeRunStatePill(r)),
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
      final who => '${t('Onaylayan', 'Approved by')} ${shortAddress(who)}',
    };
    return NodeTableRow(
      key: ValueKey('job-${j.id}'),
      selected: _expandedId == j.id,
      onTap: () => _toggle(j),
      cells: [
        NodeCellText(
          t('Uzak araç', 'Remote tool'),
          sub: j.payloadSize > 0 ? '${j.payloadSize} B' : null,
        ),
        NodeCellText(
          j.jobId.isNotEmpty ? 'job-${j.jobId}' : '#${j.id}',
          sub: j.tool.isEmpty ? null : j.tool,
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
              '${t('blob silindi', 'blob deleted')} ${nodeDateTime(context, j.shreddedAt)}',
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

  Widget _filters(BuildContext context, bool both) {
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
        if (both)
          drop(
            t('Tür', 'Kind'),
            _kind,
            {
              'local': t('Yerel ajan', 'Local agent'),
              'remote': t('Uzak araç', 'Remote tool'),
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
    final c = context.colors;
    final roles = NodeScope.of(context).session.roles;
    final isOperator = roles.contains(NodeRole.operator);
    final remote = _remote;
    final local = widget.localEnabled;
    final runs = local ? widget.runs : const <NodeRun>[];
    final jobs = remote ? _rows : const <EmbassyJob>[];
    final ready = runs != null && jobs != null;
    final all = ready ? nodeJobItems(runs, jobs) : const <NodeJobItem>[];
    final both = local && remote;
    final shown = [
      for (final i in all)
        if ((_kind.isEmpty || (_kind == 'local') == i.isLocal) &&
            (_bucket.isEmpty || i.bucket.name == _bucket))
          i,
    ];
    int count(NodeJobBucket b) => all.where((i) => i.bucket == b).length;
    String n(int? v) => v == null ? '—' : v.toString();
    final open = jobs?.where((j) => j.id == _expandedId).firstOrNull;
    final active = count(NodeJobBucket.running) + count(NodeJobBucket.waiting);
    final failed = count(NodeJobBucket.failed);
    final filtering = _kind.isNotEmpty || _bucket.isNotEmpty;

    return SliverMainAxisGroup(
      slivers: [
        SliverToBoxAdapter(
          child: NodeStatStrip([
            if (local)
              NodeStat(
                t('Yerel çalıştırma', 'Local runs'),
                n(runs?.length),
                caption:
                    t('Bu düğümdeki ajan görevleri', 'Agent assignments here'),
              ),
            if (remote)
              NodeStat(
                t('Gönderilen uzak iş', 'Remote jobs sent'),
                n(jobs?.length),
                caption: _before != null
                    ? t('Yüklenen sayfalar', 'Loaded pages')
                    : t('Karşı taraf araçlarına', 'To peer tools'),
              ),
            NodeStat(
              t('Sürüyor', 'Running'),
              n(ready ? active : null),
              caption:
                  t('Onay bekleyenler dahil', 'Including awaiting approval'),
            ),
            NodeStat(
              t('Başarısız', 'Failed'),
              n(ready ? failed : null),
              caption: t('Son kayıtlarda', 'In recent records'),
              color: failed > 0 ? c.error : null,
            ),
          ]),
        ),
        if (widget.assignments != null)
          SliverToBoxAdapter(child: widget.assignments!),
        if (remote && isOperator)
          SliverToBoxAdapter(
            child: ValueListenableBuilder<bool>(
              valueListenable: widget.formOpen,
              builder: (context, formOpen, _) => !formOpen
                  ? const SizedBox.shrink()
                  : ModuleSection(
                      label: t('Uzak iş gönder', 'Send remote job'),
                      trailing: TextLinkButton(
                        label: t('Kapat', 'Close'),
                        onPressed: () => widget.formOpen.value = false,
                      ),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          Text(
                            t(
                              'Yük şifreli gider; zincire yalnız hash yazılır.',
                              'The payload travels encrypted; only hashes go on chain.',
                            ),
                            style: context.type.small,
                          ),
                          const Gap(AppSpacing.x12),
                          _form(context),
                        ],
                      ),
                    ),
            ),
          ),
        SliverToBoxAdapter(
          child: ModuleSection(
            label: t('İş geçmişi', 'Job history'),
            trailing: ready && all.isNotEmpty
                ? Wrap(
                    spacing: AppSpacing.x12,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: [
                      Text(
                        shown.length == all.length
                            ? '${all.length}'
                            : '${shown.length} / ${all.length}',
                        style: context.type.small,
                      ),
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
                  _filters(context, both),
                  const Gap(AppSpacing.x12),
                ],
                if (_notice.isNotEmpty) InlineNote(_notice, tone: NoteTone.ok),
                if (_error != null)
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
        if (open != null)
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.only(top: AppSpacing.x12),
              child: NodeJobRow(
                key: ValueKey('job-detail-${open.id}'),
                job: _detail?.id == open.id ? _detail! : open,
                expanded: true,
                loading: _loadingDetail == open.id,
                detailLoaded: _detail?.id == open.id,
                onCancel: isOperator &&
                        _cancelling == null &&
                        _detail?.id == open.id &&
                        _detail!.canCancel
                    ? () => _cancelJob(_detail!)
                    : null,
                onToggle: () => _toggle(open),
              ),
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

/// The merged jobs table: Kind, Job, Counterparty, Started, State.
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
        NodeColumn(t('Tür', 'Kind')),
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
